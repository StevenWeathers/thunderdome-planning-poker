package gitlab

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMarkdown(t *testing.T) {
	done, open := true, false
	got := markdown([]thunderdome.PageSection{
		{Heading: "Went *well*", Items: []thunderdome.PageItem{
			{Text: "Shipped <script>alert(1)</script> [link](http://x)", Tags: []string{"team"}},
			{Text: "first line\nsecond line"},
			{Text: "- not a nested list"},
			{Text: "1. not numbered"},
		}},
		{Heading: "Action items", Items: []thunderdome.PageItem{
			{Text: "Fix CI", Done: &done, Assignees: []string{"Ann", "Bob"}},
			{Text: "Write docs", Done: &open},
		}},
		{Heading: "Empty"},
	})

	assert.Equal(t, "## Went \\*well\\*\n\n"+
		"- Shipped \\<script\\>alert(1)\\</script\\> \\[link\\](http://x) _\\[team\\]_\n"+
		"- first line  \n  second line\n"+
		"- \\- not a nested list\n"+
		"- 1\\. not numbered\n\n"+
		"## Action items\n\n"+
		"- [x] Fix CI — Ann, Bob\n"+
		"- [ ] Write docs\n\n"+
		"## Empty\n\n", got)
}

func TestSpaces(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "30", r.URL.Query().Get("min_access_level"))
			assert.Equal(t, "retro", r.URL.Query().Get("search"))
			assert.Equal(t, "Bearer secret-token", r.Header.Get("Authorization"))
			reply(`[{"path_with_namespace":"team/app"}]`)(w, r)
		},
		"/api/v4/projects/team%2Fapp": reply(`{"path_with_namespace":"team/app"}`),
	})

	spaces, err := c.Spaces(t.Context(), "retro")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "team/app", Name: "team/app"}}, spaces)

	spaces, err = c.Spaces(t.Context(), "team/app")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "team/app", Name: "team/app"}}, spaces)

	spaces, err = c.Spaces(t.Context(), "team/missing")
	require.NoError(t, err)
	assert.Empty(t, spaces)
}

func TestPages(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects/team%2Fapp/wikis": reply(`[{"slug":"retros","title":"Retros"},{"slug":"home","title":"Home"}]`),
	})

	pages, err := c.Pages(t.Context(), "team/app", "")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.PageParent{{ID: "home", Title: "Home"}, {ID: "retros", Title: "Retros"}}, pages)

	pages, err = c.Pages(t.Context(), "team/app", "RETR")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.PageParent{{ID: "retros", Title: "Retros"}}, pages)

	pages, err = c.Pages(t.Context(), "team/nowiki", "")
	require.NoError(t, err)
	assert.Empty(t, pages)

	_, err = c.Pages(t.Context(), "../etc", "")
	assert.ErrorIs(t, err, thunderdome.ErrPageInvalid)
}

func TestCreatePage(t *testing.T) {
	var sent map[string]string
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/v4/projects/team%2Fapp/wikis": func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"slug":"retros/Sprint-1","title":"retros/Sprint 1","format":"markdown"}`))
		},
		"/api/v4/projects/team%2Ftaken/wikis": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Duplicate page: A page with that title already exists"}`))
		},
	})
	sections := []thunderdome.PageSection{{Heading: "Went well", Items: []thunderdome.PageItem{{Text: "CI"}}}}

	t.Run("under a parent", func(t *testing.T) {
		made, err := c.CreatePage(t.Context(), thunderdome.NewPage{
			SpaceKey: "team/app", ParentID: "retros", Title: "Sprint/1", Sections: sections,
		})
		require.NoError(t, err)
		assert.Equal(t, "retros/Sprint-1", sent["title"])
		assert.Equal(t, "markdown", sent["format"])
		assert.Equal(t, "## Went well\n\n- CI\n\n", sent["content"])
		assert.Equal(t, thunderdome.PublishedPage{
			ID: "retros/Sprint-1", Title: "retros/Sprint 1", URL: c.web + "/team/app/-/wikis/retros/Sprint-1",
		}, made)
	})

	t.Run("at the top", func(t *testing.T) {
		_, err := c.CreatePage(t.Context(), thunderdome.NewPage{SpaceKey: "team/app", Title: "Sprint 2", Sections: sections})
		require.NoError(t, err)
		assert.Equal(t, "Sprint 2", sent["title"])
	})

	t.Run("refused with GitLab's words", func(t *testing.T) {
		_, err := c.CreatePage(t.Context(), thunderdome.NewPage{SpaceKey: "team/taken", Title: "Sprint 2"})
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, err, &refused)
		assert.Contains(t, refused.Message, "already exists")
	})

	t.Run("invalid", func(t *testing.T) {
		for _, page := range []thunderdome.NewPage{
			{SpaceKey: "../x/y", Title: "t"},
			{SpaceKey: "team/app", ParentID: "a/../b", Title: "t"},
		} {
			_, err := c.CreatePage(t.Context(), page)
			assert.ErrorIs(t, err, thunderdome.ErrPageInvalid)
		}
	})
}
