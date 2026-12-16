package linear

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// request is what Linear is asked
type request struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

// serve starts a Linear whose answers are chosen by a word in the query that is asked
func serve(t *testing.T, answers map[string]func(w http.ResponseWriter, r request)) (*client, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/uploads/") {
			answers[r.URL.Path](w, request{})
			return
		}
		assert.Equal(t, "lin_api_secret", r.Header.Get("Authorization"), "a personal key is sent without Bearer")
		var asked request
		require.NoError(t, json.NewDecoder(r.Body).Decode(&asked))
		for word, answer := range answers {
			if strings.Contains(asked.Query, word) {
				answer(w, asked)
				return
			}
		}
		t.Errorf("unexpected query %s", asked.Query)
	}))
	t.Cleanup(server.Close)

	opened, err := Provider{APIURL: server.URL + "/graphql", UploadsURL: server.URL + "/uploads"}.Open(
		thunderdome.Connection{Provider: thunderdome.ProviderLinear, BaseURL: "https://linear.app"},
		integration.StaticToken("lin_api_secret"), server.Client())
	require.NoError(t, err)

	return opened.(*client), server
}

func data(body string) func(w http.ResponseWriter, r request) {
	return func(w http.ResponseWriter, _ request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": ` + body + `}`))
	}
}

