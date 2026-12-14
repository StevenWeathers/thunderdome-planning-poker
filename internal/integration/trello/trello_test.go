package trello

import (
	"context"
	"fmt"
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

const (
	testBoard = "65b000000000000000000001"
	signed    = `OAuth oauth_consumer_key="apikey", oauth_token="secret"`
)

// serve starts a Trello that answers each path with what is given for it
func serve(t *testing.T, answers map[string]http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, signed, r.Header.Get("Authorization"), r.URL.Path)
		assert.Empty(t, r.URL.Query().Get("token"), "the token is never part of an address")
		if answer, ok := answers[r.URL.Path]; ok {
			answer(w, r)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	opened, err := Provider{APIURL: server.URL + "/1", RateWait: time.Millisecond}.Open(
		thunderdome.Connection{BaseURL: "https://trello.com", Account: "apikey"}, integration.StaticToken("secret"),
		server.Client())
	require.NoError(t, err)

	return opened.(*client), server
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestOpenOnlyForTrello(t *testing.T) {
	_, err := Provider{}.Open(thunderdome.Connection{BaseURL: "https://trello.com", Account: "abc123"},
		integration.StaticToken("t"), http.DefaultClient)
	require.NoError(t, err)

	for _, address := range []string{"https://example.com", "https://www.trello.com", "http://trello.com", "https://trello.com/b/x"} {
		_, err := Provider{}.Open(thunderdome.Connection{BaseURL: address, Account: "abc123"},
			integration.StaticToken("t"), http.DefaultClient)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionAddressInvalid, address)
	}

	_, err = Provider{}.Open(thunderdome.Connection{BaseURL: "https://trello.com", Account: `a", oauth_token="b`},
		integration.StaticToken("t"), http.DefaultClient)
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
}

func TestVerify(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/1/members/me": answer(200, `{"id": "m1", "fullName": "Ada Lovelace", "username": "ada"}`),
	})
	account, err := c.Verify(context.Background())
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ExternalAccount{ID: "m1", Name: "Ada Lovelace"}, account)

	c, _ = serve(t, map[string]http.HandlerFunc{"/1/members/me": answer(401, "invalid token")})
	_, err = c.Verify(context.Background())
	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
}

func TestTokenForms(t *testing.T) {
	// a token as Trello makes them now, which is longer than an API key
	long := "ATTA" + strings.Repeat("0a1b2c3d", 9)
	for token, taken := range map[string]bool{
		long: true, "abc_DEF-123.=": true, "": false, `a", oauth_consumer_key="b`: false, "two words": false,
		"line\nbreak": false, `back\slash`: false,
	} {
		c := &client{key: "apikey", credentials: integration.StaticToken(token)}
		header, err := c.authorization(context.Background())
		if !taken {
			assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized, token)
			continue
		}
		require.NoError(t, err, token)
		assert.Equal(t, `OAuth oauth_consumer_key="apikey", oauth_token="`+token+`"`, header)
	}
}

