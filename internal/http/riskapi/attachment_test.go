package riskapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestIsAttachmentUpload(t *testing.T) {
	tests := map[string]struct {
		method string
		path   string
		upload bool
	}{
		"a team's risk":      {http.MethodPost, "/api/teams/t/risks/r/attachments", true},
		"a department's":     {http.MethodPost, "/api/organizations/o/departments/d/risks/r/attachments", true},
		"a work item's":      {http.MethodPost, "/api/projects/p/items/i/attachments", false},
		"listing them":       {http.MethodGet, "/api/teams/t/risks/r/attachments", false},
		"another risk route": {http.MethodPost, "/api/teams/t/risks/r/comments", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.upload, IsAttachmentUpload(httptest.NewRequest(test.method, test.path, nil), ""))
		})
	}
}

type attachmentStub struct {
	RiskDataSvc
	err error
}

func (s *attachmentStub) ListRiskAttachments(context.Context, thunderdome.RiskScope, thunderdome.RiskActor,
	string) (*thunderdome.ItemAttachmentList, error) {
	return &thunderdome.ItemAttachmentList{CanUpload: true}, s.err
}

func (s *attachmentStub) GetRiskAttachment(context.Context, thunderdome.RiskScope, thunderdome.RiskActor, string,
	string) (*thunderdome.ItemAttachment, []byte, error) {
	return &thunderdome.ItemAttachment{Name: "plan.txt", ContentType: "text/plain"}, []byte("the plan"), s.err
}

type teamSubscriptions struct {
	access.Teams
	subscribed bool
}

func (s teamSubscriptions) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func TestHandleAttachments(t *testing.T) {
	service := func(data *attachmentStub, subscribed bool) *Service {
		return &Service{
			Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data, AttachmentMaxBytes: 10, ProjectAttachmentsMaxBytes: 100,
			Guard: &access.Guard{
				Options: access.Options{SubscriptionsEnabled: true},
				Teams:   teamSubscriptions{subscribed: subscribed},
			},
		}
	}
	list := func(subscribed bool) string {
		w := serve(t, func(w http.ResponseWriter, r *http.Request) {
			r.SetPathValue("riskId", riskID)
			service(&attachmentStub{}, subscribed).handleAttachments("teamId")(w, r)
		}, "/risks", "", map[any]any{
			web.ContextKeyUserType: "REGISTERED", web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{},
		})
		assert.Equal(t, http.StatusOK, w.Code)

		return w.Body.String()
	}

	assert.Contains(t, list(true), `"canUpload":true`)
	assert.Contains(t, list(false), `"canUpload":false`, "uploading needs a subscription")

	download := func(err error) *httptest.ResponseRecorder {
		return onRisk(t, func(w http.ResponseWriter, r *http.Request) {
			r.SetPathValue("attachmentId", "0b6fbb6e-4f5c-4ce4-8f2a-0f6f0d7b5a11")
			service(&attachmentStub{err: err}, true).handleAttachment("teamId")(w, r)
		}, "")
	}
	w := download(nil)
	assert.Equal(t, "the plan", w.Body.String())
	assert.Contains(t, w.Header().Get("Content-Disposition"), "attachment")
	assert.Equal(t, http.StatusNotFound, download(thunderdome.ErrAttachmentNotFound).Code)
}
