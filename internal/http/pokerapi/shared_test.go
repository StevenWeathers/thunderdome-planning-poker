package pokerapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

const (
	childID        = "0f8fad5b-d9cb-469f-a165-70867728950e"
	ownerUserID    = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	otherUserID    = "1a2b3c4d-5e6f-4a1b-9c2d-3e4f5a6b7c8d"
	scopeOrgID     = "22222222-2222-4222-8222-222222222222"
	scopeTeamID    = "11111111-1111-4111-8111-111111111111"
	scopeProjectID = "44444444-4444-4444-8444-444444444444"
)

// noSessionScopeStub is a user with no part in the team of any session
type noSessionScopeStub struct{ access.Teams }

func (noSessionScopeStub) TeamUserRolesByUserID(context.Context, string, string) (*thunderdome.UserTeamRoleInfo, error) {
	return &thunderdome.UserTeamRoleInfo{}, nil
}

func (noSessionScopeStub) ViewerSessionScope(context.Context, thunderdome.SessionType, string,
	string) (*thunderdome.SessionScope, error) {
	return nil, nil
}

func sessionGuard() *access.Guard {
	return &access.Guard{Logger: otelzap.New(zap.NewNop()), Teams: noSessionScopeStub{}}
}
