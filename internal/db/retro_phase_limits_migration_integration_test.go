package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the version before the retro brainstorm time limit moved into phase_time_limits
const beforeRetroPhaseLimits = 20270201130000

func TestRetroBrainstormLimitMovesIntoPhaseLimits(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)

	// as retros and settings were before the upgrade
	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeRetroPhaseLimits))
	timed := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase_time_limit_min) VALUES ('timed', $1, 7) RETURNING id`, ownerID)
	untimed := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('untimed', $1) RETURNING id`, ownerID)
	settingsID := insertID(t, d, `INSERT INTO thunderdome.retro_settings (organization_id, phase_time_limit_min, join_code, facilitator_code) VALUES ($1, 12, '', '') RETURNING id`, orgID)
	require.NoError(t, goose.Up(d.DB, "migrations", goose.WithAllowMissing()))

	got, err := retros.RetroGetByID(timed, ownerID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 7}, got.PhaseTimeLimits)
	assert.Equal(t, 7, got.PhaseTimeLimitMin, "the older field is still served")
	assert.Equal(t, 7, got.PhaseTimeLimits.ForPhase("brainstorm"))

	got, err = retros.RetroGetByID(untimed, ownerID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.RetroPhaseLimits{}, got.PhaseTimeLimits)

	settings, err := retros.GetSettingsByID(ctx, settingsID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 12}, settings.PhaseTimeLimits)
	assert.Equal(t, int16(12), settings.PhaseTimeLimit)

	var columns int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = 'thunderdome' AND table_name IN ('retro', 'retro_settings') AND column_name = 'phase_time_limit_min'`).Scan(&columns))
	assert.Equal(t, 0, columns, "the single brainstorm column is gone")

	// and back again, the other phases' limits have nowhere to go
	_, err = d.DB.Exec(`UPDATE thunderdome.retro SET phase_time_limits = '{"brainstorm": 9, "group": 4}' WHERE id = $1`, timed)
	require.NoError(t, err)
	require.NoError(t, goose.DownTo(d.DB, "migrations", beforeRetroPhaseLimits))
	var brainstorm, settingsBrainstorm int
	require.NoError(t, d.DB.QueryRow(`SELECT phase_time_limit_min FROM thunderdome.retro WHERE id = $1`, timed).Scan(&brainstorm))
	require.NoError(t, d.DB.QueryRow(`SELECT phase_time_limit_min FROM thunderdome.retro_settings WHERE id = $1`, settingsID).Scan(&settingsBrainstorm))
	assert.Equal(t, 9, brainstorm)
	assert.Equal(t, 12, settingsBrainstorm)
}
