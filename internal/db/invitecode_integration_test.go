package db_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/invitecode"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestInviteCodes(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	codes := &invitecode.Service{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('codes') RETURNING id`)

	inviteID, err := teams.TeamInviteUser(ctx, teamID, "invitee@example.com", "MEMBER")
	require.NoError(t, err)

	t.Run("an invite lasts longer than its code", func(t *testing.T) {
		invite, err := teams.TeamUserGetInviteByID(ctx, inviteID)
		require.NoError(t, err)
		assert.True(t, invite.ExpireDate.After(invite.CreatedDate.AddDate(0, 0, 29)))
	})

	code, err := codes.InviteCodeIssue(ctx, thunderdome.InviteKindTeam, inviteID)
	require.NoError(t, err)
	assert.Len(t, code, thunderdome.InviteCodeLength)

	t.Run("a code opens its invite", func(t *testing.T) {
		got, err := codes.InviteCodeResolve(ctx, thunderdome.InviteKindTeam, code)
		require.NoError(t, err)
		assert.Equal(t, inviteID, got)
	})

	t.Run("only the hash is stored", func(t *testing.T) {
		var plain int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.invite_code WHERE encode(code_hash, 'hex') = $1`, code,
		).Scan(&plain))
		assert.Zero(t, plain)
	})

	t.Run("a code opens only the kind it was issued for", func(t *testing.T) {
		_, err := codes.InviteCodeResolve(ctx, thunderdome.InviteKindProject, code)
		assert.ErrorIs(t, err, thunderdome.ErrInviteNotFound)
	})

	t.Run("an unknown code opens nothing", func(t *testing.T) {
		_, err := codes.InviteCodeResolve(ctx, thunderdome.InviteKindTeam, "00"+code[2:])
		assert.ErrorIs(t, err, thunderdome.ErrInviteNotFound)
	})

	t.Run("issuing another code revokes the last", func(t *testing.T) {
		next, err := codes.InviteCodeIssue(ctx, thunderdome.InviteKindTeam, inviteID)
		require.NoError(t, err)
		assert.NotEqual(t, code, next)

		_, err = codes.InviteCodeResolve(ctx, thunderdome.InviteKindTeam, code)
		assert.ErrorIs(t, err, thunderdome.ErrInviteNotFound)
		got, err := codes.InviteCodeResolve(ctx, thunderdome.InviteKindTeam, next)
		require.NoError(t, err)
		assert.Equal(t, inviteID, got)
		code = next
	})

	t.Run("an expired code opens nothing", func(t *testing.T) {
		_, err := d.DB.Exec(
			`UPDATE thunderdome.invite_code SET expire_date = NOW() - INTERVAL '1 minute' WHERE invite_id = $1`, inviteID)
		require.NoError(t, err)

		_, err = codes.InviteCodeResolve(ctx, thunderdome.InviteKindTeam, code)
		assert.ErrorIs(t, err, thunderdome.ErrInviteNotFound)

		// the invite itself stays and takes a fresh code
		_, err = teams.TeamUserGetInviteByID(ctx, inviteID)
		require.NoError(t, err)
		code, err = codes.InviteCodeIssue(ctx, thunderdome.InviteKindTeam, inviteID)
		require.NoError(t, err)
		_, err = codes.InviteCodeResolve(ctx, thunderdome.InviteKindTeam, code)
		require.NoError(t, err)
	})

	t.Run("verifying an email needs the account to have it", func(t *testing.T) {
		userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ('invitee', 'Invitee@Example.com', 'REGISTERED', false) RETURNING id`)
		verified := func() bool {
			var v bool
			require.NoError(t, d.DB.QueryRow(`SELECT verified FROM thunderdome.users WHERE id = $1`, userID).Scan(&v))
			return v
		}

		require.NoError(t, codes.InviteCodeVerifyEmail(ctx, userID, "someone-else@example.com"))
		assert.False(t, verified())

		require.NoError(t, codes.InviteCodeVerifyEmail(ctx, userID, "invitee@example.com"))
		assert.True(t, verified())
	})
}

