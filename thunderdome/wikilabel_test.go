package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeWikiLabelName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		err  error
	}{
		{"as it is", "Ops", "Ops", nil},
		{"tidied", "  Ops \t team\n", "Ops team", nil},
		{"empty", "", "", ErrWikiLabelInvalid},
		{"blank", " \t ", "", ErrWikiLabelInvalid},
		{"longest", strings.Repeat("é", WikiLabelNameMaxLength), strings.Repeat("é", WikiLabelNameMaxLength), nil},
		{"too long", strings.Repeat("é", WikiLabelNameMaxLength+1), "", ErrWikiLabelInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeWikiLabelName(tt.in)
			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseWikiReviewDate(t *testing.T) {
	day, err := ParseWikiReviewDate(" 2027-03-31 ")
	assert.NoError(t, err)
	assert.Equal(t, "2027-03-31", day.Format(WikiReviewDateLayout))

	none, err := ParseWikiReviewDate("")
	assert.NoError(t, err)
	assert.Nil(t, none)

	for _, bad := range []string{"31/03/2027", "2027-02-30", "2027-3-1x", "soon"} {
		_, err := ParseWikiReviewDate(bad)
		assert.ErrorIs(t, err, ErrWikiReviewDateInvalid, bad)
	}
}
