package retro

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type rotiStub struct {
	RetroDataSvc
	phase     string
	submitted []int
	err       error
}

func (s *rotiStub) GetRetroPhaseGuard(context.Context, string, string) (thunderdome.RetroPhaseGuard, error) {
	return thunderdome.RetroPhaseGuard{Phase: s.phase}, nil
}

func (s *rotiStub) RetroSubmitRoti(_ context.Context, _ string, _ string, score int) error {
	s.submitted = append(s.submitted, score)
	return s.err
}

func (s *rotiStub) GetRetroRoti(context.Context, string, string) (thunderdome.RetroRoti, error) {
	return thunderdome.RetroRoti{Counts: []int{0, 0, 1, 2, 0}, Mine: 4}, nil
}

func TestSubmitRoti(t *testing.T) {
	ctx := context.Background()

	t.Run("keeps the score and tells everyone the counts, not who scored", func(t *testing.T) {
		stub := &rotiStub{phase: "completed"}
		s := &Service{RetroService: stub}

		_, msg, err, _ := s.SubmitRoti(ctx, retroA, "alice", `{"score":4}`)

		require.NoError(t, err)
		assert.Equal(t, []int{4}, stub.submitted)
		var event wshub.SocketEvent
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "roti_updated", event.Type)
		assert.JSONEq(t, `{"counts":[0,0,1,2,0]}`, event.Value)
		assert.NotContains(t, event.Value, "alice")
	})

	t.Run("only once the retro is completed", func(t *testing.T) {
		for _, phase := range []string{"intro", "brainstorm", "group", "vote", "discuss", "action"} {
			stub := &rotiStub{phase: phase}
			s := &Service{RetroService: stub}

			_, msg, err, _ := s.SubmitRoti(ctx, retroA, "alice", `{"score":4}`)

			assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseLocked, phase)
			assert.Nil(t, msg)
			assert.Empty(t, stub.submitted)
		}
	})

	t.Run("passes on a score the service refuses", func(t *testing.T) {
		stub := &rotiStub{phase: "completed", err: thunderdome.ErrRetroRotiInvalid}
		s := &Service{RetroService: stub}

		_, _, err, _ := s.SubmitRoti(ctx, retroA, "alice", `{"score":9}`)

		assert.ErrorIs(t, err, thunderdome.ErrRetroRotiInvalid)
	})

	t.Run("a body that is not JSON", func(t *testing.T) {
		s := &Service{RetroService: &rotiStub{phase: "completed"}}

		_, _, err, _ := s.SubmitRoti(ctx, retroA, "alice", `nope`)

		assert.Error(t, err)
	})
}

func TestShowIcebreaker(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		phase   string
		body    string
		wantErr error
	}{
		{name: "shows a question", phase: "intro", body: `{"index":3}`},
		{name: "takes it away", phase: "intro", body: `{"index":-1}`},
		{name: "the last question", phase: "intro", body: `{"index":23}`},
		{name: "past the bank", phase: "intro", body: `{"index":24}`, wantErr: thunderdome.ErrRetroIcebreakerInvalid},
		{name: "before the bank", phase: "intro", body: `{"index":-2}`, wantErr: thunderdome.ErrRetroIcebreakerInvalid},
		{name: "only while introducing", phase: "brainstorm", body: `{"index":3}`, wantErr: thunderdome.ErrRetroPhaseLocked},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{RetroService: &rotiStub{phase: tt.phase}}

			_, msg, err, _ := s.ShowIcebreaker(ctx, retroA, "alice", tt.body)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			var event wshub.SocketEvent
			require.NoError(t, json.Unmarshal(msg, &event))
			assert.Equal(t, "icebreaker_shown", event.Type)
			assert.JSONEq(t, tt.body, event.Value)
		})
	}

	t.Run("is for facilitators", func(t *testing.T) {
		events, facilitatorEvents := (&Service{}).events(wshub.Facilitation{})
		assert.Contains(t, facilitatorEvents, "icebreaker_show")
		assert.Contains(t, events, "roti_submit")
		assert.NotContains(t, facilitatorEvents, "roti_submit")
	})
}
