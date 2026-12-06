package storyboard

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type commentStub struct {
	StoryboardDataSvc
	added      []string
	reacted    []string
	unreacted  []string
	commentErr error
}

func (s *commentStub) AddStoryComment(board string, user string, story string, comment string, parent string) ([]*thunderdome.StoryboardGoal, error) {
	s.added = []string{board, user, story, comment, parent}

	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.commentErr
}

func (s *commentStub) StoryCommentReactionAdd(board string, comment string, user string, reaction string) ([]*thunderdome.StoryboardGoal, error) {
	s.reacted = []string{board, comment, user, reaction}

	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.commentErr
}

func (s *commentStub) StoryCommentReactionDelete(board string, user string, reaction string) ([]*thunderdome.StoryboardGoal, error) {
	s.unreacted = []string{board, user, reaction}

	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.commentErr
}

func TestStoryCommentEvents(t *testing.T) {
	ctx := context.Background()

	t.Run("a comment carries the comment it replies to", func(t *testing.T) {
		stub := &commentStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.AddStoryComment(ctx, "board", "user", `{nope`)
		require.Error(t, err, "malformed JSON is refused")
		assert.Nil(t, msg)

		_, msg, err, _ = s.AddStoryComment(ctx, "board", "user", `{"storyId":"story","comment":"<p>hi</p>","parentId":"parent"}`)

		require.NoError(t, err)
		assert.NotEmpty(t, msg)
		assert.Equal(t, []string{"board", "user", "story", "<p>hi</p>", "parent"}, stub.added)
	})

	t.Run("a comment that is refused is not broadcast", func(t *testing.T) {
		s := &Service{StoryboardService: &commentStub{commentErr: thunderdome.ErrStoryboardCommentParentInvalid}}

		_, msg, err, _ := s.AddStoryComment(ctx, "board", "user", `{"storyId":"story","comment":"x"}`)

		assert.True(t, errors.Is(err, thunderdome.ErrStoryboardCommentParentInvalid))
		assert.Nil(t, msg)
	})

	t.Run("reactions are added and removed for the user", func(t *testing.T) {
		stub := &commentStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.StoryCommentReactionAdd(ctx, "board", "user", `{"commentId":"c1","reaction":"👍"}`)
		require.NoError(t, err)
		assert.NotEmpty(t, msg)
		assert.Equal(t, []string{"board", "c1", "user", "👍"}, stub.reacted)

		_, msg, err, _ = s.StoryCommentReactionDelete(ctx, "board", "user", `{"reactionId":"r1"}`)
		require.NoError(t, err)
		assert.NotEmpty(t, msg)
		assert.Equal(t, []string{"board", "user", "r1"}, stub.unreacted)
	})
}
