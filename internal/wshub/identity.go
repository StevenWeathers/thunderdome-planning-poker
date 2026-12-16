package wshub

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ErrCookieNotFound is what the cookie checks return when the request has no such cookie, so the next way of knowing
// who is connecting is tried
const ErrCookieNotFound = "COOKIE_NOT_FOUND"

var errUnauthorized = AuthError{Code: 4001, Message: "unauthorized"}

// Sessions finds the user of a signed in session
type Sessions interface {
	GetSessionUserByID(ctx context.Context, sessionID string) (*thunderdome.User, error)
}

// Guests finds a guest by the ID their cookie holds
type Guests interface {
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Identity says who is connecting: the user of the session cookie, else the guest of the guest cookie. Anyone it can't
// say is turned away with the close code 4001, the same for every game.
type Identity struct {
	// SessionCookie and UserCookie read the cookies, returning an error of ErrCookieNotFound when there is none
	SessionCookie func(w http.ResponseWriter, r *http.Request) (string, error)
	UserCookie    func(w http.ResponseWriter, r *http.Request) (string, error)
	Sessions      Sessions
	Guests        Guests
}

// User returns the user making the request, or the error to close the socket with
func (i Identity) User(w http.ResponseWriter, r *http.Request) (*thunderdome.User, *AuthError) {
	ctx := r.Context()

	sessionID, err := i.SessionCookie(w, r)
	if err != nil && err.Error() != ErrCookieNotFound {
		return nil, &errUnauthorized
	}
	if sessionID != "" {
		user, err := i.Sessions.GetSessionUserByID(ctx, sessionID)
		if err != nil {
			return nil, &errUnauthorized
		}

		return user, nil
	}

	userID, err := i.UserCookie(w, r)
	if err != nil {
		return nil, &errUnauthorized
	}
	user, err := i.Guests.GetGuestUserByID(ctx, userID)
	if err != nil {
		return nil, &errUnauthorized
	}

	return user, nil
}

// UserHandler is WebSocketHandler for rooms that only the users the identity knows may join, which hands join the user
func (h *Hub) UserHandler(
	roomIDVar string,
	identity Identity,
	join func(w http.ResponseWriter, r *http.Request, c *Connection, roomID string, user *thunderdome.User) *AuthError,
) http.HandlerFunc {
	return h.WebSocketHandler(roomIDVar, func(w http.ResponseWriter, r *http.Request, c *Connection, roomID string) *AuthError {
		user, authErr := identity.User(w, r)
		if authErr != nil {
			return authErr
		}

		return join(w, r, c, roomID, user)
	})
}

// DisconnectUser closes the user's open connections, used once the user may no longer sign in
func (h *Hub) DisconnectUser(userID string) {
	h.RevokeUser(userID)
}

// DisconnectNonMembers closes connections of users who can no longer open the room they are connected to
func (h *Hub) DisconnectNonMembers(ctx context.Context) {
	h.RevokeNonMembers(ctx)
}
