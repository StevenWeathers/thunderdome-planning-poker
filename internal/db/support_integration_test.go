package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSupportTicketPendingLimit(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &user.Service{DB: d.DB, Logger: d.Logger}
	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('support', 'support@example.com', 'REGISTERED') RETURNING id`)
	create := func() error {
		_, err := svc.CreateSupportTicket(ctx, userID, "support", "support@example.com", "It does not work")

		return err
	}

	for range 3 {
		require.NoError(t, create())
	}
	assert.ErrorIs(t, create(), thunderdome.ErrSupportTicketLimit)

	// resolved tickets no longer count, however many there are
	_, err := d.DB.Exec(`UPDATE thunderdome.support_ticket SET resolved_at = NOW() WHERE user_id = $1`, userID)
	require.NoError(t, err)
	for range 3 {
		require.NoError(t, create())
	}
	assert.ErrorIs(t, create(), thunderdome.ErrSupportTicketLimit)
}
