package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroCompletedEmailUsers(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}

	owner := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('Owner', 'retro-owner@example.com', 'REGISTERED', true) RETURNING id`)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('emails', $1) RETURNING id`, owner)
	join := func(name string, email string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1, NULLIF($2, ''), 'REGISTERED', true) RETURNING id`, name, email)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, retroID, id)
		require.NoError(t, err)

		return id
	}
	join("Default", "retro-default@example.com")
	join("NoEmail", "")
	optedOut := join("OptedOut", "retro-out@example.com")
	require.NoError(t, notifications.SetItemEmailPreferences(ctx, optedOut,
		thunderdome.ItemEmailPreferences{Assigned: true, Retros: false}))
	optedIn := join("OptedIn", "retro-in@example.com")
	require.NoError(t, notifications.SetItemEmailPreferences(ctx, optedIn,
		thunderdome.ItemEmailPreferences{Retros: true}))

	users, err := retros.RetroGetCompletedEmailUsers(ctx, retroID)
	require.NoError(t, err)

	emails := make([]string, 0, len(users))
	for _, u := range users {
		emails = append(emails, u.Email)
	}
	assert.Equal(t, []string{"retro-default@example.com", "retro-in@example.com"}, emails,
		"a person with no saved choice is emailed, and who turned retros off or has no email isn't")
}
