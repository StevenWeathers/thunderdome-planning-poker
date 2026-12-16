package retro

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// viewLoadTimeout is how long reading a retro's view from the database may take while a message is being sent
const viewLoadTimeout = 5 * time.Second

// views remembers what each retro's items are shown as, so a message does not need a query for every person.
// The zero value is ready to use.
type views struct {
	mu   sync.RWMutex
	byID map[string]thunderdome.RetroView
}

func (v *views) get(retroID string) (thunderdome.RetroView, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	view, ok := v.byID[retroID]

	return view, ok
}

func (v *views) set(retroID string, view thunderdome.RetroView) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.byID == nil {
		v.byID = make(map[string]thunderdome.RetroView)
	}
	v.byID[retroID] = view
}

func (v *views) forget(retroID string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.byID, retroID)
}

// viewOf is how the retro's items are shown. A retro whose settings can't be read is shown the strictest way,
// so a failed read never gives away what the retro keeps.
func (s *Service) viewOf(roomID string) thunderdome.RetroView {
	if view, ok := s.views.get(roomID); ok {
		return view
	}

	ctx, cancel := context.WithTimeout(context.Background(), viewLoadTimeout)
	defer cancel()
	view, err := s.RetroService.GetRetroView(ctx, roomID)
	if err != nil {
		s.logger.Ctx(ctx).Error("error reading retro view", zap.Error(err), zap.String("retro_id", roomID))

		return thunderdome.StrictRetroView
	}
	s.views.set(roomID, view)

	return view
}

// redact is what the hub does to every message before it is queued for a person, so what a retro keeps from
// someone never reaches their browser
func (s *Service) redact(roomID string, userID string, data []byte) []byte {
	var event wshub.SocketEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return data
	}

	switch event.Type {
	case "items_updated", "item_moved", "item_regrouped", "groups_regrouped", "phase_updated", "retro_edited":
	default:
		return data
	}

	view := s.viewOf(roomID)
	if !view.Redacts() {
		return data
	}

	value, err := redactEventValue(view, event.Type, event.Value, userID)
	if errors.Is(err, errNoItems) {
		return data
	}
	if err != nil {
		// better that a person misses an update than is shown what they should not see
		return nil
	}
	event.Value = value
	out, err := json.Marshal(event)
	if err != nil {
		return nil
	}

	return out
}

// errNoItems is returned for an event that carries no items to redact
var errNoItems = errors.New("event has no items")

// redactEventValue redacts the items in the value of an event
func redactEventValue(view thunderdome.RetroView, eventType string, value string, userID string) (string, error) {
	switch eventType {
	case "items_updated":
		var items []*thunderdome.RetroItem
		if err := json.Unmarshal([]byte(value), &items); err != nil {
			return "", err
		}
		out, err := json.Marshal(view.RedactItems(items, userID))

		return string(out), err
	case "item_moved":
		var item *thunderdome.RetroItem
		if err := json.Unmarshal([]byte(value), &item); err != nil {
			return "", err
		}
		out, err := json.Marshal(view.RedactItem(item, userID))

		return string(out), err
	case "item_regrouped":
		var regrouped struct {
			Item   *thunderdome.RetroItem `json:"item"`
			Groups json.RawMessage        `json:"groups"`
		}
		if err := json.Unmarshal([]byte(value), &regrouped); err != nil {
			return "", err
		}
		regrouped.Item = view.RedactItem(regrouped.Item, userID)
		out, err := json.Marshal(regrouped)

		return string(out), err
	default:
		// the retro as a whole, or what changed about it, with its items in "items"
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(value), &fields); err != nil {
			return "", err
		}
		if fields["items"] == nil {
			return "", errNoItems
		}
		var items []*thunderdome.RetroItem
		if err := json.Unmarshal(fields["items"], &items); err != nil {
			return "", err
		}
		redacted, err := json.Marshal(view.RedactItems(items, userID))
		if err != nil {
			return "", err
		}
		fields["items"] = redacted
		out, err := json.Marshal(fields)

		return string(out), err
	}
}

// viewChanged tells the other nodes that what the retro is shown as has changed
func (s *Service) viewChanged(retroID string) {
	if s.hub != nil {
		s.hub.Invalidate(retroID, "view")
	}
}