func TestProjects(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/1/members/me/boards": answer(200, `[
			{"id": "65b000000000000000000002", "name": "Website"},
			{"id": "65b000000000000000000001", "name": "Product"},
			{"id": "65b000000000000000000003", "name": "Web app"}
		]`),
	})

	found, err := c.Projects(context.Background(), "web")

	require.NoError(t, err)
	assert.Equal(t, []thunderdome.Container{
		{Key: "65b000000000000000000003", Name: "Web app"}, {Key: "65b000000000000000000002", Name: "Website"},
	}, found)
}

func TestExport(t *testing.T) {
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/1/boards/" + testBoard + "/lists": answer(200, `[
			{"id": "done", "name": "Done", "pos": 2, "closed": false},
			{"id": "todo", "name": "To do", "pos": 1, "closed": false}
		]`),
		"/1/boards/" + testBoard + "/members": answer(200, `[{"id": "ada", "fullName": "Ada Lovelace"}]`),
		"/1/boards/" + testBoard + "/customFields": answer(200, `[{
			"id": "cf1", "name": "Risk", "type": "list", "pos": 1,
			"options": [{"id": "high", "value": {"text": "High"}}]
		}]`),
		"/1/boards/" + testBoard + "/cards/all": answer(200, `[
			{"id": "65a000000000000000000002", "idShort": 2, "idList": "done", "pos": 1},
			{"id": "65a000000000000000000001", "idShort": 1, "idList": "todo", "pos": 1},
			{"id": "65a000000000000000000003", "idShort": 3, "idList": "todo", "pos": 2}
		]`),
		"/1/cards/65a000000000000000000001": answer(200, `{
			"id": "65a000000000000000000001", "idShort": 1, "idList": "todo", "name": "Sign in",
			"url": "https://trello.com/c/aaaa/1-sign-in",
			"desc": "![screen](https://trello.com/1/cards/65a000000000000000000001/attachments/f1/download/screen.png)",
			"customFieldItems": [{"idCustomField": "cf1", "idValue": "high"}],
			"idMembers": ["ada", "gone"], "members": [{"id": "gone", "fullName": "Grace Hopper"}],
			"badges": {"comments": 1},
			"checklists": [{"name": "Steps", "checkItems": [{"name": "Draw", "state": "complete", "pos": 1}]}],
			"attachments": [
				{"id": "f1", "name": "The screen", "fileName": "screen.png", "isUpload": true, "bytes": 12,
				 "mimeType": "image/png", "idMember": "ada", "date": "2026-01-02T03:04:05.000Z",
				 "url": "https://trello.com/1/cards/65a000000000000000000001/attachments/f1/download/screen.png"},
				{"id": "l1", "name": "Design", "isUpload": false, "url": "https://example.com/design"}
			]
		}`),
		"/1/cards/65a000000000000000000001/actions": answer(200, `[{
			"id": "c1", "type": "commentCard", "date": "2026-01-03T00:00:00.000Z", "data": {"text": "**Looks** good"},
			"memberCreator": {"id": "ada", "fullName": "Ada Lovelace"}
		}]`),
		// the card after it has been deleted since it was listed
		"/1/cards/65a000000000000000000002": answer(200, `{
			"id": "65a000000000000000000002", "idShort": 2, "idList": "done", "name": "Ship it"
		}`),
	})

	page, err := c.Export(context.Background(), testBoard, "")

	require.NoError(t, err)
	assert.Empty(t, page.NextCursor)
	require.Len(t, page.Items, 2)

	card := page.Items[0]
	assert.Equal(t, "#1", card.Key)
	assert.Equal(t, "To do", card.Status)
	assert.Equal(t, "Ada Lovelace", card.Assignee.Name)
	assert.Equal(t, []thunderdome.ImportField{{Name: "Risk", Value: "High"}}, card.Fields)
	assert.Equal(t, []thunderdome.ImportPerson{{ID: "gone", Name: "Grace Hopper"}}, card.CoAssignees)
	assert.Equal(t, []thunderdome.ImportChecklistEntry{{Text: "Draw", Checked: true}}, card.Checklist)
	assert.Equal(t, []thunderdome.ImportWebLink{{Title: "Design", URL: "https://example.com/design"}}, card.WebLinks)
	assert.Zero(t, card.FilesLinked, "an uploaded file is copied, not linked")

	require.Len(t, card.Attachments, 1)
	file := card.Attachments[0]
	assert.Equal(t, "screen.png", file.Name, "a name that says no type is replaced by the file's")
	assert.EqualValues(t, 12, file.Size)
	assert.Equal(t, "Ada Lovelace", file.Author.Name)
	assert.Equal(t, 2026, file.CreatedAt.Year())

	require.Len(t, card.Comments, 1)
	assert.Contains(t, card.Comments[0].BodyHTML, "<strong>Looks</strong>")
	assert.False(t, card.CommentsMissing)

	assert.Equal(t, 1, card.Pictures)
	assert.Contains(t, card.DescriptionImagesHTML, "<img")
	assert.NotContains(t, card.DescriptionHTML, "<img")

	assert.Equal(t, "#2", page.Items[1].Key)
}

func TestExportPages(t *testing.T) {
	var listed []string
	answers := map[string]http.HandlerFunc{
		"/1/boards/" + testBoard + "/lists":        answer(200, `[{"id": "todo", "name": "To do", "pos": 1}]`),
		"/1/boards/" + testBoard + "/members":      answer(200, `[]`),
		"/1/boards/" + testBoard + "/customFields": answer(200, `[]`),
	}
	// two cards have the same number, on different pages
	for i := range pageSize + 1 {
		id := fmt.Sprintf("65a0000000000000000%05d", i)
		number := i + 1
		if i == pageSize {
			number = 1
		}
		card := fmt.Sprintf(`{"id": "%s", "idShort": %d, "shortLink": "s%d", "idList": "todo", "pos": %d}`, id, number, i, i)
		listed = append(listed, card)
		answers["/1/cards/"+id] = answer(200, card)
	}
	answers["/1/boards/"+testBoard+"/cards/all"] = answer(200, "["+strings.Join(listed, ",")+"]")
	c, _ := serve(t, answers)

	first, err := c.Export(context.Background(), testBoard, "")
	require.NoError(t, err)
	assert.Len(t, first.Items, pageSize)

	last, err := c.Export(context.Background(), testBoard, first.NextCursor)
	require.NoError(t, err)
	require.Len(t, last.Items, 1)
	assert.Empty(t, last.NextCursor)
	assert.Equal(t, fmt.Sprintf("s%d", pageSize), last.Items[0].Key)
}

func TestExportRefused(t *testing.T) {
	c, _ := serve(t, nil)
	for _, key := range []string{"", "../members", "65B000000000000000000001"} {
		_, err := c.Export(context.Background(), key, "")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid, key)
	}
	_, err := c.Export(context.Background(), testBoard, "-1")
	assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)

	// a board that isn't there, or that the token may not see, is not a token gone bad
	for _, status := range []http.HandlerFunc{answer(404, "not found"), answer(401, "unauthorized permission requested")} {
		c, _ = serve(t, map[string]http.HandlerFunc{"/1/boards/" + testBoard + "/lists": status})
		_, err = c.Export(context.Background(), testBoard, "")
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
		assert.NotErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	}
}

func TestRateLimit(t *testing.T) {
	var calls atomic.Int32
	c, _ := serve(t, map[string]http.HandlerFunc{
		"/1/members/me": func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			answer(200, `{"id": "m1"}`)(w, r)
		},
	})
	_, err := c.Verify(context.Background())
	require.NoError(t, err)
	assert.EqualValues(t, 2, calls.Load())

	c, _ = serve(t, map[string]http.HandlerFunc{"/1/members/me": answer(429, "")})
	_, err = c.Verify(context.Background())
	var limited *thunderdome.RateLimitedError
	assert.ErrorAs(t, err, &limited)
}

func TestFetch(t *testing.T) {
	offsite := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"), "the token stays with Trello")
		_, _ = w.Write([]byte("elsewhere"))
	}))
	t.Cleanup(offsite.Close)
	c, server := serve(t, map[string]http.HandlerFunc{
		"/1/cards/a1/attachments/f1/download/a.txt": answer(200, "content"),
		"/1/cards/a1/attachments/f2/download/b.txt": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, offsite.URL+"/b.txt", http.StatusFound)
		},
		"/1/cards/a1/attachments/f3/download/c.txt": answer(401, "unauthorized permission requested"),
	})
	ctx := context.Background()

	// the address on the site is asked of the API
	data, err := c.Fetch(ctx, "https://trello.com/1/cards/a1/attachments/f1/download/a.txt", 100)
	require.NoError(t, err)
	assert.Equal(t, "content", string(data))

	data, err = c.Fetch(ctx, server.URL+"/1/cards/a1/attachments/f2/download/b.txt", 100)
	require.NoError(t, err)
	assert.Equal(t, "elsewhere", string(data))

	_, err = c.Fetch(ctx, "https://trello.com/1/cards/a1/attachments/f1/download/a.txt", 3)
	assert.ErrorIs(t, err, thunderdome.ErrFetchTooLarge)

	_, err = c.Fetch(ctx, "https://trello.com/1/cards/a1/attachments/f3/download/c.txt", 100)
	assert.ErrorIs(t, err, thunderdome.ErrFetchUnavailable)
	assert.False(t, c.IsTemporary(err))

	for _, address := range []string{
		"https://example.com/1/cards/a1/attachments/f1/download/a.txt",
		"http://trello.com/1/cards/a1/attachments/f1/download/a.txt",
		"https://trello.com/1/members/me",
		"https://trello.com/1/cards/a1/attachments/f1/download/..%2F..%2F..%2F..%2F..%2Fmembers%2Fme",
		"https://user@trello.com/1/cards/a1/attachments/f1/download/a.txt",
	} {
		_, err := c.Fetch(ctx, address, 100)
		assert.ErrorIs(t, err, thunderdome.ErrFetchForeign, address)
		assert.False(t, c.copyable(address), address)
	}
}
