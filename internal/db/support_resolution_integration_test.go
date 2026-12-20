package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSupportTicketResolution(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	admins := &admin.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	adminID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('Helper', 'helper@example.com', 'ADMIN') RETURNING id`)
	created, err := users.CreateSupportTicket(ctx, ownerID, "Ada", "ada@example.com", "It does not work")
	require.NoError(t, err)
	notes := "private"

	var lastNews bool
	save := func(resolved bool, resolution string) *thunderdome.SupportTicket {
		update := &thunderdome.SupportTicket{
			ID: created.ID, FullName: "Ada", Email: "ada@example.com", Inquiry: "It does not work", Notes: &notes,
		}
		if resolved {
			now := time.Now()
			update.ResolvedAt, update.ResolvedBy = &now, &adminID
		}
		if resolution != "" {
			update.Resolution = &resolution
		}
		news, err := admins.UpdateSupportTicket(ctx, update)
		require.NoError(t, err)
		lastNews = news
		ticket, err := admins.GetSupportTicketByID(ctx, created.ID)
		require.NoError(t, err)

		return ticket
	}
	seen := func() *thunderdome.UserSupportTicket {
		ticket, err := users.GetUserSupportTicket(ctx, ownerID, created.ID)
		require.NoError(t, err)

		return ticket
	}

	save(true, "")
	assert.True(t, lastNews, "resolved")
	assert.Nil(t, seen().Resolution, "the notes are never the resolution")
	assert.Empty(t, seen().Messages)

	first := save(true, "Fixed the retro")
	assert.True(t, lastNews, "first given its resolution")
	require.NotNil(t, first.Resolution)
	assert.Equal(t, "Fixed the retro", *seen().Resolution)
	require.Len(t, seen().Messages, 1)
	assert.True(t, seen().Messages[0].IsResolution)
	assert.True(t, seen().Messages[0].FromAdmin)

	corrected := save(true, "Fixed last week's retro")
	assert.False(t, lastNews, "a correction is not news")
	assert.True(t, first.ResolvedAt.Equal(*corrected.ResolvedAt))
	assert.Equal(t, "Fixed last week's retro", *corrected.Resolution)
	require.Len(t, corrected.Messages, 1, "corrected rather than added to")
	assert.Equal(t, "Fixed last week's retro", *save(true, "").Resolution, "left as it is without one")

	_, err = users.ReplyToUserSupportTicket(ctx, ownerID, created.ID, "Still broken")
	require.NoError(t, err)
	assert.Nil(t, seen().Resolution, "no longer current once reopened")
	assert.Len(t, seen().Messages, 2)

	again := save(true, "Fixed for good")
	assert.Equal(t, "Fixed for good", *again.Resolution)
	require.Len(t, again.Messages, 3)

	assert.Nil(t, save(false, "ignored while open").Resolution)
	assert.Len(t, seen().Messages, 3)
	assert.Nil(t, save(true, "").Resolution, "resolving again doesn't bring the old one back")

	// an admin's form left open while the submitter replies doesn't resolve it over the reply
	seenAt := save(false, "").UpdatedAt
	_, err = users.ReplyToUserSupportTicket(ctx, ownerID, created.ID, "One more thing")
	require.NoError(t, err)
	now := time.Now()
	stale := &thunderdome.SupportTicket{ID: created.ID, FullName: "Ada", Email: "ada@example.com",
		Inquiry: "It does not work", ResolvedAt: &now, ResolvedBy: &adminID, SeenAt: &seenAt}
	_, err = admins.UpdateSupportTicket(ctx, stale)
	assert.ErrorIs(t, err, thunderdome.ErrSupportTicketChanged)
	assert.Nil(t, seen().ResolvedAt)

	latest := save(false, "").UpdatedAt
	stale.SeenAt = &latest
	_, err = admins.UpdateSupportTicket(ctx, stale)
	assert.NoError(t, err)
}
