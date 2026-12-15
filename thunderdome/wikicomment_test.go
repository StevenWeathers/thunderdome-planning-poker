package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiCommentAnchorNormalize(t *testing.T) {
	long := func(n int) string { return strings.Repeat("é", n) }
	tests := []struct {
		name   string
		anchor *WikiCommentAnchor
		want   *WikiCommentAnchor
		err    error
	}{
		{name: "none", anchor: nil, want: nil},
		{name: "a blank quote is none", anchor: &WikiCommentAnchor{Quote: " \t"}, want: nil},
		{
			name:   "kept as it is, spaces too, minus NUL",
			anchor: &WikiCommentAnchor{Quote: " a\x00b ", Prefix: "x", Suffix: "y"},
			want:   &WikiCommentAnchor{Quote: " ab ", Prefix: "x", Suffix: "y"},
		},
		{name: "longest quote", anchor: &WikiCommentAnchor{Quote: long(WikiCommentAnchorQuoteMax)},
			want: &WikiCommentAnchor{Quote: long(WikiCommentAnchorQuoteMax)}},
		{name: "quote too long", anchor: &WikiCommentAnchor{Quote: long(WikiCommentAnchorQuoteMax + 1)},
			err: ErrWikiCommentInvalid},
		{name: "prefix too long", anchor: &WikiCommentAnchor{Quote: "a", Prefix: long(WikiCommentAnchorContextMax + 1)},
			err: ErrWikiCommentInvalid},
		{name: "suffix too long", anchor: &WikiCommentAnchor{Quote: "a", Suffix: long(WikiCommentAnchorContextMax + 1)},
			err: ErrWikiCommentInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.anchor.Normalize()
			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}
