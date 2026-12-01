package integration_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type linkStore struct {
	integration.LinkStore
	startErr  error
	started   *thunderdome.ExternalRef
	completed *thunderdome.ExternalRef
	unknown   bool
	abandoned bool
}

func (s *linkStore) StartLink(_ context.Context, _ thunderdome.IssueTarget, ref thunderdome.ExternalRef, _ string,
	_ string, _ bool,
) (string, error) {
	if s.startErr != nil {
		return "", s.startErr
	}
	s.started = &ref
	return "link", nil
}

func (s *linkStore) CompleteLink(_ context.Context, _ string, ref thunderdome.ExternalRef) error {
	s.completed = &ref
	return nil
}

func (s *linkStore) MarkLinkUnknown(context.Context, string) error {
	s.unknown = true
	return nil
}

func (s *linkStore) AbandonLink(context.Context, string) error {
	s.abandoned = true
	return nil
}

func TestCreateIssue(t *testing.T) {
	tests := []struct {
		name          string
		actor         integration.Actor
		readOnly      bool
		unsubscribed  bool
		startErr      error
		title         string
		status        int
		body          string
		hangUp        bool
		wantErr       error
		wantRefused   string
		wantSent      bool
		wantUnknown   bool
		wantAbandoned bool
	}{
		{name: "made and recorded", status: http.StatusCreated, body: `{"id":"10001","key":"ABC-7"}`, wantSent: true},
		{name: "Jira refuses, so there is no issue", status: http.StatusBadRequest,
			body: `{"errors":{"components":"Component is required."}}`, wantRefused: "Component is required.",
			wantSent: true, wantAbandoned: true},
		{name: "a rejected token", status: http.StatusUnauthorized, body: `{}`,
			wantErr: thunderdome.ErrConnectionUnauthorized, wantSent: true, wantAbandoned: true},
		{name: "a server error may have made it", status: http.StatusBadGateway, body: `{}`,
			wantErr: thunderdome.ErrIssueOutcomeUnknown, wantSent: true, wantUnknown: true},
		{name: "an answer without an issue may have made it", status: http.StatusCreated, body: `{}`,
			wantErr: thunderdome.ErrIssueOutcomeUnknown, wantSent: true, wantUnknown: true},
		{name: "a lost connection may have made it", hangUp: true,
			wantErr: thunderdome.ErrIssueOutcomeUnknown, wantSent: true, wantUnknown: true},
		{name: "there is already one", startErr: thunderdome.ErrIssueExists, wantErr: thunderdome.ErrIssueExists},
		{name: "read only", readOnly: true, wantErr: thunderdome.ErrConnectionReadOnly},
		{name: "no subscription", unsubscribed: true, wantErr: thunderdome.ErrConnectionSubscriptionNeeded},
		{name: "someone else's connection", actor: integration.Actor{UserID: other, IsAdmin: true},
			wantErr: thunderdome.ErrConnectionNotFound},
		{name: "no title", title: "  ", wantErr: thunderdome.ErrIssueInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				sent = append(sent, r.Method+" "+r.URL.Path+" "+string(body))
				if tt.hangUp {
					panic(http.ErrAbortHandler)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			conn := writable(func(c *thunderdome.Connection) { c.APIURL, c.BaseURL = server.URL, server.URL+"/" })
			if tt.readOnly {
				conn.Access = thunderdome.ConnectionAccessRead
			}
			links := &linkStore{startErr: tt.startErr}
			service := newService(&store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "token"}}, !tt.unsubscribed)
			service.Links = links
			actor := tt.actor
			if actor.UserID == "" {
				actor.UserID = owner
			}
			title := tt.title
			if title == "" {
				title = " Fix\n the  build "
			}

			link, err := service.CreateIssue(context.Background(), actor,
				thunderdome.IssueTarget{Kind: thunderdome.IssueTargetRetroAction, SessionID: "r", RecordID: "a"},
				integration.CreateIssueRequest{ConnectionID: "c1", Issue: thunderdome.NewIssue{
					ContainerKey: "ABC", TypeID: "10002", Title: title, Description: "Why {it} matters",
				}})

			if tt.wantRefused != "" {
				var refused *thunderdome.WriteRefusedError
				require.ErrorAs(t, err, &refused)
				assert.Equal(t, tt.wantRefused, refused.Message)
			} else {
				assert.ErrorIs(t, err, tt.wantErr)
			}
			assert.Equal(t, tt.wantUnknown, links.unknown)
			assert.Equal(t, tt.wantAbandoned, links.abandoned)
			if !tt.wantSent {
				assert.Empty(t, sent)
				return
			}
			// sent once, however it went
			require.Len(t, sent, 1)
			assert.True(t, strings.HasPrefix(sent[0], "POST /rest/api/2/issue "), sent[0])
			assert.JSONEq(t, `{"fields":{"project":{"key":"ABC"},"issuetype":{"id":"10002"},"summary":"Fix the build",
				"description":"Why \\{it} matters"}}`, strings.TrimPrefix(sent[0], "POST /rest/api/2/issue "))
			if tt.wantErr == nil && tt.wantRefused == "" {
				assert.Equal(t, "ABC-7", link.Key)
				assert.Equal(t, server.URL+"/browse/ABC-7", link.URL)
				require.NotNil(t, links.completed)
				assert.Equal(t, server.URL, links.completed.BaseURL)
				assert.Equal(t, "10001", links.completed.ExternalID)
			}
		})
	}
}

// nothing reached the tool, so no note of a possible issue is left
func TestCreateIssueWhenTheToolCantBeReached(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close()
	links := &linkStore{}
	service := newService(&store{conn: writable(func(c *thunderdome.Connection) { c.APIURL = address })}, true)
	service.Links = links

	_, err := service.CreateIssue(context.Background(), integration.Actor{UserID: owner},
		thunderdome.IssueTarget{Kind: thunderdome.IssueTargetRetroAction},
		integration.CreateIssueRequest{ConnectionID: "c1", Issue: thunderdome.NewIssue{ContainerKey: "ABC", TypeID: "1", Title: "x"}})

	assert.ErrorIs(t, err, thunderdome.ErrConnectionFailed)
	assert.True(t, links.abandoned)
	assert.False(t, links.unknown)
}
