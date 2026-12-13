package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestItemTemplateInputNormalize(t *testing.T) {
	many := make([]string, ItemTemplateMaxSubItems+1)
	for i := range many {
		many[i] = "step"
	}
	manyEntries := make([]string, ItemChecklistMaxPerItem+1)
	for i := range manyEntries {
		manyEntries[i] = "entry"
	}

	tests := []struct {
		name  string
		input ItemTemplateInput
		want  error
		check func(t *testing.T, i ItemTemplateInput)
	}{
		{"a name is enough", ItemTemplateInput{Name: "  Bug  "}, nil, func(t *testing.T, i ItemTemplateInput) {
			assert.Equal(t, "Bug", i.Name)
		}},
		{"no name", ItemTemplateInput{Name: "  "}, ErrItemTemplateInvalid, nil},
		{"a name that is too long", ItemTemplateInput{Name: strings.Repeat("a", ItemTemplateNameMaxLength+1)},
			ErrItemTemplateInvalid, nil},
		{"the space ending a prefix stays", ItemTemplateInput{Name: "a", TitlePrefix: "  Bug: "}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, "Bug: ", i.TitlePrefix) }},
		{"a prefix that is too long", ItemTemplateInput{Name: "a", TitlePrefix: strings.Repeat("a", 51)},
			ErrItemTemplateInvalid, nil},
		{"story points that are too long", ItemTemplateInput{Name: "a", StoryPoints: "123456789"},
			ErrItemTemplateInvalid, nil},
		{"labels are tidied", ItemTemplateInput{Name: "a", Labels: []string{" ui  work ", "UI work", ""}}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, []string{"ui work"}, i.Labels) }},
		{"too many labels", ItemTemplateInput{Name: "a", Labels: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}},
			ErrItemTemplateInvalid, nil},
		{"blank sub-items are dropped", ItemTemplateInput{Name: "a", SubItems: []string{" design ", "", "build"}}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, []string{"design", "build"}, i.SubItems) }},
		{"too many sub-items", ItemTemplateInput{Name: "a", SubItems: many}, ErrItemTemplateInvalid, nil},
		{"a sub-item title that is too long", ItemTemplateInput{Name: "a", SubItems: []string{strings.Repeat("a", 256)}},
			ErrItemTemplateInvalid, nil},
		{"blank checklist entries are dropped", ItemTemplateInput{Name: "a", Checklist: []string{" write ", "", "ship"}}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, []string{"write", "ship"}, i.Checklist) }},
		{"too many checklist entries", ItemTemplateInput{Name: "a", Checklist: manyEntries},
			ErrItemTemplateInvalid, nil},
		{"a checklist entry that is too long", ItemTemplateInput{Name: "a", Checklist: []string{strings.Repeat("a", 256)}},
			ErrItemTemplateInvalid, nil},
		{"a checklist entry of two lines", ItemTemplateInput{Name: "a", Checklist: []string{"one\ntwo"}},
			ErrItemTemplateInvalid, nil},
		{"a description that is too long", ItemTemplateInput{Name: "a", Description: strings.Repeat("a", ItemTemplateDescriptionMaxLength+1)},
			ErrItemTemplateInvalid, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			err := input.Normalize()
			assert.ErrorIs(t, err, tt.want)
			if err == nil {
				assert.NotNil(t, input.Labels)
				assert.NotNil(t, input.SubItems)
				assert.NotNil(t, input.Checklist)
				if tt.check != nil {
					tt.check(t, input)
				}
			}
		})
	}
}

