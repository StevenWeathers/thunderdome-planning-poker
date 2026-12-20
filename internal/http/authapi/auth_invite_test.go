package authapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type departmentInviteStub struct {
	OrganizationDataSvc
	err error
}

func (s departmentInviteStub) DepartmentUserGetInviteByID(_ context.Context, inviteID string) (thunderdome.DepartmentUserInvite, error) {
	return thunderdome.DepartmentUserInvite{InviteID: inviteID, Email: "invitee@thunderdome.dev"}, s.err
}

func TestHandleGetDepartmentInviteByID(t *testing.T) {
	const inviteID = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"

	tests := []struct {
		name       string
		inviteID   string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"returns the invite", inviteID, nil, http.StatusOK, "invitee@thunderdome.dev"},
		{"rejects an invalid ID", "nope", nil, http.StatusBadRequest, ""},
		{"fails when the invite can't be read", inviteID, errors.New("expired"), http.StatusInternalServerError, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				OrganizationDataSvc: departmentInviteStub{err: tt.err},
				Logger:              otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodGet, "/api/auth/invite/department/"+tt.inviteID, nil)
			req.SetPathValue("inviteId", tt.inviteID)
			rec := httptest.NewRecorder()

			s.handleGetDepartmentInviteByID()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
