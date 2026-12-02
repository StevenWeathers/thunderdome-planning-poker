package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type flagStub struct {
	WorkItemDataSvc
	err     error
	reason  string
	cleared bool
}

func (s *flagStub) SetItemFlag(_ context.Context, _ string, _ string, _ string, reason string,
) (*thunderdome.ItemFlag, error) {
	s.reason = reason
	return &thunderdome.ItemFlag{Reason: reason}, s.err
}

func (s *flagStub) ClearItemFlag(context.Context, string, string, string) error {
	s.cleared = true
	return s.err
}

func flagHandler(member bool, stub *flagStub) http.Handler {
	return New(Service{
		Config:            &Config{FeatureProject: true},
		Logger:            otelzap.New(zap.NewNop()),
		Cookie:            routeCookieStub{},
		AuthDataSvc:       routeAuthStub{},
		AlertDataSvc:      routeAlertStub{},
		PokerDataSvc:      routePokerStub{},
		RetroDataSvc:      routeRetroStub{},
		StoryboardDataSvc: routeStoryboardStub{},
		ProjectDataSvc:    routeProjectStub{member: member},
		WorkItemDataSvc:   stub,
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestItemFlag(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/flag"
	tests := []struct {
		name   string
		method string
		body   string
		member bool
		err    error
		status int
		reason string
		clear  bool
	}{
		{"a member flags", http.MethodPut, `{"reason":"Waiting on legal"}`, true, nil, http.StatusOK, "Waiting on legal", false},
		{"an outsider can't flag", http.MethodPut, `{"reason":"x"}`, false, nil, http.StatusForbidden, "", false},
		{"no reason", http.MethodPut, `{"reason":" "}`, true, thunderdome.ErrItemFlagInvalid, http.StatusBadRequest, " ", false},
		{"not json", http.MethodPut, `reason`, true, nil, http.StatusBadRequest, "", false},
		{"item archived", http.MethodPut, `{"reason":"x"}`, true, thunderdome.ErrItemArchived, http.StatusConflict, "x", false},
		{"item not found", http.MethodPut, `{"reason":"x"}`, true, thunderdome.ErrItemNotFound, http.StatusNotFound, "x", false},
		{"a member clears", http.MethodDelete, "", true, nil, http.StatusOK, "", true},
		{"an outsider can't clear", http.MethodDelete, "", false, nil, http.StatusForbidden, "", false},
		{"clearing an archived item", http.MethodDelete, "", true, thunderdome.ErrItemArchived, http.StatusConflict, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &flagStub{err: tt.err}
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			flagHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.reason, stub.reason)
			assert.Equal(t, tt.clear, stub.cleared)
		})
	}
}
