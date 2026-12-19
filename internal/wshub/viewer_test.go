package wshub

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRequireParticipant(t *testing.T) {
	tests := []struct {
		name     string
		confirm  error
		watching bool
		handled  bool
		failed   bool
	}{
		{name: "participant", handled: true},
		{name: "viewer", confirm: thunderdome.ErrViewerReadOnly, watching: true},
		{name: "disabled member", confirm: thunderdome.ErrMemberDisabled, failed: true},
		{name: "check failure", confirm: errors.New("boom"), failed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handled := false
			hub := NewHub(nil, RoomType{
				Events: map[string]Handler{
					"vote": func(context.Context, string, string, string) (any, []byte, error, bool) {
						handled = true
						return nil, nil, nil, false
					},
				},
				RequireParticipant: func(context.Context, string, string) error { return tt.confirm },
			})
			go hub.Run()

			watching, err := hub.IsWatching(context.Background(), "room", "user")
			assert.Equal(t, tt.watching, watching)
			assert.Equal(t, tt.failed, err != nil)

			_, err = hub.ProcessAPIEventHandler(context.Background(), "user", "room", "vote", "")
			assert.ErrorIs(t, err, tt.confirm)
			assert.Equal(t, tt.handled, handled)
		})
	}
}
