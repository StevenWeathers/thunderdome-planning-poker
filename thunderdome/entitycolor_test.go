package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeEntityColor(t *testing.T) {
	tests := []struct {
		name    string
		color   string
		want    string
		wantErr error
	}{
		{name: "empty means left out", color: "", want: ""},
		{name: "whitespace means left out", color: "  ", want: ""},
		{name: "gray", color: "gray", want: "gray"},
		{name: "trimmed", color: " rose ", want: "rose"},
		{name: "every item color", color: ItemColors[0], want: ItemColors[0]},
		{name: "hex is refused", color: "#ff0000", wantErr: ErrEntityColorInvalid},
		{name: "unknown name is refused", color: "mauve", wantErr: ErrEntityColorInvalid},
		{name: "case matters", color: "Red", wantErr: ErrEntityColorInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeEntityColor(tt.color)
			assert.Equal(t, tt.wantErr, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestEntityColorOrDefault(t *testing.T) {
	assert.Equal(t, "gray", EntityColorOrDefault(""))
	assert.Equal(t, "teal", EntityColorOrDefault("teal"))
}
