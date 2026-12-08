package db_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// runConcurrently starts every func at once and returns what each returned. The pool is warmed up first, otherwise
// connection setup staggers the funcs and they run one after the other.
func runConcurrently(t *testing.T, d *db.Service, fns ...func() error) []error {
	t.Helper()

	warm := make([]func() error, len(fns))
	for i := range warm {
		warm[i] = func() error {
			_, err := d.DB.Exec(`SELECT pg_sleep(0.2)`)
			return err
		}
	}
	if len(fns) > 0 {
		for _, err := range startTogether(warm...) {
			require.NoError(t, err)
		}
	}

	return startTogether(fns...)
}

func startTogether(fns ...func() error) []error {
	errs := make([]error, len(fns))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Go(func() {
			<-start
			errs[i] = fn()
		})
	}
	close(start)
	wg.Wait()

	return errs
}

func TestRetroVotesStayWithinTheLimit(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	userID := insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase, max_votes, allow_cumulative_voting)
		VALUES ('integration', $1, 'vote', 1, TRUE) RETURNING id`, userID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id, active) VALUES ($1, $2, TRUE)`,
		retroID, userID)
	require.NoError(t, err)
	groupA := insertID(t, d, `INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id`, retroID)
	groupB := insertID(t, d, `INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id`, retroID)

	vote := func(groupID string) func() error {
		return func() error {
			_, err := retros.GroupUserVote(retroID, groupID, userID)
			return err
		}
	}
	// a handful of simultaneous votes for one allowed vote: only one may land
	errs := runConcurrently(t, d, vote(groupA), vote(groupB), vote(groupA), vote(groupB), vote(groupA), vote(groupB))

	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
		} else {
			assert.ErrorIs(t, err, thunderdome.ErrRetroVoteLimitExceeded)
		}
	}
	assert.Equal(t, 1, succeeded, "votes accepted")
	assert.Equal(t, 1, count(t, d,
		`SELECT COALESCE(SUM(vote_count), 0) FROM thunderdome.retro_group_vote WHERE retro_id = $1`, retroID))
}

func TestRetroVoteErrorsAreDomainErrors(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	userID, strangerID := insertUser(t, d), insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase, max_votes)
		VALUES ('integration', $1, 'brainstorm', 3) RETURNING id`, userID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id, active) VALUES ($1, $2, TRUE)`,
		retroID, userID)
	require.NoError(t, err)
	groupID := insertID(t, d, `INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id`, retroID)

	_, err = retros.GroupUserVote(retroID, groupID, strangerID)
	assert.ErrorIs(t, err, thunderdome.ErrRetroVoteUnauthorized)

	_, err = retros.GroupUserVote(retroID, groupID, userID)
	assert.ErrorIs(t, err, thunderdome.ErrRetroVotePhaseNotActive)

	_, err = d.DB.Exec(`UPDATE thunderdome.retro SET phase = 'vote' WHERE id = $1`, retroID)
	require.NoError(t, err)
	_, err = retros.GroupUserVote(retroID, groupID, userID)
	require.NoError(t, err)
	_, err = retros.GroupUserVote(retroID, groupID, userID)
	assert.ErrorIs(t, err, thunderdome.ErrRetroVoteAlreadyCast)
}

func TestRetroAdvancePhaseRejectsUnknownPhases(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('integration', $1) RETURNING id`,
		ownerID)

	for _, phase := range []string{"", "nope", "VOTE", "group "} {
		_, err := retros.RetroAdvancePhase(retroID, phase)
		assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhase, "phase %q", phase)
	}

	// known phases still work in any direction, as the facilitator controls allow
	for _, phase := range []string{"vote", "brainstorm", "completed", "intro"} {
		got, err := retros.RetroAdvancePhase(retroID, phase)
		require.NoError(t, err, "phase %q", phase)
		assert.Equal(t, phase, got.Phase)
	}
}

func TestRetroReadyUsersAreNotDuplicated(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	userID, otherID := insertUser(t, d), insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('integration', $1) RETURNING id`,
		userID)

	for range 3 {
		ready, err := retros.MarkUserReady(retroID, userID)
		require.NoError(t, err)
		assert.Equal(t, []string{userID}, ready)
	}
	ready, err := retros.MarkUserReady(retroID, otherID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{userID, otherID}, ready)

	ready, err = retros.UnmarkUserReady(retroID, userID)
	require.NoError(t, err)
	assert.Equal(t, []string{otherID}, ready)
}

