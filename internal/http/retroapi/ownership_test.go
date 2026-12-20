package retroapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type templateStub struct {
	RetroTemplateDataSvc
	organizationID string
}

func (s templateStub) GetTemplateByID(context.Context, string) (*thunderdome.RetroTemplate, error) {
	return &thunderdome.RetroTemplate{OrganizationID: &s.organizationID}, nil
}

func TestConfirmSettingsTemplate(t *testing.T) {
	const orgID = "22222222-2222-4222-8222-222222222222"
	templateID := "44444444-4444-4444-8444-444444444444"
	request := func() *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.SetPathValue("orgId", orgID)

		return r
	}
	confirm := func(owner string) bool {
		s := &Service{Logger: otelzap.New(zap.NewNop()), RetroTemplateDataSvc: templateStub{organizationID: owner}}

		return s.confirmSettingsTemplate(httptest.NewRecorder(), request(), &templateID)
	}

	assert.True(t, confirm(orgID))
	assert.False(t, confirm("1a2b3c4d-5e6f-4a1b-9c2d-3e4f5a6b7c8d"), "another organization's")

	empty := ""
	assert.True(t, (&Service{}).confirmSettingsTemplate(httptest.NewRecorder(), request(), &empty), "nothing chosen")
}
