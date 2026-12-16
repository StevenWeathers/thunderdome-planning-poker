package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiVerifySettingsNormalize(t *testing.T) {
	chars := func(n int) *int { return &n }
	for name, test := range map[string]struct {
		settings WikiVerifySettings
		err      error
	}{
		"no limit":      {WikiVerifySettings{}, nil},
		"any save":      {WikiVerifySettings{ClearChars: chars(0)}, nil},
		"the most":      {WikiVerifySettings{ClearChars: chars(WikiVerifyMaxClearChars)}, nil},
		"too many":      {WikiVerifySettings{ClearChars: chars(WikiVerifyMaxClearChars + 1)}, ErrWikiVerifyInvalid},
		"below nothing": {WikiVerifySettings{ClearChars: chars(-1)}, ErrWikiVerifyInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, test.settings.Normalize(), test.err)
		})
	}
}
