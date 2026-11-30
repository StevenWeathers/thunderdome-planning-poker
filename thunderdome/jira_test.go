package thunderdome

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJiraInstanceJSONNeverHasTheToken(t *testing.T) {
	instance := JiraInstance{ID: "one", Host: "https://example.atlassian.net", AccessToken: "secret-token"}

	tests := []struct {
		name  string
		value any
	}{
		{name: "a value", value: instance},
		{name: "a pointer", value: &instance},
		{name: "a list", value: []JiraInstance{instance}},
		{name: "inside a response", value: map[string]any{"data": instance}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.value)

			require.NoError(t, err)
			assert.NotContains(t, string(encoded), "secret-token")
			assert.Contains(t, string(encoded), `"access_token":""`)
			assert.Contains(t, string(encoded), `"host":"https://example.atlassian.net"`)
		})
	}
	assert.Equal(t, "secret-token", instance.AccessToken, "the value in use keeps it")
}
