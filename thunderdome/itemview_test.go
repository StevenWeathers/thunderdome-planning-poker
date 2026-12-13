package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestItemViewInputNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   ItemViewInput
		want    ItemViewInput
		wantErr error
	}{
		{"tidies the name and drops empty filters",
			ItemViewInput{Name: "  My   open  bugs ", Filters: map[string]string{"typeId": " abc ", "label": ""}},
			ItemViewInput{Name: "My open bugs", Filters: map[string]string{"typeId": "abc"}}, nil},
		{"every filter of the list is known",
			ItemViewInput{Name: "all", Filters: map[string]string{"reporterId": "r", "parentId": "p", "flagged": "true"}},
			ItemViewInput{Name: "all", Filters: map[string]string{"reporterId": "r", "parentId": "p", "flagged": "true"}}, nil},
		{"no name", ItemViewInput{Name: "   ", Filters: map[string]string{"label": "x"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a name that is too long",
			ItemViewInput{Name: strings.Repeat("a", ItemViewNameMaxLength+1), Filters: map[string]string{"label": "x"}},
			ItemViewInput{}, ErrItemViewInvalid},
		{"a name at the limit",
			ItemViewInput{Name: strings.Repeat("é", ItemViewNameMaxLength), Filters: map[string]string{"label": "x"}},
			ItemViewInput{Name: strings.Repeat("é", ItemViewNameMaxLength), Filters: map[string]string{"label": "x"}}, nil},
		{"a filter that doesn't exist", ItemViewInput{Name: "a", Filters: map[string]string{"limit": "5"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a value that is too long",
			ItemViewInput{Name: "a", Filters: map[string]string{"search": strings.Repeat("a", ItemViewValueMaxLength+1)}},
			ItemViewInput{}, ErrItemViewInvalid},
		{"nothing filtered", ItemViewInput{Name: "a", Filters: map[string]string{"label": " "}}, ItemViewInput{}, ErrItemViewInvalid},
		{"no filters", ItemViewInput{Name: "a"}, ItemViewInput{}, ErrItemViewInvalid},
		{"a table with its sort, grouping and columns",
			ItemViewInput{Name: "t", Filters: map[string]string{"layout": "table", "sort": "points", "order": "desc", "groupBy": "status", "columns": "key,title,status"}},
			ItemViewInput{Name: "t", Filters: map[string]string{"layout": "table", "sort": "points", "order": "desc", "groupBy": "status", "columns": "key,title,status"}}, nil},
		{"a layout alone is a view", ItemViewInput{Name: "t", Filters: map[string]string{"layout": "table"}},
			ItemViewInput{Name: "t", Filters: map[string]string{"layout": "table"}}, nil},
		{"a layout that doesn't exist", ItemViewInput{Name: "t", Filters: map[string]string{"layout": "grid"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a sort that doesn't exist", ItemViewInput{Name: "t", Filters: map[string]string{"sort": "id; DROP"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"an order that doesn't exist", ItemViewInput{Name: "t", Filters: map[string]string{"order": "up"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a grouping that doesn't exist", ItemViewInput{Name: "t", Filters: map[string]string{"groupBy": "title"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a column that doesn't exist", ItemViewInput{Name: "t", Filters: map[string]string{"columns": "key,nope"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a custom field filter, sort, grouping and columns",
			ItemViewInput{Name: "t", Filters: map[string]string{"cf.0A1B2C3D-4E5F-4A6B-8C7D-9E0F1A2B3C4D": "High", "layout": "table", "sort": "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", "groupBy": "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", "columns": "key,cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"}},
			ItemViewInput{Name: "t", Filters: map[string]string{"cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d": "High", "layout": "table", "sort": "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", "groupBy": "cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", "columns": "key,cf.0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"}}, nil},
		{"a custom field that is no ID", ItemViewInput{Name: "t", Filters: map[string]string{"cf.nope": "x"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a custom field column that is no ID", ItemViewInput{Name: "t", Filters: map[string]string{"columns": "key,cf.nope"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a column twice", ItemViewInput{Name: "t", Filters: map[string]string{"columns": "key,key"}}, ItemViewInput{}, ErrItemViewInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			err := input.Normalize()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, input)
		})
	}
}
