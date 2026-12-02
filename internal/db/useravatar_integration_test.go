package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestUserAvatars(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}
	userID := insertUser(t, d)
	setting := func() string {
		var avatar string
		require.NoError(t, d.DB.QueryRow(`SELECT avatar FROM thunderdome.users WHERE id = $1`, userID).Scan(&avatar))

		return avatar
	}
	updateProfile := func(avatar string) {
		require.NoError(t, users.UpdateUserProfile(ctx, userID, "integration", avatar, true, "", "en", "", "", "auto"))
	}
	first := thunderdome.UserAvatar{ContentType: "image/png", Data: []byte("first")}
	second := thunderdome.UserAvatar{ContentType: "image/png", Data: []byte("second")}

	_, err := users.GetUserAvatar(ctx, userID)
	assert.ErrorIs(t, err, thunderdome.ErrAvatarNotFound)

	// a profile can't claim a picture that isn't there
	updateProfile("upload-123")
	assert.Equal(t, "robohash", setting())

	firstSetting, err := users.SetUserAvatar(ctx, userID, first)
	require.NoError(t, err)
	assert.True(t, thunderdome.IsUploadedAvatar(firstSetting))
	assert.Equal(t, firstSetting, setting())
	got, err := users.GetUserAvatar(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, first, *got)

	// saving the profile keeps the picture, whatever avatar the form sent
	updateProfile("upload-123")
	assert.Equal(t, firstSetting, setting())
	require.NoError(t, users.UpdateUserProfileLdap(ctx, userID, "upload-123", true, "", "en", "", "", "auto"))
	assert.Equal(t, firstSetting, setting())
	require.NoError(t, users.UpdateUserAccount(ctx, userID, "integration", "", "upload-123", true, "", "en", "", "", "auto"))
	assert.Equal(t, firstSetting, setting())

	// a new picture replaces it, at a new address
	secondSetting, err := users.SetUserAvatar(ctx, userID, second)
	require.NoError(t, err)
	assert.NotEqual(t, firstSetting, secondSetting)
	got, err = users.GetUserAvatar(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, second, *got)
	var rows int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.user_avatar WHERE user_id = $1`, userID).Scan(&rows))
	assert.Equal(t, 1, rows)

	// choosing another avatar in the profile is allowed
	updateProfile("monsterid")
	assert.Equal(t, "monsterid", setting())

	// removing puts the default back, and is no error when there is nothing to remove
	_, err = users.SetUserAvatar(ctx, userID, first)
	require.NoError(t, err)
	require.NoError(t, users.DeleteUserAvatar(ctx, userID))
	assert.Equal(t, "robohash", setting())
	_, err = users.GetUserAvatar(ctx, userID)
	assert.ErrorIs(t, err, thunderdome.ErrAvatarNotFound)
	require.NoError(t, users.DeleteUserAvatar(ctx, userID))

	// removing doesn't touch an avatar that isn't a picture
	updateProfile("monsterid")
	require.NoError(t, users.DeleteUserAvatar(ctx, userID))
	assert.Equal(t, "monsterid", setting())

	// the picture goes with the user
	_, err = users.SetUserAvatar(ctx, userID, first)
	require.NoError(t, err)
	_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, userID)
	require.NoError(t, err)
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.user_avatar WHERE user_id = $1`, userID).Scan(&rows))
	assert.Equal(t, 0, rows)
}

func TestUserAvatarsKeptOutsideTheDatabase(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	inDatabase := &user.Service{DB: d.DB, Logger: d.Logger}
	inFiles := &user.Service{DB: d.DB, Logger: d.Logger, Storage: store}
	userID := insertUser(t, d)
	picture := func(s string) thunderdome.UserAvatar {
		return thunderdome.UserAvatar{ContentType: "image/png", Data: []byte(s)}
	}

	// one kept before files were
	_, err := inDatabase.SetUserAvatar(ctx, userID, picture("old"))
	require.NoError(t, err)
	got, err := inFiles.GetUserAvatar(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, "old", string(got.Data))
	assert.Equal(t, 0, filesIn(t, dir))

	// a new one goes to files, with nothing left in the row
	_, err = inFiles.SetUserAvatar(ctx, userID, picture("new"))
	require.NoError(t, err)
	assert.Equal(t, 1, filesIn(t, dir))
	var place string
	var inRow int
	require.NoError(t, d.DB.QueryRow(
		`SELECT storage, COALESCE(length(data), 0) FROM thunderdome.user_avatar WHERE user_id = $1`, userID,
	).Scan(&place, &inRow))
	assert.Equal(t, storage.Filesystem, place)
	assert.Zero(t, inRow)
	got, err = inFiles.GetUserAvatar(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, "new", string(got.Data))

	// replacing and removing take the bytes away
	_, err = inFiles.SetUserAvatar(ctx, userID, picture("newer"))
	require.NoError(t, err)
	assert.Equal(t, 1, filesIn(t, dir))
	require.NoError(t, inFiles.DeleteUserAvatar(ctx, userID))
	assert.Equal(t, 0, filesIn(t, dir))

	// bytes that are gone are a picture that isn't there
	_, err = inFiles.SetUserAvatar(ctx, userID, picture("lost"))
	require.NoError(t, err)
	var key string
	require.NoError(t, d.DB.QueryRow(`SELECT storage_key FROM thunderdome.user_avatar WHERE user_id = $1`, userID).Scan(&key))
	require.NoError(t, store.ActiveBackend().Delete(ctx, key))
	_, err = inFiles.GetUserAvatar(ctx, userID)
	assert.ErrorIs(t, err, thunderdome.ErrAvatarNotFound)
}

func TestUserAvatarsMovedAndSwept(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	users := &user.Service{DB: d.DB, Logger: d.Logger, Storage: store}
	userID := insertUser(t, d)

	// kept in the database first, as before files were set up
	_, err := (&user.Service{DB: d.DB, Logger: d.Logger}).SetUserAvatar(ctx, userID,
		thunderdome.UserAvatar{ContentType: "image/png", Data: []byte("pixels")})
	require.NoError(t, err)

	mover := &storage.Mover{DB: d.DB, Store: store, Logger: d.Logger}
	report, err := mover.Move(ctx, storage.MoveOptions{To: storage.Filesystem})
	require.NoError(t, err)
	assert.Equal(t, 1, report.Moved)
	assert.Zero(t, report.Failed)
	assert.Equal(t, 1, filesIn(t, dir))
	got, err := users.GetUserAvatar(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, "pixels", string(got.Data))

	// the sweep leaves what a row points to and removes what none does
	orphan, err := storage.NewKey(storage.KindUserAvatar)
	require.NoError(t, err)
	require.NoError(t, store.ActiveBackend().Put(ctx, orphan, "image/png", []byte("orphan")))
	assert.Equal(t, 2, filesIn(t, dir))
	// the grace is none, so that what was just kept is old enough
	sweeper := &storage.Sweeper{DB: d.DB, Store: store, Logger: d.Logger, Grace: time.Nanosecond}
	time.Sleep(10 * time.Millisecond)
	removed, err := sweeper.Sweep(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, removed)
	assert.Equal(t, 1, filesIn(t, dir))
	_, err = users.GetUserAvatar(ctx, userID)
	require.NoError(t, err)
}
