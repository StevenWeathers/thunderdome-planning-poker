package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type inviteCodeStub struct {
	resolveErr error
	kind       string
	issued     []string
	verified   []string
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

const inviteCodeTestID = "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11"
const inviteCodeTestCode = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
