package http

import "context"

// socketRevoker closes websocket connections of a user who may no longer sign in
type socketRevoker interface {
	DisconnectUser(userID string)
}

// membershipRevoker closes websocket connections of users who are no longer team members
type membershipRevoker interface {
	DisconnectNonMembers(ctx context.Context)
}

// disconnectUser closes every websocket the user has open
func (s *Service) disconnectUser(userID string) {
	for _, sockets := range s.userSockets {
		sockets.DisconnectUser(userID)
	}
}

// disconnectFormerTeamMembers closes check-in and project websockets after membership is removed. Poker, retro and
// storyboard access doesn't depend on team membership, so those connections stay open.
func (s *Service) disconnectFormerTeamMembers(ctx context.Context) {
	for _, sockets := range s.teamSockets {
		sockets.DisconnectNonMembers(context.WithoutCancel(ctx))
	}
}

// DisconnectUsers closes every websocket the users have open, for work outside requests that ends their sessions
func (s *Service) DisconnectUsers(userIDs []string) {
	for _, userID := range userIDs {
		s.disconnectUser(userID)
	}
}
