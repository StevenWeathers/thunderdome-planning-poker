package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSprintReviewItemInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input SprintReviewItemInput
		err   error
	}{
		{"trimmed title is enough", SprintReviewItemInput{Title: "  Login  "}, nil},
		{"needs a title", SprintReviewItemInput{Title: "   ", ItemKey: "A-1"}, ErrSprintReviewItemInvalid},
		{"title too long", SprintReviewItemInput{Title: strings.Repeat("é", 257)}, ErrSprintReviewItemInvalid},
		{"title at the limit", SprintReviewItemInput{Title: strings.Repeat("é", 256)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.err, tt.input.Normalize())
		})
	}
}

func TestSprintReviewItemDetailsNormalize(t *testing.T) {
	d := SprintReviewItemDetails{PresenterName: " Ana ", TimeboxMinutes: 120}
	assert.NoError(t, d.Normalize())
	assert.Equal(t, "Ana", d.PresenterName)

	assert.Equal(t, ErrSprintReviewItemInvalid, (&SprintReviewItemDetails{TimeboxMinutes: 121}).Normalize())
	assert.Equal(t, ErrSprintReviewItemInvalid, (&SprintReviewItemDetails{TimeboxMinutes: -1}).Normalize())
}

func TestParseSprintReviewFeedback(t *testing.T) {
	got, err := ParseSprintReviewFeedback("  nice  ")
	assert.NoError(t, err)
	assert.Equal(t, "nice", got)

	_, err = ParseSprintReviewFeedback("  ")
	assert.ErrorIs(t, err, ErrSprintReviewFeedbackInvalid)
}

func TestSprintReviewItemLink(t *testing.T) {
	tests := []struct {
		link string
		ok   bool
	}{
		{"", true},
		{"https://github.com/acme/app/issues/7", true},
		{"http://jira.internal/browse/AB-1", true},
		{"javascript:alert(1)", false},
		{"data:text/html,hi", false},
		{"/relative", false},
		{"https://" + strings.Repeat("a", 2048), false},
	}
	for _, tc := range tests {
		t.Run(tc.link, func(t *testing.T) {
			item := SprintReviewItemInput{Title: "Login", Link: tc.link}

			assert.Equal(t, tc.ok, item.Normalize() == nil)
		})
	}
}
