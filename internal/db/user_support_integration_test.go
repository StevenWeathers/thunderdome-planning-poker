package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestUsersSeeOnlyTheirOwnSupportTickets(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &user.Service{DB: d.DB, Logger: d.Logger}
	owner := insertUser(t, d)
	other := insertUser(t, d)

	tickets, count, err := svc.ListUserSupportTickets(ctx, owner, 10, 0)
	require.NoError(t, err)
	assert.NotNil(t, tickets)
	assert.Empty(t, tickets)
	assert.Zero(t, count)

	first, err := svc.CreateSupportTicket(ctx, owner, "Ada", "ada@example.com", "First problem")
	require.NoError(t, err)
	second, err := svc.CreateSupportTicket(ctx, owner, "Ada", "ada@example.com", "Second problem")
	require.NoError(t, err)
	// the same email typed by someone else doesn't make it theirs to read
	theirs, err := svc.CreateSupportTicket(ctx, other, "Eve", "ada@example.com", "Not yours")
	require.NoError(t, err)

	tickets, count, err = svc.ListUserSupportTickets(ctx, owner, 1, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	require.Len(t, tickets, 1)
	assert.Equal(t, second.ID, tickets[0].ID)

	got, err := svc.GetUserSupportTicket(ctx, owner, first.ID)
	require.NoError(t, err)
	assert.Equal(t, "First problem", got.Inquiry)
	assert.Nil(t, got.ResolvedAt)

	_, err = svc.GetUserSupportTicket(ctx, owner, theirs.ID)
	assert.ErrorIs(t, err, thunderdome.ErrSupportTicketNotFound)
}
