package workitem

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSourceNumber(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{"ABC-12", "12"},
		{"acme/widgets#9", "9"},
		{"my-org/my-repo#123456789", "123456789"},
		{"acme/widgets#1234567890", ""},
		{"my-org/my-repo", ""},
		{"acme/widgets#", ""},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got := ""
			if match := sourceNumber.FindStringSubmatch(tt.key); match != nil {
				got = match[1]
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
