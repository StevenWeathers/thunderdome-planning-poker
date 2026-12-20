package orgapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type credentialStub struct {
	CredentialDataSvc
	added *thunderdome.MemberCredentialInput
	err   error
}

func (s *credentialStub) MemberCredentialAdd(_ context.Context, _, _, _ string, _ bool, input thunderdome.MemberCredentialInput) (string, error) {
	s.added = &input
	return "", s.err
}

func TestHandleAddMemberCredential(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		want       *thunderdome.MemberCredentialInput
	}{
		{
			name:       "text is made a single trimmed line",
			body:       `{"kind":"course","name":" First\n aid ","url":"https://example.com/a","earnedDate":"2024-02-29"}`,
			wantStatus: http.StatusOK,
			want: &thunderdome.MemberCredentialInput{
				Kind: "course", Name: "First aid", URL: "https://example.com/a", EarnedDate: "2024-02-29",
			},
		},
		{name: "a name is required", body: `{"kind":"other","name":" "}`, wantStatus: http.StatusBadRequest},
		{name: "a kind is required", body: `{"name":"CKA"}`, wantStatus: http.StatusBadRequest},
		{
			name: "a name has a length limit", body: `{"kind":"other","name":"` + strings.Repeat("a", 129) + `"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "only web links", body: `{"kind":"other","name":"CKA","url":"javascript:alert(1)"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "dates must be real", body: `{"kind":"other","name":"CKA","earnedDate":"2023-02-29"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "expiry can't come before earning", wantStatus: http.StatusBadRequest,
			body: `{"kind":"other","name":"CKA","earnedDate":"2024-01-02","expiryDate":"2024-01-01"}`,
		},
		{
			name: "skills are IDs", body: `{"kind":"other","name":"CKA","skillIds":["go"]}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "a full profile conflicts", body: `{"kind":"other","name":"CKA"}`, err: thunderdome.ErrCredentialLimit,
			wantStatus: http.StatusConflict,
			want:       &thunderdome.MemberCredentialInput{Kind: "other", Name: "CKA"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validate = validator.New()
			stub := &credentialStub{err: tt.err}
			s := &Service{CredentialDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("orgId", profileTestOrgID)
			req.SetPathValue("userId", directoryTestUserID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, directoryTestUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			w := httptest.NewRecorder()
			s.handleAddMemberCredential()(w, req.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.want, stub.added)
		})
	}
}
