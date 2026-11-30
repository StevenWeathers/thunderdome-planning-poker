package poker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemPokerStub struct {
	PokerDataSvc
	finalizeErr error
}

func (s *itemPokerStub) GetStories(_ string, userID string) []*thunderdome.Story {
	return []*thunderdome.Story{{ID: "story", Name: "viewer:" + userID}}
}

func (s *itemPokerStub) FinalizeStory(_ string, _ string, _ string) ([]*thunderdome.Story, error) {
	return []*thunderdome.Story{}, s.finalizeErr
}

type workItemStub struct {
	added    []string
	estimate []string
	err      error
}

func (s *workItemStub) AddItemsToGame(_ context.Context, _ string, _ string, itemIDs []string, _ bool,
	_ func(string, string) string,
) error {
	s.added = itemIDs
	return s.err
}

func (s *workItemStub) ApplyEstimate(_ context.Context, storyID string, userID string, points string) error {
	s.estimate = []string{storyID, userID, points}
	return s.err
}

func TestStoryAddFromWorkItems(t *testing.T) {
	const id = "0c0b2f3c-52a6-4f0b-8d1e-3f6a5b1c9d20"

	tests := []struct {
		name     string
		value    string
		disabled bool
		err      error
		wantErr  bool
	}{
		{name: "adds the items", value: `{"itemIds":["` + id + `"]}`},
		{name: "without projects", value: `{"itemIds":["` + id + `"]}`, disabled: true, wantErr: true},
		{name: "no items", value: `{"itemIds":[]}`, wantErr: true},
		{name: "not an id", value: `{"itemIds":["one"]}`, wantErr: true},
		{name: "not json", value: `items`, wantErr: true},
		{name: "refused items", value: `{"itemIds":["` + id + `"]}`, err: thunderdome.ErrGameItemInvalid, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := &workItemStub{err: tt.err}
			s := &Service{PokerService: &itemPokerStub{}}
			if !tt.disabled {
				s.EnableWorkItems(items, false, nil)
			}

			_, msg, err, _ := s.StoryAddFromWorkItems(context.Background(), "game", "user", tt.value)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{id}, items.added)

			var event wshub.SocketEvent
			require.NoError(t, json.Unmarshal(msg, &event))
			assert.Equal(t, "plan_added", event.Type)
			// sent to everyone, so read as no particular user
			assert.Contains(t, event.Value, `"viewer:"`)
		})
	}
}

func TestStoryFinalizeWritesEstimate(t *testing.T) {
	const value = `{"planId":"story","planPoints":"5"}`

	tests := []struct {
		name        string
		finalizeErr error
		itemErr     error
		want        []string
		wantErr     bool
	}{
		{name: "written back", want: []string{"story", "user", "5"}},
		{name: "not when finalizing fails", finalizeErr: errors.New("no"), wantErr: true},
		{name: "the story stays finalized when writing back fails", itemErr: errors.New("no"),
			want: []string{"story", "user", "5"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := &workItemStub{err: tt.itemErr}
			s := &Service{PokerService: &itemPokerStub{finalizeErr: tt.finalizeErr}, logger: otelzap.New(zap.NewNop())}
			s.EnableWorkItems(items, false, nil)

			_, msg, err, _ := s.StoryFinalize(context.Background(), "game", "user", value)

			assert.Equal(t, tt.want, items.estimate)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, msg)
		})
	}
}
