package thunderdome

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeItemLookup(t *testing.T) {
	tests := []struct {
		name    string
		entry   ItemLookup
		key     string
		wantErr bool
	}{
		{"words are hyphenated", ItemLookup{Name: "  In   Progress "}, "in-progress", false},
		{"underscores match the global names", ItemLookup{Name: "sub_task"}, "sub-task", false},
		{"any language", ItemLookup{Name: "Готово 2", Color: "red"}, "готово-2", false},
		{"empty", ItemLookup{Name: "  "}, "", true},
		{"only separators", ItemLookup{Name: "__"}, "", true},
		{"too long", ItemLookup{Name: strings.Repeat("a", ItemLookupNameMaxLength+1)}, "", true},
		{"unknown color", ItemLookup{Name: "a", Color: "brown"}, "", true},
		{"unknown category", ItemLookup{Name: "a", Category: "blocked"}, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NormalizeItemLookup(&tt.entry)
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrItemLookupInvalid)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.key, tt.entry.Key)
		})
	}
}

func TestItemInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input ItemInput
		want  error
	}{
		{"valid", ItemInput{Title: " a ", StartDate: "2026-01-02", EndDate: "2026-01-02",
			ExternalReferenceLink: "https://example.com/1"}, nil},
		{"no title", ItemInput{Title: " "}, ErrItemInvalid},
		{"long title", ItemInput{Title: strings.Repeat("a", ItemTitleMaxLength+1)}, ErrItemInvalid},
		{"long points", ItemInput{Title: "a", StoryPoints: "123456789"}, ErrItemInvalid},
		{"bad date", ItemInput{Title: "a", StartDate: "tomorrow"}, ErrItemDatesInvalid},
		{"ends before starting", ItemInput{Title: "a", StartDate: "2026-01-02", EndDate: "2026-01-01"},
			ErrItemDatesInvalid},
		{"script link", ItemInput{Title: "a", ExternalReferenceLink: "javascript:alert(1)"}, ErrItemLinkInvalid},
		{"relative link", ItemInput{Title: "a", ExternalReferenceLink: "/path"}, ErrItemLinkInvalid},
		{"estimate", ItemInput{Title: "a", OriginalEstimateHours: 1.5}, nil},
		{"estimate at the limit", ItemInput{Title: "a", OriginalEstimateHours: ItemOriginalEstimateMaxHours}, nil},
		{"negative estimate", ItemInput{Title: "a", OriginalEstimateHours: -1}, ErrItemInvalid},
		{"estimate too large", ItemInput{Title: "a", OriginalEstimateHours: ItemOriginalEstimateMaxHours + 1}, ErrItemInvalid},
		{"estimate not a number", ItemInput{Title: "a", OriginalEstimateHours: math.NaN()}, ErrItemInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.input.Normalize(), tt.want)
		})
	}

	t.Run("estimate is rounded to hundredths", func(t *testing.T) {
		input := ItemInput{Title: "a", OriginalEstimateHours: 1.256}
		assert.NoError(t, input.Normalize())
		assert.InDelta(t, 1.26, input.OriginalEstimateHours, 0.0001)
	})

	t.Run("assignees are unique", func(t *testing.T) {
		input := ItemInput{Title: "a", AssigneeIDs: []string{"b", "a", "b"}}
		assert.NoError(t, input.Normalize())
		assert.Equal(t, []string{"a", "b"}, input.AssigneeIDs)
	})
}

func TestNormalizeItemLabels(t *testing.T) {
	many := make([]string, ItemMaxLabels+1)
	for i := range many {
		many[i] = strings.Repeat("a", i+1)
	}

	tests := []struct {
		name   string
		labels []string
		want   []string
		err    error
	}{
		{"none", nil, []string{}, nil},
		{"tidied, in the order given", []string{"  Tech   debt ", "api"}, []string{"Tech debt", "api"}, nil},
		{"blank and repeated ones dropped", []string{"API", " ", "api", "Api"}, []string{"API"}, nil},
		{"too long", []string{strings.Repeat("a", ItemLabelMaxLength+1)}, nil, ErrItemLabelInvalid},
		{"too many", many, nil, ErrItemLabelInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeItemLabels(tt.labels)
			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProjectLabelInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input ProjectLabelInput
		want  ProjectLabelInput
		err   error
	}{
		{"tidied", ProjectLabelInput{Name: "  Tech   debt ", Color: " red "}, ProjectLabelInput{Name: "Tech debt", Color: "red"}, nil},
		{"default color", ProjectLabelInput{Name: "bug"}, ProjectLabelInput{Name: "bug", Color: "gray"}, nil},
		{"any language", ProjectLabelInput{Name: "Ошибка", Color: "pink"}, ProjectLabelInput{Name: "Ошибка", Color: "pink"}, nil},
		{"empty", ProjectLabelInput{Name: "  "}, ProjectLabelInput{}, ErrProjectLabelInvalid},
		{"too long", ProjectLabelInput{Name: strings.Repeat("a", ItemLabelMaxLength+1)}, ProjectLabelInput{}, ErrProjectLabelInvalid},
		{"unknown color", ProjectLabelInput{Name: "a", Color: "brown"}, ProjectLabelInput{}, ErrProjectLabelInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.input)
		})
	}
}

func TestStatusNameNotDelivered(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"Canceled", true},
		{"Cancelled", true},
		{"Won't Do", true},
		{"Won’t Do", true},
		{"wont-do", true},
		{"Duplicate", true},
		{"Closed (not planned)", true},
		{"Closed (duplicate)", true},
		{"Rejected", true},
		{"Removed", true},
		{"Done", false},
		{"Closed", false},
		{"Released", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, StatusNameNotDelivered(tt.name))
		})
	}
}

func TestNormalizeItemLookupNotDelivered(t *testing.T) {
	tests := []struct {
		category string
		want     bool
	}{
		{ItemCategoryDone, true},
		{ItemCategoryInProgress, false},
		{ItemCategoryToDo, false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.category, func(t *testing.T) {
			entry := ItemLookup{Name: "a", Category: tt.category, NotDelivered: true}
			assert.NoError(t, NormalizeItemLookup(&entry))
			assert.Equal(t, tt.want, entry.NotDelivered)
		})
	}
}
