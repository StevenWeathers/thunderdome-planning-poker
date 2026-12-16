package github

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const issueRoute = "/api/v3/repos/acme/widgets/issues/7"

var linked = thunderdome.ExternalRef{
	Provider: thunderdome.ProviderGitHub, ExternalID: "9001", ExternalKey: "acme/widgets#7", ContainerKey: "acme/widgets",
}

func TestEstimateFields(t *testing.T) {
	ctx := context.Background()

	t.Run("offers a label and a comment, neither recommended", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{issueRoute: reply(`{"number":7}`)})
		fields, err := c.EstimateFields(ctx, linked)
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.EstimateField{
			{ID: "label", Name: "Label (points:5)"}, {ID: "comment", Name: "Comment"},
		}, fields)
	})

	t.Run("refuses an issue it can't see", func(t *testing.T) {
		c, _ := serve(t, nil)
		_, err := c.EstimateFields(ctx, linked)
		var refused *thunderdome.WriteRefusedError
		assert.ErrorAs(t, err, &refused)
	})

	t.Run("refuses keys that aren't an issue of a repository", func(t *testing.T) {
		c, _ := serve(t, nil)
		for _, key := range []string{"", "7", "acme#7", "../x/y#7", "acme/widgets#x"} {
			_, err := c.EstimateFields(ctx, thunderdome.ExternalRef{ExternalKey: key})
			var refused *thunderdome.WriteRefusedError
			assert.ErrorAs(t, err, &refused, key)
		}
	})
}

func TestSetEstimateLabel(t *testing.T) {
	ctx := context.Background()

	t.Run("adds the label and takes off the one of the points before", func(t *testing.T) {
		var added, auth string
		var removed []string
		c, _ := serve(t, map[string]http.HandlerFunc{
			issueRoute: reply(`{"number":7,"labels":[{"name":"bug"},{"name":"points:3"},{"name":"Points:8"}]}`),
			issueRoute + "/labels": func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				added, auth = string(raw), r.Header.Get("Authorization")
				reply(`[{"name":"bug"},{"name":"points:5"}]`)(w, r)
			},
			issueRoute + "/labels/{name}": func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				removed = append(removed, r.PathValue("name"))
				reply(`[]`)(w, r)
			},
		})
		require.NoError(t, c.SetEstimate(ctx, linked, "label", "5"))
		assert.JSONEq(t, `{"labels":["points:5"]}`, added)
		assert.Equal(t, "Bearer secret-token", auth)
		assert.ElementsMatch(t, []string{"points:3", "Points:8"}, removed)
	})

	t.Run("keeps a half and a size as text", func(t *testing.T) {
		for value, label := range map[string]string{"1/2": "points:0.5", "0.5": "points:0.5", "xl": "points:XL", " 13 ": "points:13"} {
			var added string
			c, _ := serve(t, map[string]http.HandlerFunc{
				issueRoute: reply(`{"number":7,"labels":[]}`),
				issueRoute + "/labels": func(w http.ResponseWriter, r *http.Request) {
					raw, _ := io.ReadAll(r.Body)
					added = string(raw)
					reply(`[{"name":"`+label+`"}]`)(w, r)
				},
			})
			require.NoError(t, c.SetEstimate(ctx, linked, "label", value), value)
			assert.JSONEq(t, `{"labels":["`+label+`"]}`, added)
		}
	})

	t.Run("says when GitHub left the label off", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{
			issueRoute:             reply(`{"number":7,"labels":[]}`),
			issueRoute + "/labels": reply(`[]`),
		})
		var refused *thunderdome.WriteRefusedError
		assert.ErrorAs(t, c.SetEstimate(ctx, linked, "label", "5"), &refused)
	})

	t.Run("explains a token that can't edit", func(t *testing.T) {
		c, _ := serve(t, map[string]http.HandlerFunc{
			issueRoute: reply(`{"number":7,"labels":[]}`),
			issueRoute + "/labels": func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, `{"message":"Resource not accessible by personal access token"}`, http.StatusForbidden)
			},
		})
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, c.SetEstimate(ctx, linked, "label", "5"), &refused)
		assert.Contains(t, refused.Message, "can't edit")
	})
}

func TestSetEstimateComment(t *testing.T) {
	ctx := context.Background()
	const comments = issueRoute + "/comments"

	t.Run("adds a comment the first time", func(t *testing.T) {
		var body string
		c, _ := serve(t, map[string]http.HandlerFunc{
			"/api/v3/user": reply(`{"id":1,"login":"me"}`),
			comments: func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					reply(`[{"id":1,"body":"hello","user":{"login":"me"}}]`)(w, r)
					return
				}
				raw, _ := io.ReadAll(r.Body)
				body = string(raw)
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{}`))
			},
		})
		require.NoError(t, c.SetEstimate(ctx, linked, "comment", "5"))
		assert.Contains(t, body, "**5**")
		assert.Contains(t, body, "thunderdome-estimate")
	})

	t.Run("changes its own comment of the last estimate", func(t *testing.T) {
		var patched, method string
		c, _ := serve(t, map[string]http.HandlerFunc{
			"/api/v3/user": reply(`{"id":1,"login":"Me"}`),
			comments: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					method = r.Method
				}
				reply(`[{"id":4,"body":"x `+commentMarker+`","user":{"login":"other"}},
					{"id":5,"body":"old `+commentMarker+`","user":{"login":"me"}}]`)(w, r)
			},
			"/api/v3/repos/acme/widgets/issues/comments/5": func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				patched = r.Method + string(raw)
				reply(`{}`)(w, r)
			},
		})
		require.NoError(t, c.SetEstimate(ctx, linked, "comment", "8"))
		assert.Empty(t, method, "no comment is added")
		assert.Contains(t, patched, "PATCH")
		assert.Contains(t, patched, "**8**")
	})
}

func TestSetEstimateRefuses(t *testing.T) {
	ctx := context.Background()
	c, _ := serve(t, nil)

	for _, value := range []string{"", "?", "☕", "-1", "abc", "NaN", "Inf", "5\n[x](http://evil)"} {
		assert.ErrorIs(t, c.SetEstimate(ctx, linked, "label", value), thunderdome.ErrEstimateValueUnsupported, value)
	}
	var refused *thunderdome.WriteRefusedError
	assert.ErrorAs(t, c.SetEstimate(ctx, linked, "projects", "5"), &refused, "a field it doesn't have")
	assert.ErrorAs(t, c.SetEstimate(ctx, thunderdome.ExternalRef{ExternalKey: "nope"}, "label", "5"), &refused)
}
