package reviewstarter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryStarterIsCompleteInEveryLanguage(t *testing.T) {
	english := words("en")
	for _, locale := range []string{"de", "en", "es", "fa", "fr", "it", "pt", "ru"} {
		t.Run(locale, func(t *testing.T) {
			assert.Len(t, words(locale), len(english))
			for _, starter := range All(locale) {
				if starter.Key == Blank {
					continue
				}
				content, ok := Content(starter.Key, locale, []string{"upward"})
				require.True(t, ok)
				require.NoError(t, content.Normalize(), starter.Key)
				for _, q := range content.Questions {
					assert.NotEmpty(t, q.Statement, starter.Key)
				}
			}
		})
	}
}

func TestStarterContent(t *testing.T) {
	_, ok := Content(Blank, "en", nil)
	assert.False(t, ok)
	_, ok = Content("nope", "en", nil)
	assert.False(t, ok)
	content, ok := Content("sbi", "zz", nil)
	require.True(t, ok)
	assert.Equal(t, "Situation", content.Questions[0].Heading, "English stands in")
	assert.Len(t, content.Questions, 3)
	both, _ := Content("sbi", "en", []string{"self", "upward"})
	assert.Len(t, both.Questions, 6, "with the upward starter's")
	assert.Contains(t, both.ReviewTypes, "upward")
}
