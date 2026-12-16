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
			require.Len(t, fields, 2)
			assert.Equal(t, thunderdome.EstimateField{ID: "weight", Name: "Weight", Recommended: true}, fields[0])
		}
	})

	t.Run("offers only the label where the issue has no weight", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: reply(`{"iid":7}`)})
		fields, err := c.EstimateFields(ctx, linked)
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.EstimateField{{ID: "label", Name: "Label (points:5)"}}, fields)
	})

	t.Run("offers the label after the weight, which alone is recommended", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: reply(`{"iid":7,"weight":null}`)})
		fields, err := c.EstimateFields(ctx, linked)
		require.NoError(t, err)
		require.Len(t, fields, 2)
		assert.Equal(t, "weight", fields[0].ID)
		assert.True(t, fields[0].Recommended)
		assert.Equal(t, "label", fields[1].ID)
		assert.False(t, fields[1].Recommended)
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

func TestSetEstimateLabel(t *testing.T) {
	ctx := context.Background()

	// issue answers as an issue with labels does, remembering what is put to it
	issue := func(labels string, answer string, put *string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPut {
				raw, _ := io.ReadAll(r.Body)
				*put = string(raw)
				_, _ = w.Write([]byte(answer))
				return
			}
			_, _ = w.Write([]byte(`{"iid":7,"labels":` + labels + `}`))
		}
	}

	t.Run("adds the label of the points", func(t *testing.T) {
		var put string
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: issue(`["bug"]`, `{"labels":["bug","points:5"]}`, &put)})
		require.NoError(t, c.SetEstimate(ctx, linked, "label", "5"))
		assert.JSONEq(t, `{"add_labels":"points:5"}`, put)
	})

	t.Run("takes off the label of other points, and keeps other labels", func(t *testing.T) {
		var put string
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: issue(`["bug","points:3","Points:8"]`,
			`{"labels":["bug","points:5"]}`, &put)})
		require.NoError(t, c.SetEstimate(ctx, linked, "label", "5"))
		assert.JSONEq(t, `{"add_labels":"points:5","remove_labels":"points:3,Points:8"}`, put)
	})

	t.Run("holds what a weight can't", func(t *testing.T) {
		tests := map[string]string{"1/2": "points:0.5", "2.50": "points:2.5", " 13 ": "points:13", "xl": "points:XL", "M": "points:M"}
		for value, label := range tests {
			var put string
			c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: issue(`[]`, `{"labels":["`+label+`"]}`, &put)})
			require.NoError(t, c.SetEstimate(ctx, linked, "label", value), value)
			assert.JSONEq(t, `{"add_labels":"`+label+`"}`, put, value)
		}
	})

	t.Run("doesn't send what a label can't be", func(t *testing.T) {
		var put string
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: issue(`[]`, `{}`, &put)})
		for _, value := range []string{"?", "coffee", "", "-1", "NaN", "Inf", "5,6", "5\nx", "2000000"} {
			assert.ErrorIs(t, c.SetEstimate(ctx, linked, "label", value), thunderdome.ErrEstimateValueUnsupported, value)
		}
		assert.Empty(t, put)
	})

	t.Run("refuses a label GitLab didn't add", func(t *testing.T) {
		var put string
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: issue(`[]`, `{"labels":[]}`, &put)})
		var refused *thunderdome.WriteRefusedError
		assert.ErrorAs(t, c.SetEstimate(ctx, linked, "label", "5"), &refused)
	})

	t.Run("says why GitLab turned the change down", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"labels":[]}`))
				return
			}
			http.Error(w, `{"message":"403 Forbidden"}`, http.StatusForbidden)
		}})
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, c.SetEstimate(ctx, linked, "label", "5"), &refused)
		assert.NotEmpty(t, refused.Message)
	})
}
