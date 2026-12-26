package wshub

import (
	"context"
	"encoding/json"
)

// Facilitation is how a game lets its rooms' facilitators be made and unmade: a facilitator adds or removes another,
// and anyone who has the room's facilitator code makes themselves one. The game says how it keeps them, and what the
// room is told afterwards; what they may do is the hub's FacilitatorEvents rule.
type Facilitation struct {
	// Event is the event the room is told of the change with
	Event string
	// WrongCode is the error for a facilitator code that isn't the room's
	WrongCode error
	// Target reads the user to add or remove from the event's value, a JSON object with a userId when it is nil
	Target func(value string) (string, error)
	// Add and Remove change the room's facilitators and give what the room is told
	Add    func(roomID string, userID string) (any, error)
	Remove func(roomID string, userID string) (any, error)
	// Code gives the room's facilitator code
	Code func(roomID string) (string, error)
}

func (f Facilitation) target(value string) (string, error) {
	if f.Target != nil {
		return f.Target(value)
	}
	var v struct {
		UserID string `json:"userId"`
	}
	if err := json.Unmarshal([]byte(value), &v); err != nil {
		return "", err
	}

	return v.UserID, nil
}

func (f Facilitation) told(updated any) []byte {
	value, _ := json.Marshal(updated)

	return CreateSocketEvent(f.Event, string(value), "")
}

// Promote makes the user the event names a facilitator
func (f Facilitation) Promote(_ context.Context, roomID string, _ string, value string) (any, []byte, error, bool) {
	userID, err := f.target(value)
	if err != nil {
		return nil, nil, err, false
	}
	updated, err := f.Add(roomID, userID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, f.told(updated), nil, false
}

// Demote stops the user the event names being a facilitator
func (f Facilitation) Demote(_ context.Context, roomID string, _ string, value string) (any, []byte, error, bool) {
	userID, err := f.target(value)
	if err != nil {
		return nil, nil, err, false
	}
	updated, err := f.Remove(roomID, userID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, f.told(updated), nil, false
}

// PromoteSelf makes the user who sent the event a facilitator when it holds the room's facilitator code
func (f Facilitation) PromoteSelf(_ context.Context, roomID string, userID string, value string) (any, []byte, error, bool) {
	code, err := f.Code(roomID)
	if err != nil {
		return nil, nil, err, false
	}
	if value != code {
		return nil, nil, f.WrongCode, false
	}
	updated, err := f.Add(roomID, userID)
	if err != nil {
		return nil, nil, err, false
	}

	return nil, f.told(updated), nil, false
}
