package gitlab

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const issueRoute = "/api/v4/projects/group%2Fproject/issues/7"

var linked = thunderdome.ExternalRef{
	Provider: thunderdome.ProviderGitLab, ExternalID: "9001", ExternalKey: "group/project#7", ContainerKey: "group/project",
}

func TestEstimateFields(t *testing.T) {
	ctx := context.Background()

	t.Run("offers the weight of an issue that has one, weighed or not", func(t *testing.T) {
		for _, body := range []string{`{"iid":7,"weight":null}`, `{"iid":7,"weight":3}`} {
			c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: reply(body)})
			fields, err := c.EstimateFields(ctx, linked)
			require.NoError(t, err)
			assert.Equal(t, []thunderdome.EstimateField{{ID: "weight", Name: "Weight", Recommended: true}}, fields)
		}
	})

	t.Run("refuses an issue that has no weight, with the reason", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: reply(`{"iid":7}`)})
		_, err := c.EstimateFields(ctx, linked)
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, err, &refused)
		assert.NotEmpty(t, refused.Message)
	})

	t.Run("refuses an issue it can't see", func(t *testing.T) {
		c, _ := serve(t, nil)
		_, err := c.EstimateFields(ctx, linked)
		var refused *thunderdome.WriteRefusedError
		assert.ErrorAs(t, err, &refused)
	})

	t.Run("refuses keys that aren't an issue of a project", func(t *testing.T) {
		c, _ := serve(t, nil)
		for _, key := range []string{"", "7", "group#7", "../x/y#7", "group/project#x"} {
			_, err := c.EstimateFields(ctx, thunderdome.ExternalRef{ExternalKey: key})
			var refused *thunderdome.WriteRefusedError
			assert.ErrorAs(t, err, &refused, key)
		}
	})
}

func TestSetEstimate(t *testing.T) {
	ctx := context.Background()

	t.Run("sets the weight with the token of the person", func(t *testing.T) {
		var method, body, auth string
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			method, body, auth = r.Method, string(raw), r.Header.Get("Authorization")
			_, _ = w.Write([]byte(`{"iid":7,"weight":5}`))
		}})
		require.NoError(t, c.SetEstimate(ctx, linked, "weight", "5"))
		assert.Equal(t, http.MethodPut, method)
		assert.JSONEq(t, `{"weight":5}`, body)
		assert.Equal(t, "Bearer secret-token", auth)
	})

	t.Run("sends whole numbers written with a fraction part of zero", func(t *testing.T) {
		var body string
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			body = string(raw)
			_, _ = w.Write([]byte(`{"weight":8}`))
		}})
		require.NoError(t, c.SetEstimate(ctx, linked, "weight", " 8.0 "))
		assert.JSONEq(t, `{"weight":8}`, body)
	})

	t.Run("doesn't send what a weight can't be", func(t *testing.T) {
		called := false
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: func(http.ResponseWriter, *http.Request) { called = true }})
		for _, value := range []string{"1/2", "0.5", "2.5", "XL", "?", "", "-1", "NaN", "Inf", "3000000000"} {
			assert.ErrorIs(t, c.SetEstimate(ctx, linked, "weight", value), thunderdome.ErrEstimateValueUnsupported, value)
		}
		assert.False(t, called)
	})

	t.Run("refuses a weight GitLab didn't keep", func(t *testing.T) {
		for _, answer := range []string{`{"iid":7}`, `{"iid":7,"weight":null}`, `{"iid":7,"weight":2}`} {
			c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: reply(answer)})
			var refused *thunderdome.WriteRefusedError
			assert.ErrorAs(t, c.SetEstimate(ctx, linked, "weight", "5"), &refused, answer)
		}
	})

	t.Run("says why GitLab turned the change down", func(t *testing.T) {
		tests := []struct {
			status  int
			message bool
		}{{http.StatusForbidden, true}, {http.StatusNotFound, true}, {http.StatusUnprocessableEntity, false}}
		for _, tt := range tests {
			c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, `{"message":"no"}`, tt.status)
			}})
			var refused *thunderdome.WriteRefusedError
			require.ErrorAs(t, c.SetEstimate(ctx, linked, "weight", "5"), &refused, tt.status)
			assert.Equal(t, tt.message, refused.Message != "", tt.status)
		}
	})

	t.Run("passes on a rejected token, a rate limit and a failure to try again", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"401 Unauthorized"}`, http.StatusUnauthorized)
		}})
		assert.ErrorIs(t, c.SetEstimate(ctx, linked, "weight", "5"), thunderdome.ErrConnectionUnauthorized)

		c, _ = serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "90")
			http.Error(w, "", http.StatusTooManyRequests)
		}})
		var limited *thunderdome.RateLimitedError
		require.ErrorAs(t, c.SetEstimate(ctx, linked, "weight", "5"), &limited)
		assert.Equal(t, "1m30s", limited.After.String())

		c, _ = serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "", http.StatusBadGateway)
		}})
		err := c.SetEstimate(ctx, linked, "weight", "5")
		require.Error(t, err)
		var refused *thunderdome.WriteRefusedError
		assert.NotErrorAs(t, err, &refused)
	})

	t.Run("writes nowhere but the weight of an issue of a project", func(t *testing.T) {
		c, _ := serve(t, nil)
		assert.Error(t, c.SetEstimate(ctx, linked, "title", "5"))
		assert.Error(t, c.SetEstimate(ctx, thunderdome.ExternalRef{ExternalKey: "../x/y#1"}, "weight", "5"))
	})
}
