package integration_test

import (
	"context"
	"encoding/base64"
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

// a picture of one pixel
var pixel, _ = base64.StdEncoding.DecodeString(
	"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")

type imageStore struct {
	stored    []string
	quota     int
	gone      bool
	replaced  string
	applied   bool
	expected  string
	storeFail error
}

func (s *imageStore) StoreImportedImage(_ context.Context, _ string, _ string, source string,
	_ thunderdome.ProjectImage,
) (string, error) {
	if s.storeFail != nil {
		return "", s.storeFail
	}
	if s.gone {
		return "", thunderdome.ErrIssueTargetNotFound
	}
	if s.quota > 0 && len(s.stored) >= s.quota {
		return "", thunderdome.ErrImageQuotaReached
	}
	s.stored = append(s.stored, source)

	return "image-" + string(rune('0'+len(s.stored))), nil
}

func (s *imageStore) ReplaceImportedDescription(_ context.Context, _ string, _ string, expected string,
	description string,
) (bool, error) {
	s.expected, s.replaced = expected, description
	return s.applied, nil
}

type siteFiles struct {
	paths         []string
	authorization map[string]string
	files         map[string]func(http.ResponseWriter)
}

func (f *siteFiles) server(t *testing.T) *httptest.Server {
	f.authorization = map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.paths = append(f.paths, r.URL.Path)
		f.authorization[r.URL.Path] = r.Header.Get("Authorization")
		if serve, ok := f.files[r.URL.Path]; ok {
			serve(w)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)

	return server
}

func picture(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(pixel)
}

func runImageJob(t *testing.T, server *httptest.Server, html string, images *imageStore, subscribed bool,
	change func(*thunderdome.Connection),
) (*estimateStore, *integration.Service, *store) {
	t.Helper()
	conn := writable(func(c *thunderdome.Connection) { c.APIURL, c.BaseURL = server.URL, server.URL })
	if change != nil {
		change(&conn)
	}
	payload, err := json.Marshal(thunderdome.StoryImagesPayload{PokerID: "game", Expected: "<p>was</p>", HTML: html})
	require.NoError(t, err)
	connections := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "token"}}
	estimates := &estimateStore{claim: thunderdome.Job{
		ID: "job", Kind: thunderdome.JobKindStoryImages, StoryID: "story", UserID: owner, ConnectionID: "c1",
		Payload: payload, Attempts: 1,
	}}
	service := newService(connections, subscribed)
	service.Estimates, service.Images, service.PathPrefix = estimates, images, "/td"

	ran, err := service.RunNextJob(context.Background())
	require.NoError(t, err)
	require.True(t, ran)

	return estimates, service, connections
}

func TestCopyStoryImages(t *testing.T) {
	files := &siteFiles{files: map[string]func(http.ResponseWriter){
		"/secure/attachment/1/full.png":  picture,
		"/secure/thumb/1.png":            picture,
		"/secure/attachment/2/other.png": picture,
		"/secure/attachment/3/notes.txt": func(w http.ResponseWriter) { _, _ = w.Write([]byte("not an image")) },
	}}
	server := files.server(t)
	images := &imageStore{applied: true}
	const html = `<p>Intro</p>` +
		`<a href="%[1]s/secure/attachment/1/full.png"><img src="%[1]s/secure/thumb/1.png" alt="shot" data-full="%[1]s/secure/attachment/1/full.png"></a>` +
		`<img src="%[1]s/secure/attachment/2/other.png" alt="other">` +
		`<img src="%[1]s/secure/attachment/2/other.png" alt="again">` +
		`<img src="%[1]s/secure/attachment/3/notes.txt" alt="notes">` +
		`<img src="%[1]s/secure/attachment/4/missing.png" alt="missing">`

	estimates, _, _ := runImageJob(t, server, replace(html, server.URL), images, true, nil)

	assert.Equal(t, thunderdome.JobStateSent, estimates.state)
	// the larger picture is tried first, and one used twice is fetched once
	assert.Equal(t, []string{
		"/secure/attachment/1/full.png", "/secure/attachment/2/other.png", "/secure/attachment/3/notes.txt",
		"/secure/attachment/4/missing.png",
	}, files.paths)
	for path, authorization := range files.authorization {
		assert.Equal(t, "Bearer token", authorization, path)
	}
	assert.Equal(t, "<p>was</p>", images.expected)
	assert.Equal(t, `<p>Intro</p>`+
		`<a href="`+server.URL+`/secure/attachment/1/full.png"><img src="/td/api/battles/game/images/image-1" alt="shot"/></a>`+
		`<img src="/td/api/battles/game/images/image-2" alt="other"/>`+
		`<img src="/td/api/battles/game/images/image-2" alt="again"/>`+
		// what isn't a picture stays a link to Jira
		`<a href="`+server.URL+`/secure/attachment/3/notes.txt">notes</a>`+
		`<a href="`+server.URL+`/secure/attachment/4/missing.png">missing</a>`, images.replaced)
}