func failure(status int, body string) func(w http.ResponseWriter, r request) {
	return func(w http.ResponseWriter, _ request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestOpenOnlyForLinear(t *testing.T) {
	for _, address := range []string{"https://linear.app", "https://www.linear.app", "https://api.linear.app"} {
		_, err := Provider{}.Open(thunderdome.Connection{BaseURL: address}, integration.StaticToken("k"), http.DefaultClient)
		assert.NoError(t, err, address)
	}
	for _, address := range []string{"https://evil.example.com", "https://linear.app.evil.com", "http://127.0.0.1", "nope"} {
		_, err := Provider{}.Open(thunderdome.Connection{BaseURL: address}, integration.StaticToken("k"), http.DefaultClient)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionAddressInvalid, address)
	}

	d := Provider{}.Descriptor()
	assert.Equal(t, "linear", d.ID)
	assert.False(t, d.ReadOnly, "estimates can be written")
	assert.True(t, d.RequiresHTTPS)
}

func TestVerify(t *testing.T) {
	t.Run("who the key is", func(t *testing.T) {
		c, _ := serve(t, map[string]func(http.ResponseWriter, request){
			"viewer": data(`{"viewer": {"id": "u1", "name": "Ann Lee", "displayName": "ann"}}`),
		})
		account, err := c.Verify(context.Background())
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ExternalAccount{ID: "u1", Name: "ann"}, account)
	})

	t.Run("a rejected key", func(t *testing.T) {
		c, _ := serve(t, map[string]func(http.ResponseWriter, request){"viewer": failure(http.StatusUnauthorized,
			`{"errors":[{"message":"Authentication required","extensions":{"type":"authentication error","code":"AUTHENTICATION_ERROR"}}]}`)})
		_, err := c.Verify(context.Background())
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("a rejected key that is answered with a bad request", func(t *testing.T) {
		c, _ := serve(t, map[string]func(http.ResponseWriter, request){"viewer": failure(http.StatusBadRequest,
			`{"errors":[{"message":"x","extensions":{"type":"authentication error"}}]}`)})
		_, err := c.Verify(context.Background())
		assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	})

	t.Run("a rate limit", func(t *testing.T) {
		c, _ := serve(t, map[string]func(http.ResponseWriter, request){"viewer": func(w http.ResponseWriter, _ request) {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"message":"slow down","extensions":{"code":"RATELIMITED"}}]}`))
		}})
		_, err := c.Verify(context.Background())
		var limited *thunderdome.RateLimitedError
		require.ErrorAs(t, err, &limited)
		assert.Equal(t, "30s", limited.After.String())
	})
}

func TestParseSearch(t *testing.T) {
	f, err := parseSearch("team=ENG")
	require.NoError(t, err)
	assert.Equal(t, "open", f.state)
	assert.Equal(t, "createdAt", f.sort)

	for _, query := range []string{
		"", "state=open", "team=../x", "team=ENG-1", "team=ENG&state=merged", "team=ENG&assignee=bob",
		"team=ENG&sort=priority", "team=ENG&first=1000", "team=ENG&labels=a,b,c,d,e,f,g,h,i,j,k",
	} {
		_, err := parseSearch(query)
		var bad *thunderdome.IssueQueryError
		assert.ErrorAs(t, err, &bad, query)
	}
}

func TestFilter(t *testing.T) {
	f, err := parseSearch("team=ENG&state=closed&assignee=me&labels=bug,ui&project=Web&text=crash")
	require.NoError(t, err)
	encoded, err := json.Marshal(f.filter())
	require.NoError(t, err)
	text := string(encoded)

	for _, part := range []string{
		`"team":{"key":{"eq":"ENG"}}`, `"state":{"type":{"in":["completed","canceled"]}}`,
		`"assignee":{"isMe":{"eq":true}}`, `"eqIgnoreCase":"bug"`, `"eqIgnoreCase":"ui"`,
		`"project":{"name":{"containsIgnoreCase":"Web"}}`, `"title":{"containsIgnoreCase":"crash"}`,
	} {
		assert.Contains(t, text, part)
	}
}

const issueJSON = `{
	"id": "a0000000-0000-4000-8000-000000000001", "identifier": "ENG-7", "title": " Crash on save ",
	"url": "https://linear.app/acme/issue/ENG-7/crash", "priority": 2, "estimate": 5,
	"createdAt": "2026-01-01T10:00:00Z", "updatedAt": "2026-01-02T10:00:00Z", "completedAt": null,
	"team": {"key": "ENG"}, "state": {"name": "In Progress", "type": "started"},
	"labels": {"nodes": [{"name": "Bug"}]}, "description": "It **crashes** [docs](https://example.com/d)"
}`

func TestSearch(t *testing.T) {
	var asked request
	c, _ := serve(t, map[string]func(http.ResponseWriter, request){"issues(filter": func(w http.ResponseWriter, r request) {
		asked = r
		data(`{"issues": {"nodes": [`+issueJSON+`], "pageInfo": {"hasNextPage": true, "endCursor": "abc123"}}}`)(w, r)
	}})

	page, err := c.Search(context.Background(), "team=ENG&state=open", "")
	require.NoError(t, err)
	assert.Equal(t, "abc123", page.NextCursor)
	assert.Equal(t, "createdAt", asked.Variables["orderBy"])
	assert.NotContains(t, asked.Variables, "after")
	require.Len(t, page.Issues, 1)
	assert.Equal(t, thunderdome.ExternalIssue{
		ID: "a0000000-0000-4000-8000-000000000001", Key: "ENG-7", ContainerKey: "ENG", Title: "Crash on save",
		Type: "Bug", Priority: "High", URL: "https://linear.app/acme/issue/ENG-7/crash",
	}, page.Issues[0], "a search gives no descriptions")

	_, err = c.Search(context.Background(), "team=ENG", "abc123")
	require.NoError(t, err)
	assert.Equal(t, "abc123", asked.Variables["after"])

	_, err = c.Search(context.Background(), "team=ENG", "bad cursor!")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}

func TestGet(t *testing.T) {
	c, _ := serve(t, map[string]func(http.ResponseWriter, request){"issue(id": func(w http.ResponseWriter, r request) {
		switch r.Variables["id"] {
		case "ENG-7":
			data(`{"issue": `+issueJSON+`}`)(w, r)
		case "ENG-8":
			data(`{"issue": null}`)(w, r)
		default:
			failure(http.StatusBadRequest, `{"errors":[{"message":"Entity not found: Issue","extensions":{"type":"invalid input","code":"INVALID_INPUT"}}]}`)(w, r)
		}
	}})

	issues, err := c.Get(context.Background(), []string{"ENG-7"})
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, `<p>It <strong>crashes</strong> <a href="https://example.com/d">docs</a></p>`, issues[0].DescriptionHTML)

	for _, key := range []string{"ENG-8", "ENG-9"} {
		_, err = c.Get(context.Background(), []string{key})
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
	}
	for _, key := range []string{"ENG", "ENG-", "../x-1", "ENG-7/../x", "#7"} {
		_, err = c.Get(context.Background(), []string{key})
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
	}
}

func TestMarkdownDropsRawHTML(t *testing.T) {
	html := markdownHTML("hi <script>alert(1)</script>\n\n- [x] a\n- b")
	assert.NotContains(t, html, "<script")
	assert.Contains(t, html, "<li>")
}

func TestProjects(t *testing.T) {
	var asked request
	c, _ := serve(t, map[string]func(http.ResponseWriter, request){"teams(": func(w http.ResponseWriter, r request) {
		asked = r
		data(`{"teams": {"nodes": [{"key": "ENG", "name": "Engineering"}, {"key": "bad key!", "name": "Bad"}]}}`)(w, r)
	}})

	found, err := c.Projects(context.Background(), "eng")
	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{{Key: "ENG", Name: "Engineering"}}, found)
	assert.Contains(t, asked.Variables, "filter")

	_, err = c.Projects(context.Background(), "")
	require.NoError(t, err)
	assert.NotContains(t, asked.Variables, "filter")

	_, err = c.ProjectIssueTypes(context.Background(), "../x")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	assert.True(t, c.ValidContainerKey("ENG"))
	assert.False(t, c.ValidContainerKey("ENG/x"))
}

func TestExport(t *testing.T) {
	older := strings.NewReplacer(`"ENG-7"`, `"ENG-6"`, `a0000000-0000-4000-8000-000000000001`, `a0000000-0000-4000-8000-000000000006`).Replace(issueJSON)
	exported := func(raw string, extra string) string {
		return strings.TrimSuffix(raw, "\n}") + `,
			"comments": {"nodes": [{"id": "c1", "body": "first **one**", "user": {"id": "u1", "name": "Ann", "email": "ann@example.com"},
				"createdAt": "2026-01-03T10:00:00Z", "updatedAt": "2026-01-03T10:00:00Z"}], "pageInfo": {"hasNextPage": ` + extra + `, "endCursor": "k1"}},
			"relations": {"nodes": [{"type": "blocks", "relatedIssue": {"identifier": "ENG-9"}}, {"type": "other", "relatedIssue": {"identifier": "ENG-10"}}]}
		}`
	}
	// Linear lists the newest first, so the newest is first in what it gives
	var asked request
	moreAsked := 0
	c, _ := serve(t, map[string]func(http.ResponseWriter, request){
		"issues(filter": func(w http.ResponseWriter, r request) {
			asked = r
			withParent := strings.Replace(exported(issueJSON, "true"), `"team": {"key": "ENG"}`,
				`"team": {"key": "ENG"}, "parent": {"identifier": "ENG-1"},
				"cycle": {"id": "cy1", "number": 4, "name": "", "startsAt": "2020-01-01T00:00:00Z", "endsAt": "2020-01-14T00:00:00Z", "completedAt": null},
				"projectMilestone": {"id": "m1", "name": "Beta", "description": "", "targetDate": "2026-03-01"}`, 1)
			data(`{"issues": {"nodes": [`+withParent+`, `+exported(older, "false")+`], "pageInfo": {"hasPreviousPage": true, "startCursor": "s1"}}}`)(w, r)
		},
		"issue(id": func(w http.ResponseWriter, r request) {
			moreAsked++
			assert.Equal(t, "k1", r.Variables["after"])
			data(`{"issue": {"comments": {"nodes": [{"id": "c2", "body": "second"}], "pageInfo": {"hasNextPage": false, "endCursor": ""}}}}`)(w, r)
		},
	})

	page, err := c.Export(context.Background(), "ENG", "")
	require.NoError(t, err)
	assert.Equal(t, "s1", page.NextCursor)
	assert.Equal(t, float64(pageSize), asked.Variables["last"])
	assert.NotContains(t, asked.Variables, "before")
	require.Len(t, page.Items, 2)
	assert.Equal(t, []string{"ENG-6", "ENG-7"}, []string{page.Items[0].Key, page.Items[1].Key}, "oldest first")

	item := page.Items[1]
	assert.Equal(t, 1, moreAsked, "more comments are read where there are")
	assert.Equal(t, "Sub-issue", item.Type)
	assert.True(t, item.IsSubTask)
	assert.Equal(t, "ENG-1", item.ParentKey)
	assert.Equal(t, "High", item.Priority)
	assert.Equal(t, 2, item.PriorityRank)
	assert.Equal(t, "5", item.StoryPoints)
	assert.Equal(t, "In Progress", item.Status)
	assert.Equal(t, thunderdome.ItemCategoryInProgress, item.StatusCategory)
	assert.Equal(t, []string{"Bug"}, item.Labels)
	require.Len(t, item.Links, 1, "only the relations that are imported")
	assert.Equal(t, thunderdome.ImportLink{Kind: "Blocks", Key: "ENG-9", Outward: true}, item.Links[0])
	require.Len(t, item.Sprints, 1)
	assert.Equal(t, "Cycle 4", item.Sprints[0].Name)
	assert.Equal(t, thunderdome.ImportSprintClosed, item.Sprints[0].State)
	require.Len(t, item.Releases, 1)
	assert.Equal(t, "Beta", item.Releases[0].Name)
	assert.Equal(t, 2026, item.Releases[0].ReleaseDate.Year())
	require.Len(t, item.Comments, 2)
	assert.Equal(t, &thunderdome.ImportPerson{ID: "u1", Name: "Ann", Email: "ann@example.com"}, item.Comments[0].Author)
	assert.Equal(t, "<p>first <strong>one</strong></p>", item.Comments[0].BodyHTML)
	assert.Equal(t, 0, item.CommentsOver)

	_, err = c.Export(context.Background(), "ENG", "s1")
	require.NoError(t, err)
	assert.Equal(t, "s1", asked.Variables["before"])

	_, err = c.Export(context.Background(), "../x", "")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
}

const issueID = "a0000000-0000-4000-8000-000000000001"

func TestEstimates(t *testing.T) {
	scale := "fibonacci"
	var mutation request
	c, _ := serve(t, map[string]func(http.ResponseWriter, request){
		"issueEstimationType": func(w http.ResponseWriter, r request) {
			data(`{"issue": {"team": {"issueEstimationType": "`+scale+`"}}}`)(w, r)
		},
		"issueUpdate": func(w http.ResponseWriter, r request) {
			mutation = r
			if r.Variables["estimate"] == float64(4) {
				failure(http.StatusBadRequest, `{"errors":[{"message":"Estimate 4 is not allowed","extensions":{"code":"INVALID_INPUT"}}]}`)(w, r)
				return
			}
			data(`{"issueUpdate": {"success": true}}`)(w, r)
		},
	})
	ctx := context.Background()

	t.Run("the estimate of the issue is the one place", func(t *testing.T) {
		fields, err := c.EstimateFields(ctx, ref(issueID))
		require.NoError(t, err)
		assert.Equal(t, []thunderdome.EstimateField{{ID: "estimate", Name: "Estimate", Recommended: true}}, fields)
	})

	t.Run("a team that doesn't estimate is refused with the reason", func(t *testing.T) {
		scale = "notUsed"
		var refused *thunderdome.WriteRefusedError
		_, err := c.EstimateFields(ctx, ref(issueID))
		require.ErrorAs(t, err, &refused)
		assert.Contains(t, refused.Message, "doesn't use estimates")
		assert.ErrorAs(t, c.SetEstimate(ctx, ref(issueID), "estimate", "3"), &refused)
		scale = "fibonacci"
	})

	t.Run("points are written", func(t *testing.T) {
		require.NoError(t, c.SetEstimate(ctx, ref(issueID), "estimate", "5"))
		assert.Equal(t, float64(5), mutation.Variables["estimate"])
		assert.Equal(t, issueID, mutation.Variables["id"])
	})

	t.Run("sizes are written as the numbers they are on a t-shirt scale", func(t *testing.T) {
		scale = "tShirt"
		require.NoError(t, c.SetEstimate(ctx, ref(issueID), "estimate", "XL"))
		assert.Equal(t, float64(8), mutation.Variables["estimate"])

		scale = "fibonacci"
		assert.ErrorIs(t, c.SetEstimate(ctx, ref(issueID), "estimate", "XL"), thunderdome.ErrEstimateValueUnsupported)
	})

	t.Run("what can't be a number of points is unsupported", func(t *testing.T) {
		for _, value := range []string{"1/2", "?", "-1", "2.5", "coffee", ""} {
			assert.ErrorIs(t, c.SetEstimate(ctx, ref(issueID), "estimate", value), thunderdome.ErrEstimateValueUnsupported, value)
		}
	})

	t.Run("a value the scale turns down is refused with its reason", func(t *testing.T) {
		var refused *thunderdome.WriteRefusedError
		require.ErrorAs(t, c.SetEstimate(ctx, ref(issueID), "estimate", "4"), &refused)
		assert.Equal(t, "Estimate 4 is not allowed", refused.Message)
	})

	t.Run("nothing but an issue's ID and the estimate field are let through", func(t *testing.T) {
		var refused *thunderdome.WriteRefusedError
		assert.ErrorAs(t, c.SetEstimate(ctx, ref("ENG-7"), "estimate", "3"), &refused)
		assert.ErrorAs(t, c.SetEstimate(ctx, ref(issueID), "title", "3"), &refused)
		_, err := c.EstimateFields(ctx, ref("../x"))
		assert.ErrorAs(t, err, &refused)
	})
}

func TestFetch(t *testing.T) {
	offsite := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"), "the key never goes off the site")
		_, _ = w.Write([]byte("x"))
	}))
	t.Cleanup(offsite.Close)

	c, server := serve(t, map[string]func(http.ResponseWriter, request){
		"/uploads/a.png": func(w http.ResponseWriter, _ request) { _, _ = w.Write([]byte("png")) },
		"/uploads/big":   func(w http.ResponseWriter, _ request) { _, _ = w.Write([]byte("0123456789")) },
		"/uploads/moved": func(w http.ResponseWriter, _ request) {
			w.Header().Set("Location", offsite.URL+"/x")
			w.WriteHeader(http.StatusFound)
		},
		"/uploads/busy": func(w http.ResponseWriter, _ request) { w.WriteHeader(http.StatusServiceUnavailable) },
	})
	ctx := context.Background()

	data, err := c.Fetch(ctx, server.URL+"/uploads/a.png", 100)
	require.NoError(t, err)
	assert.Equal(t, "png", string(data))
	_, err = c.Fetch(ctx, server.URL+"/uploads/big", 5)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)
	_, err = c.Fetch(ctx, offsite.URL+"/x", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchForeign)
	_, err = c.Fetch(ctx, server.URL+"/uploads/moved", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)
	_, err = c.Fetch(ctx, server.URL+"/uploads/busy", 100)
	require.Error(t, err)
	assert.True(t, c.IsTemporary(err))
}

func TestImagesAreCopiedOnlyFromLinearsFileSite(t *testing.T) {
	c := &client{uploads: "https://uploads.linear.app"}
	html := `<p><img src="https://uploads.linear.app/abc/def/shot.png" alt="shot"> <img src="https://elsewhere.test/b.png" alt="away"></p>`

	kept, n := c.images(html)
	assert.Equal(t, 1, n)
	assert.Contains(t, kept, `<img src="https://uploads.linear.app/abc/def/shot.png" alt="shot"`)
	assert.NotContains(t, kept, `<img src="https://elsewhere`)
	assert.NotContains(t, c.portable(html), "<img")
}

// ref is the issue with an ID, as a story from the tool is linked
func ref(id string) thunderdome.ExternalRef { return thunderdome.ExternalRef{ExternalID: id} }
