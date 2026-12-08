package email

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Test for removeAccents function
func TestRemoveAccents(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		err      bool
	}{
		// Test 1: String without accents
		{
			input:    "hello",
			expected: "hello",
			err:      false,
		},
		// Test 2: String with accents (common case)
		{
			input:    "héllo",
			expected: "hello",
			err:      false,
		},
		// Test 3: String with multiple accents
		{
			input:    "façade",
			expected: "facade",
			err:      false,
		},
		// Test 4: String with combined accented characters
		{
			input:    "café",
			expected: "cafe",
			err:      false,
		},
		// Test 5: Empty string
		{
			input:    "",
			expected: "",
			err:      false,
		},
		// Test 6: String with only non-accented characters
		{
			input:    "hello world!",
			expected: "hello world!",
			err:      false,
		},
		// Test 7: String with special characters (no accents)
		{
			input:    "123!@#$",
			expected: "123!@#$",
			err:      false,
		},
		// Test 8: String with a mix of accented and non-accented characters
		{
			input:    "niño, jalapeño",
			expected: "nino, jalapeno",
			err:      false,
		},
		// Test 9: Handling an invalid byte sequence
		{
			// Input with an invalid byte sequence (0x80 is not valid UTF-8)
			input:    string([]byte{0x80}),
			expected: "�",   // The replacement character that Go uses for invalid UTF-8 sequences
			err:      false, // No error is expected, just replacement
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			output, err := removeAccents(test.input)

			// Check if we expect an error
			if test.err && err == nil {
				t.Errorf("expected error, but got nil")
			}

			// Check if we don't expect an error
			if !test.err && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			// Check the output
			if output != test.expected {
				t.Errorf("expected %v, got %v", test.expected, output)
			}
		})
	}
}

func TestSanitizeEmailName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "leaves safe characters intact",
			input:    "Mary-Jane O'Neil",
			expected: "Mary-Jane O'Neil",
		},
		{
			name:     "removes accents and email punctuation",
			input:    "Jöhn, Dáe <john@example.com>",
			expected: "John Dae",
		},
		{
			name:     "strips control characters and collapses whitespace",
			input:    "Jane\r\n\tDoe",
			expected: "Jane Doe",
		},
		{
			name:     "removes address delimiters from email-like display name",
			input:    "test@test.com <test@test.com>",
			expected: "test",
		},
		{
			name:     "keeps display name before bracketed email",
			input:    "Jane Doe <jane@example.com>",
			expected: "Jane Doe",
		},
		{
			name:     "trims empty result",
			input:    "<>\r\n",
			expected: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output, err := sanitizeEmailName(test.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if output != test.expected {
				t.Fatalf("expected %q, got %q", test.expected, output)
			}
		})
	}
}

func TestFormatRetroItemWithTags(t *testing.T) {
	got := formatRetroItemWithTags(&thunderdome.RetroItem{Content: "Slow builds", Tags: []string{"Blocked", "<img src=x>"}})
	want := "- Slow builds [Blocked] [&lt;img src=x&gt;]\n"
	if got != want {
		t.Errorf("formatRetroItemWithTags() = %q, want %q", got, want)
	}
}

func TestFormatRetroActionWithAssignee(t *testing.T) {
	tests := []struct {
		name   string
		action *thunderdome.RetroAction
		want   string
	}{
		{"just the content", &thunderdome.RetroAction{Content: "fix deploys"}, "- fix deploys\n"},
		{
			"with assignees",
			&thunderdome.RetroAction{Content: "fix deploys", Assignees: []*thunderdome.User{{Name: "Ada"}}},
			"- [Ada] fix deploys\n",
		},
		{
			"with a due date",
			&thunderdome.RetroAction{Content: "fix deploys", DueDate: "2027-03-01"},
			"- fix deploys (due 2027-03-01)\n",
		},
		{
			"with a due date and the group it came from",
			&thunderdome.RetroAction{Content: "fix deploys", DueDate: "2027-03-01", GroupName: "Slow <b>CI</b>"},
			"- fix deploys (due 2027-03-01, from group Slow &lt;b&gt;CI&lt;/b&gt;)\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, formatRetroActionWithAssignee(tt.action))
		})
	}
}
