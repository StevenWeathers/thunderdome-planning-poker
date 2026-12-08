package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroRoti(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	guestID := insertUser(t, d)
	outsiderID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)

	r, err := retros.CreateRetro(ctx, ownerID, "", "roti", "", "", 3, "visible",
		false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, r.ID, guestID)
	require.NoError(t, err)

	t.Run("is not taken before the retro is completed", func(t *testing.T) {
		err := retros.RetroSubmitRoti(ctx, r.ID, ownerID, 4)

		assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseLocked)
	})

	_, err = d.DB.Exec(`UPDATE thunderdome.retro SET phase = 'completed' WHERE id = $1`, r.ID)
	require.NoError(t, err)

	t.Run("refuses scores off the scale", func(t *testing.T) {
		for _, score := range []int{-1, 0, 6} {
			assert.ErrorIs(t, retros.RetroSubmitRoti(ctx, r.ID, ownerID, score), thunderdome.ErrRetroRotiInvalid)
		}
	})

	t.Run("refuses someone who was not in the retro", func(t *testing.T) {
		err := retros.RetroSubmitRoti(ctx, r.ID, outsiderID, 3)

		assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseLocked)
	})

	t.Run("counts each score and tells each person their own", func(t *testing.T) {
		require.NoError(t, retros.RetroSubmitRoti(ctx, r.ID, ownerID, 4))
		require.NoError(t, retros.RetroSubmitRoti(ctx, r.ID, guestID, 2))

		roti, err := retros.GetRetroRoti(ctx, r.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, []int{0, 1, 0, 1, 0}, roti.Counts)
		assert.Equal(t, 4, roti.Mine)

		roti, err = retros.GetRetroRoti(ctx, r.ID, outsiderID)
		require.NoError(t, err)
		assert.Equal(t, 0, roti.Mine)
		assert.Equal(t, []int{0, 1, 0, 1, 0}, roti.Counts)
	})

	t.Run("a person can change their score but not add another", func(t *testing.T) {
		require.NoError(t, retros.RetroSubmitRoti(ctx, r.ID, ownerID, 5))

		roti, err := retros.GetRetroRoti(ctx, r.ID, ownerID)
		require.NoError(t, err)
		assert.Equal(t, []int{0, 1, 0, 0, 1}, roti.Counts)
		assert.Equal(t, 5, roti.Mine)
		assert.Equal(t, 2, count(t, d, `SELECT count(*) FROM thunderdome.retro_roti WHERE retro_id = $1`, r.ID))
	})

	t.Run("comes with the retro", func(t *testing.T) {
		got, err := retros.RetroGetByID(r.ID, guestID)
		require.NoError(t, err)

		assert.Equal(t, 2, got.Roti.Mine)
		assert.Equal(t, []int{0, 1, 0, 0, 1}, got.Roti.Counts)
	})

	t.Run("goes with the retro", func(t *testing.T) {
		require.NoError(t, retros.RetroDelete(r.ID))

		assert.Equal(t, 0, count(t, d, `SELECT count(*) FROM thunderdome.retro_roti WHERE retro_id = $1`, r.ID))
	})
}
