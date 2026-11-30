package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemNotifications(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	user := func(name string, userType string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, $2) RETURNING id`, name, userType)
	}
	member := func(name string) string {
		id := user(name, "REGISTERED")
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)

		return id
	}
	author, assignee, other := member("Author"), member("Assignee"), member("Other")
	outsider := user("Outsider", "REGISTERED")

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := func(title string, change func(in *thunderdome.ItemInput)) thunderdome.ItemInput {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "story").ID, ActorID: author}
		if change != nil {
			change(&in)
		}
		require.NoError(t, in.Normalize())

		return in
	}
	mention := func(userID string) string { return `<p>hello <span data-mention="` + userID + `">@x</span></p>` }

	// takes what the user has been told since last asked
	told := func(userID string) map[string]*thunderdome.Notification {
		list, err := notifications.GetUserNotifications(ctx, userID, true, true)
		require.NoError(t, err)
		result := make(map[string]*thunderdome.Notification)
		for _, n := range list {
			result[n.Type] = n
		}
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, userID)

		return result
	}
	kinds := func(userID string) []string {
		var result []string
		for kind := range told(userID) {
			result = append(result, kind)
		}

		return result
	}
	watching := func(itemID string, userID string) bool {
		result, err := items.IsItemWatched(ctx, f.teamProject, itemID, userID)
		require.NoError(t, err)

		return result
	}

	item, err := items.CreateItem(ctx, f.teamProject, author, input("Story", func(in *thunderdome.ItemInput) {
		in.AssigneeIDs = []string{assignee}
		in.Description = mention(other) + mention(outsider)
	}))
	require.NoError(t, err)

	t.Run("tells those assigned and mentioned, if they can open the project", func(t *testing.T) {
		found := told(assignee)
		require.Contains(t, found, thunderdome.NotificationTypeItemAssigned)
		n := found[thunderdome.NotificationTypeItemAssigned]
		assert.Equal(t, item.ID, *n.ReferenceID)
		assert.Equal(t, item.ItemKey+" Story", n.Data["name"])
		assert.Equal(t, f.teamProject, n.Data["projectId"])
		assert.Equal(t, "Author", n.Data["actor"])

		assert.Equal(t, []string{thunderdome.NotificationTypeItemMentioned}, kinds(other))
		assert.Empty(t, kinds(outsider))
		assert.Empty(t, kinds(author), "never the one who did it")
		for _, id := range []string{author, assignee, other} {
			assert.True(t, watching(item.ID, id))
		}
	})

	t.Run("tells watchers of comments, and the author replied to", func(t *testing.T) {
		comment, err := items.CreateItemComment(ctx, f.teamProject, item.ID, assignee, "", "<p>first</p>")
		require.NoError(t, err)
		assert.Equal(t, []string{thunderdome.NotificationTypeItemComment}, kinds(author))
		assert.Equal(t, []string{thunderdome.NotificationTypeItemComment}, kinds(other))
		assert.Empty(t, kinds(assignee))

		reply, err := items.CreateItemComment(ctx, f.teamProject, item.ID, author, comment.ID, "<p>reply</p>")
		require.NoError(t, err)
		assert.Equal(t, []string{thunderdome.NotificationTypeItemReply}, kinds(assignee))
		assert.Equal(t, []string{thunderdome.NotificationTypeItemComment}, kinds(other))

		// an edit only tells those it newly mentions
		_, err = items.UpdateItemComment(ctx, f.teamProject, item.ID, reply.ID, author, mention(other))
		require.NoError(t, err)
		assert.Equal(t, []string{thunderdome.NotificationTypeItemMentioned}, kinds(other))
		assert.Empty(t, kinds(assignee))
		_, err = items.UpdateItemComment(ctx, f.teamProject, item.ID, reply.ID, author, mention(other)+"<p>more</p>")
		require.NoError(t, err)
		assert.Empty(t, kinds(other))
	})

	t.Run("stopping lasts until asked for by name", func(t *testing.T) {
		require.NoError(t, items.SetItemWatch(ctx, f.teamProject, item.ID, other, false))
		_, err := items.CreateItemComment(ctx, f.teamProject, item.ID, author, "", "<p>quiet</p>")
		require.NoError(t, err)
		assert.Empty(t, kinds(other))

		// commenting doesn't start it again, being mentioned does
		_, err = items.CreateItemComment(ctx, f.teamProject, item.ID, other, "", "<p>mine</p>")
		require.NoError(t, err)
		assert.False(t, watching(item.ID, other))
		_, err = items.CreateItemComment(ctx, f.teamProject, item.ID, author, "", mention(other))
		require.NoError(t, err)
		assert.True(t, watching(item.ID, other))
		assert.Equal(t, []string{thunderdome.NotificationTypeItemMentioned}, kinds(other))
		told(assignee)
	})

	t.Run("tells watchers of status changes, naming the status", func(t *testing.T) {
		done := findLookup(lookups.Statuses, "done").ID
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, done, "", ""))
		found := told(assignee)
		require.Contains(t, found, thunderdome.NotificationTypeItemStatus)
		assert.Equal(t, "done", found[thunderdome.NotificationTypeItemStatus].Data["statusKey"])
		assert.Equal(t, "true", found[thunderdome.NotificationTypeItemStatus].Data["statusGlobal"])
		told(other)

		// saving without a new status or person says nothing
		_, err := items.UpdateItem(ctx, f.teamProject, item.ID, input("Renamed", func(in *thunderdome.ItemInput) {
			in.AssigneeIDs = []string{assignee}
		}))
		require.NoError(t, err)
		assert.Empty(t, kinds(assignee))
		assert.Empty(t, kinds(other))
	})

	t.Run("tells each watcher once of what was archived together", func(t *testing.T) {
		_, err := items.CreateItem(ctx, f.teamProject, author, input("Child", func(in *thunderdome.ItemInput) {
			in.TypeID = findLookup(lookups.Types, "sub-task").ID
			in.ParentID = item.ID
			in.AssigneeIDs = []string{other, outsider}
		}))
		// outsiders can't be assigned
		require.ErrorIs(t, err, thunderdome.ErrItemAssigneeInvalid)
		child, err := items.CreateItem(ctx, f.teamProject, author, input("Child", func(in *thunderdome.ItemInput) {
			in.TypeID = findLookup(lookups.Types, "sub-task").ID
			in.ParentID = item.ID
			in.AssigneeIDs = []string{other}
		}))
		require.NoError(t, err)
		told(other)

		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, item.ID, author))
		found := told(other)
		require.Len(t, found, 1)
		assert.Equal(t, item.ID, *found[thunderdome.NotificationTypeItemArchived].ReferenceID)
		assert.NotEqual(t, child.ID, item.ID)
		assert.Equal(t, []string{thunderdome.NotificationTypeItemArchived}, kinds(assignee))

		require.NoError(t, items.RestoreItem(ctx, f.teamProject, item.ID, author))
		assert.Equal(t, []string{thunderdome.NotificationTypeItemRestored}, kinds(other))
	})

	t.Run("lists nothing once the item is out of reach", func(t *testing.T) {
		_, err := items.CreateItemComment(ctx, f.teamProject, item.ID, author, "", mention(other))
		require.NoError(t, err)
		list, err := notifications.GetUserNotifications(ctx, other, true, false)
		require.NoError(t, err)
		assert.Empty(t, list, "projects are off")

		exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team, other)
		assert.Empty(t, kinds(other))

		_, err = items.CreateItemComment(ctx, f.teamProject, item.ID, author, "", "<p>x</p>")
		require.NoError(t, err)
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, item.ID, author, false))
		assert.Empty(t, kinds(assignee))
	})
}
