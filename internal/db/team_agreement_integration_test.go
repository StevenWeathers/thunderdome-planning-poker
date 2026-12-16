package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTeamAgreement(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.Service{DB: d.DB, Logger: d.Logger}
	notices := &notification.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	join := func(teamID string, name string, role string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::varchar, $1::varchar || '@example.com', 'REGISTERED', true) RETURNING id`, name)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`,
			teamID, id, role)
		require.NoError(t, err)

		return id
	}
	ana, ben, viewer := join(f.team, "ana", "ADMIN"), join(f.team, "ben", "MEMBER"), join(f.team, "vic", "VIEWER")
	outsider := join(f.soloTeam, "oz", "ADMIN")

	// unread gives the unread notices of the type a person has
	unread := func(userID string, kind string) []*thunderdome.Notification {
		list, err := notices.GetUserNotifications(ctx, userID, true, true)
		require.NoError(t, err)
		found := make([]*thunderdome.Notification, 0)
		for _, n := range list {
			if n.Type == kind && !n.Read {
				found = append(found, n)
			}
		}

		return found
	}
	acknowledged := func(agreement *thunderdome.TeamAgreement) map[string]bool {
		members := map[string]bool{}
		for _, m := range agreement.Members {
			members[m.ID] = m.Acknowledged
		}

		return members
	}
	const ask, due = thunderdome.NotificationTypeAgreementAcknowledge, thunderdome.NotificationTypeAgreementReviewDue

	t.Run("a team starts without one", func(t *testing.T) {
		agreement, err := svc.AgreementGet(ctx, f.team)
		require.NoError(t, err)
		assert.Zero(t, agreement.Version)
		assert.Empty(t, agreement.Items)
		assert.NotNil(t, agreement.Items)

		assert.ErrorIs(t, svc.AgreementAcknowledge(ctx, f.team, ana, 1), thunderdome.ErrAgreementNotFound)
		assert.ErrorIs(t, svc.AgreementReview(ctx, f.team, ana), thunderdome.ErrAgreementNotFound)
		assert.ErrorIs(t, svc.AgreementSetSettings(ctx, f.team, thunderdome.AgreementSettings{ReviewMonths: 3}),
			thunderdome.ErrAgreementNotFound)
	})

	var first *thunderdome.TeamAgreement
	t.Run("the first version asks everyone but its author and viewers", func(t *testing.T) {
		var err error
		first, err = svc.AgreementSave(ctx, f.team, ana, thunderdome.AgreementInput{Items: []*thunderdome.AgreementItem{
			{Title: "Be on time", Category: thunderdome.AgreementCategoryMeetings},
			{Title: "Review within a day", Text: "Or say when", Category: thunderdome.AgreementCategoryQuality},
		}})
		require.NoError(t, err)
		assert.Equal(t, 1, first.Version)
		require.Len(t, first.Items, 2)
		assert.Equal(t, "Be on time", first.Items[0].Title)
		assert.NotEmpty(t, first.Items[0].ID)
		require.NotNil(t, first.UpdatedBy)
		assert.Equal(t, ana, first.UpdatedBy.ID)
		assert.Equal(t, map[string]bool{ana: true, ben: false}, acknowledged(first))

		require.Len(t, unread(ben, ask), 1)
		notice := unread(ben, ask)[0]
		assert.Equal(t, "integration", notice.Data["name"], "the notice names the team")
		assert.Equal(t, f.org, notice.Data["organizationId"])
		assert.Equal(t, f.dept, notice.Data["departmentId"])
		assert.Empty(t, unread(ana, ask))
		assert.Empty(t, unread(viewer, ask))
	})

	t.Run("a member acknowledges what is in force", func(t *testing.T) {
		assert.ErrorIs(t, svc.AgreementAcknowledge(ctx, f.team, ben, 2), thunderdome.ErrAgreementConflict)
		assert.ErrorIs(t, svc.AgreementAcknowledge(ctx, f.team, outsider, 1), thunderdome.ErrAgreementNotMember)
		assert.ErrorIs(t, svc.AgreementAcknowledge(ctx, f.team, viewer, 1), thunderdome.ErrAgreementNotMember)
		require.NoError(t, svc.AgreementAcknowledge(ctx, f.team, ben, 1))

		agreement, err := svc.AgreementGet(ctx, f.team)
		require.NoError(t, err)
		assert.Equal(t, map[string]bool{ana: true, ben: true}, acknowledged(agreement))
		assert.Empty(t, unread(ben, ask), "what was asked is done")
	})

	t.Run("saving what is there changes nothing", func(t *testing.T) {
		same, err := svc.AgreementSave(ctx, f.team, ben, thunderdome.AgreementInput{Version: 1, Items: first.Items})
		require.NoError(t, err)
		assert.Equal(t, 1, same.Version)
	})

	t.Run("a change asks again, and is kept in the history", func(t *testing.T) {
		changed := *first.Items[1]
		changed.Text = "Within the working day"
		in := thunderdome.AgreementInput{Version: 1, Note: "From the retro", Items: []*thunderdome.AgreementItem{
			&changed, {Title: "No meetings on Friday", Category: thunderdome.AgreementCategoryMeetings},
		}}
		second, err := svc.AgreementSave(ctx, f.team, ben, in)
		require.NoError(t, err)
		assert.Equal(t, 2, second.Version)
		assert.Equal(t, map[string]bool{ana: false, ben: true}, acknowledged(second))
		assert.Len(t, unread(ana, ask), 1)

		_, err = svc.AgreementSave(ctx, f.team, ana, in)
		assert.ErrorIs(t, err, thunderdome.ErrAgreementConflict, "the first version is no longer in force")

		versions, total, err := svc.AgreementVersions(ctx, f.team, 1, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, total)
		require.Len(t, versions, 1)
		assert.Equal(t, 2, versions[0].Version)
		assert.Equal(t, "From the retro", versions[0].Note)
		assert.Equal(t, ben, versions[0].CreatedBy.ID)
		kinds := make([]string, 0)
		for _, change := range versions[0].Changes {
			kinds = append(kinds, change.Kind+" "+change.Item.Title)
		}
		assert.Equal(t, []string{
			"changed Review within a day", "added No meetings on Friday", "removed Be on time",
		}, kinds)

		versions, _, err = svc.AgreementVersions(ctx, f.team, 10, 1)
		require.NoError(t, err)
		require.Len(t, versions, 1)
		assert.Len(t, versions[0].Changes, 2, "all of the first was added")
	})

	t.Run("who joins later is asked once, and again when they come back", func(t *testing.T) {
		told, err := svc.AgreementNotifyMembers(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "everyone was told by the save")

		cat := join(f.team, "cat", "MEMBER")
		told, err = svc.AgreementNotifyMembers(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
		assert.Len(t, unread(cat, ask), 1)
		told, err = svc.AgreementNotifyMembers(ctx)
		require.NoError(t, err)
		assert.Zero(t, told)

		require.NoError(t, svc.AgreementAcknowledge(ctx, f.team, cat, 2))
		_, err = d.DB.Exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team, cat)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2)`, f.team, cat)
		require.NoError(t, err)
		agreement, err := svc.AgreementGet(ctx, f.team)
		require.NoError(t, err)
		assert.False(t, acknowledged(agreement)[cat])
	})

	t.Run("the reviews follow the cadence", func(t *testing.T) {
		day := func(query string) string { return insertID(t, d, `SELECT to_char((`+query+`)::date, 'YYYY-MM-DD')`) }

		assert.ErrorIs(t, svc.AgreementSetSettings(ctx, f.team, thunderdome.AgreementSettings{ReviewMonths: 5}),
			thunderdome.ErrAgreementInvalid)
		require.NoError(t, svc.AgreementSetSettings(ctx, f.team,
			thunderdome.AgreementSettings{ReviewMonths: 3, RetroPrompt: true}))
		agreement, err := svc.AgreementGet(ctx, f.team)
		require.NoError(t, err)
		assert.Equal(t, 3, agreement.ReviewMonths)
		assert.True(t, agreement.RetroPrompt)
		assert.Equal(t, day(`CURRENT_DATE + INTERVAL '3 months'`), agreement.NextReviewOn)
		assert.False(t, agreement.ReviewDue)
		told, err := svc.AgreementNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told)

		_, err = d.DB.Exec(`UPDATE thunderdome.team_agreement SET next_review_on = CURRENT_DATE WHERE team_id = $1`, f.team)
		require.NoError(t, err)
		told, err = svc.AgreementNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
		assert.Len(t, unread(ana, due), 1)
		assert.Len(t, unread(ben, due), 1)
		assert.Empty(t, unread(viewer, due))
		told, err = svc.AgreementNotifyReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "once for each time it is due")

		require.NoError(t, svc.AgreementReview(ctx, f.team, ben))
		agreement, err = svc.AgreementGet(ctx, f.team)
		require.NoError(t, err)
		assert.False(t, agreement.ReviewDue)
		assert.Equal(t, day(`CURRENT_DATE + INTERVAL '3 months'`), agreement.NextReviewOn)
		require.NotNil(t, agreement.LastReviewedBy)
		assert.Equal(t, ben, agreement.LastReviewedBy.ID)

		require.NoError(t, svc.AgreementSetSettings(ctx, f.team, thunderdome.AgreementSettings{}))
		agreement, err = svc.AgreementGet(ctx, f.team)
		require.NoError(t, err)
		assert.Empty(t, agreement.NextReviewOn)
	})

	t.Run("the notices are emailed with where the team is", func(t *testing.T) {
		queued, err := notices.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		kinds := map[string]bool{}
		for _, q := range queued {
			kinds[q.Type] = true
			assert.Equal(t, f.team, q.CheckinTeamID)
			assert.Equal(t, "integration", q.CheckinTeamName)
			assert.Equal(t, f.org, q.OwnerOrgID)
		}
		assert.Equal(t, map[string]bool{ask: true, due: true}, kinds)
	})

	t.Run("one emptied asks nothing", func(t *testing.T) {
		_, err := svc.AgreementSave(ctx, f.team, ana, thunderdome.AgreementInput{Version: 2})
		require.NoError(t, err)
		told, err := svc.AgreementNotifyMembers(ctx)
		require.NoError(t, err)
		assert.Zero(t, told)
	})

	t.Run("its people leave and the history stays", func(t *testing.T) {
		_, err := d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, ben)
		require.NoError(t, err)
		versions, _, err := svc.AgreementVersions(ctx, f.team, 10, 1)
		require.NoError(t, err)
		assert.Nil(t, versions[0].CreatedBy)
	})
}
