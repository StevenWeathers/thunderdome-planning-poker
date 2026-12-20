package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the version before support ticket text stopped being stored HTML escaped
const beforeSupportTextUnescape = 20261220165236

func TestSupportTicketTextIsUnescaped(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	userID := insertUser(t, d)

	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeSupportTextUnescape))
	stored := bluemonday.StrictPolicy().Sanitize("Ada O'Brien")
	ticketID := insertID(t, d, `INSERT INTO thunderdome.support_ticket (user_id, full_name, email, inquiry)
		VALUES ($1, $2, $3, $4) RETURNING id`, userID, stored,
		bluemonday.StrictPolicy().Sanitize("o'brien@example.com"),
		bluemonday.StrictPolicy().Sanitize("I can't see \"my\" games & retros\r\nI typed &lt; and &#39; myself"))
	_, err := d.DB.Exec(`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		VALUES ($1, 'SUPPORT_TICKET_NEW', $2, jsonb_build_object('name', $3::text))`, userID, ticketID, stored)
	require.NoError(t, err)
	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	ticket, err := (&admin.Service{DB: d.DB, Logger: d.Logger}).GetSupportTicketByID(ctx, ticketID)
	require.NoError(t, err)
	assert.Equal(t, "Ada O'Brien", ticket.FullName)
	assert.Equal(t, "o'brien@example.com", ticket.Email)
	// the sanitizer had already decoded entities that were typed, and unified line endings
	assert.Equal(t, "I can't see \"my\" games & retros\nI typed < and ' myself", ticket.Inquiry)
	var name string
	require.NoError(t, d.DB.QueryRow(`SELECT data->>'name' FROM thunderdome.notification WHERE reference_id = $1`,
		ticketID).Scan(&name))
	assert.Equal(t, "Ada O'Brien", name)
}

func TestSupportTicketKeepsWhenItWasResolved(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	firstAdmin := insertUser(t, d)
	secondAdmin := insertUser(t, d)
	ticketID := insertID(t, d, `INSERT INTO thunderdome.support_ticket (full_name, email, inquiry)
		VALUES ('Ada', 'ada@example.com', 'help') RETURNING id`)

	save := func(resolvedAt *time.Time, resolvedBy *string) *thunderdome.SupportTicket {
		_, err := svc.UpdateSupportTicket(ctx, &thunderdome.SupportTicket{
			ID: ticketID, FullName: "Ada", Email: "ada@example.com", Inquiry: "help",
			ResolvedAt: resolvedAt, ResolvedBy: resolvedBy,
		})
		require.NoError(t, err)
		ticket, err := svc.GetSupportTicketByID(ctx, ticketID)
		require.NoError(t, err)

		return ticket
	}
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	later := first.Add(time.Hour)

	resolved := save(&first, &firstAdmin)
	require.NotNil(t, resolved.ResolvedAt)
	assert.True(t, first.Equal(*resolved.ResolvedAt))

	again := save(&later, &secondAdmin)
	assert.True(t, first.Equal(*again.ResolvedAt), "an update of a resolved ticket keeps when it was resolved")
	assert.Equal(t, firstAdmin, *again.ResolvedBy)

	reopened := save(nil, nil)
	assert.Nil(t, reopened.ResolvedAt)
	assert.Nil(t, reopened.ResolvedBy)

	resolved = save(&later, &secondAdmin)
	assert.True(t, later.Equal(*resolved.ResolvedAt))
	assert.Equal(t, secondAdmin, *resolved.ResolvedBy)
}