func TestItemTemplateInputNormalizeForm(t *testing.T) {
	tests := []struct {
		name  string
		input ItemTemplateInput
		want  error
		check func(t *testing.T, i ItemTemplateInput)
	}{
		{"a template that isn't a form keeps no form values",
			ItemTemplateInput{Name: "a", FormIntro: "hello", FormFields: []string{"labels"}}, nil,
			func(t *testing.T, i ItemTemplateInput) {
				assert.Empty(t, i.FormIntro)
				assert.Equal(t, []string{}, i.FormFields)
			}},
		{"a form needs a type", ItemTemplateInput{Name: "a", IsForm: true}, ErrItemTemplateInvalid, nil},
		{"a field the form can't ask for",
			ItemTemplateInput{Name: "a", IsForm: true, TypeID: "t", FormFields: []string{"assignee"}},
			ErrItemTemplateInvalid, nil},
		{"an introduction that is too long",
			ItemTemplateInput{Name: "a", IsForm: true, TypeID: "t", FormIntro: strings.Repeat("a", ItemFormIntroMaxLength+1)},
			ErrItemTemplateInvalid, nil},
		{"the fields are ordered and kept once",
			ItemTemplateInput{Name: "a", IsForm: true, TypeID: "t", FormIntro: "  Tell us  ",
				FormFields: []string{"storyPoints", "description", "storyPoints"}}, nil,
			func(t *testing.T, i ItemTemplateInput) {
				assert.Equal(t, "Tell us", i.FormIntro)
				assert.Equal(t, []string{"description", "storyPoints"}, i.FormFields)
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			err := input.Normalize()
			assert.ErrorIs(t, err, tt.want)
			if err == nil && tt.check != nil {
				tt.check(t, input)
			}
		})
	}
}

func TestItemTemplateItemInput(t *testing.T) {
	form := ItemTemplate{ID: "tpl", ItemTemplateInput: ItemTemplateInput{
		Name: "Bug", TypeID: "type", PriorityID: "low", TitlePrefix: "Bug: ", Description: "<p>Steps</p>",
		Labels: []string{"bug"}, StoryPoints: "1", IsForm: true,
		FormFields: []string{ItemFormFieldDescription, ItemFormFieldPriority, ItemFormFieldLabels},
	}}
	submission := ItemFormSubmission{
		Title: "  Crash  ", Description: "<p>It broke</p>", PriorityID: "high", Labels: []string{"Bug", "ui"},
		StoryPoints: "13",
	}

	t.Run("what the form asks for is taken, the rest comes from the template", func(t *testing.T) {
		input, err := form.ItemInput(submission)
		assert.NoError(t, err)
		assert.Equal(t, "Bug: Crash", input.Title)
		assert.Equal(t, "type", input.TypeID)
		assert.Equal(t, "tpl", input.TemplateID)
		assert.Equal(t, "<p>It broke</p>", input.Description)
		assert.Equal(t, "high", input.PriorityID)
		assert.Equal(t, []string{"bug", "ui"}, input.Labels)
		// story points weren't asked for
		assert.Equal(t, "1", input.StoryPoints)
		assert.Empty(t, input.AssigneeIDs)
		assert.Empty(t, input.ReporterID)
	})

	t.Run("a form that asks for nothing ignores everything but the title", func(t *testing.T) {
		bare := form
		bare.FormFields = []string{}
		input, err := bare.ItemInput(submission)
		assert.NoError(t, err)
		assert.Equal(t, "<p>Steps</p>", input.Description)
		assert.Equal(t, "low", input.PriorityID)
		assert.Equal(t, []string{"bug"}, input.Labels)
	})

	t.Run("a priority left blank keeps the template's", func(t *testing.T) {
		blank := submission
		blank.PriorityID = ""
		input, err := form.ItemInput(blank)
		assert.NoError(t, err)
		assert.Equal(t, "low", input.PriorityID)
	})

	t.Run("a title is needed, whatever the prefix", func(t *testing.T) {
		_, err := form.ItemInput(ItemFormSubmission{Title: "  "})
		assert.ErrorIs(t, err, ErrItemInvalid)
	})

	t.Run("a description that is too long", func(t *testing.T) {
		_, err := form.ItemInput(ItemFormSubmission{Title: "a", Description: strings.Repeat("a", ItemTemplateDescriptionMaxLength+1)})
		assert.ErrorIs(t, err, ErrItemInvalid)
	})
}
