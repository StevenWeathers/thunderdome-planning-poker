package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSupportTicketReplies(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	admins := &admin.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	otherID := insertUser(t, d)
	adminID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('Helper', 'helper@example.com', 'ADMIN') RETURNING id`)
	created, err := users.CreateSupportTicket(ctx, ownerID, "Ada", "ada@example.com", "It does not work")
	require.NoError(t, err)

	awaiting := func() bool {
		ticket, err := admins.GetSupportTicketByID(ctx, created.ID)
		require.NoError(t, err)
		list, _, err := admins.ListSupportTickets(ctx, 10, 0)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, ticket.AwaitingReply, list[0].AwaitingReply)

		return ticket.AwaitingReply
	}
	assert.True(t, awaiting(), "a new ticket waits on a reply")

	reply, err := admins.ReplyToSupportTicket(ctx, created.ID, adminID, "What did you try?")
	require.NoError(t, err)
	assert.Equal(t, "Helper", reply.AuthorName)
	assert.False(t, awaiting())

	_, err = users.ReplyToUserSupportTicket(ctx, otherID, created.ID, "not mine")
	assert.ErrorIs(t, err, thunderdome.ErrSupportTicketNotFound)

	_, err = d.DB.Exec(`UPDATE thunderdome.support_ticket SET resolved_at = NOW(), resolved_by = $1`, adminID)
	require.NoError(t, err)
	assert.False(t, awaiting(), "a resolved ticket waits on nothing")
	_, err = users.ReplyToUserSupportTicket(ctx, ownerID, created.ID, "Still broken")
	require.NoError(t, err)
	assert.True(t, awaiting())

	ticket, err := users.GetUserSupportTicket(ctx, ownerID, created.ID)
	require.NoError(t, err)
	assert.Nil(t, ticket.ResolvedAt, "the reply reopens it")
	require.Len(t, ticket.Messages, 2)
	assert.True(t, ticket.Messages[0].FromAdmin)
	assert.Equal(t, "Still broken", ticket.Messages[1].Body)
	assert.False(t, ticket.Messages[1].FromAdmin)

	_, err = admins.ReplyToSupportTicket(ctx, ownerID, adminID, "no such ticket")
	assert.ErrorIs(t, err, thunderdome.ErrSupportTicketNotFound)
	_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, ownerID)
	require.NoError(t, err)
	_, err = admins.ReplyToSupportTicket(ctx, created.ID, adminID, "anyone?")
	assert.ErrorIs(t, err, thunderdome.ErrSupportTicketNoSubmitter)

	require.NoError(t, admins.DeleteSupportTicket(ctx, created.ID))
}

func TestSupportTicketReplyNotifications(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &notification.Service{DB: d.DB, Logger: d.Logger}
	newUser := func(email string, userType string, disabled bool) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, disabled)
			VALUES ('support', $1, $2, $3) RETURNING id`, email, userType, disabled)
	}
	adminID := newUser("admin@example.com", "ADMIN", false)
	secondID := newUser("second@example.com", "ADMIN", false)
	newUser("disabled@example.com", "ADMIN", true)
	memberID := newUser("member@example.com", "REGISTERED", false)
	ticketID := insertID(t, d, `INSERT INTO thunderdome.support_ticket (user_id, full_name, email, inquiry)
		VALUES ($1, 'Ada', 'member@example.com', 'help') RETURNING id`, memberID)
	told := func() []string {
		users, err := svc.NotifySupportTicketReply(ctx, ticketID)
		require.NoError(t, err)
		ids := make([]string, 0, len(users))
		for _, u := range users {
			ids = append(ids, u.ID)
		}

		return ids
	}

	assert.ElementsMatch(t, []string{adminID, secondID}, told(), "every enabled admin when nobody is assigned")

	_, err := d.DB.Exec(`UPDATE thunderdome.support_ticket SET assigned_to = $1`, secondID)
	require.NoError(t, err)
	assert.Equal(t, []string{secondID}, told())

	list, err := svc.GetUserNotifications(ctx, secondID, false, false)
	require.NoError(t, err)
	require.Len(t, list, 1, "a further reply replaces the notification")
	assert.Equal(t, thunderdome.NotificationTypeSupportTicketReply, list[0].Type)

	_, err = d.DB.Exec(`UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, secondID)
	require.NoError(t, err)
	list, err = svc.GetUserNotifications(ctx, secondID, false, false)
	require.NoError(t, err)
	assert.Empty(t, list, "no longer an admin")
	assert.Equal(t, []string{adminID}, told())
}
