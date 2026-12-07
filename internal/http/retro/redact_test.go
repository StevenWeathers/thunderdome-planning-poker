package retro

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// viewStub answers with the view the retro has, or fails
type viewStub struct {
	RetroDataSvc
	view  thunderdome.RetroView
	err   error
	loads int
}

func (s *viewStub) GetRetroView(context.Context, string) (thunderdome.RetroView, error) {
	s.loads++
	return s.view, s.err
}

func redactService(stub *viewStub) *Service {
	return &Service{RetroService: stub, logger: otelzap.New(zap.NewNop())}
}

func sampleItems() []*thunderdome.RetroItem {
	return []*thunderdome.RetroItem{
		{ID: "mine", UserID: "me", Content: "my words", Type: "worked"},
		{ID: "theirs", UserID: "them", Content: "their words", Type: "worked"},
	}
}

func decodeItems(t *testing.T, out []byte, key string) []*thunderdome.RetroItem {
	t.Helper()
	var event wshub.SocketEvent
	require.NoError(t, json.Unmarshal(out, &event))
	if key == "" {
		var items []*thunderdome.RetroItem
		require.NoError(t, json.Unmarshal([]byte(event.Value), &items))
		return items
	}
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(event.Value), &fields))
	var items []*thunderdome.RetroItem
	require.NoError(t, json.Unmarshal(fields[key], &items))
	return items
}

func TestRedactItemsUpdated(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}})
	value, _ := json.Marshal(sampleItems())
	data := wshub.CreateSocketEvent("items_updated", string(value), "")

	mine := decodeItems(t, s.redact("retro", "me", data), "")
	theirs := decodeItems(t, s.redact("retro", "them", data), "")

	assert.Equal(t, "my words", mine[0].Content)
	assert.Equal(t, "me", mine[0].UserID)
	assert.Empty(t, mine[1].Content, "someone else's feedback is not sent while hidden")
	assert.Empty(t, mine[1].UserID)
	assert.Equal(t, "their words", theirs[1].Content)
	assert.Empty(t, theirs[0].Content)
	assert.NotContains(t, string(s.redact("retro", "me", data)), "their words")
	assert.NotContains(t, string(s.redact("retro", "me", data)), "them")
}

func TestRedactAnonymousKeepsContentAfterBrainstorm(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{Phase: "vote", BrainstormVisibility: "hidden", AnonymousItems: true}})
	value, _ := json.Marshal(sampleItems())

	items := decodeItems(t, s.redact("retro", "me", wshub.CreateSocketEvent("items_updated", string(value), "")), "")

	assert.Equal(t, "their words", items[1].Content)
	assert.Empty(t, items[1].UserID)
}

func TestRedactItemMoved(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{Phase: "group", AnonymousItems: true}})
	value, _ := json.Marshal(sampleItems()[1])

	out := s.redact("retro", "me", wshub.CreateSocketEvent("item_moved", string(value), ""))

	var event wshub.SocketEvent
	require.NoError(t, json.Unmarshal(out, &event))
	var item thunderdome.RetroItem
	require.NoError(t, json.Unmarshal([]byte(event.Value), &item))
	assert.Equal(t, "their words", item.Content)
	assert.Empty(t, item.UserID)
}

func TestRedactEventsThatCarryTheRetro(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}})

	for _, eventType := range []string{"phase_updated", "retro_edited"} {
		t.Run(eventType, func(t *testing.T) {
			value, _ := json.Marshal(map[string]any{"name": "Retro", "phase": "brainstorm", "items": sampleItems()})

			out := s.redact("retro", "me", wshub.CreateSocketEvent(eventType, string(value), ""))

			items := decodeItems(t, out, "items")
			assert.Equal(t, "my words", items[0].Content)
			assert.Empty(t, items[1].Content)
			assert.Empty(t, items[1].UserID)
			assert.Contains(t, string(out), "Retro", "the rest of the retro is kept")
		})
	}
}

func TestRedactLeavesOtherMessagesAlone(t *testing.T) {
	stub := &viewStub{view: thunderdome.RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}}
	s := redactService(stub)

	for _, data := range [][]byte{
		wshub.CreateSocketEvent("votes_updated", `[]`, ""),
		wshub.CreateSocketEvent("retro_edited", `{"retroName":"no items here"}`, ""),
		[]byte("not json"),
	} {
		assert.Equal(t, data, s.redact("retro", "me", data))
	}
}

