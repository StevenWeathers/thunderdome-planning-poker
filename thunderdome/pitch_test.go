package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRichTextEmpty(t *testing.T) {
	for _, empty := range []string{"", "<p></p>", "<p><br></p>", "<ul><li>&nbsp;</li></ul>", "<p><em> </em></p>"} {
		assert.True(t, RichTextEmpty(empty), empty)
	}
	for _, full := range []string{"words", "<p>words</p>", `<p><img src="/a.png"></p>`, "<i>x</i>"} {
		assert.False(t, RichTextEmpty(full), full)
	}
}

func TestItemPitchPatchValidate(t *testing.T) {
	value := func(v string) *string { return &v }

	assert.NoError(t, ItemPitchPatch{Appetite: value(""), State: value(PitchStateReady)}.Validate())
	assert.ErrorIs(t, ItemPitchPatch{Appetite: value("huge")}.Validate(), ErrPitchInvalid)
	assert.ErrorIs(t, ItemPitchPatch{State: value(PitchStateBet)}.Validate(), ErrPitchInvalid)
	assert.NoError(t, ItemPitchPatch{State: value(PitchStateNotBet)}.Validate())
}

func TestAppetiteSettingsValid(t *testing.T) {
	assert.True(t, AppetiteSettings{BigAppetiteWeeks: 4}.Valid())
	assert.True(t, AppetiteSettings{BigAppetiteWeeks: 26, SmallAppetiteWeeks: 1}.Valid())
	assert.False(t, AppetiteSettings{}.Valid())
	assert.False(t, AppetiteSettings{BigAppetiteWeeks: 27}.Valid())
	assert.False(t, AppetiteSettings{BigAppetiteWeeks: 6, SmallAppetiteWeeks: -1}.Valid())
}
