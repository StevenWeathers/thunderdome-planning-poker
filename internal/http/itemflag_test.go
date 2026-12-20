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
	// clearedFor is the reason the flag was cleared for
	clearedFor string
}

func (s *flagStub) SetItemFlag(_ context.Context, _ string, _ string, _ string, reason string,
) (*thunderdome.ItemFlag, error) {
	s.reason = reason
	return &thunderdome.ItemFlag{Reason: reason}, s.err
}

func (s *flagStub) ClearItemFlag(_ context.Context, _ string, _ string, _ string, reason string) error {
	s.cleared = true
	s.clearedFor = reason
	return s.err
}

func flagHandler(member bool, stub *flagStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  routeProjectStub{member: member},
			WorkItemDataSvc: stub,
		},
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
		{"a member flags without a reason", http.MethodPut, `{"reason":""}`, true, nil, http.StatusOK, "", false},
		{"a reason that is refused", http.MethodPut, `{"reason":" "}`, true, thunderdome.ErrItemFlagInvalid, http.StatusBadRequest, " ", false},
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

func TestItemFlagClearReason(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/flag"
	tests := []struct {
		name       string
		body       string
		err        error
		status     int
		clearedFor string
		cleared    bool
	}{
		{"cleared without a body, as before reasons were asked for", "", nil, http.StatusOK, "", true},
		{"cleared with only space as a body", "  \n", nil, http.StatusOK, "", true},
		{"cleared with a reason", `{"reason":"Legal agreed"}`, nil, http.StatusOK, "Legal agreed", true},
		{"cleared with an empty reason", `{"reason":""}`, nil, http.StatusOK, "", true},
		{"a body that isn't json", `reason`, nil, http.StatusBadRequest, "", false},
		{"a reason that is refused", `{"reason":"too long"}`, thunderdome.ErrItemFlagInvalid, http.StatusBadRequest, "too long", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &flagStub{err: tt.err}
			req := httptest.NewRequest(http.MethodDelete, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			flagHandler(true, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.cleared, stub.cleared)
			assert.Equal(t, tt.clearedFor, stub.clearedFor)
		})
	}
}
