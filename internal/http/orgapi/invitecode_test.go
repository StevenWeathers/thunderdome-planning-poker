package orgapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	inviteCodeTestID   = "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11"
	inviteCodeTestCode = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

type inviteCodeStub struct {
	resolveErr error
	kind       string
	issued     []string
	verified   []string
	queued     []string
	cleared    []string
	queueErr   error
}

func (c *inviteCodeStub) InviteSendQueue(_ context.Context, kind string, inviteID string, reason string) error {
	c.queued = append(c.queued, kind+":"+inviteID+":"+reason)

	return c.queueErr
}

func (c *inviteCodeStub) InviteSendGone(_ context.Context, kind string, inviteID string) error {
	c.cleared = append(c.cleared, kind+":"+inviteID)

	return nil
}

func (c *inviteCodeStub) InviteCodeIssue(_ context.Context, kind string, inviteID string) (string, error) {
	c.issued = append(c.issued, kind+":"+inviteID)

	return inviteCodeTestCode, nil
}

func (c *inviteCodeStub) InviteCodeResolve(_ context.Context, kind string, code string) (string, error) {
	c.kind = kind
	if c.resolveErr != nil || code != inviteCodeTestCode {
		if c.resolveErr == nil {
			return "", thunderdome.ErrInviteNotFound
		}

		return "", c.resolveErr
	}

	return inviteCodeTestID, nil
}

func (c *inviteCodeStub) InviteCodeVerifyEmail(_ context.Context, userID string, _ string) error {
	c.verified = append(c.verified, userID)

	return nil
}

func TestInviteByCode(t *testing.T) {
	tests := []struct {
		name       string
		param      string
		strict     bool
		inviteType string
		resolveErr error
		wantStatus int
		wantID     string
		wantByCode bool
		wantKind   string
	}{
		{name: "id passes through", param: inviteCodeTestID, wantStatus: http.StatusOK, wantID: inviteCodeTestID},
		{name: "code is swapped for the id", param: inviteCodeTestCode, wantStatus: http.StatusOK,
			wantID: inviteCodeTestID, wantByCode: true, wantKind: thunderdome.InviteKindTeam},
		{name: "strict refuses an id", param: inviteCodeTestID, strict: true, wantStatus: http.StatusNotFound},
		{name: "strict accepts a code", param: inviteCodeTestCode, strict: true, wantStatus: http.StatusOK,
			wantID: inviteCodeTestID, wantByCode: true, wantKind: thunderdome.InviteKindTeam},
		{name: "unknown code", param: strings.Repeat("a", 64), wantStatus: http.StatusNotFound, wantKind: thunderdome.InviteKindTeam},
		{name: "malformed", param: "not-an-invite", wantStatus: http.StatusBadRequest},
		{name: "lookup failure", param: inviteCodeTestCode, resolveErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError, wantKind: thunderdome.InviteKindTeam},
		{name: "kind from the path", param: inviteCodeTestCode, inviteType: "project", wantStatus: http.StatusOK,
			wantID: inviteCodeTestID, wantByCode: true, wantKind: thunderdome.InviteKindProject},
		{name: "unknown kind in the path", param: inviteCodeTestCode, inviteType: "galaxy", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := &inviteCodeStub{resolveErr: tt.resolveErr}
			s := &Service{InviteCodeDataSvc: codes, Logger: otelzap.New(zap.NewNop())}
			var gotID string
			var gotByCode bool
			next := func(w http.ResponseWriter, r *http.Request) {
				gotID = r.PathValue("inviteId")
				gotByCode = openedByInviteCode(r.Context())
				w.WriteHeader(http.StatusOK)
			}
			kind := thunderdome.InviteKindTeam
			if tt.inviteType != "" {
				kind = ""
			}
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.SetPathValue("inviteId", tt.param)
			req.SetPathValue("inviteType", tt.inviteType)
			rec := httptest.NewRecorder()

			s.InviteByCode(kind, tt.strict, next)(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantID, gotID)
			assert.Equal(t, tt.wantByCode, gotByCode)
			assert.Equal(t, tt.wantKind, codes.kind)
		})
	}
}

func TestVerifyInvitedUser(t *testing.T) {
	tests := []struct {
		name     string
		byCode   bool
		verified bool
		want     []string
	}{
		{name: "opened by the emailed code", byCode: true, want: []string{"u1"}},
		{name: "opened by the id", byCode: false},
		{name: "already verified", byCode: true, verified: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := &inviteCodeStub{}
			s := &Service{InviteCodeDataSvc: codes, Logger: otelzap.New(zap.NewNop())}
			ctx := context.WithValue(context.Background(), web.ContextKeyInviteByCode, tt.byCode)

			s.VerifyInvitedUser(ctx, &thunderdome.User{ID: "u1", Email: "thor@example.com", Verified: tt.verified})

			assert.Equal(t, tt.want, codes.verified)
		})
	}
}

type resendTeamStub struct {
	TeamDataSvc
	inviteTeamID string
}

// TeamRenewUserInvite finds the invite only within its own team, expired or not, as the data service does
func (t resendTeamStub) TeamRenewUserInvite(
	_ context.Context, teamID string, inviteID string,
) (thunderdome.TeamUserInvite, error) {
	if inviteID != inviteCodeTestID || teamID != t.inviteTeamID {
		return thunderdome.TeamUserInvite{}, thunderdome.ErrInviteNotFound
	}

	return thunderdome.TeamUserInvite{
		InviteID: inviteID, TeamID: teamID, TeamName: "Avengers", Email: "thor@example.com",
	}, nil
}

type resendEmailStub struct {
	EmailSvc
	sent []string
}

func (e *resendEmailStub) SendTeamInvite(teamName string, email string, code string) error {
	e.sent = append(e.sent, teamName+":"+email+":"+code)

	return nil
}

func TestHandleResendTeamUserInvite(t *testing.T) {
	const teamID = "5b0e8a1c-0a4b-4d52-8f0e-2c7f1f1c9a22"
	tests := []struct {
		name         string
		inviteID     string
		inviteTeamID string
		wantStatus   int
		wantSent     []string
	}{
		{name: "sends a new code, not the invite id", inviteID: inviteCodeTestID, inviteTeamID: teamID,
			wantStatus: http.StatusOK, wantSent: []string{"Avengers:thor@example.com:" + inviteCodeTestCode}},
		{name: "another team's invite", inviteID: inviteCodeTestID, inviteTeamID: "other",
			wantStatus: http.StatusNotFound},
		{name: "unknown invite", inviteID: "9b0e8a1c-0a4b-4d52-8f0e-2c7f1f1c9a33", inviteTeamID: teamID,
			wantStatus: http.StatusNotFound},
		{name: "malformed invite", inviteID: "nope", inviteTeamID: teamID, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := &inviteCodeStub{}
			email := &resendEmailStub{}
			s := &Service{
				Config: &Config{}, TeamDataSvc: resendTeamStub{inviteTeamID: tt.inviteTeamID},
				InviteCodeDataSvc: codes, Email: email, Logger: otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.SetPathValue("teamId", teamID)
			req.SetPathValue("inviteId", tt.inviteID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "admin"))
			rec := httptest.NewRecorder()

			s.handleResendTeamUserInvite()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantSent, email.sent)
		})
	}
}