func TestRedactSkipsRetrosThatKeepNothing(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{Phase: "brainstorm", BrainstormVisibility: "visible"}})
	value, _ := json.Marshal(sampleItems())
	data := wshub.CreateSocketEvent("items_updated", string(value), "")

	assert.Equal(t, data, s.redact("retro", "me", data))
}

func TestRedactDropsWhatItCannotRead(t *testing.T) {
	s := redactService(&viewStub{view: thunderdome.RetroView{AnonymousItems: true}})

	assert.Nil(t, s.redact("retro", "me", wshub.CreateSocketEvent("items_updated", `{"not":"a list"}`, "")))
	assert.Nil(t, s.redact("retro", "me", wshub.CreateSocketEvent("phase_updated", `{"items":"nope"}`, "")))
}

func TestViewOfIsLoadedOnceAndFailsStrict(t *testing.T) {
	stub := &viewStub{view: thunderdome.RetroView{Phase: "vote", AnonymousItems: true}}
	s := redactService(stub)

	assert.Equal(t, stub.view, s.viewOf("retro"))
	assert.Equal(t, stub.view, s.viewOf("retro"))
	assert.Equal(t, 1, stub.loads, "the view is remembered")

	s.views.set("retro", thunderdome.RetroView{Phase: "group"})
	assert.Equal(t, "group", s.viewOf("retro").Phase, "what the retro handlers set wins")

	failing := redactService(&viewStub{err: errors.New("db down")})
	assert.Equal(t, thunderdome.StrictRetroView, failing.viewOf("retro"))
	assert.Equal(t, thunderdome.StrictRetroView, failing.viewOf("retro"))
	assert.Equal(t, 2, failing.RetroService.(*viewStub).loads, "a failed read is tried again")
}

type editedStub struct {
	RetroDataSvc
	flow   thunderdome.RetroFlowSettings
	edited *thunderdome.Retro
}

func (s *editedStub) EditRetro(_ string, _ string, _ string, _ string, _ int, _ string, _ bool, _ bool, flow thunderdome.RetroFlowSettings) error {
	s.flow = flow
	return nil
}

func (s *editedStub) RetroGetByID(string, string) (*thunderdome.Retro, error) {
	return s.edited, nil
}

func TestEditRetroSendsTheItemsAgainAndRemembersTheView(t *testing.T) {
	stub := &editedStub{edited: &thunderdome.Retro{
		Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true, Items: sampleItems(),
	}}
	s := &Service{RetroService: stub}

	_, msg, err, _ := s.EditRetro(context.Background(), "retro", "me",
		`{"retroName":"Retro","brainstormVisibility":"hidden","anonymousItems":true,"items":[{"id":"injected","content":"x"}]}`)

	require.NoError(t, err)
	require.NotNil(t, stub.flow.AnonymousItems)
	assert.True(t, *stub.flow.AnonymousItems)
	assert.Equal(t, thunderdome.RetroView{Phase: "brainstorm", BrainstormVisibility: "hidden", AnonymousItems: true}, s.viewOf("retro"))
	assert.NotContains(t, string(msg), "injected", "items come from the retro, not the editor")

	var event wshub.SocketEvent
	require.NoError(t, json.Unmarshal(msg, &event))
	assert.Contains(t, event.Value, `"anonymousItems":true`)

	forOthers := decodeItems(t, s.redact("retro", "them", msg), "items")
	assert.Equal(t, "their words", forOthers[1].Content)
	assert.Empty(t, forOthers[0].Content, "an edit that turns on hiding hides what others wrote at once")
}

func TestEditRetroLeavesAnonymityAloneWhenNotSent(t *testing.T) {
	stub := &editedStub{edited: &thunderdome.Retro{Items: []*thunderdome.RetroItem{}}}
	s := &Service{RetroService: stub}

	_, _, err, _ := s.EditRetro(context.Background(), "retro", "me", `{"retroName":"Retro"}`)

	require.NoError(t, err)
	assert.Nil(t, stub.flow.AnonymousItems)
}
