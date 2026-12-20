package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSupportTicketSubmitterNotifications(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &notification.Service{DB: d.DB, Logger: d.Logger}
	newUser := func(email any, userType string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
			VALUES ('support', $1, $2) RETURNING id`, email, userType)
	}
	adminID := newUser("admin@example.com", "ADMIN")
	memberID := newUser("member@example.com", "REGISTERED")
	guestID := newUser(nil, "GUEST")
	ticket := func(userID string) string {
		return insertID(t, d, `INSERT INTO thunderdome.support_ticket (user_id, full_name, email, inquiry)
			VALUES ($1, 'Ada', 'typed@example.com', 'help me') RETURNING id`, userID)
	}
	tell := func(ticketID string, actorID string) string {
		email, err := svc.NotifySupportTicketSubmitter(ctx, ticketID,
			thunderdome.NotificationTypeSupportTicketAnswered, actorID)
		require.NoError(t, err)

		return email
	}
	list := func(userID string) []*thunderdome.Notification {
		result, err := svc.GetUserNotifications(ctx, userID, false, false)
		require.NoError(t, err)

		return result
	}

	memberTicket := ticket(memberID)
	assert.Equal(t, "member@example.com", tell(memberTicket, adminID), "the account email, not the typed one")
	tell(memberTicket, adminID)
	require.Len(t, list(memberID), 1)
	assert.Equal(t, "help me", list(memberID)[0].Data["name"])

	assert.Equal(t, "typed@example.com", tell(ticket(guestID), adminID), "a guest has only the typed one")
	assert.Empty(t, list(guestID))

	assert.Empty(t, tell(ticket(adminID), adminID), "not told about what they did")

	_, err := d.DB.Exec(`DELETE FROM thunderdome.support_ticket WHERE id = $1`, memberTicket)
	require.NoError(t, err)
	assert.Empty(t, list(memberID), "ticket deleted")
}
