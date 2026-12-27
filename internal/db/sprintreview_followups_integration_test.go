package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sprintreview"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSprintReviewFollowUps(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	reviews := &sprintreview.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "secret"}
	retros := &retro.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "secret"}
	ownerID, memberID, viewerID, outsiderID := insertUser(t, d), insertUser(t, d), insertUser(t, d), insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('follow') RETURNING id`)
	for userID, role := range map[string]string{ownerID: "MEMBER", memberID: "MEMBER", viewerID: "VIEWER"} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`,
			teamID, userID, role)
		require.NoError(t, err)
	}

	newReview := func(teamID string) (*thunderdome.SprintReview, string) {
		review, err := reviews.Create(ctx, ownerID, thunderdome.SprintReviewCreate{TeamID: teamID, Name: "Review"})
		require.NoError(t, err)
		require.NoError(t, reviews.AddFeedback(ctx, review.ID, "", ownerID, "<p>Export is slow</p>", ""))
		review, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)

		return review, review.Feedback[0].ID
	}
	review, feedbackID := newReview(teamID)

	t.Run("an action item joins the team's list", func(t *testing.T) {
		require.NoError(t, reviews.CreateAction(ctx, review.ID, feedbackID, " Speed up export ", "2027-01-15",
			[]string{memberID, outsiderID, "nobody"}))

		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		require.Len(t, got.Actions, 1)
		action := got.Actions[0]
		assert.Equal(t, "Speed up export", action.Content)
		assert.Equal(t, "2027-01-15", action.DueDate)
		assert.Equal(t, feedbackID, action.FeedbackID)
		require.Len(t, action.Assignees, 1, "only those who could take part are given it")
		assert.Equal(t, memberID, action.Assignees[0].ID)
		assert.Empty(t, action.Assignees[0].Email)

		team, count, err := retros.GetTeamRetroActions(teamID, 10, 0, false, "")
		require.NoError(t, err)
		require.Equal(t, 1, count)
		assert.Equal(t, review.ID, team[0].SprintReviewID)
		assert.Empty(t, team[0].RetroID)

		_, count, err = retros.GetTeamRetroActions(teamID, 10, 0, false, "00000000-0000-0000-0000-000000000000")
		require.NoError(t, err)
		assert.Equal(t, 1, count, "carried over into retros")

		mine, count, err := retros.GetUserRetroActions(memberID, "", 10, 0, false)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		require.Len(t, mine, 1)
		assert.Equal(t, teamID, mine[0].TeamID)
		assert.Equal(t, review.ID, mine[0].SprintReviewID)
	})

	t.Run("is changed, assigned and removed", func(t *testing.T) {
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		actionID := got.Actions[0].ID
		none := ""

		require.NoError(t, reviews.UpdateAction(ctx, review.ID, actionID, "Done now", true, &none))
		require.NoError(t, reviews.AddActionAssignee(ctx, review.ID, actionID, ownerID))
		require.NoError(t, reviews.RemoveActionAssignee(ctx, review.ID, actionID, memberID))
		assert.ErrorIs(t, reviews.AddActionAssignee(ctx, review.ID, actionID, outsiderID),
			thunderdome.ErrSprintReviewActionInvalid)

		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, got.Actions[0].Completed)
		assert.Empty(t, got.Actions[0].DueDate)
		require.Len(t, got.Actions[0].Assignees, 1)
		assert.Equal(t, ownerID, got.Actions[0].Assignees[0].ID)

		other, _ := newReview(teamID)
		assert.ErrorIs(t, reviews.DeleteAction(ctx, other.ID, actionID), thunderdome.ErrSprintReviewActionInvalid)
		require.NoError(t, reviews.DeleteAction(ctx, review.ID, actionID))
	})

	t.Run("is made from the review's own feedback, after it is completed too", func(t *testing.T) {
		_, otherFeedback := newReview("")
		assert.ErrorIs(t, reviews.CreateAction(ctx, review.ID, otherFeedback, "x", "", nil),
			thunderdome.ErrSprintReviewFeedbackInvalid)
		assert.ErrorIs(t, reviews.CreateAction(ctx, review.ID, feedbackID, " ", "", nil),
			thunderdome.ErrSprintReviewActionInvalid)
		require.NoError(t, reviews.Complete(ctx, review.ID))
		assert.NoError(t, reviews.CreateAction(ctx, review.ID, feedbackID, "Later", "", nil))
	})

	t.Run("says who facilitates and who is on the team", func(t *testing.T) {
		for name, tc := range map[string]struct {
			userID              string
			facilitator, member bool
		}{
			"facilitator": {ownerID, true, true},
			"member":      {memberID, false, true},
			"viewer":      {viewerID, false, false},
			"outsider":    {outsiderID, false, false},
		} {
			t.Run(name, func(t *testing.T) {
				facilitator, member, err := reviews.ActionRights(ctx, review.ID, tc.userID)
				require.NoError(t, err)
				assert.Equal(t, tc.facilitator, facilitator)
				assert.Equal(t, tc.member, member)
			})
		}
	})
}

func TestSprintReviewFeedbackRecords(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	reviews := &sprintreview.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "secret"}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	store := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	member := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, member)
	require.NoError(t, err)
	_, err = d.DB.Exec(
		`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	require.NoError(t, err)
	review, err := reviews.Create(ctx, member, thunderdome.SprintReviewCreate{TeamID: f.team, Name: "Sprint 12"})
	require.NoError(t, err)
	require.NoError(t, reviews.AddFeedback(ctx, review.ID, "", member, "<p>Export is <strong>slow</strong></p><p>Since Monday</p>", ""))
	review, err = reviews.Get(ctx, review.ID, member)
	require.NoError(t, err)
	target := thunderdome.IssueTarget{
		Kind: thunderdome.IssueTargetSprintReviewFeedback, SessionID: review.ID, RecordID: review.Feedback[0].ID,
	}

	made, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, target, "")
	require.NoError(t, err)
	assert.Equal(t, "Export is slow", made.Item.Title)
	assert.NotContains(t, made.Item.Title, "<", "the title is the text of the first paragraph")
	item, err := items.GetItem(ctx, f.teamProject, made.Item.ID)
	require.NoError(t, err)
	assert.Contains(t, item.Description, `Sprint Review: <a href="/sprint-review/`+review.ID+`"`)
	linked, err := items.SessionWorkItems(ctx, target.Kind, review.ID, thunderdome.ItemViewer{UserID: member})
	require.NoError(t, err)
	require.Len(t, linked, 1)
	_, err = items.CreateSessionWorkItem(ctx, f.teamProject, member, target, "")
	assert.ErrorIs(t, err, thunderdome.ErrSessionWorkItemExists)

	_, err = store.StartLink(ctx, target, thunderdome.ExternalRef{
		Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ContainerKey: "ABC",
	}, "Export is slow", member, false)
	require.NoError(t, err)
}
