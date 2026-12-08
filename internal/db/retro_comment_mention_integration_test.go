package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestRetroCommentMentions checks who can be mentioned in retro comments, and who is told.
func TestRetroCommentMentions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
	}
	owner, present, gone, teammate, outsider := user("owner"), user("present"), user("gone"), user("teammate"), user("outsider")
	guest := insertUser(t, d)
	team := insert(`INSERT INTO thunderdome.team (name) VALUES ('Retro crew') RETURNING id`)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER')`,
		team, owner, teammate)
	templateID := insert(`SELECT id FROM thunderdome.retro_template LIMIT 1`)

	newRetro := func(t *testing.T, teamID string) string {
		t.Helper()
		exec(`DELETE FROM thunderdome.notification WHERE user_id = ANY($1::text[]::uuid[])`,
			[]string{owner, present, gone, teammate, outsider, guest})
		created, err := retros.CreateRetro(ctx, owner, teamID, "Sprint retro", "", "", 3, "visible",
			false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
		require.NoError(t, err)
		for _, id := range []string{owner, present, gone, guest} {
			_, err = retros.RetroAddUser(created.ID, id)
			require.NoError(t, err)
		}
		retros.RetroRetreatUser(created.ID, gone)

		return created.ID
	}
	listed := func(id string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)

		return result
	}
	mention := func(ids ...string) string {
		html := "<p>look"
		for _, id := range ids {
			html += fmt.Sprintf(` <span data-mention="%s">@x</span>`, id)
		}

		return html + "</p>"
	}
	names := func(people []*thunderdome.RetroMentionable) []string {
		result := make([]string, 0, len(people))
		for _, p := range people {
			result = append(result, p.Name)
		}

		return result
	}

	t.Run("everyone who joined can be mentioned, there or not, and the team when it has one", func(t *testing.T) {
		withTeam := newRetro(t, team)
		people, err := retros.GetRetroMentionable(ctx, withTeam)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"owner", "present", "gone", "teammate"}, names(people))

		withoutTeam := newRetro(t, "")
		people, err = retros.GetRetroMentionable(ctx, withoutTeam)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"owner", "present", "gone"}, names(people), "no guest, nobody of the team")
	})

	t.Run("a mention on each item or action is its own notice, a second on the same one replaces the first", func(t *testing.T) {
		retroID := newRetro(t, team)
		for range 2 {
			_, err := retros.CreateRetroItem(retroID, owner, "worked", "good")
			require.NoError(t, err)
		}
		items := retros.GetRetroItems(retroID)
		require.Len(t, items, 2)

		for _, item := range items {
			_, err := retros.ItemCommentAdd(retroID, item.ID, owner, mention(present), "")
			require.NoError(t, err)
		}
		_, err := retros.ItemCommentAdd(retroID, items[0].ID, owner, mention(present), "")
		require.NoError(t, err)

		targets := make([]string, 0)
		for _, notice := range listed(present) {
			targets = append(targets, fmt.Sprint(notice.Data["itemId"]))
		}
		assert.ElementsMatch(t, []string{items[0].ID, items[1].ID}, targets)
	})

	t.Run("a mention on a feedback item tells those in the retro and on its team, not the writer or others", func(t *testing.T) {
		retroID := newRetro(t, team)
		_, err := retros.CreateRetroItem(retroID, present, "worked", "good")
		require.NoError(t, err)
		itemID := retros.GetRetroItems(retroID)[0].ID

		_, err = retros.ItemCommentAdd(retroID, itemID, owner,
			mention(owner, present, gone, teammate, outsider, guest), "")
		require.NoError(t, err)

		for _, told := range []string{present, gone, teammate} {
			notices := listed(told)
			require.Len(t, notices, 1)
			assert.Equal(t, thunderdome.NotificationTypeRetroMentioned, notices[0].Type)
			assert.Equal(t, retroID, *notices[0].ReferenceID)
			assert.Equal(t, "Sprint retro", notices[0].Data["name"])
			assert.Equal(t, "owner", notices[0].Data["actor"])
		}
		assert.Empty(t, listed(owner))
		assert.Empty(t, listed(outsider))
		assert.Empty(t, listed(guest))

		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 500)
		require.NoError(t, err)
		var found bool
		for _, q := range queued {
			if q.RetroID == retroID && q.UserEmail == "present@example.com" {
				found = true
				assert.Equal(t, thunderdome.NotificationTypeRetroMentioned, q.Type)
				assert.Equal(t, "Sprint retro", q.RetroName)
				assert.Equal(t, itemID, q.RetroItemID, "the email can open the comments of the item")
			}
		}
		assert.True(t, found, "the mention is queued to be emailed")
	})

	t.Run("an edit tells only those it newly mentions, and a comment that is refused tells no one", func(t *testing.T) {
		retroID := newRetro(t, "")
		_, err := retros.CreateRetroItem(retroID, present, "worked", "good")
		require.NoError(t, err)
		itemID := retros.GetRetroItems(retroID)[0].ID
		_, err = retros.ItemCommentAdd(retroID, itemID, owner, mention(present), "")
		require.NoError(t, err)
		commentID := retros.GetRetroItems(retroID)[0].Comments[0].ID
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, present)

		_, err = retros.ItemCommentEdit(retroID, owner, commentID, mention(present)+"<p>more</p>")
		require.NoError(t, err)
		assert.Empty(t, listed(present), "already mentioned")
		_, err = retros.ItemCommentEdit(retroID, owner, commentID, mention(present, gone))
		require.NoError(t, err)
		assert.Empty(t, listed(present))
		assert.Len(t, listed(gone), 1)

		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, gone)
		_, err = retros.ItemCommentAdd(retroID, "7e1d4a30-0000-4000-8000-000000000000", owner, mention(gone), "")
		assert.Error(t, err)
		assert.Empty(t, listed(gone))
	})

	t.Run("a mention on an action item tells the person, and its edit only the new ones", func(t *testing.T) {
		retroID := newRetro(t, "")
		_, err := retros.CreateRetroAction(retroID, owner, "Fix it", "", "", nil)
		require.NoError(t, err)
		actionID := retros.GetRetroActions(retroID)[0].ID

		_, err = retros.RetroActionCommentAdd(retroID, actionID, owner, mention(present), "")
		require.NoError(t, err)
		assert.Len(t, listed(present), 1)
		commentID := retros.GetRetroActions(retroID)[0].Comments[0].ID

		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, present)
		_, err = retros.RetroActionCommentEdit(retroID, actionID, commentID, owner, mention(present, gone))
		require.NoError(t, err)
		assert.Empty(t, listed(present))
		assert.Len(t, listed(gone), 1)

		_, err = retros.RetroActionCommentAdd(retroID, "7e1d4a30-0000-4000-8000-000000000000", owner, mention(outsider), "")
		require.NoError(t, err)
		assert.Empty(t, listed(outsider))
	})

	t.Run("a reply on a feedback item is kept under its comment, and tells whose comment it answers", func(t *testing.T) {
		retroID := newRetro(t, "")
		_, err := retros.CreateRetroItem(retroID, present, "worked", "good")
		require.NoError(t, err)
		itemID := retros.GetRetroItems(retroID)[0].ID
		_, err = retros.ItemCommentAdd(retroID, itemID, present, "<p>root</p>", "")
		require.NoError(t, err)
		rootID := retros.GetRetroItems(retroID)[0].Comments[0].ID
		assert.Empty(t, listed(present))

		_, err = retros.ItemCommentAdd(retroID, itemID, owner, "<p>answer</p>", rootID)
		require.NoError(t, err)
		comments := retros.GetRetroItems(retroID)[0].Comments
		require.Len(t, comments, 2)
		require.NotNil(t, comments[1].ParentID)
		assert.Equal(t, rootID, *comments[1].ParentID)

		told := listed(present)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeRetroReply, told[0].Type)
		assert.Equal(t, "owner", told[0].Data["actor"])

		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, present)
		_, err = retros.ItemCommentAdd(retroID, itemID, owner, mention(present), rootID)
		require.NoError(t, err)
		told = listed(present)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeRetroMentioned, told[0].Type, "a mention is told once, not also as a reply")

		replyID := retros.GetRetroItems(retroID)[0].Comments[1].ID
		for name, parent := range map[string]string{
			"a reply to a reply":  replyID,
			"a missing parent":    "7e1d4a30-0000-4000-8000-000000000000",
			"a parent not a uuid": "nope",
		} {
			_, err = retros.ItemCommentAdd(retroID, itemID, owner, "<p>x</p>", parent)
			assert.ErrorIs(t, err, thunderdome.ErrRetroCommentParentInvalid, name)
		}
		assert.Len(t, retros.GetRetroItems(retroID)[0].Comments, 3)

		exec(`DELETE FROM thunderdome.retro_item_comment WHERE id = $1`, rootID)
		assert.Empty(t, retros.GetRetroItems(retroID)[0].Comments, "removing a comment removes its replies")
	})

	t.Run("a reply on an action item is kept under its comment, and cannot be to another action's comment", func(t *testing.T) {
		retroID := newRetro(t, "")
		_, err := retros.CreateRetroAction(retroID, owner, "Fix it", "", "", nil)
		require.NoError(t, err)
		_, err = retros.CreateRetroAction(retroID, owner, "Another", "", "", nil)
		require.NoError(t, err)
		actions := retros.GetRetroActions(retroID)
		first, second := actions[0].ID, actions[1].ID
		_, err = retros.RetroActionCommentAdd(retroID, first, present, "<p>root</p>", "")
		require.NoError(t, err)
		rootID := retros.GetRetroActions(retroID)[0].Comments[0].ID
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, present)

		_, err = retros.RetroActionCommentAdd(retroID, first, owner, "<p>answer</p>", rootID)
		require.NoError(t, err)
		comments := retros.GetRetroActions(retroID)[0].Comments
		require.Len(t, comments, 2)
		require.NotNil(t, comments[1].ParentID)
		assert.Equal(t, rootID, *comments[1].ParentID)
		told := listed(present)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeRetroReply, told[0].Type)

		_, err = retros.RetroActionCommentAdd(retroID, second, owner, "<p>x</p>", rootID)
		assert.ErrorIs(t, err, thunderdome.ErrRetroCommentParentInvalid)
	})
}
