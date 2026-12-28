package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sprintreview"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSprintReviewSprintItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	reviews := &sprintreview.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "secret"}
	ownerID := insertUser(t, d)
	outsiderID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('review') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		teamID, ownerID)
	require.NoError(t, err)
	projectID := insertID(t, d, `INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('REV', 'Review', $1) RETURNING id`, teamID)
	sprintID := insertID(t, d, `INSERT INTO thunderdome.project_sprint (project_id, name, started_at)
		VALUES ($1, 'Sprint 1', NOW()) RETURNING id`, projectID)
	typeID := insertID(t, d, `SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL
		AND department_id IS NULL AND team_id IS NULL LIMIT 1`)
	status := func(category string, dropped bool) string {
		return insertID(t, d, `INSERT INTO thunderdome.item_status (name, status_key, category, not_delivered, team_id)
			VALUES ($1::varchar, $1::varchar, $2, $3, $4) RETURNING id`,
			category+map[bool]string{true: "_dropped"}[dropped], category, dropped, teamID)
	}
	done, dropped, todo := status("done", false), status("done", true), status("todo", false)
	item := func(key string, statusID string) string {
		return insertID(t, d, `INSERT INTO thunderdome.project_item
			(project_id, item_key, title, description, type_id, status_id, rank, sprint_id)
			VALUES ($1, $2::varchar, 'Title ' || $2::varchar, '<p>about</p>', $3, $4, $2::varchar, $5) RETURNING id`,
			projectID, key, typeID, statusID, sprintID)
	}
	finished := item("REV-1", done)
	item("REV-2", dropped)
	later := item("REV-3", todo)

	review, err := reviews.Create(ctx, ownerID, thunderdome.SprintReviewCreate{
		TeamID: teamID, Name: "Review", FacilitatorCode: "lead", SprintID: sprintID,
	})
	require.NoError(t, err)

	t.Run("copies only the items done so far, leaving out dropped ones", func(t *testing.T) {
		require.Len(t, review.Items, 1)
		assert.Equal(t, "REV-1", review.Items[0].ItemKey)
		assert.Equal(t, "Title REV-1", review.Items[0].Title)
		assert.Equal(t, "<p>about</p>", review.Items[0].Description)
		assert.Equal(t, thunderdome.SprintReviewItemPending, review.Items[0].Status)
		assert.Equal(t, sprintID, review.SprintID)
		assert.Equal(t, projectID, review.ProjectID)
		assert.Equal(t, "lead", review.FacilitatorCode)
		assert.Equal(t, []string{ownerID}, review.Facilitators)
	})

	t.Run("keeps the copy when the work item changes", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET title = 'Renamed' WHERE id = $1`, finished)
		require.NoError(t, err)
		got, err := reviews.Get(ctx, review.ID, outsiderID)
		require.NoError(t, err)

		assert.Equal(t, "Title REV-1", got.Items[0].Title)
		assert.Empty(t, got.FacilitatorCode, "only facilitators are given the code")
	})

	t.Run("adds items finished later once", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET status_id = $2 WHERE id = $1`, later, done)
		require.NoError(t, err)
		require.NoError(t, reviews.AddItems(ctx, review.ID, ownerID, thunderdome.SprintReviewAddItems{Sprint: true}))
		require.NoError(t, reviews.AddItems(ctx, review.ID, ownerID, thunderdome.SprintReviewAddItems{Sprint: true}))

		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		require.Len(t, got.Items, 2)
		assert.Equal(t, "REV-3", got.Items[1].ItemKey)
	})

	t.Run("doesn't bring back a removed item", func(t *testing.T) {
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		require.NoError(t, reviews.RemoveItem(ctx, review.ID, got.Items[1].ID))
		require.NoError(t, reviews.AddItems(ctx, review.ID, ownerID, thunderdome.SprintReviewAddItems{Sprint: true}))
		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Len(t, got.Items, 1)
		require.NoError(t, reviews.AddItems(ctx, review.ID, ownerID,
			thunderdome.SprintReviewAddItems{WorkItemIDs: []string{later}}), "it can still be picked")
	})

	t.Run("only those who can open the project get a link", func(t *testing.T) {
		links, err := reviews.ItemLinks(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Len(t, links, 2)

		links, err = reviews.ItemLinks(ctx, review.ID, outsiderID)
		require.NoError(t, err)
		assert.Empty(t, links)
	})

	t.Run("refuses a sprint or work item the user can't open", func(t *testing.T) {
		_, err := reviews.Create(ctx, outsiderID, thunderdome.SprintReviewCreate{Name: "x", SprintID: sprintID})
		assert.ErrorIs(t, err, thunderdome.ErrSprintReviewSprintInvalid)

		_, err = reviews.Create(ctx, outsiderID, thunderdome.SprintReviewCreate{
			Name: "x", SprintReviewAddItems: thunderdome.SprintReviewAddItems{WorkItemIDs: []string{finished}},
		})
		assert.ErrorIs(t, err, thunderdome.ErrSprintReviewItemInvalid)
	})

	t.Run("takes the done items recorded when a sprint was completed", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_sprint SET completed_at = NOW() WHERE id = $1`, sprintID)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_end, end_category)
			VALUES ($1, $2, TRUE, 'done')`, sprintID, finished)
		require.NoError(t, err)
		// moved on since, which doesn't take it out of the report
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET sprint_id = NULL WHERE project_id = $1`, projectID)
		require.NoError(t, err)

		got, err := reviews.Create(ctx, ownerID, thunderdome.SprintReviewCreate{
			Name: "after", SprintID: sprintID, TeamID: teamID,
		})
		require.NoError(t, err)
		require.Len(t, got.Items, 1)
		assert.Equal(t, "REV-1", got.Items[0].ItemKey)
	})

	t.Run("is listed for the user, team, project and sprint", func(t *testing.T) {
		for name, list := range map[string]func() ([]*thunderdome.SprintReview, int, error){
			"user": func() ([]*thunderdome.SprintReview, int, error) { return reviews.ListByUser(ctx, ownerID, 10, 0) },
			"team": func() ([]*thunderdome.SprintReview, int, error) { return reviews.ListByTeam(ctx, teamID, 10, 0) },
			"sprint": func() ([]*thunderdome.SprintReview, int, error) {
				return reviews.ListByProject(ctx, projectID, sprintID, 10, 0)
			},
		} {
			got, count, err := list()
			require.NoError(t, err, name)
			assert.Equal(t, 2, count, name)
			assert.Len(t, got, 2, name)
		}
		_, count, err := reviews.ListByUser(ctx, outsiderID, 10, 0)
		require.NoError(t, err)
		assert.Zero(t, count)
	})
}

func TestSprintReviewRunning(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	reviews := &sprintreview.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "secret"}
	ownerID := insertUser(t, d)
	guestID := insertUser(t, d)

	review, err := reviews.Create(ctx, ownerID, thunderdome.SprintReviewCreate{
		Name: "Review", JoinCode: "join",
		SprintReviewAddItems: thunderdome.SprintReviewAddItems{Items: []thunderdome.SprintReviewItemInput{
			{Title: "First", Description: `<p onclick="x()">hi</p>`}, {Title: "Second"},
		}},
	})
	require.NoError(t, err)
	require.Len(t, review.Items, 2)
	first, second := review.Items[0].ID, review.Items[1].ID
	require.NoError(t, reviews.AddUser(ctx, review.ID, guestID))

	t.Run("sanitizes typed descriptions and keeps the join code", func(t *testing.T) {
		assert.Equal(t, "<p>hi</p>", review.Items[0].Description)
		assert.Equal(t, "join", review.JoinCode)
	})

	t.Run("orders every item", func(t *testing.T) {
		assert.ErrorIs(t, reviews.OrderItems(ctx, review.ID, []string{second}), thunderdome.ErrSprintReviewItemInvalid)
		require.NoError(t, reviews.OrderItems(ctx, review.ID, []string{second, first}))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, []string{second, first}, []string{got.Items[0].ID, got.Items[1].ID})
	})

	t.Run("an item is shown once marked, not by presenting it", func(t *testing.T) {
		require.NoError(t, reviews.SetCurrentItem(ctx, review.ID, first))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, first, got.CurrentItemID)
		assert.NotNil(t, got.CurrentItemStartedAt)
		assert.Equal(t, thunderdome.SprintReviewItemPending, got.Items[1].Status)

		assert.ErrorIs(t, reviews.SetCurrentItem(ctx, review.ID, "00000000-0000-0000-0000-000000000000"),
			thunderdome.ErrSprintReviewItemInvalid)
		require.NoError(t, reviews.SetItemStatus(ctx, review.ID, first, thunderdome.SprintReviewItemShown))
		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.SprintReviewItemShown, got.Items[1].Status)
	})

	t.Run("a presenter is someone who joined or a typed name", func(t *testing.T) {
		require.NoError(t, reviews.SetItemDetails(ctx, review.ID, first,
			thunderdome.SprintReviewItemDetails{PresenterID: guestID, TimeboxMinutes: 5}))
		err := reviews.SetItemDetails(ctx, review.ID, first,
			thunderdome.SprintReviewItemDetails{PresenterID: insertUser(t, d)})
		assert.ErrorIs(t, err, thunderdome.ErrSprintReviewPresenterInvalid)
		require.NoError(t, reviews.SetItemDetails(ctx, review.ID, second,
			thunderdome.SprintReviewItemDetails{PresenterName: "Ana"}))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, "Ana", got.Items[0].PresenterName)
		assert.Equal(t, "integration", got.Items[1].PresenterName)
		assert.Equal(t, 5, got.Items[1].TimeboxMinutes)
	})

	t.Run("feedback is edited and deleted by its author or a facilitator", func(t *testing.T) {
		require.NoError(t, reviews.AddFeedback(ctx, review.ID, first, guestID, " <p>great</p> ", ""))
		require.NoError(t, reviews.AddFeedback(ctx, review.ID, "", ownerID, "<p>overall</p>", ""))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		require.Len(t, got.Feedback, 2)
		theirs, mine := got.Feedback[0], got.Feedback[1]
		assert.Equal(t, "<p>great</p>", theirs.Content)
		assert.Empty(t, mine.ItemID)

		assert.ErrorIs(t, reviews.EditFeedback(ctx, review.ID, mine.ID, guestID, "<p>no</p>"),
			thunderdome.ErrSprintReviewNotAllowed)
		assert.ErrorIs(t, reviews.DeleteFeedback(ctx, review.ID, mine.ID, guestID),
			thunderdome.ErrSprintReviewNotAllowed)
		require.NoError(t, reviews.EditFeedback(ctx, review.ID, theirs.ID, ownerID, "<p>moderated</p>"))
		require.NoError(t, reviews.AddReaction(ctx, review.ID, theirs.ID, ownerID, "👍"))
		require.NoError(t, reviews.AddReaction(ctx, review.ID, theirs.ID, ownerID, "👍"))
		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		require.Len(t, got.Feedback[0].Reactions, 1)
		assert.ErrorIs(t, reviews.RemoveReaction(ctx, review.ID, got.Feedback[0].Reactions[0].ID, guestID),
			thunderdome.ErrSprintReviewNotAllowed)
		require.NoError(t, reviews.RemoveReaction(ctx, review.ID, got.Feedback[0].Reactions[0].ID, ownerID))
		require.NoError(t, reviews.DeleteFeedback(ctx, review.ID, theirs.ID, ownerID))
	})

	t.Run("replies stay in the thread they are to", func(t *testing.T) {
		require.NoError(t, reviews.AddFeedback(ctx, review.ID, second, ownerID, "<p>question</p>", ""))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		overall, question := got.Feedback[0], got.Feedback[1]

		require.NoError(t, reviews.AddFeedback(ctx, review.ID, second, guestID, "<p>answer</p>", question.ID))
		require.NoError(t, reviews.AddFeedback(ctx, review.ID, "", guestID, "<p>agreed</p>", overall.ID))
		assert.ErrorIs(t, reviews.AddFeedback(ctx, review.ID, "", guestID, "<p>x</p>", question.ID),
			thunderdome.ErrSprintReviewFeedbackInvalid, "a reply is on what its thread is on")
		assert.ErrorIs(t, reviews.AddFeedback(ctx, review.ID, first, guestID, "<p>x</p>", question.ID),
			thunderdome.ErrSprintReviewFeedbackInvalid)
		assert.ErrorIs(t, reviews.AddFeedback(ctx, review.ID, second, guestID, "<script>x</script>", ""),
			thunderdome.ErrSprintReviewFeedbackInvalid, "nothing is left to say")

		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		require.Len(t, got.Feedback, 4)
		assert.Equal(t, question.ID, got.Feedback[2].ParentID)
		assert.Equal(t, second, got.Feedback[2].ItemID)
		require.NoError(t, reviews.DeleteFeedback(ctx, review.ID, question.ID, ownerID))
		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Len(t, got.Feedback, 2, "a thread goes with its replies")
	})

	t.Run("is read only once completed, until reopened", func(t *testing.T) {
		require.NoError(t, reviews.Complete(ctx, review.ID))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.NotNil(t, got.CompletedAt)
		assert.Empty(t, got.CurrentItemID)
		assert.Equal(t, thunderdome.SprintReviewItemSkipped, got.Items[0].Status)
		assert.Equal(t, thunderdome.SprintReviewItemShown, got.Items[1].Status)

		assert.ErrorIs(t, reviews.AddFeedback(ctx, review.ID, "", guestID, "late", ""),
			thunderdome.ErrSprintReviewCompleted)
		assert.ErrorIs(t, reviews.SetNotes(ctx, review.ID, ownerID, "late"), thunderdome.ErrSprintReviewCompleted)

		require.NoError(t, reviews.Reopen(ctx, review.ID))
		assert.NoError(t, reviews.SetNotes(ctx, review.ID, ownerID, "more"))
	})

	t.Run("keeps a facilitator", func(t *testing.T) {
		_, err := reviews.RemoveFacilitator(ctx, review.ID, ownerID)
		assert.ErrorContains(t, err, "ONLY_FACILITATOR")
		ids, err := reviews.AddFacilitator(ctx, review.ID, guestID)
		require.NoError(t, err)
		assert.Len(t, ids, 2)
		assert.NoError(t, reviews.ConfirmFacilitator(ctx, review.ID, guestID))
	})

	t.Run("emails registered people only", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET type = 'REGISTERED', email = 'a@example.com' WHERE id = $1`,
			ownerID)
		require.NoError(t, err)
		users, err := reviews.CompletedEmailUsers(ctx, review.ID)
		require.NoError(t, err)
		require.Len(t, users, 1)
		assert.Equal(t, ownerID, users[0].ID)
	})

	t.Run("tells those mentioned", func(t *testing.T) {
		reader := insertUser(t, d)
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET type = 'REGISTERED', verified = TRUE,
			email = 'reader@example.com' WHERE id = $1`, reader)
		require.NoError(t, err)
		require.NoError(t, reviews.AddUser(ctx, review.ID, reader))
		people, err := reviews.Mentionable(ctx, review.ID)
		require.NoError(t, err)
		assert.Contains(t, people, &thunderdome.SprintReviewMentionable{ID: reader, Name: "integration"})

		require.NoError(t, reviews.AddFeedback(ctx, review.ID, first, ownerID,
			`<p><span data-mention="`+reader+`">@r</span> look</p>`, ""))

		notices := &notification.Service{DB: d.DB, Logger: d.Logger}
		listed, err := notices.GetUserNotifications(ctx, reader, true, true)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, thunderdome.NotificationTypeSprintReviewMentioned, listed[0].Type)
		assert.Equal(t, review.ID, *listed[0].ReferenceID)
		assert.Equal(t, "Review", listed[0].Data["name"])
		assert.Equal(t, first, listed[0].Data["itemId"])

		queued, err := notices.ItemEmailClaim(ctx, 3, time.Minute, 10)
		require.NoError(t, err)
		require.Len(t, queued, 1)
		assert.Equal(t, review.ID, queued[0].SprintReviewID)
		assert.Equal(t, first, queued[0].SprintReviewItemID)
	})

	t.Run("notes are sanitized HTML, telling those newly mentioned", func(t *testing.T) {
		writer := insertUser(t, d)
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, writer)
		require.NoError(t, err)
		require.NoError(t, reviews.AddUser(ctx, review.ID, writer))
		html := `<p onclick="x()">Q&amp;A <span data-mention="` + writer + `">@w</span></p>`
		require.NoError(t, reviews.SetNotes(ctx, review.ID, ownerID, html))
		got, err := reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, `<p>Q&amp;A <span data-mention="`+writer+`">@w</span></p>`, got.Notes)

		notices := &notification.Service{DB: d.DB, Logger: d.Logger}
		listed, err := notices.GetUserNotifications(ctx, writer, true, true)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, "notes", listed[0].Data["itemId"])

		require.NoError(t, reviews.SetNotes(ctx, review.ID, ownerID, "<p></p>"))
		got, err = reviews.Get(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.Empty(t, got.Notes)
	})

	t.Run("can be deleted by its facilitators", func(t *testing.T) {
		allowed, err := reviews.CanDelete(ctx, review.ID, ownerID)
		require.NoError(t, err)
		assert.True(t, allowed)
		require.NoError(t, reviews.Delete(ctx, review.ID))
		_, err = reviews.Get(ctx, review.ID, ownerID)
		assert.ErrorIs(t, err, thunderdome.ErrSprintReviewNotFound)
	})
}

func TestSprintReviewImportedItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	reviews := &sprintreview.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "secret"}
	ownerID := insertUser(t, d)
	guestID := insertUser(t, d)
	_, err := d.DB.Exec(`UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, ownerID)
	require.NoError(t, err)
	imported := thunderdome.SprintReviewAddItems{Items: []thunderdome.SprintReviewItemInput{
		{ItemKey: "AB-1", Title: "Login", Link: "https://jira.test/browse/AB-1"},
	}}
	review, err := reviews.Create(ctx, ownerID, thunderdome.SprintReviewCreate{Name: "Review"})
	require.NoError(t, err)

	assert.ErrorIs(t, reviews.AddItems(ctx, review.ID, guestID, imported), thunderdome.ErrSprintReviewNotAllowed)
	require.NoError(t, reviews.AddItems(ctx, review.ID, ownerID, imported))

	got, err := reviews.Get(ctx, review.ID, ownerID)
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, "https://jira.test/browse/AB-1", got.Items[0].Link)
}
