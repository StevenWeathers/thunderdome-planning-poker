package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeedbackPortalInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		in    FeedbackPortalInput
		want  string
		error error
	}{
		{name: "lowercases and trims the address", in: FeedbackPortalInput{Slug: "  Acme-Ideas "}, want: "acme-ideas"},
		{name: "an empty address is made up later", in: FeedbackPortalInput{}, want: ""},
		{name: "too short", in: FeedbackPortalInput{Slug: "ab"}, error: ErrFeedbackPortalInvalid},
		{name: "too long", in: FeedbackPortalInput{Slug: strings.Repeat("a", FeedbackSlugMaxLength+1)},
			error: ErrFeedbackPortalInvalid},
		{name: "spaces", in: FeedbackPortalInput{Slug: "a b c"}, error: ErrFeedbackPortalInvalid},
		{name: "a leading dash", in: FeedbackPortalInput{Slug: "-abc"}, error: ErrFeedbackPortalInvalid},
		{name: "a title that is too long", in: FeedbackPortalInput{Title: strings.Repeat("a", 101)},
			error: ErrFeedbackPortalInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Normalize()
			if tt.error != nil {
				assert.ErrorIs(t, err, tt.error)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.in.Slug)
		})
	}
}

func TestFeedbackPostInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		in    FeedbackPostInput
		error error
	}{
		{name: "a title is enough", in: FeedbackPostInput{Title: " Dark mode "}},
		{name: "with an address", in: FeedbackPostInput{Title: "a", AuthorEmail: " a@b.co "}},
		{name: "no title", in: FeedbackPostInput{Title: "  "}, error: ErrFeedbackPostInvalid},
		{name: "a body that is too long", in: FeedbackPostInput{Title: "a", Body: strings.Repeat("a", FeedbackPostBodyMaxLength+1)},
			error: ErrFeedbackPostInvalid},
		{name: "a name that is too long", in: FeedbackPostInput{Title: "a", AuthorName: strings.Repeat("a", 61)},
			error: ErrFeedbackPostInvalid},
		{name: "an address that is not one", in: FeedbackPostInput{Title: "a", AuthorEmail: "a@b"},
			error: ErrFeedbackPostInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Normalize()
			if tt.error != nil {
				assert.ErrorIs(t, err, tt.error)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, strings.TrimSpace(tt.in.Title), tt.in.Title)
		})
	}
}

func TestFeedbackPublicQueryNormalize(t *testing.T) {
	q := FeedbackPublicQuery{Sort: "sideways", Status: "someday", Limit: 500, Offset: -4, Search: " " + strings.Repeat("a", 300)}
	q.Normalize()
	assert.Equal(t, FeedbackSortVotes, q.Sort)
	assert.Empty(t, q.Status)
	assert.Equal(t, FeedbackMaxPageSize, q.Limit)
	assert.Zero(t, q.Offset)
	assert.Len(t, q.Search, FeedbackSearchMaxLength)

	q = FeedbackPublicQuery{Sort: FeedbackSortRecent, Status: FeedbackStatusShipped}
	q.Normalize()
	assert.Equal(t, FeedbackSortRecent, q.Sort)
	assert.Equal(t, FeedbackStatusShipped, q.Status)
	assert.Equal(t, FeedbackPageSize, q.Limit)
}

func TestFeedbackPostPatchNormalize(t *testing.T) {
	blank, bad, title := " ", "someday", "  Better  "
	state := "merged"
	assert.ErrorIs(t, (&FeedbackPostPatch{Title: &blank}).Normalize(), ErrFeedbackPostInvalid)
	assert.ErrorIs(t, (&FeedbackPostPatch{Status: &bad}).Normalize(), ErrFeedbackPostInvalid)
	assert.ErrorIs(t, (&FeedbackPostPatch{State: &state}).Normalize(), ErrFeedbackPostInvalid, "merging is its own action")
	patch := FeedbackPostPatch{Title: &title}
	assert.NoError(t, patch.Normalize())
	assert.Equal(t, "Better", *patch.Title)
}

func TestFeedbackStatusFor(t *testing.T) {
	assert.Equal(t, FeedbackStatusPlanned, FeedbackStatusFor(ItemCategoryToDo, false))
	assert.Equal(t, FeedbackStatusInProgress, FeedbackStatusFor(ItemCategoryInProgress, false))
	assert.Equal(t, FeedbackStatusShipped, FeedbackStatusFor(ItemCategoryDone, false))
	assert.Equal(t, FeedbackStatusDeclined, FeedbackStatusFor(ItemCategoryDone, true))
}
