package retro

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const groupB = "dddddddd-dddd-dddd-dddd-dddddddddddd"

type regroupStub struct {
	RetroDataSvc
	phase   string
	move    thunderdome.RetroGroupMove
	merged  [][2]string
	ungroup []string
	err     error
}

func (s *regroupStub) GetRetroPhaseGuard(context.Context, string, string) (thunderdome.RetroPhaseGuard, error) {
	return thunderdome.RetroPhaseGuard{Phase: s.phase}, nil
}

func (s *regroupStub) GroupRetroItem(string, string, string) (thunderdome.RetroGroupMove, error) {
	return s.move, s.err
}

func (s *regroupStub) RetroMergeGroups(_ string, from string, into string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error) {
	s.merged = append(s.merged, [2]string{from, into})
	return []*thunderdome.RetroItem{{ID: itemA, GroupID: into}}, []*thunderdome.RetroGroup{{ID: into}}, s.err
}

func (s *regroupStub) RetroUngroup(_ string, group string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error) {
	s.ungroup = append(s.ungroup, group)
	return []*thunderdome.RetroItem{{ID: itemA}}, []*thunderdome.RetroGroup{{ID: group}}, s.err
}

func TestGroupItemTellsEveryoneOfGroupsItChanged(t *testing.T) {
	ctx := context.Background()
	body := `{"itemId":"` + itemA + `","groupId":"` + groupA + `"}`

	t.Run("a move that changed no group is an item moved", func(t *testing.T) {
		stub := &regroupStub{phase: "group", move: thunderdome.RetroGroupMove{Item: thunderdome.RetroItem{ID: itemA}}}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}

		_, msg, err, _ := s.GroupItem(ctx, retroA, "alice", body)

		require.NoError(t, err)
		assert.Contains(t, string(msg), "item_moved")
		assert.NotContains(t, string(msg), "item_regrouped")
	})

	t.Run("a move that made or removed a group brings the groups with it", func(t *testing.T) {
		stub := &regroupStub{phase: "group", move: thunderdome.RetroGroupMove{
			Item:          thunderdome.RetroItem{ID: itemA, GroupID: groupA},
			Groups:        []*thunderdome.RetroGroup{{ID: groupA, Name: "Deploys"}},
			GroupsChanged: true,
		}}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}

		_, msg, err, _ := s.GroupItem(ctx, retroA, "alice", body)

		require.NoError(t, err)
		var event wshub.SocketEvent
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "item_regrouped", event.Type)
		var value struct {
			Item   thunderdome.RetroItem     `json:"item"`
			Groups []*thunderdome.RetroGroup `json:"groups"`
		}
		require.NoError(t, json.Unmarshal([]byte(event.Value), &value))
		assert.Equal(t, groupA, value.Item.GroupID)
		require.Len(t, value.Groups, 1)
		assert.Equal(t, "Deploys", value.Groups[0].Name)
	})
}

func TestMergeAndUngroupGroups(t *testing.T) {
	ctx := context.Background()
	merge := `{"fromGroupId":"` + groupA + `","intoGroupId":"` + groupB + `"}`
	ungroup := `{"groupId":"` + groupA + `"}`

	t.Run("merging sends everyone the cards and groups", func(t *testing.T) {
		stub := &regroupStub{phase: "group"}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}

		_, msg, err, _ := s.MergeGroups(ctx, retroA, "alice", merge)

		require.NoError(t, err)
		assert.Equal(t, [][2]string{{groupA, groupB}}, stub.merged)
		var event wshub.SocketEvent
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "groups_regrouped", event.Type)
		assert.Contains(t, event.Value, `"items"`)
		assert.Contains(t, event.Value, `"groups"`)
	})

	t.Run("ungrouping sends everyone the cards and groups", func(t *testing.T) {
		stub := &regroupStub{phase: "group"}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}

		_, msg, err, _ := s.Ungroup(ctx, retroA, "alice", ungroup)

		require.NoError(t, err)
		assert.Equal(t, []string{groupA}, stub.ungroup)
		assert.Contains(t, string(msg), "groups_regrouped")
	})

	for _, phase := range []string{"intro", "brainstorm", "vote", "discuss", "action", "completed"} {
		t.Run("neither is allowed in the "+phase+" phase", func(t *testing.T) {
			stub := &regroupStub{phase: phase}
			s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}

			_, _, err, _ := s.MergeGroups(ctx, retroA, "alice", merge)
			assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseLocked)
			_, _, err, _ = s.Ungroup(ctx, retroA, "alice", ungroup)
			assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseLocked)
			assert.Empty(t, stub.merged)
			assert.Empty(t, stub.ungroup)
		})
	}

	t.Run("a group someone is renaming is left alone", func(t *testing.T) {
		stub := &regroupStub{phase: "group"}
		s := &Service{claims: wshub.NewClaimer(wshub.NewClaims(), retroLocked, retroLockedKinds), RetroService: stub}
		_, _, _, _ = s.GroupEditStart(ctx, retroA, "bob", ungroup)

		_, _, err, _ := s.MergeGroups(ctx, retroA, "alice", merge)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupLocked)
		_, _, err, _ = s.Ungroup(ctx, retroA, "alice", ungroup)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupLocked)
		assert.Empty(t, stub.merged)
		assert.Empty(t, stub.ungroup)
	})

	t.Run("only facilitators can", func(t *testing.T) {
		// the events are registered as facilitator only, which the hub enforces before a handler runs
		_, facilitatorEvents := (&Service{}).events(wshub.Facilitation{})
		assert.Contains(t, facilitatorEvents, "merge_groups")
		assert.Contains(t, facilitatorEvents, "ungroup")
	})
}

func TestRedactItemRegrouped(t *testing.T) {
	s := &Service{
		RetroService: &viewStub{view: thunderdome.RetroView{Phase: "group", AnonymousItems: true}},
		logger:       otelzap.New(zap.NewNop()),
	}
	value, _ := json.Marshal(map[string]any{
		"item":   sampleItems()[1],
		"groups": []*thunderdome.RetroGroup{{ID: groupA, Name: "Deploys"}},
	})

	out := s.redact("retro", "me", wshub.CreateSocketEvent("item_regrouped", string(value), ""))

	var event wshub.SocketEvent
	require.NoError(t, json.Unmarshal(out, &event))
	var got struct {
		Item   thunderdome.RetroItem     `json:"item"`
		Groups []*thunderdome.RetroGroup `json:"groups"`
	}
	require.NoError(t, json.Unmarshal([]byte(event.Value), &got))
	assert.Equal(t, "their words", got.Item.Content)
	assert.Empty(t, got.Item.UserID)
	assert.Equal(t, "Deploys", got.Groups[0].Name, "the groups come through")
}

func TestRedactGroupsRegrouped(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{Phase: "group", AnonymousItems: true}})
	value, _ := json.Marshal(map[string]any{
		"items":  sampleItems(),
		"groups": []*thunderdome.RetroGroup{{ID: groupA}},
	})

	out := s.redact("retro", "me", wshub.CreateSocketEvent("groups_regrouped", string(value), ""))

	items := decodeItems(t, out, "items")
	assert.Equal(t, "me", items[0].UserID, "the user's own card still says whose it is")
	assert.Empty(t, items[1].UserID)
}
