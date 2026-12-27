package db_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramComments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	newUser := func(name string) string {
		id := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::text, $1::text || '@example.com', 'REGISTERED', true) RETURNING id`, name)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.team, id)
		require.NoError(t, err)

		return id
	}
	writer, other, watcher, mentioned := newUser("writer"), newUser("other"), newUser("watcher"), newUser("mentioned")
	node := func(id string, text string) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{ID: id, Type: "database", W: 10, H: 10, Color: "default", Text: text}
	}
	created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, writer, "Flow", thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{node("a", "Orders\nprimary")},
	})
	require.NoError(t, err)
	id := created.ID

	add := func(userID string, html string, parentID string, targetID string) error {
		return diagrams.AddDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, userID, html, parentID, targetID)
	}
	list := func(t *testing.T) []*thunderdome.DiagramComment {
		comments, err := diagrams.ListDiagramComments(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id)
		require.NoError(t, err)

		return comments
	}
	told := func(t *testing.T, userID string) []string {
		found, err := notifications.GetUserNotifications(ctx, userID, true, true)
		require.NoError(t, err)
		types := make([]string, 0)
		for _, n := range found {
			types = append(types, n.Type)
		}

		return types
	}
	require.NoError(t, diagrams.SetDiagramWatch(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, watcher, true))
	require.NoError(t, diagrams.SetDiagramWatch(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, mentioned, true))

	var root string
	t.Run("keeps what a comment is on, and tells each person once", func(t *testing.T) {
		require.NoError(t, add(writer, fmt.Sprintf(
			`<p>why <span data-mention="%s">@mentioned</span>?<script>x()</script></p>`, mentioned), "", "a"))

		comments := list(t)
		require.Len(t, comments, 1)
		root = comments[0].ID
		assert.Equal(t, "a", comments[0].TargetID)
		assert.Equal(t, "database", comments[0].TargetType)
		assert.Equal(t, "Orders", comments[0].TargetText)
		assert.NotContains(t, comments[0].Comment, "script")
		assert.Equal(t, []string{thunderdome.NotificationTypeDiagramCommentMentioned}, told(t, mentioned))
		assert.Equal(t, []string{thunderdome.NotificationTypeDiagramCommented}, told(t, watcher))
		assert.Empty(t, told(t, writer))
	})

	t.Run("threads are one reply deep", func(t *testing.T) {
		require.NoError(t, add(other, "<p>because</p>", root, ""))
		comments := list(t)
		require.Len(t, comments, 2)
		assert.Equal(t, &root, comments[1].ParentID)
		assert.Empty(t, comments[1].TargetID)
		assert.Equal(t, []string{thunderdome.NotificationTypeDiagramCommentReply}, told(t, writer))

		assert.ErrorIs(t, add(writer, "<p>deeper</p>", comments[1].ID, ""), thunderdome.ErrCommentReplyInvalid)
	})

	t.Run("refuses nothing to say and what isn't drawn", func(t *testing.T) {
		assert.ErrorIs(t, add(writer, "<p></p>", "", ""), thunderdome.ErrCommentEmpty)
		assert.ErrorIs(t, add(writer, "<p>x</p>", "", "gone"), thunderdome.ErrDiagramInvalid)
		assert.ErrorIs(t, diagrams.AddDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id, writer, "<p>x</p>", "", ""),
			thunderdome.ErrDiagramNotFound)
	})

	t.Run("is edited by its writer alone, and deleted by them or an admin", func(t *testing.T) {
		assert.ErrorIs(t, diagrams.UpdateDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, root, "<p>no</p>"),
			thunderdome.ErrCommentForbidden)
		require.NoError(t, diagrams.UpdateDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, writer, root, "<p>yes</p>"))
		assert.Equal(t, "<p>yes</p>", list(t)[0].Comment)
		assert.ErrorIs(t, diagrams.DeleteDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, root, false),
			thunderdome.ErrCommentForbidden)
	})

	t.Run("is resolved and reopened, and reacted to", func(t *testing.T) {
		require.NoError(t, diagrams.ResolveDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, root, true))
		require.NoError(t, diagrams.ResolveDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, writer, root, true))
		assert.Equal(t, "other", list(t)[0].ResolvedByName)
		require.NoError(t, diagrams.ResolveDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, writer, root, false))
		assert.Nil(t, list(t)[0].ResolvedAt)

		require.NoError(t, diagrams.AddDiagramCommentReaction(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, root, "👍"))
		require.NoError(t, diagrams.AddDiagramCommentReaction(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, root, "👍"))
		reactions := list(t)[0].Reactions
		require.Len(t, reactions, 1)
		assert.ErrorIs(t, diagrams.RemoveDiagramCommentReaction(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, writer, reactions[0].ID),
			thunderdome.ErrCommentReactionNotFound)
		require.NoError(t, diagrams.RemoveDiagramCommentReaction(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, reactions[0].ID))
		assert.Empty(t, list(t)[0].Reactions)
	})

	t.Run("goes with its replies", func(t *testing.T) {
		require.NoError(t, diagrams.DeleteDiagramComment(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, other, root, true))
		assert.Empty(t, list(t))
	})

	t.Run("keeps its images, which move with the diagram", func(t *testing.T) {
		upload := func() string {
			return insert(`INSERT INTO thunderdome.project_image (project_id, content_type, size, data, created_at)
				VALUES ($1, 'image/png', 3, 'png', NOW() - INTERVAL '2 days') RETURNING id`, f.teamProject)
		}
		used, unused := upload(), upload()
		require.NoError(t, add(writer,
			fmt.Sprintf(`<p><img src="/api/projects/%s/images/%s"></p>`, f.teamProject, used), "", ""))

		// uploading tidies up the images nothing uses
		items := &workitem.Service{DB: d.DB, Logger: d.Logger}
		_, err := items.CreateImage(ctx, f.teamProject, writer,
			thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}, 1<<20)
		require.NoError(t, err)
		_, err = items.GetImage(ctx, f.teamProject, used)
		require.NoError(t, err)
		_, err = items.GetImage(ctx, f.teamProject, unused)
		require.ErrorIs(t, err, thunderdome.ErrImageNotFound)

		shown, err := diagrams.DiagramImages(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id)
		require.NoError(t, err)
		assert.Equal(t, []string{used}, shown)
		require.NoError(t, diagrams.MoveDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, thunderdome.DiagramScope{ProjectID: f.soloProject},
			copyProjectImages(t, d, f.teamProject, f.soloProject, writer, shown...)))
		moved, err := diagrams.ListDiagramComments(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id)
		require.NoError(t, err)
		body := moved[len(moved)-1].Comment
		prefix := "/api/projects/" + f.soloProject + "/images/"
		require.Contains(t, body, prefix)
		copied := strings.SplitN(strings.SplitN(body, prefix, 2)[1], `"`, 2)[0]
		_, err = items.GetImage(ctx, f.soloProject, copied)
		require.NoError(t, err)
		require.NoError(t, diagrams.MoveDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id, thunderdome.DiagramScope{ProjectID: f.teamProject}, nil))
	})
}
