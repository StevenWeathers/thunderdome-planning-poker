package thunderdome

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestItemSkillsNormalize(t *testing.T) {
	ids := func(n int) []string {
		found := make([]string, n)
		for i := range found {
			found[i] = strconv.Itoa(i)
		}
		return found
	}

	for name, test := range map[string]struct {
		given []string
		want  int
		err   error
	}{
		"ten are allowed":         {given: ids(ItemMaxSkills), want: ItemMaxSkills},
		"eleven are too many":     {given: ids(ItemMaxSkills + 1), want: ItemMaxSkills + 1, err: ErrItemSkillInvalid},
		"repeats count only once": {given: append(ids(ItemMaxSkills), "0"), want: ItemMaxSkills},
	} {
		t.Run(name, func(t *testing.T) {
			input := ItemInput{Title: "Work", SkillIDs: &test.given}
			assert.ErrorIs(t, input.Normalize(), test.err)
			assert.Len(t, *input.SkillIDs, test.want)
		})
	}
}
