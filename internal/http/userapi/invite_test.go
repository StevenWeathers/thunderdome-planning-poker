package userapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type inviteUserStub struct{ UserDataSvc }

type otherTeamInviteStub struct{ TeamDataSvc }

type otherOrgInviteStub struct{ OrganizationDataSvc }

func TestInviteEmailMismatchIsRejected(t *testing.T) {
	validate = validator.New()
	s := &Service{
		Config:              &Config{},
		Logger:              otelzap.New(zap.NewNop()),
		UserDataSvc:         inviteUserStub{},
		TeamDataSvc:         otherTeamInviteStub{},
		OrganizationDataSvc: otherOrgInviteStub{},
	}
	handlers := map[string]http.HandlerFunc{
		"team":         s.handleUserTeamInvite(),
		"organization": s.handleUserOrganizationInvite(),
		"department":   s.handleUserDepartmentInvite(),
	}

	for name, handler := range handlers {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			ctx := context.WithValue(r.Context(), web.ContextKeyUserID, ownerUserID)
			r = r.WithContext(context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType))
			r.SetPathValue("userId", ownerUserID)
			r.SetPathValue("inviteId", scopeProjectID)
			rec := httptest.NewRecorder()

			handler(rec, r)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, rec.Body.String(), "INVITE_EMAIL_MISMATCH")
		})
	}
}

type disabledInviteStub struct{ TeamDataSvc }

type disabledInviteUserStub struct{ UserDataSvc }

func TestHandleUserTeamInviteRefusesDisabled(t *testing.T) {
	validate = validator.New()
	const id = "11111111-1111-4111-8111-111111111111"
	s := &Service{Config: &Config{}, TeamDataSvc: disabledInviteStub{}, UserDataSvc: disabledInviteUserStub{},
		Logger:            otelzap.New(zap.NewNop()),
		VerifyInvitedUser: func(context.Context, *thunderdome.User) {}}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.SetPathValue("userId", id)
	req.SetPathValue("inviteId", id)
	sessionUserID := id
	req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, &sessionUserID))
	w := httptest.NewRecorder()

	s.handleUserTeamInvite()(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "MEMBER_DISABLED")
}

func (inviteUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{Email: "someone@example.com", Verified: true}, nil
}

func (otherTeamInviteStub) TeamUserGetInviteByID(context.Context, string) (thunderdome.TeamUserInvite, error) {
	return thunderdome.TeamUserInvite{Email: "invited@example.com"}, nil
}

func (otherOrgInviteStub) OrganizationUserGetInviteByID(context.Context, string) (thunderdome.OrganizationUserInvite, error) {
	return thunderdome.OrganizationUserInvite{Email: "invited@example.com"}, nil
}

func (otherOrgInviteStub) DepartmentUserGetInviteByID(context.Context, string) (thunderdome.DepartmentUserInvite, error) {
	return thunderdome.DepartmentUserInvite{Email: "invited@example.com"}, nil
}

func (disabledInviteStub) TeamUserGetInviteByID(context.Context, string) (thunderdome.TeamUserInvite, error) {
	return thunderdome.TeamUserInvite{Email: "away@example.com", Role: "MEMBER"}, nil
}

func (disabledInviteStub) TeamGetByID(context.Context, string) (*thunderdome.Team, error) {
	return &thunderdome.Team{}, nil
}

func (disabledInviteStub) TeamAddUser(context.Context, string, string, string) (string, error) {
	return "", thunderdome.ErrMemberDisabled
}

func (disabledInviteUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{Email: "away@example.com"}, nil
}