func TestInviteSendQueue(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	codes := &invitecode.Service{DB: d.DB, Logger: d.Logger}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('queue') RETURNING id`)
	teamInvite := insertID(t, d, `INSERT INTO thunderdome.team_user_invite (team_id, email) VALUES ($1, 'a@example.com') RETURNING invite_id`, teamID)
	projectInvite := insertID(t, d, `INSERT INTO thunderdome.team_user_invite (team_id, email) VALUES ($1, 'b@example.com') RETURNING invite_id`, teamID)
	for _, id := range []string{teamInvite, projectInvite} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.invite_send (kind, invite_id) VALUES ($1, $2)`,
			map[bool]string{true: thunderdome.InviteKindTeam, false: thunderdome.InviteKindProject}[id == teamInvite], id)
		require.NoError(t, err)
	}
	kinds := []string{thunderdome.InviteKindTeam}
	const maxAttempts = 5
	retryDelay := 15 * time.Minute

	t.Run("claims only the kinds asked for, and counts the attempt", func(t *testing.T) {
		claimed, err := codes.InviteSendClaim(ctx, kinds, maxAttempts, retryDelay, 10)
		require.NoError(t, err)
		require.Len(t, claimed, 1)
		assert.Equal(t, teamInvite, claimed[0].InviteID)

		var attempts int
		require.NoError(t, d.DB.QueryRow(`SELECT attempts FROM thunderdome.invite_send WHERE invite_id = $1`, teamInvite).Scan(&attempts))
		assert.Equal(t, 1, attempts)
	})

	t.Run("a failed one waits before it is tried again", func(t *testing.T) {
		require.NoError(t, codes.InviteSendFailed(ctx, thunderdome.InviteKindTeam, teamInvite, "smtp timeout"))

		claimed, err := codes.InviteSendClaim(ctx, kinds, maxAttempts, retryDelay, 10)
		require.NoError(t, err)
		assert.Empty(t, claimed)

		_, err = d.DB.Exec(`UPDATE thunderdome.invite_send SET last_attempt_date = NOW() - INTERVAL '1 hour' WHERE invite_id = $1`, teamInvite)
		require.NoError(t, err)
		claimed, err = codes.InviteSendClaim(ctx, kinds, maxAttempts, retryDelay, 10)
		require.NoError(t, err)
		assert.Len(t, claimed, 1)
	})

	t.Run("it gives up after its attempts", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.invite_send SET attempts = $2, last_attempt_date = NOW() - INTERVAL '1 day'
			WHERE invite_id = $1`, teamInvite, maxAttempts)
		require.NoError(t, err)

		claimed, err := codes.InviteSendClaim(ctx, kinds, maxAttempts, retryDelay, 10)
		require.NoError(t, err)
		assert.Empty(t, claimed)
	})

	t.Run("a sent one is not claimed again, and a gone one is dropped", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.invite_send SET attempts = 0, last_attempt_date = NULL WHERE invite_id = $1`, teamInvite)
		require.NoError(t, err)
		require.NoError(t, codes.InviteSendSent(ctx, thunderdome.InviteKindTeam, teamInvite))

		claimed, err := codes.InviteSendClaim(ctx, kinds, maxAttempts, retryDelay, 10)
		require.NoError(t, err)
		assert.Empty(t, claimed)

		require.NoError(t, codes.InviteSendGone(ctx, thunderdome.InviteKindProject, projectInvite))
		var left int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.invite_send WHERE invite_id = $1`, projectInvite).Scan(&left))
		assert.Zero(t, left)
	})
}

func TestInviteSendQueueFailedEmail(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	codes := &invitecode.Service{DB: d.DB, Logger: d.Logger}
	inviteID := "7f4a0d4e-0a4b-4d52-8f0e-2c7f1f1c9a11"
	kinds := []string{thunderdome.InviteKindTeam}

	row := func() (attempts int, lastError string, sent bool) {
		require.NoError(t, d.DB.QueryRow(
			`SELECT attempts, last_error, sent_date IS NOT NULL FROM thunderdome.invite_send WHERE invite_id = $1`,
			inviteID,
		).Scan(&attempts, &lastError, &sent))

		return attempts, lastError, sent
	}

	due := func() {
		_, err := d.DB.Exec(`UPDATE thunderdome.invite_send SET last_attempt_date = NOW() - INTERVAL '2 hours',
			created_date = NOW() - INTERVAL '3 hours' WHERE invite_id = $1`, inviteID)
		require.NoError(t, err)
	}

	t.Run("queues it to be claimed after the retry delay", func(t *testing.T) {
		require.NoError(t, codes.InviteSendQueue(ctx, thunderdome.InviteKindTeam, inviteID, "smtp timeout"))

		attempts, lastError, sent := row()
		assert.Zero(t, attempts)
		assert.Equal(t, "smtp timeout", lastError)
		assert.False(t, sent)

		claimed, err := codes.InviteSendClaim(ctx, kinds, 5, time.Hour, 10)
		require.NoError(t, err)
		assert.Empty(t, claimed)

		due()
		claimed, err = codes.InviteSendClaim(ctx, kinds, 5, time.Hour, 10)
		require.NoError(t, err)
		assert.Len(t, claimed, 1)
	})

	t.Run("a send under way when it is queued again does not mark it sent", func(t *testing.T) {
		require.NoError(t, codes.InviteSendQueue(ctx, thunderdome.InviteKindTeam, inviteID, "refused"))
		require.NoError(t, codes.InviteSendSent(ctx, thunderdome.InviteKindTeam, inviteID))

		_, _, sent := row()
		assert.False(t, sent)
	})

	t.Run("one already sent or given up on starts over", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.invite_send SET attempts = 5, sent_date = NOW() WHERE invite_id = $1`, inviteID)
		require.NoError(t, err)

		require.NoError(t, codes.InviteSendQueue(ctx, thunderdome.InviteKindTeam, inviteID, "refused"))

		attempts, lastError, sent := row()
		assert.Zero(t, attempts)
		assert.Equal(t, "refused", lastError)
		assert.False(t, sent)
	})

	t.Run("a long reason is cut without breaking a character", func(t *testing.T) {
		require.NoError(t, codes.InviteSendQueue(ctx, thunderdome.InviteKindTeam, inviteID, strings.Repeat("é", 400)))

		_, lastError, _ := row()
		assert.Equal(t, strings.Repeat("é", 250), lastError)
	})
}
