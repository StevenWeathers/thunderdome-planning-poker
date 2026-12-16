package retro

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// flowStub records which item change was made and by what rule
type flowStub struct {
	RetroDataSvc
	guard     thunderdome.RetroPhaseGuard
	updated   string
	anyAuthor bool
	deleted   string
	created   bool
}

func (s *flowStub) GetRetroPhaseGuard(context.Context, string, string) (thunderdome.RetroPhaseGuard, error) {
	return s.guard, nil
}

func (s *flowStub) UpdateRetroItem(_ string, itemID string, _ string, anyAuthor bool, content string) ([]*thunderdome.RetroItem, error) {
	s.updated = itemID + ":" + content
	s.anyAuthor = anyAuthor
	return []*thunderdome.RetroItem{}, nil
}

func (s *flowStub) DeleteRetroItem(_ string, _ string, _ string, itemID string) ([]*thunderdome.RetroItem, error) {
	s.deleted = "own:" + itemID
	return []*thunderdome.RetroItem{}, nil
}

func (s *flowStub) DeleteRetroItemAsFacilitator(_ string, itemID string) ([]*thunderdome.RetroItem, error) {
	s.deleted = "any:" + itemID
	return []*thunderdome.RetroItem{}, nil
}

func (s *flowStub) CreateRetroItem(string, string, string, string) ([]*thunderdome.RetroItem, error) {
	s.created = true
	return []*thunderdome.RetroItem{}, nil
}

func TestItemEditAccess(t *testing.T) {
	tests := []struct {
		name      string
		guard     thunderdome.RetroPhaseGuard
		wantErr   error
		anyAuthor bool
	}{
		{"author in brainstorm edits their own", thunderdome.RetroPhaseGuard{Phase: "brainstorm"}, nil, false},
		{"facilitator in brainstorm still edits only their own", thunderdome.RetroPhaseGuard{Phase: "brainstorm", IsFacilitator: true}, nil, false},
		{"author after brainstorm is refused", thunderdome.RetroPhaseGuard{Phase: "group"}, thunderdome.ErrRetroItemNotAllowed, false},
		{"facilitator in group edits any", thunderdome.RetroPhaseGuard{Phase: "group", IsFacilitator: true}, nil, true},
		{"facilitator in vote edits any", thunderdome.RetroPhaseGuard{Phase: "vote", IsFacilitator: true}, nil, true},
		{"facilitator in discuss edits any", thunderdome.RetroPhaseGuard{Phase: "discuss", IsFacilitator: true}, nil, true},
		{"facilitator in action edits any", thunderdome.RetroPhaseGuard{Phase: "action", IsFacilitator: true}, nil, true},
		{"nobody edits a completed retro", thunderdome.RetroPhaseGuard{Phase: "completed", IsFacilitator: true}, thunderdome.ErrRetroItemNotAllowed, false},
		{"nobody edits during the intro", thunderdome.RetroPhaseGuard{Phase: "intro", IsFacilitator: true}, thunderdome.ErrRetroItemNotAllowed, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &flowStub{guard: tt.guard}
			s := &Service{RetroService: stub}

			_, _, err, _ := s.UpdateItem(context.Background(), "retro", "user", `{"id":"item","content":" better words "}`)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, stub.updated)
			} else {
				require.NoError(t, err)
				assert.Equal(t, "item:better words", stub.updated, "content is trimmed")
				assert.Equal(t, tt.anyAuthor, stub.anyAuthor)
			}

			_, _, err, _ = s.DeleteItem(context.Background(), "retro", "user", `{"id":"item","type":"worked"}`)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, stub.deleted)
			} else {
				require.NoError(t, err)
				if tt.anyAuthor {
					assert.Equal(t, "any:item", stub.deleted)
				} else {
					assert.Equal(t, "own:item", stub.deleted)
				}
			}
		})
	}
}

func TestUpdateItemRejectsEmptyContent(t *testing.T) {
	stub := &flowStub{guard: thunderdome.RetroPhaseGuard{Phase: "brainstorm"}}
	s := &Service{RetroService: stub}

	_, _, err, _ := s.UpdateItem(context.Background(), "retro", "user", `{"id":"item","content":"   "}`)

	assert.ErrorIs(t, err, thunderdome.ErrRetroItemInvalid)
	assert.Empty(t, stub.updated)
}

func TestItemsAreOnlyCreatedInBrainstorm(t *testing.T) {
	tests := []struct {
		name    string
		guard   thunderdome.RetroPhaseGuard
		wantErr error
	}{
		{"brainstorm accepts items", thunderdome.RetroPhaseGuard{Phase: "brainstorm"}, nil},
		{"the vote phase refuses items", thunderdome.RetroPhaseGuard{Phase: "vote"}, thunderdome.ErrRetroPhaseLocked},
		{"a completed retro refuses items", thunderdome.RetroPhaseGuard{Phase: "completed"}, thunderdome.ErrRetroPhaseLocked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &flowStub{guard: tt.guard}
			s := &Service{RetroService: stub}

			_, _, err, _ := s.CreateItem(context.Background(), "retro", "user", `{"type":"worked","content":"fine"}`)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.False(t, stub.created)
			} else {
				require.NoError(t, err)
				assert.True(t, stub.created)
			}
		})
	}
}

func TestGroupItemOnlyInGroupPhase(t *testing.T) {
	s := &Service{
		RetroService: &flowStub{guard: thunderdome.RetroPhaseGuard{Phase: "brainstorm"}},
		claims:       wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds),
	}

	_, _, err, _ := s.GroupItem(context.Background(), "retro", "user", `{"itemId":"i","groupId":"g"}`)

	assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseLocked)
}

func TestEditRetroTimeLimits(t *testing.T) {
	t.Run("rejects an out of range limit in any phase", func(t *testing.T) {
		for _, body := range []string{
			`{"phaseTimeLimitMin":-1}`, `{"phaseTimeLimitMin":60}`,
			`{"phaseTimeLimits":{"brainstorm":60}}`, `{"phaseTimeLimits":{"group":-1}}`,
			`{"phaseTimeLimits":{"vote":60}}`, `{"phaseTimeLimits":{"action":-5}}`,
		} {
			s := &Service{RetroService: &editRetroStub{}}

			_, _, err, _ := s.EditRetro(context.Background(), "retro", "user", body)

			assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhaseTimeLimit, body)
		}
	})

	t.Run("an older client's brainstorm minutes become the brainstorm limit", func(t *testing.T) {
		stub := &editRetroStub{}
		s := &Service{RetroService: stub}

		_, msg, err, _ := s.EditRetro(context.Background(), "retro", "user", `{"retroName":"Retro","phaseTimeLimitMin":7}`)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 7}, stub.limits)
		assert.Contains(t, string(msg), `\"phaseTimeLimitMin\":7`)
		assert.Contains(t, string(msg), `\"brainstorm\":7`)
	})

	t.Run("the limits object wins and everyone is sent what was saved", func(t *testing.T) {
		stub := &editRetroStub{}
		s := &Service{RetroService: stub}

		_, msg, err, _ := s.EditRetro(context.Background(), "retro", "user",
			`{"retroName":"Retro","phaseTimeLimitMin":7,"phaseTimeLimits":{"brainstorm":2,"group":3}}`)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 2, Group: 3}, stub.limits)
		assert.Contains(t, string(msg), `\"phaseTimeLimitMin\":2`)
	})
}
