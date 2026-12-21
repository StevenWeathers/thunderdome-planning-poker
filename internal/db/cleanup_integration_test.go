package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCleanupPreviewMatchesDelete(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	games := &poker.Service{DB: d.DB, Logger: d.Logger}
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	storyboards := &storyboard.Service{DB: d.DB, Logger: d.Logger}

	owner := insertID(t, d,
		`INSERT INTO thunderdome.users (name, type) VALUES ('integration', 'REGISTERED') RETURNING id`)
	// two past the age and one inside it, of each kind
	for _, age := range []int{90, 31, 29} {
		insertID(t, d, `INSERT INTO thunderdome.users (name, type, last_active)
			VALUES ('integration', 'GUEST', NOW() - $1 * INTERVAL '1 day') RETURNING id`, age)
		insertID(t, d, `INSERT INTO thunderdome.poker (owner_id, name, last_active)
			VALUES ($1, 'integration', NOW() - $2 * INTERVAL '1 day') RETURNING id`, owner, age)
		insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name, updated_date)
			VALUES ($1, 'integration', NOW() - $2 * INTERVAL '1 day') RETURNING id`, owner, age)
		insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name, updated_date)
			VALUES ($1, 'integration', NOW() - $2 * INTERVAL '1 day') RETURNING id`, owner, age)
	}
	// an old guest who paid before guests were refused is kept
	subscribed := insertID(t, d, `INSERT INTO thunderdome.users (name, type, last_active)
		VALUES ('integration', 'GUEST', NOW() - INTERVAL '90 days') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.subscription (user_id, customer_id, subscription_id, type)
		VALUES ($1, 'cus_1', 'sub_1', 'user') RETURNING id`, subscribed)

	tests := []struct {
		name    string
		preview func(context.Context, int) (*thunderdome.CleanupPreview, error)
		clean   func(context.Context, int) (int64, error)
	}{
		{name: "guests", preview: users.PreviewCleanGuests, clean: users.CleanGuests},
		{name: "games", preview: games.PreviewPurgeOldGames, clean: games.PurgeOldGames},
		{name: "retros", preview: retros.PreviewCleanRetros, clean: retros.CleanRetros},
		{name: "storyboards", preview: storyboards.PreviewCleanStoryboards, clean: storyboards.CleanStoryboards},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			preview, err := tt.preview(ctx, 30)
			require.NoError(t, err)
			assert.Equal(t, 2, preview.Count)
			assert.WithinDuration(t, time.Now().AddDate(0, 0, -30), preview.Cutoff, 2*time.Hour)

			deleted, err := tt.clean(ctx, 30)
			require.NoError(t, err)
			assert.EqualValues(t, preview.Count, deleted)

			after, err := tt.preview(ctx, 30)
			require.NoError(t, err)
			assert.Zero(t, after.Count)
		})
	}
}

// the Maintenance page warns of this
func TestCleanGuestsDeletesWhatTheyOwn(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}

	guest := insertID(t, d, `INSERT INTO thunderdome.users (name, type, last_active)
		VALUES ('integration', 'GUEST', NOW() - INTERVAL '90 days') RETURNING id`)
	for _, table := range []string{"poker", "retro", "storyboard"} {
		insertID(t, d, `INSERT INTO thunderdome.`+table+` (owner_id, name) VALUES ($1, 'integration') RETURNING id`, guest)
	}

	_, err := users.CleanGuests(ctx, 30)
	require.NoError(t, err)

	var owned int
	require.NoError(t, d.DB.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM thunderdome.poker)
		+ (SELECT COUNT(*) FROM thunderdome.retro) + (SELECT COUNT(*) FROM thunderdome.storyboard)`).Scan(&owned))
	assert.Zero(t, owned)
}
