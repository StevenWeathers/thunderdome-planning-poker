package asana

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testProject = "1200000000000001"

// serve starts an Asana that answers each path with what is given for it
func serve(t *testing.T, answers map[string]http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/files/") {
			assert.Equal(t, "Bearer secret", r.Header.Get("Authorization"), r.URL.Path)
		} else {
			assert.Empty(t, r.Header.Get("Authorization"), "the token goes only to the API")
		}
		assert.Empty(t, r.URL.Query().Get("access_token"), "the token is never part of an address")
		if answer, ok := answers[r.URL.Path]; ok {
			answer(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/stories") {
			_, _ = w.Write([]byte(`{"data": []}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	opened, err := Provider{APIURL: server.URL + "/api/1.0", RateWait: time.Millisecond}.Open(
		thunderdome.Connection{BaseURL: "https://app.asana.com"}, integration.StaticToken("secret"), server.Client())
	require.NoError(t, err)

	return opened.(*client), server
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestOpenOnlyForAsana(t *testing.T) {
	_, err := Provider{}.Open(thunderdome.Connection{BaseURL: "https://app.asana.com"}, integration.StaticToken("t"),
		http.DefaultClient)
	require.NoError(t, err)

	for _, address := range []string{"https://example.com", "http://app.asana.com", "https://app.asana.com/x", "https://asana.com"} {
		_, err := Provider{}.Open(thunderdome.Connection{BaseURL: address}, integration.StaticToken("t"), http.DefaultClient)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionAddressInvalid, address)
	}
}

func TestTokenForms(t *testing.T) {
	for token, taken := range map[string]bool{
		"2/1200000000000001/1200000000000002:0a1b2c3d": true, "1/12345:abcdef": true, "": false, `a", b="c`: false,
		"two words": false, "line\nbreak": false, `back\slash`: false,
	} {
		c := &client{credentials: integration.StaticToken(token)}
		header, err := c.authorization(context.Background())
		if !taken {
			assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized, token)
			continue
		}
		require.NoError(t, err, token)
		assert.Equal(t, "Bearer "+token, header)
	}
}

func TestVerify(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/1.0/users/me": answer(200, `{"data": {"gid": "u1", "name": "Ada Lovelace"}}`),
	})
	account, err := c.Verify(context.Background())
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ExternalAccount{ID: "u1", Name: "Ada Lovelace"}, account)

	c, _ = serve(t, map[string]http.HandlerFunc{"/api/1.0/users/me": answer(401, `{"errors": [{"message": "Not Authorized"}]}`)})
	_, err = c.Verify(context.Background())
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
}

func TestProjects(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/1.0/workspaces": answer(200, `{"data": [{"gid": "w1", "name": "Acme"}, {"gid": "w2", "name": "Home"}]}`),
		"/api/1.0/projects": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "false", r.URL.Query().Get("archived"))
			if r.URL.Query().Get("workspace") == "w1" {
				_, _ = w.Write([]byte(`{"data": [{"gid": "20", "name": "Website"}, {"gid": "not-a-gid", "name": "Odd"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"data": [{"gid": "10", "name": "Chores"}]}`))
		},
	})

	found, err := c.Projects(context.Background(), "")

	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{
		{Key: "10", Name: "Chores (Home)"}, {Key: "20", Name: "Website (Acme)"},
	}, found)
}

func TestProjectsSearch(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/1.0/workspaces": answer(200, `{"data": [{"gid": "w1", "name": "Acme"}]}`),
		"/api/1.0/workspaces/w1/typeahead": func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "project", r.URL.Query().Get("resource_type"))
			assert.Equal(t, "web", r.URL.Query().Get("query"))
			_, _ = w.Write([]byte(`{"data": [{"gid": "20", "name": "Website"}]}`))
		},
	})

	found, err := c.Projects(context.Background(), " web ")

	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "20", Name: "Website"}}, found)
}

// the project of the export tests: two sections, the first with a task that has a subtask, a task of its own and a
// dependency, comments and files
func projectAnswers() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"/api/1.0/projects/" + testProject + "/sections": answer(200, `{"data": [
			{"gid": "s1", "name": "To do"}, {"gid": "s2", "name": "Doing"}
		]}`),
		"/api/1.0/sections/s1/tasks": answer(200, `{"data": [
			{
				"gid": "101", "name": "Sign in", "notes": "plain",
				"html_notes": "<body>First<strong>bold</strong>\nSecond\n<ul>\n<li>one</li>\n<li>two</li>\n</ul>\n<img data-src=\"https://x/y.png\"><a data-asana-gid=\"9\"/></body>",
				"completed": false, "created_at": "2026-01-01T00:00:00.000Z", "modified_at": "2026-01-02T00:00:00.000Z",
				"start_on": "2026-02-01", "due_on": "2026-02-10", "permalink_url": "https://app.asana.com/0/`+testProject+`/101",
				"resource_subtype": "default_task", "num_subtasks": 2,
				"assignee": {"gid": "u1", "name": "Ada Lovelace", "email": "ada@example.com"},
				"created_by": {"gid": "u2", "name": "Grace Hopper"},
				"tags": [{"gid": "t1", "name": "web"}, {"gid": "t2", "name": "web"}],
				"dependencies": [{"gid": "102"}],
				"custom_fields": [
					{"name": "Priority", "resource_subtype": "enum", "enum_value": {"gid": "o2", "name": "Medium"},
					 "enum_options": [{"gid": "o1", "name": "High"}, {"gid": "o2", "name": "Medium"}]},
					{"name": "Story points", "resource_subtype": "number", "number_value": 3, "display_value": "3"},
					{"name": "Risk", "resource_subtype": "text", "display_value": "Low"},
					{"name": "Empty", "resource_subtype": "text", "display_value": ""}
				]
			},
			{"gid": "102", "name": "Design", "completed": true, "completed_at": "2026-01-05T00:00:00.000Z",
			 "resource_subtype": "milestone"}
		]}`),
		"/api/1.0/sections/s2/tasks": answer(200, `{"data": [
			{"gid": "103", "name": "A listed subtask", "parent": {"gid": "101"}, "memberships": [{"project": {"gid": "`+testProject+`"}}]}
		]}`),
		"/api/1.0/tasks/101/subtasks": answer(200, `{"data": [
			{"gid": "201", "name": "Wireframe", "parent": {"gid": "101"}, "num_subtasks": 1},
			{"gid": "103", "name": "A listed subtask", "parent": {"gid": "101"}, "memberships": [{"project": {"gid": "`+testProject+`"}}]}
		]}`),
		"/api/1.0/tasks/201/subtasks": answer(200, `{"data": [{"gid": "301", "name": "Sketch", "parent": {"gid": "201"}}]}`),
		"/api/1.0/tasks/101/stories": answer(200, `{"data": [
			{"gid": "c0", "resource_subtype": "assigned", "text": "Ada assigned to Ada"},
			{"gid": "c1", "resource_subtype": "comment_added", "created_at": "2026-01-03T00:00:00.000Z",
			 "created_by": {"gid": "u1", "name": "Ada Lovelace"}, "text": "Looks good", "html_text": "<body>Looks <em>good</em></body>"}
		]}`),
		"/api/1.0/attachments": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("parent") != "101" {
				_, _ = w.Write([]byte(`{"data": []}`))
				return
			}
			_, _ = w.Write([]byte(`{"data": [
				{"gid": "f1", "name": "screen.png", "host": "asana", "size": 12, "created_at": "2026-01-02T03:04:05.000Z",
				 "created_by": {"gid": "u1", "name": "Ada Lovelace"}},
				{"gid": "f2", "name": "Design", "host": "external", "permanent_url": "https://example.com/design"},
				{"gid": "f3", "name": "Again", "host": "gdrive", "view_url": "https://example.com/design"}
			]}`))
		},
	}
}

func TestExport(t *testing.T) {
	c, _ := serve(t, projectAnswers())

	page, err := c.Export(context.Background(), testProject, "")

	require.NoError(t, err)
	assert.Equal(t, "1:", page.NextCursor, "the next section follows")
	require.Len(t, page.Items, 4)

	task := page.Items[0]
	assert.Equal(t, "101", task.ID)
	assert.Equal(t, "101", task.Key)
	assert.Equal(t, "Task", task.Type)
	assert.Equal(t, "To do", task.Status)
	assert.Equal(t, thunderdome.ItemCategoryToDo, task.StatusCategory)
	assert.Equal(t, "https://app.asana.com/0/"+testProject+"/101", task.URL)
	assert.Equal(t, "Ada Lovelace", task.Assignee.Name)
	assert.Equal(t, "ada@example.com", task.Assignee.Email)
	assert.Equal(t, "Grace Hopper", task.Reporter.Name)
	assert.Equal(t, []string{"web"}, task.Labels)
	assert.Equal(t, "Medium", task.Priority)
	assert.Equal(t, 2, task.PriorityRank)
	assert.Equal(t, "3", task.StoryPoints)
	assert.Equal(t, []thunderdome.ImportField{{Name: "Risk", Value: "Low"}}, task.Fields)
	assert.Equal(t, "2026-02-01", task.StartDate.Format(time.DateOnly))
	assert.Equal(t, "2026-02-10", task.DueDate.Format(time.DateOnly))
	assert.Equal(t, []thunderdome.ImportLink{{Kind: "Blocks", Key: "102"}}, task.Links, "this task waits for the other")
	assert.Equal(t, "First<strong>bold</strong><br>Second<ul><li>one</li><li>two</li></ul>", task.DescriptionHTML)

	require.Len(t, task.Comments, 1, "what Asana says happened isn't a comment")
	assert.Equal(t, "Looks <em>good</em>", task.Comments[0].BodyHTML)
	assert.Equal(t, "Ada Lovelace", task.Comments[0].Author.Name)
	assert.Equal(t, 1, task.CommentCount)
	assert.False(t, task.CommentsMissing)

	require.Len(t, task.Attachments, 1)
	assert.Equal(t, "screen.png", task.Attachments[0].Name)
	assert.EqualValues(t, 12, task.Attachments[0].Size)
	assert.Equal(t, c.api+"/attachments/f1", task.Attachments[0].URL)
	assert.Equal(t, []thunderdome.ImportWebLink{{Title: "Design", URL: "https://example.com/design"}}, task.WebLinks,
		"a file kept elsewhere is a link, once")

	// subtasks follow their task, however deep
	assert.Equal(t, "201", page.Items[1].Key)
	assert.Equal(t, "Subtask", page.Items[1].Type)
	assert.True(t, page.Items[1].IsSubTask)
	assert.Equal(t, "101", page.Items[1].ParentKey)
	assert.Equal(t, "301", page.Items[2].Key)
	assert.Equal(t, "201", page.Items[2].ParentKey)

	// a task done is so whatever its section, and a milestone is its own type
	done := page.Items[3]
	assert.Equal(t, "102", done.Key)
	assert.Equal(t, "Completed", done.Status)
	assert.Equal(t, thunderdome.ItemCategoryDone, done.StatusCategory)
	assert.Equal(t, "Milestone", done.Type)
	assert.Equal(t, 2026, done.ResolvedAt.Year())
}

func TestExportLastSection(t *testing.T) {
	c, _ := serve(t, projectAnswers())

	page, err := c.Export(context.Background(), testProject, "1:")

	require.NoError(t, err)
	assert.Empty(t, page.NextCursor)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "103", page.Items[0].Key)
	assert.Equal(t, "Doing", page.Items[0].Status)
	assert.Equal(t, "101", page.Items[0].ParentKey)
}

func TestExportPagesOfASection(t *testing.T) {
	answers := projectAnswers()
	answers["/api/1.0/sections/s1/tasks"] = func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "20", r.URL.Query().Get("limit"))
		assert.Equal(t, "abc==", r.URL.Query().Get("offset"))
		_, _ = w.Write([]byte(`{"data": [{"gid": "104", "name": "More"}], "next_page": {"offset": "def=="}}`))
	}
	c, _ := serve(t, answers)

	page, err := c.Export(context.Background(), testProject, "0:abc==")

	require.NoError(t, err)
	assert.Equal(t, "0:def==", page.NextCursor)
	require.Len(t, page.Items, 1)
}

func TestExportRefusesWhatIsNotAProject(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{})

	for _, test := range []struct{ key, cursor string }{
		{"../etc", ""}, {"", ""}, {testProject, "x"}, {testProject, "1"}, {testProject, "1:a b"},
	} {
		_, err := c.Export(context.Background(), test.key, test.cursor)
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, test)
	}

	// a project the token can't see
	_, err := c.Export(context.Background(), testProject, "")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}

func TestWaitsOutTheRateLimit(t *testing.T) {
	var calls atomic.Int32
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/1.0/users/me": func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) < 3 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			_, _ = w.Write([]byte(`{"data": {"gid": "u1", "name": "Ada"}}`))
		},
	})

	account, err := c.Verify(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "Ada", account.Name)
	assert.EqualValues(t, 3, calls.Load())
}

func TestGivesUpOnTheRateLimit(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/api/1.0/users/me": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(http.StatusTooManyRequests)
		},
	})

	_, err := c.Verify(context.Background())

	var limited *thunderdome.RateLimitedError
	require.ErrorAs(t, err, &limited)
	assert.Equal(t, time.Hour, limited.After)
}

func TestFetch(t *testing.T) {
	var server *httptest.Server
	c, server := serve(t, map[string]http.HandlerFunc{
		"/api/1.0/attachments/77": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"data": {"download_url": "` + server.URL + `/files/77", "size": 5}}`))
		},
		"/api/1.0/attachments/88": answer(200, `{"data": {"download_url": "", "size": 5}}`),
		"/api/1.0/attachments/99": answer(200, `{"data": {"download_url": "https://example.com/x", "size": 500}}`),
		"/files/77":               answer(200, "hello"),
	})

	data, err := c.Fetch(context.Background(), c.api+"/attachments/77", 100)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))

	_, err = c.Fetch(context.Background(), c.api+"/attachments/77", 3)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
	_, err = c.Fetch(context.Background(), c.api+"/attachments/99", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
	_, err = c.Fetch(context.Background(), c.api+"/attachments/88", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)
	_, err = c.Fetch(context.Background(), c.api+"/attachments/55", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)
}

func TestFetchOnlyFromAsana(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{})

	for _, address := range []string{
		"https://example.com/api/1.0/attachments/77", c.api + "/attachments/77/../../users/me",
		c.api + "/users/me", c.api + "/attachments/77?x=1", c.api + "/attachments/abc", "http://app.asana.com/api/1.0/attachments/77",
	} {
		_, err := c.Fetch(context.Background(), address, 100)
		assert.ErrorIs(t, err, thunderdome.ErrFetchForeign, address)
	}
}

func TestIsTemporary(t *testing.T) {
	c := &client{}
	assert.True(t, c.IsTemporary(statusError(503)))
	assert.True(t, c.IsTemporary(statusError(429)))
	assert.False(t, c.IsTemporary(statusError(404)))
	assert.False(t, c.IsTemporary(thunderdome.ErrFetchTooLarge))
	assert.True(t, c.IsTemporary(context.DeadlineExceeded))
}
