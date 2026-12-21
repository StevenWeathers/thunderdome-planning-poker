package storyboard

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type historyStub struct {
	StoryboardDataSvc
	recorded  [][]string
	pruned    int
	archived  []string
	restored  []string
	archiveBy string
	err       error
}

func (s *historyStub) RecordStoryboardEvent(_ context.Context, board string, user string, eventType string, story string, subject string, detail string) error {
	s.recorded = append(s.recorded, []string{board, user, eventType, story, subject, detail})

	return nil
}

func (s *historyStub) PruneStoryboardEvents(context.Context, string, int) error {
	s.pruned++

	return nil
}

func (s *historyStub) StoryboardStoryName(context.Context, string, string) string {
	return "Gone story"
}

func (s *historyStub) ArchiveStoryboardStories(_ context.Context, _ string, user string, ids []string) ([]*thunderdome.StoryboardGoal, error) {
	s.archived, s.archiveBy = ids, user

	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.err
}

func (s *historyStub) RestoreStoryboardStories(_ context.Context, _ string, ids []string) ([]*thunderdome.StoryboardGoal, error) {
	s.restored = ids

	return []*thunderdome.StoryboardGoal{{ID: "goal-1"}}, s.err
}

const historyStoryID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"

func TestWithHistory(t *testing.T) {
	ok := func(context.Context, string, string, string) (any, []byte, error, bool) { return nil, nil, nil, false }
	fails := func(context.Context, string, string, string) (any, []byte, error, bool) {
		return nil, nil, errors.New("failed"), false
	}

	t.Run("a change that works is recorded", func(t *testing.T) {
		stub := &historyStub{}
		s := &Service{StoryboardService: stub, config: Config{HistoryDays: 30}}

		_, _, err, _ := s.withHistory("add_goal", ok)(context.Background(), "board", "user", `{"name":"Goal"}`)

		require.NoError(t, err)
		require.Len(t, stub.recorded, 1)
		assert.Equal(t, []string{"board", "user", "add_goal", "", "Goal", ""}, stub.recorded[0])
	})

	t.Run("a change that fails is not", func(t *testing.T) {
		stub := &historyStub{}
		s := &Service{StoryboardService: stub, config: Config{HistoryDays: 30}}

		_, _, err, _ := s.withHistory("add_goal", fails)(context.Background(), "board", "user", `{"name":"Goal"}`)

		assert.Error(t, err)
		assert.Empty(t, stub.recorded)
	})

	t.Run("events that are not changes and a log that is off are left alone", func(t *testing.T) {
		stub := &historyStub{}
		on := &Service{StoryboardService: stub, config: Config{HistoryDays: 30}}
		off := &Service{StoryboardService: stub, config: Config{HistoryDays: 0}}

		_, _, _, _ = on.withHistory("user_vote", ok)(context.Background(), "board", "user", "x")
		_, _, _, _ = off.withHistory("add_goal", ok)(context.Background(), "board", "user", "x")
		off.RecordHistory(context.Background(), "board", "user", "snapshot_created", "x")

		assert.Empty(t, stub.recorded)
	})

	t.Run("the name of a deleted story is looked up before it goes", func(t *testing.T) {
		stub := &historyStub{}
		s := &Service{StoryboardService: stub, config: Config{HistoryDays: 30}}

		_, _, _, _ = s.withHistory("delete_story", ok)(context.Background(), "board", "user", historyStoryID)

		require.Len(t, stub.recorded, 1)
		assert.Equal(t, historyStoryID, stub.recorded[0][3])
		assert.Equal(t, "Gone story", stub.recorded[0][4])
	})

	t.Run("old events are forgotten once in a while", func(t *testing.T) {
		stub := &historyStub{}
		s := &Service{StoryboardService: stub, config: Config{HistoryDays: 30}}
		handler := s.withHistory("add_goal", ok)

		for i := 0; i < 3; i++ {
			_, _, _, _ = handler(context.Background(), "board", "user", "{}")
		}
		_, _, _, _ = handler(context.Background(), "other board", "user", "{}")

		assert.Equal(t, 2, stub.pruned)
	})
}

type touchStub struct {
	StoryboardDataSvc
	touched []string
}

func (s *touchStub) TouchStoryboard(_ context.Context, storyboardID string) error {
	s.touched = append(s.touched, storyboardID)

	return nil
}

