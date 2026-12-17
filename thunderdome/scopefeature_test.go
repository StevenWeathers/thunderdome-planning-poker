package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScopeFeatureSettingsNormalize(t *testing.T) {
	tests := []struct {
		name    string
		hidden  []string
		want    []string
		wantErr error
	}{
		{"none hidden", []string{}, []string{}, nil},
		{"missing list", nil, nil, ErrScopeFeatureInvalid},
		{"unknown feature", []string{"poker", "bogus"}, nil, ErrScopeFeatureInvalid},
		{"ordered and without repeats", []string{"wiki", "poker", "wiki"}, []string{"poker", "wiki"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := ScopeFeatureSettings{Hidden: tt.hidden}
			err := settings.Normalize()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, settings.Hidden)
		})
	}
}
