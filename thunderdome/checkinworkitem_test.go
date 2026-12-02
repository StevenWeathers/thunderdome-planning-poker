package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckinWorkItemRefsByField(t *testing.T) {
	a := "0f8fad5b-d9cb-469f-a165-70867728950e"
	b := "1f8fad5b-d9cb-469f-a165-70867728950e"

	t.Run("each field keeps its IDs once, in order", func(t *testing.T) {
		refs := CheckinWorkItemRefs{Yesterday: []string{a, b, a}, Blockers: []string{b}}

		got, err := refs.ByField()

		require.NoError(t, err)
		assert.Equal(t, map[string][]string{
			CheckinFieldYesterday: {a, b}, CheckinFieldToday: {}, CheckinFieldBlockers: {b},
		}, got)
	})

	t.Run("an ID that isn't one is refused", func(t *testing.T) {
		for _, bad := range []string{"", "nope", a + "x", "' OR 1=1 --", "0f8fad5bd9cb469fa16570867728950e"} {
			refs := CheckinWorkItemRefs{Today: []string{bad}}
			_, err := refs.ByField()
			assert.ErrorIs(t, err, ErrCheckinWorkItemInvalid, bad)
		}
	})

	t.Run("more than the limit is refused, the limit is not", func(t *testing.T) {
		ids := make([]string, 0, CheckinWorkItemMaxPerField+1)
		for i := 0; i <= CheckinWorkItemMaxPerField; i++ {
			ids = append(ids, "0f8fad5b-d9cb-469f-a165-7086772895"+string(rune('a'+i/10))+string(rune('0'+i%10)))
		}

		over := CheckinWorkItemRefs{Today: ids}
		_, err := over.ByField()
		assert.ErrorIs(t, err, ErrCheckinWorkItemInvalid)

		at := CheckinWorkItemRefs{Today: ids[:CheckinWorkItemMaxPerField]}
		_, err = at.ByField()
		assert.NoError(t, err)
	})
}
