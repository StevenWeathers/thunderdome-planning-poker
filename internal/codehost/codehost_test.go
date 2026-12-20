package codehost

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)

	return hex.EncodeToString(mac.Sum(nil))
}

func TestAuthorized(t *testing.T) {
	body := []byte(`{"a":1}`)
	tests := []struct {
		name   string
		secret string
		header http.Header
		query  url.Values
		want   bool
	}{
		{"token in the address", "s3cret", http.Header{}, url.Values{"token": {"s3cret"}}, true},
		{"wrong token", "s3cret", http.Header{}, url.Values{"token": {"nope"}}, false},
		{"gitlab token", "s3cret", http.Header{"X-Gitlab-Token": {"s3cret"}}, nil, true},
		{"bearer token", "s3cret", http.Header{"Authorization": {"Bearer s3cret"}}, nil, true},
		{"github signature", "s3cret", http.Header{"X-Hub-Signature-256": {"sha256=" + sign("s3cret", body)}}, nil, true},
		{"forgejo signature", "s3cret", http.Header{"X-Forgejo-Signature": {sign("s3cret", body)}}, nil, true},
		{"signature of another secret", "s3cret", http.Header{"X-Hub-Signature-256": {"sha256=" + sign("other", body)}}, nil, false},
		{"signature that isn't hex", "s3cret", http.Header{"X-Hub-Signature-256": {"sha256=zz"}}, nil, false},
		{"nothing given", "s3cret", http.Header{}, nil, false},
		{"empty secret never matches", "", http.Header{"X-Gitlab-Token": {""}}, url.Values{"token": {""}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Authorized(tt.secret, tt.header, tt.query, body))
		})
	}
}