func TestWithActivity(t *testing.T) {
	tests := []struct {
		name    string
		event   string
		err     error
		touched bool
	}{
		{name: "a change in the history", event: "add_goal", touched: true},
		{name: "a change the history leaves out", event: "add_dot", touched: true},
		{name: "a change that fails", event: "add_goal", err: errors.New("nope")},
		{name: "an event that changes nothing", event: "editing_story"},
		{name: "a timer", event: "start_timer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &touchStub{}
			// the history being off makes no difference
			s := &Service{StoryboardService: stub}
			handler := func(context.Context, string, string, string) (any, []byte, error, bool) {
				return nil, nil, tt.err, false
			}

			_, _, err, _ := s.withActivity(tt.event, handler)(context.Background(), "board", "user", "{}")

			assert.Equal(t, tt.err, err)
			assert.Equal(t, tt.touched, len(stub.touched) == 1)
		})
	}
}

func TestPrunedDue(t *testing.T) {
	var p pruned

	assert.True(t, p.due("board"))
	assert.False(t, p.due("board"))
	p.mu.Lock()
	p.last["board"] = time.Now().Add(-2 * pruneEvery)
	p.mu.Unlock()
	assert.True(t, p.due("board"))
}

func TestDescribeEvent(t *testing.T) {
	tests := []struct {
		name      string
		eventType string
		value     string
		story     string
		subject   string
		detail    string
	}{
		{name: "a bare id is a story", eventType: "delete_story", value: historyStoryID, story: historyStoryID},
		{name: "a goal has its name", eventType: "add_goal", value: `{"name":"Discover"}`, subject: "Discover"},
		{name: "a story rename keeps no name", eventType: "update_story_name", value: `{"storyId":"` + historyStoryID + `","name":"Secret"}`, story: historyStoryID},
		{name: "points are the detail", eventType: "update_story_points", value: `{"storyId":"` + historyStoryID + `","points":"5"}`, story: historyStoryID, detail: "5"},
		{name: "content is never kept", eventType: "update_story_content", value: `{"storyId":"` + historyStoryID + `","content":"<p>private</p>"}`, story: historyStoryID},
		{name: "many stories are counted", eventType: "delete_stories", value: `{"storyIds":["a","b","c"]}`, detail: "3"},
		{name: "one story of the list is the story", eventType: "bulk_update_stories", value: `{"storyIds":["` + historyStoryID + `"]}`, story: historyStoryID},
		{name: "closed is the detail", eventType: "update_story_closed", value: `{"storyId":"` + historyStoryID + `","closed":true}`, story: historyStoryID, detail: "true"},
		{name: "not json is nothing", eventType: "add_goal", value: "nope"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			story, subject, detail := describeEvent(tt.eventType, tt.value)

			assert.Equal(t, tt.story, story)
			assert.Equal(t, tt.subject, subject)
			assert.Equal(t, tt.detail, detail)
		})
	}
}

func TestArchiveAndRestoreStories(t *testing.T) {
	input := `{"storyIds":["` + historyStoryID + `"]}`

	t.Run("archiving takes the stories off the board for everyone", func(t *testing.T) {
		stub := &historyStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.ArchiveStories(context.Background(), "board", "user", input)

		require.NoError(t, err)
		assert.Equal(t, []string{historyStoryID}, stub.archived)
		assert.Equal(t, "user", stub.archiveBy)
		goals, _ := json.Marshal([]*thunderdome.StoryboardGoal{{ID: "goal-1"}})
		assert.Equal(t, wshub.CreateSocketEvent("stories_archived", string(goals), ""), msg)
	})

	t.Run("restoring puts them back", func(t *testing.T) {
		stub := &historyStub{}
		s := &Service{StoryboardService: stub}

		_, msg, err, _ := s.RestoreStories(context.Background(), "board", "user", input)

		require.NoError(t, err)
		assert.Equal(t, []string{historyStoryID}, stub.restored)
		goals, _ := json.Marshal([]*thunderdome.StoryboardGoal{{ID: "goal-1"}})
		assert.Equal(t, wshub.CreateSocketEvent("stories_restored", string(goals), ""), msg)
	})

	t.Run("no stories, bad input and data errors fail", func(t *testing.T) {
		for name, value := range map[string]string{"empty": `{"storyIds":[]}`, "not json": "nope"} {
			s := &Service{StoryboardService: &historyStub{}}
			_, msg, err, _ := s.ArchiveStories(context.Background(), "board", "user", value)
			assert.Error(t, err, name)
			assert.Nil(t, msg, name)
		}
		s := &Service{StoryboardService: &historyStub{err: errors.New("db")}}
		_, msg, err, _ := s.RestoreStories(context.Background(), "board", "user", input)
		assert.Error(t, err)
		assert.Nil(t, msg)
	})
}