func replace(html string, address string) string {
	return stringsReplaceAll(html, "%[1]s", address)
}

func TestCopyStoryImagesLeavesLinksWhere(t *testing.T) {
	picturesOnly := map[string]func(http.ResponseWriter){"/a.png": picture, "/b.png": picture}
	const html = `<img src="%[1]s/a.png" alt="a"><img src="%[1]s/b.png" alt="b">`

	tests := []struct {
		name         string
		images       *imageStore
		subscribed   bool
		change       func(*thunderdome.Connection)
		wantState    string
		wantReason   string
		wantFetched  int
		wantReplaced bool
		wantLinks    int
	}{
		{name: "the game has no room for more", images: &imageStore{applied: true, quota: 1}, subscribed: true,
			wantState: thunderdome.JobStateSent, wantFetched: 2, wantReplaced: true, wantLinks: 1},
		{name: "the story was edited meanwhile", images: &imageStore{applied: false}, subscribed: true,
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonStoryChanged, wantFetched: 2,
			wantReplaced: true},
		{name: "the story was removed meanwhile", images: &imageStore{gone: true}, subscribed: true,
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonStoryChanged, wantFetched: 1},
		{name: "no subscription now", images: &imageStore{applied: true},
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonSubscription},
		{name: "the connection needs reconnecting", images: &imageStore{applied: true}, subscribed: true,
			change:    func(c *thunderdome.Connection) { c.Status = thunderdome.ConnectionStatusReconnect },
			wantState: thunderdome.JobStateFailed, wantReason: thunderdome.SendReasonReconnect},
		{name: "someone else's connection", images: &imageStore{applied: true}, subscribed: true,
			change:    func(c *thunderdome.Connection) { c.UserID = other },
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonNoConnection},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := &siteFiles{files: picturesOnly}
			server := files.server(t)

			estimates, _, _ := runImageJob(t, server, replace(html, server.URL), tt.images, tt.subscribed, tt.change)

			assert.Equal(t, tt.wantState, estimates.state)
			assert.Equal(t, tt.wantReason, estimates.reason)
			assert.Len(t, files.paths, tt.wantFetched)
			assert.Equal(t, tt.wantReplaced, tt.images.replaced != "")
			if tt.wantReplaced {
				assert.Equal(t, tt.wantLinks, countOf(tt.images.replaced, "<a href="))
			}
		})
	}
}

func TestCopyStoryImagesAfterTroubleWithJira(t *testing.T) {
	const html = `<img src="%[1]s/a.png" alt="a">`

	t.Run("rejected token", func(t *testing.T) {
		files := &siteFiles{files: map[string]func(http.ResponseWriter){
			"/a.png": func(w http.ResponseWriter) { w.WriteHeader(http.StatusUnauthorized) },
		}}
		server := files.server(t)

		estimates, _, connections := runImageJob(t, server, replace(html, server.URL), &imageStore{applied: true}, true, nil)

		assert.Equal(t, thunderdome.JobStateFailed, estimates.state)
		assert.Equal(t, thunderdome.SendReasonReconnect, estimates.reason)
		assert.True(t, connections.reconnect)
	})

	t.Run("Jira failing is tried again, as often as images are stored once", func(t *testing.T) {
		files := &siteFiles{files: map[string]func(http.ResponseWriter){
			"/a.png": func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) },
		}}
		server := files.server(t)
		images := &imageStore{applied: true}

		estimates, _, _ := runImageJob(t, server, replace(html, server.URL), images, true, nil)

		assert.Equal(t, thunderdome.JobStatePending, estimates.state)
		assert.Empty(t, images.replaced, "nothing is changed until all of it has been done")
	})
}

func TestStoriesChangedIsToldAboutTheGame(t *testing.T) {
	files := &siteFiles{files: map[string]func(http.ResponseWriter){"/a.png": picture}}
	server := files.server(t)
	told := ""
	conn := writable(func(c *thunderdome.Connection) { c.APIURL, c.BaseURL = server.URL, server.URL })
	payload, _ := json.Marshal(thunderdome.StoryImagesPayload{
		PokerID: "game", Expected: "x", HTML: `<img src="` + server.URL + `/a.png" alt="a">`,
	})
	estimates := &estimateStore{claim: thunderdome.Job{
		ID: "job", Kind: thunderdome.JobKindStoryImages, StoryID: "story", UserID: owner, ConnectionID: "c1",
		Payload: payload, Attempts: 1,
	}}
	service := newService(&store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "t"}}, true)
	service.Estimates, service.Images = estimates, &imageStore{applied: true}
	service.SetStoriesNotifier(func(pokerID string) { told = pokerID })

	_, err := service.RunNextJob(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "game", told)
}

func stringsReplaceAll(s string, old string, replacement string) string {
	return strings.ReplaceAll(s, old, replacement)
}

func countOf(s string, part string) int {
	return strings.Count(s, part)
}