func TestParse(t *testing.T) {
	t.Run("github push gives an event for each commit", func(t *testing.T) {
		body := `{"ref":"refs/heads/feature/td-1","repository":{"full_name":"org/repo"},"commits":[
			{"id":"abc","message":"TD-1 Fix\n\nlong body","url":"https://github.com/org/repo/commit/abc","author":{"name":"Ann","username":"ann"}},
			{"id":"def","message":"second","url":"https://github.com/org/repo/commit/def","author":{"username":"bob"}}]}`
		events, err := Parse(http.Header{"X-Github-Event": {"push"}}, []byte(body))
		require.NoError(t, err)
		require.Len(t, events, 2)
		assert.Equal(t, thunderdome.CodeEvent{Kind: "commit", Repository: "org/repo", Reference: "abc",
			URL: "https://github.com/org/repo/commit/abc", Title: "TD-1 Fix", Text: "TD-1 Fix\n\nlong body",
			Author: "Ann", Branch: "feature/td-1"}, events[0])
		assert.Equal(t, "bob", events[1].Author)
	})

	t.Run("a deleted branch gives nothing", func(t *testing.T) {
		events, err := Parse(http.Header{"X-Github-Event": {"push"}}, []byte(`{"deleted":true,"commits":[{"id":"a"}]}`))
		require.NoError(t, err)
		assert.Empty(t, events)
	})

	t.Run("github pull request is merged when merged", func(t *testing.T) {
		body := `{"action":"closed","repository":{"full_name":"org/repo"},"pull_request":{"number":7,
			"html_url":"https://github.com/org/repo/pull/7","title":"Add","body":"Closes TD-2","state":"closed",
			"merged":true,"user":{"login":"ann"},"head":{"ref":"td-2"}}}`
		events, err := Parse(http.Header{"X-Github-Event": {"pull_request"}}, []byte(body))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "pullRequest", events[0].Kind)
		assert.Equal(t, "7", events[0].Reference)
		assert.Equal(t, "merged", events[0].Status)
		assert.Equal(t, "Closes TD-2", events[0].Text)
		assert.Equal(t, "ann", events[0].Author)
	})

	t.Run("forgejo and gitea use their own header", func(t *testing.T) {
		body := `{"repository":{"full_name":"o/r"},"pull_request":{"number":1,"html_url":"https://f.example/o/r/pulls/1","title":"t","state":"closed"}}`
		for _, name := range []string{"X-Forgejo-Event", "X-Gitea-Event"} {
			events, err := Parse(http.Header{name: {"pull_request"}}, []byte(body))
			require.NoError(t, err)
			require.Len(t, events, 1)
			assert.Equal(t, "closed", events[0].Status)
		}
	})

	t.Run("gitlab push and merge request", func(t *testing.T) {
		push := `{"ref":"refs/heads/td-3","project":{"path_with_namespace":"g/p"},"commits":[
			{"id":"c1","message":"TD-3 do","url":"https://gitlab.example/g/p/-/commit/c1","author":{"name":"Cy"}}]}`
		events, err := Parse(http.Header{"X-Gitlab-Event": {"Push Hook"}}, []byte(push))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "g/p", events[0].Repository)
		assert.Equal(t, "td-3", events[0].Branch)

		mr := `{"user":{"id":7,"username":"cy"},"project":{"path_with_namespace":"g/p"},"object_attributes":{"iid":4,
			"url":"https://gitlab.example/g/p/-/merge_requests/4","title":"TD-3","state":"opened","source_branch":"td-3",
			"author_id":7}}`
		events, err = Parse(http.Header{"X-Gitlab-Event": {"Merge Request Hook"}}, []byte(mr))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "open", events[0].Status)
		assert.Equal(t, "4", events[0].Reference)
		assert.Equal(t, "cy", events[0].Author)
	})

	t.Run("gitlab merge request author is only taken from the author's own events", func(t *testing.T) {
		for name, body := range map[string]string{
			"someone else's event": `{"user":{"id":8,"username":"di"},"object_attributes":{"author_id":7}}`,
			"no IDs":               `{"user":{"username":"di"},"object_attributes":{}}`,
		} {
			t.Run(name, func(t *testing.T) {
				events, err := Parse(http.Header{"X-Gitlab-Event": {"Merge Request Hook"}}, []byte(body))
				require.NoError(t, err)
				require.Len(t, events, 1)
				assert.Empty(t, events[0].Author)
			})
		}
	})

	t.Run("bitbucket push and pull request", func(t *testing.T) {
		push := `{"repository":{"full_name":"w/r"},"push":{"changes":[{"new":{"name":"td-5"},"commits":[
			{"hash":"h1","message":"TD-5","links":{"html":{"href":"https://bitbucket.org/w/r/commits/h1"}},
			"author":{"raw":"Di <di@example.com>","user":{"display_name":"Di"}}}]}]}}`
		events, err := Parse(http.Header{"X-Event-Key": {"repo:push"}}, []byte(push))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "Di", events[0].Author)
		assert.Equal(t, "td-5", events[0].Branch)

		pr := `{"repository":{"full_name":"w/r"},"pullrequest":{"id":9,"title":"TD-5","state":"DECLINED",
			"links":{"html":{"href":"https://bitbucket.org/w/r/pull-requests/9"}},"author":{"display_name":"Di"},
			"source":{"branch":{"name":"td-5"}}}}`
		events, err = Parse(http.Header{"X-Event-Key": {"pullrequest:rejected"}}, []byte(pr))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, "closed", events[0].Status)
	})

	t.Run("generic payload, one or several", func(t *testing.T) {
		one := `{"kind":"commit","repository":"r","reference":"x","url":"https://h.example/x","title":"TD-1","itemKeys":["TD-9"]}`
		events, err := Parse(http.Header{}, []byte(one))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, []string{"TD-9"}, events[0].ItemKeys)

		events, err = Parse(http.Header{}, []byte("["+one+","+one+"]"))
		require.NoError(t, err)
		assert.Len(t, events, 2)
	})

	t.Run("events that carry no code give nothing", func(t *testing.T) {
		events, err := Parse(http.Header{"X-Github-Event": {"ping"}}, []byte(`{"zen":"x"}`))
		require.NoError(t, err)
		assert.Empty(t, events)
	})

	t.Run("a body that isn't JSON is refused", func(t *testing.T) {
		for _, h := range []http.Header{{}, {"X-Github-Event": {"push"}}, {"X-Gitlab-Event": {"Push Hook"}}, {"X-Event-Key": {"repo:push"}}} {
			_, err := Parse(h, []byte("not json"))
			assert.ErrorIs(t, err, ErrPayloadInvalid)
		}
	})

	t.Run("a push of too many commits is cut", func(t *testing.T) {
		commits := ""
		for i := 0; i < MaxEvents+20; i++ {
			commits += `{"id":"c","message":"m"},`
		}
		events, err := Parse(http.Header{"X-Github-Event": {"push"}}, []byte(`{"commits":[`+commits[:len(commits)-1]+`]}`))
		require.NoError(t, err)
		assert.Len(t, events, MaxEvents)
	})
}

func TestParseDraftPullRequests(t *testing.T) {
	github := `{"repository":{"full_name":"o/r"},"pull_request":{"number":1,"html_url":"https://f.example/o/r/pulls/1",
		"title":"t","state":"open","draft":%t}}`
	gitlab := `{"project":{"path_with_namespace":"g/p"},"object_attributes":{"iid":4,"url":"https://gitlab.example/g/p/-/merge_requests/4",
		"title":"t","state":"opened","draft":%t}}`

	for _, draft := range []bool{true, false} {
		for header, body := range map[string]string{
			"X-Github-Event": github, "X-Forgejo-Event": github, "X-Gitea-Event": github,
		} {
			events, err := Parse(http.Header{header: {"pull_request"}}, []byte(fmt.Sprintf(body, draft)))
			require.NoError(t, err)
			require.Len(t, events, 1)
			assert.Equal(t, draft, events[0].Draft, header)
		}
		events, err := Parse(http.Header{"X-Gitlab-Event": {"Merge Request Hook"}}, []byte(fmt.Sprintf(gitlab, draft)))
		require.NoError(t, err)
		require.Len(t, events, 1)
		assert.Equal(t, draft, events[0].Draft, "gitlab")
	}

	events, err := Parse(http.Header{}, []byte(`{"kind":"pullRequest","reference":"1","url":"https://h.example/1","draft":true}`))
	require.NoError(t, err)
	assert.True(t, events[0].Draft)
}
