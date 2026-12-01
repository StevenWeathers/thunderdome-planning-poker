package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestIssueLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	userID := insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name) VALUES ('Sprint') RETURNING id`)
	otherRetro := insertID(t, d, `INSERT INTO thunderdome.retro (name) VALUES ('Other') RETURNING id`)
	actionID := insertID(t, d, `INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, 'Fix it') RETURNING id`, retroID)
	boardID := insertID(t, d, `INSERT INTO thunderdome.storyboard (name) VALUES ('Map') RETURNING id`)
	storyID := insertID(t, d, `INSERT INTO thunderdome.storyboard_story (storyboard_id, name) VALUES ($1, 'Story') RETURNING id`, boardID)

	target := thunderdome.IssueTarget{Kind: thunderdome.IssueTargetRetroAction, SessionID: retroID, RecordID: actionID}
	ref := thunderdome.ExternalRef{Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ContainerKey: "ABC"}
	made := ref
	made.ExternalID, made.ExternalKey, made.URL = "1", "ABC-1", "https://a.atlassian.net/browse/ABC-1"
	start := func(target thunderdome.IssueTarget, another bool) (string, error) {
		return store.StartLink(ctx, target, ref, "Fix it", userID, another)
	}

	// a record is only found through its own session
	elsewhere := target
	elsewhere.SessionID = otherRetro
	_, err := start(elsewhere, false)
	assert.ErrorIs(t, err, thunderdome.ErrIssueTargetNotFound)

	linkID, err := start(target, false)
	require.NoError(t, err)
	_, err = start(target, true)
	assert.ErrorIs(t, err, thunderdome.ErrIssueCreationPending, "one at a time")
	assert.ErrorIs(t, store.DismissUnknownLink(ctx, target.Kind, retroID, linkID), thunderdome.ErrIssueLinkNotFound,
		"one being made can't be dismissed")
	require.NoError(t, store.CompleteLink(ctx, linkID, made))

	_, err = start(target, false)
	assert.ErrorIs(t, err, thunderdome.ErrIssueExists)
	second, err := start(target, true)
	require.NoError(t, err)
	require.NoError(t, store.AbandonLink(ctx, second))
	require.NoError(t, store.AbandonLink(ctx, linkID), "does nothing to a made issue")

	links, err := store.SessionLinks(ctx, target.Kind, retroID)
	require.NoError(t, err)
	require.Len(t, links, 1)
	assert.Equal(t, thunderdome.IssueLink{
		ID: linkID, RecordID: actionID, Provider: thunderdome.ProviderJiraCloud, Key: "ABC-1", URL: made.URL,
		Title: "Fix it", State: thunderdome.LinkStateLinked,
	}, *links[0])

	// an interrupted creation shows as unknown, still counts as an issue and can then be dismissed
	interrupted, err := start(target, true)
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.external_link SET created_at = NOW() - interval '1 hour' WHERE id = $1`, interrupted)
	require.NoError(t, err)
	links, err = store.SessionLinks(ctx, target.Kind, retroID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.LinkStateUnknown, links[0].State)
	third, err := start(target, true)
	require.NoError(t, err, "it no longer blocks another")
	require.NoError(t, store.MarkLinkUnknown(ctx, third))
	assert.ErrorIs(t, store.DismissUnknownLink(ctx, target.Kind, otherRetro, third), thunderdome.ErrIssueLinkNotFound)
	require.NoError(t, store.DismissUnknownLink(ctx, target.Kind, retroID, third))

	// storyboard stories have their own
	story := thunderdome.IssueTarget{Kind: thunderdome.IssueTargetStoryboardStory, SessionID: boardID, RecordID: storyID}
	_, err = start(story, false)
	require.NoError(t, err)
	links, err = store.SessionLinks(ctx, story.Kind, boardID)
	require.NoError(t, err)
	assert.Len(t, links, 1)

	// links go with their record
	_, err = d.DB.Exec(`DELETE FROM thunderdome.retro_action WHERE id = $1`, actionID)
	require.NoError(t, err)
	links, err = store.SessionLinks(ctx, target.Kind, retroID)
	require.NoError(t, err)
	assert.Empty(t, links)
}
