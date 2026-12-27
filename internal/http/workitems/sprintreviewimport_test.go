package workitems

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestImportedReviewItems(t *testing.T) {
	items := importedReviewItems([]thunderdome.ExternalIssue{
		{Key: "AB-1", Title: "Login", Type: "Story", DescriptionHTML: "<p>x</p>", URL: "https://jira.test/browse/AB-1"},
		{Key: "AB-2", Title: strings.Repeat("é", 300), DescriptionHTML: strings.Repeat("a", 20001), URL: "ftp://x"},
	})

	assert.Equal(t, thunderdome.SprintReviewItemInput{ItemKey: "AB-1", Title: "Login", Type: "Story",
		Description: "<p>x</p>", Link: "https://jira.test/browse/AB-1"}, items[0])
	assert.Equal(t, thunderdome.SprintReviewItemInput{ItemKey: "AB-2", Title: strings.Repeat("é", 256)}, items[1])
	for _, item := range items {
		assert.NoError(t, item.Normalize())
	}
}
