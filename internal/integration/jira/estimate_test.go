package jira_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestEstimates(t *testing.T) {
	const editMeta = `{"fields":{
		"summary":{"name":"Summary","schema":{"type":"string"}},
		"customfield_3":{"name":"Budget","schema":{"type":"number"}},
		"customfield_2":{"name":"Story Points","schema":{"type":"number"}},
		"timeoriginalestimate":{"name":"Original estimate","schema":{"type":"number"}}}}`
	versions := map[string]string{"cloud": "3", "data center": "2"}

	for name, provider := range providers {
		t.Run(name, func(t *testing.T) {
			var requests []string
			status, answer := http.StatusNoContent, ""
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				requests = append(requests, r.Method+" "+r.URL.Path+" "+string(body))
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet {
					_, _ = w.Write([]byte(editMeta))
					return
				}
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(answer))
			}))
			defer server.Close()

			client, err := provider.Open(thunderdome.Connection{APIURL: server.URL, Account: "a@example.com"},
				integration.StaticToken("token"), httpx.New(httpx.Options{}))
			require.NoError(t, err)
			writer, ok := client.(integration.EstimateWriter)
			require.True(t, ok)
			ctx := context.Background()
			path := "/rest/api/" + versions[name] + "/issue/10001"

			fields, err := writer.EstimateFields(ctx, ref("10001"))
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.EstimateField{
				{ID: "customfield_2", Name: "Story Points", Recommended: true}, {ID: "customfield_3", Name: "Budget"},
			}, fields)
			assert.Equal(t, "GET "+path+"/editmeta ", requests[0])

			require.NoError(t, writer.SetEstimate(ctx, ref("10001"), "customfield_2", "13"))
			assert.Contains(t, requests[1], "PUT "+path+" ")
			assert.Contains(t, requests[1], `"customfield_2":13`)

			status, answer = http.StatusForbidden, `{"errorMessages":["You can't edit this issue."]}`
			var refused *thunderdome.WriteRefusedError
			require.ErrorAs(t, writer.SetEstimate(ctx, ref("10001"), "customfield_2", "1"), &refused)
			assert.Equal(t, "You can't edit this issue.", refused.Message)

			answer = "internal-only-content"
			require.ErrorAs(t, writer.SetEstimate(ctx, ref("10001"), "customfield_2", "1"), &refused)
			assert.Empty(t, refused.Message)

			status = http.StatusTooManyRequests
			var limited *thunderdome.RateLimitedError
			require.ErrorAs(t, writer.SetEstimate(ctx, ref("10001"), "customfield_2", "1"), &limited)
			assert.Equal(t, time.Minute, limited.After)

			status = http.StatusUnauthorized
			assert.ErrorIs(t, writer.SetEstimate(ctx, ref("10001"), "customfield_2", "1"), thunderdome.ErrConnectionUnauthorized)

			// nothing but an issue id and a custom field is ever written to
			sent := len(requests)
			assert.Error(t, writer.SetEstimate(ctx, ref("../project/ABC"), "customfield_2", "1"))
			assert.Error(t, writer.SetEstimate(ctx, ref("10001"), "summary", "1"))
			for _, value := range []string{"XL", "-1", "NaN", "Inf"} {
				assert.ErrorIs(t, writer.SetEstimate(ctx, ref("10001"), "customfield_2", value), thunderdome.ErrEstimateValueUnsupported)
			}
			assert.Len(t, requests, sent)
		})
	}
}

// ref is the issue with an ID, as a story from the tool is linked
func ref(id string) thunderdome.ExternalRef { return thunderdome.ExternalRef{ExternalID: id} }