func TestRetroKeepsItsLastFacilitator(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	userA, userB := insertUser(t, d), insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('integration', $1) RETURNING id`,
		userA)
	for _, id := range []string{userA, userB} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_facilitator (retro_id, user_id) VALUES ($1, $2)`, retroID, id)
		require.NoError(t, err)
	}

	remove := func(userID string) func() error {
		return func() error {
			_, err := retros.RetroFacilitatorRemove(retroID, userID)
			return err
		}
	}
	// each facilitator removing the other at the same moment must not leave the retro without one
	errs := runConcurrently(t, d, remove(userA), remove(userB))

	failed := 0
	for _, err := range errs {
		if err != nil {
			failed++
			assert.EqualError(t, err, "ONLY_FACILITATOR")
		}
	}
	assert.Equal(t, 1, failed, "removals refused")
	assert.Equal(t, 1, count(t, d, `SELECT count(*) FROM thunderdome.retro_facilitator WHERE retro_id = $1`, retroID))
}

func TestRetroWriteFailuresAreReturned(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id) VALUES ('integration', $1) RETURNING id`,
		ownerID)
	const unknownUser = "00000000-0000-0000-0000-000000000000"

	t.Run("an item that can't be stored leaves no group behind", func(t *testing.T) {
		groups := func() int {
			return count(t, d, `SELECT count(*) FROM thunderdome.retro_group WHERE retro_id = $1`, retroID)
		}
		before := groups()

		_, err := retros.CreateRetroItem(retroID, unknownUser, "worked", "content")

		assert.Error(t, err)
		assert.Equal(t, before, groups())
	})

	t.Run("a stored item adds its own group", func(t *testing.T) {
		items, err := retros.CreateRetroItem(retroID, ownerID, "worked", "content")

		require.NoError(t, err)
		assert.Len(t, items, 1)
	})

	t.Run("actions for a missing retro are an error", func(t *testing.T) {
		_, err := retros.CreateRetroAction(unknownUser, ownerID, "do it", "", "", nil)
		assert.Error(t, err)
	})

	t.Run("actions are created, updated and deleted", func(t *testing.T) {
		actions, err := retros.CreateRetroAction(retroID, ownerID, "do it", "", "", nil)
		require.NoError(t, err)
		require.Len(t, actions, 1)

		actions, err = retros.UpdateRetroAction(retroID, actions[0].ID, "done it", true, nil)
		require.NoError(t, err)
		assert.True(t, actions[0].Completed)

		actions, err = retros.DeleteRetroAction(retroID, ownerID, actions[0].ID)
		require.NoError(t, err)
		assert.Empty(t, actions)
	})
}

func TestGetActiveRetrosReturnsRetros(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)
	retroID := insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, template_id)
		VALUES ('integration active', $1, $2) RETURNING id`, ownerID, templateID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id, active) VALUES ($1, $2, TRUE)`,
		retroID, ownerID)
	require.NoError(t, err)

	got, _, err := retros.GetActiveRetros(1000, 0)

	require.NoError(t, err)
	var found bool
	for _, r := range got {
		if r.ID == retroID {
			found = true
			assert.NotNil(t, r.Template)
		}
	}
	assert.True(t, found, "active retro in the list")
}

func TestRetroAutoAdvanceHappensOnce(t *testing.T) {
	d := testDB(t)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	newRetro := func(phase string) string {
		return insertID(t, d, `INSERT INTO thunderdome.retro (name, owner_id, phase) VALUES ('integration', $1, $2) RETURNING id`,
			ownerID, phase)
	}

	t.Run("simultaneous advances from several facilitators move the phase once", func(t *testing.T) {
		retroID := newRetro("brainstorm")
		advance := func() error {
			_, err := retros.RetroAutoAdvancePhase(retroID, "group")
			return err
		}

		errs := runConcurrently(t, d, advance, advance, advance)

		advanced := 0
		for _, err := range errs {
			if err == nil {
				advanced++
			} else {
				assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseAlreadyChanged)
			}
		}
		assert.Equal(t, 1, advanced, "advances applied")
	})

	t.Run("a late advance does not restart the phase", func(t *testing.T) {
		retroID := newRetro("brainstorm")
		_, err := retros.RetroAutoAdvancePhase(retroID, "group")
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.retro SET ready_users = '["someone"]'::jsonb WHERE id = $1`, retroID)
		require.NoError(t, err)

		_, err = retros.RetroAutoAdvancePhase(retroID, "group")

		assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseAlreadyChanged)
		assert.Equal(t, 1, count(t, d, `SELECT jsonb_array_length(ready_users) FROM thunderdome.retro WHERE id = $1`, retroID))
	})

	t.Run("only the step after the current phase is automatic", func(t *testing.T) {
		retroID := newRetro("brainstorm")

		_, err := retros.RetroAutoAdvancePhase(retroID, "vote")
		assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseAlreadyChanged)
		_, err = retros.RetroAutoAdvancePhase(retroID, "intro")
		assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhase)
		_, err = retros.RetroAutoAdvancePhase(retroID, "nope")
		assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhase)
	})

	t.Run("a facilitator can still jump to any phase", func(t *testing.T) {
		retroID := newRetro("brainstorm")

		got, err := retros.RetroAdvancePhase(retroID, "completed")

		require.NoError(t, err)
		assert.Equal(t, "completed", got.Phase)
	})
}
