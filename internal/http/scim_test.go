package http

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type scimInviteCodeStub struct {
	InviteCodeDataSvc
	queued []string
}

func (c *scimInviteCodeStub) InviteCodeIssue(context.Context, string, string) (string, error) {
	return "code", nil
}

func (c *scimInviteCodeStub) InviteSendQueue(_ context.Context, kind string, inviteID string, reason string) error {
	c.queued = append(c.queued, kind+":"+inviteID+":"+reason)
	return nil
}

type scimOrgStub struct{ OrganizationDataSvc }

func (scimOrgStub) OrganizationGetByID(context.Context, string) (*thunderdome.Organization, error) {
	return &thunderdome.Organization{Name: "Stark"}, nil
}

type scimEmailStub struct{ EmailService }

func (scimEmailStub) SendOrganizationInvite(string, string, string) error {
	return errors.New("refused")
}

func TestSCIMInviteEmailFailureIsQueued(t *testing.T) {
	codes := &scimInviteCodeStub{}
	s := &Service{
		Config: &Config{SMTPEnabled: true}, Logger: otelzap.New(zap.NewNop()), SCIM: &scim.Reconciler{},
		OrganizationDataSvc: scimOrgStub{}, InviteCodeDataSvc: codes, Email: scimEmailStub{},
	}

	s.scimAPI()
	s.SCIM.SendInvite(context.Background(), "org", "invite", "thor@example.com")

	assert.Equal(t, []string{"ORGANIZATION:invite:refused"}, codes.queued)
}
