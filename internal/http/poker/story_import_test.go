package poker

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storyImportStub struct {
	PokerDataSvc
	created []string
}

func (s *storyImportStub) CreateStory(string, string, string, string, string, string, string, int32,
) ([]*thunderdome.Story, error) {
	s.created = []string{"typed"}

	return nil, nil
}

func (s *storyImportStub) CreateStoryboardStory(_ context.Context, _ string, storyboardStoryID string, userID string, _ string, _ string,
	_ string, _ string, _ string, _ string, _ int32) ([]*thunderdome.Story, error) {
	s.created = []string{storyboardStoryID, userID}

	return nil, nil
}

func TestStoryAddFromStoryboard(t *testing.T) {
	const card = "1f0c3f2e-5a52-4b1a-9b1e-3c2f3c9b7a10"
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "a storyboard's story", value: `{"planName":"a","storyboardStoryId":"` + card + `"}`,
			want: []string{card, "user"}},
		{name: "a new story", value: `{"planName":"a"}`, want: []string{"typed"}},
		{name: "not an ID", value: `{"planName":"a","storyboardStoryId":"x"}`, want: []string{"typed"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &storyImportStub{}
			s := &Service{PokerService: data}

			_, msg, err, _ := s.StoryAdd(context.Background(), "game", "user", tt.value)

			require.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Equal(t, tt.want, data.created)
		})
	}
}
