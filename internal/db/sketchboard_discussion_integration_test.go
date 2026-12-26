package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSketchboardDiscussion(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	person := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('person', 'REGISTERED') RETURNING id`)
	}
	author, watcher, outsider := person(), person(), person()
	for _, user := range []string{author, watcher} {
		insertID(t, d, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')
			RETURNING user_id`, f.team, user)
	}
	team, org := thunderdome.SketchboardScope{TeamID: f.team}, thunderdome.SketchboardScope{OrganizationID: f.org}

	b, err := boards.CreateSketchboard(ctx, team, author, thunderdome.SketchboardInput{Name: "Talked"},
		thunderdome.SketchboardContent{Elements: []*thunderdome.SketchElement{
			{ID: "a", Type: "rect", Style: "clean", Text: "Cart\nmore"},
		}})
	require.NoError(t, err)
	require.NoError(t, boards.SetSketchboardWatch(ctx, team, b.ID, watcher, true))
	require.NoError(t, boards.SetSketchboardWatch(ctx, team, b.ID, outsider, true))
	told := func(user string) []string {
		rows, err := d.DB.QueryContext(ctx,
			`SELECT type FROM thunderdome.notification WHERE user_id = $1 AND reference_id = $2 ORDER BY type`, user, b.ID)
		require.NoError(t, err)
		defer rows.Close()
		var types []string
		for rows.Next() {
			var kind string
			require.NoError(t, rows.Scan(&kind))
			types = append(types, kind)
		}
		require.NoError(t, rows.Err())
		return types
	}

	old := "/api/teams/" + f.team + "/sketchboards/" + b.ID + "/images/0f8fad5b-d9cb-469f-a165-70867728950e"
	require.NoError(t, boards.AddSketchboardComment(ctx, team, b.ID, author,
		`<p>Small?</p><img src="`+old+`">`, "", "a"))
	assert.ErrorIs(t, boards.AddSketchboardComment(ctx, team, b.ID, author, "<p>x</p>", "", "gone"),
		thunderdome.ErrSketchboardInvalid)
	assert.ErrorIs(t, boards.AddSketchboardComment(ctx, org, b.ID, author, "<p>x</p>", "", ""),
		thunderdome.ErrSketchboardNotFound)

	comments, err := boards.ListSketchboardComments(ctx, team, b.ID)
	require.NoError(t, err)
	require.Len(t, comments, 1)
	assert.Equal(t, "rect", comments[0].TargetType)
	assert.Equal(t, "Cart", comments[0].TargetText)
	assert.Equal(t, []string{thunderdome.NotificationTypeSketchboardCommented}, told(watcher))
	// only those who can open the board are told
	assert.Empty(t, told(outsider))
	assert.Empty(t, told(author))

	require.NoError(t, boards.AddSketchboardComment(ctx, team, b.ID, watcher, "<p>Yes</p>", comments[0].ID, ""))
	assert.Equal(t, []string{thunderdome.NotificationTypeSketchboardCommentReply}, told(author))
	assert.ErrorIs(t, boards.DeleteSketchboardComment(ctx, team, b.ID, watcher, comments[0].ID, false),
		thunderdome.ErrCommentForbidden)
	require.NoError(t, boards.ResolveSketchboardComment(ctx, team, b.ID, watcher, comments[0].ID, true))

	now, err := boards.GetSketchboard(ctx, team, b.ID, 1)
	require.NoError(t, err)
	_, err = boards.PublishSketchboard(ctx, team, b.ID, author, "", now.Revision)
	require.NoError(t, err)
	assert.Contains(t, told(watcher), thunderdome.NotificationTypeSketchboardPublished)

	// a comment's pictures are read from where the board is moved to
	to := "7c9e6679-7425-40de-944b-e07fc1f90ae7"
	require.NoError(t, boards.MoveSketchboard(ctx, team, b.ID, org, author,
		map[string]string{"0f8fad5b-d9cb-469f-a165-70867728950e": to}))
	comments, err = boards.ListSketchboardComments(ctx, org, b.ID)
	require.NoError(t, err)
	assert.Contains(t, comments[0].Comment, "/api/organizations/"+f.org+"/sketchboards/"+b.ID+"/images/"+to)
	images, err := boards.SketchboardImages(ctx, b.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{to}, images)
}
