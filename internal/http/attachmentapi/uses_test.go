package attachmentapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type usesStub struct {
	DataSvc
	err error
}

func (s *usesStub) Uses(context.Context, thunderdome.AttachmentViewer, string, string,
) ([]*thunderdome.AttachmentUse, error) {
	return []*thunderdome.AttachmentUse{
		{Type: thunderdome.SessionTypeRetro, Name: "Sprint 1"},
		{Type: thunderdome.SessionTypePoker, Name: "Refine"},
	}, s.err
}

func TestHandleUses(t *testing.T) {
	const url = "/api/attachables/diagram/1f0c3f2e-5a52-4b1a-9b1e-3c2f3c9b7a10/sessions"
	tests := []struct {
		name       string
		url        string
		err        error
		wantStatus int
	}{
		{name: "of the sessions turned on", url: url, wantStatus: http.StatusOK},
		{name: "something they can't open", url: url, err: thunderdome.ErrSessionAttachmentNotFound,
			wantStatus: http.StatusNotFound},
		{name: "an unknown kind", url: "/api/attachables/file/1f0c3f2e-5a52-4b1a-9b1e-3c2f3c9b7a10/sessions",
			wantStatus: http.StatusBadRequest},
		{name: "not an ID", url: "/api/attachables/diagram/x/sessions", wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop()), Data: &usesStub{err: tt.err}}
			router := http.NewServeMux()
			s.RegisterUsesRoute(router, "", func(h http.HandlerFunc) http.HandlerFunc { return h },
				[]thunderdome.SessionType{thunderdome.SessionTypeRetro})
			request := httptest.NewRequest(http.MethodGet, tt.url, nil)
			ctx := context.WithValue(request.Context(), web.ContextKeyUserID, "session-user")
			ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, response.Code, response.Body.String())
			if tt.wantStatus == http.StatusOK {
				assert.Contains(t, response.Body.String(), "Sprint 1")
				assert.NotContains(t, response.Body.String(), "Refine")
			}
		})
	}
}
