package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
)

func TestOnlyParticipantsAndTeamMembersBecomeFacilitators(t *testing.T) {
	d := testDB(t)
	ownerID := insertUser(t, d)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	games := &poker.Service{DB: d.DB, Logger: d.Logger}
	boards := &storyboard.Service{DB: d.DB, Logger: d.Logger}
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	sessions := []struct {
		table  string
		insert string
		args   []any
		add    func(sessionID string, userID string) error
	}{
		{table: "poker", insert: `INSERT INTO thunderdome.poker (owner_id, name, estimation_scale_id)
			VALUES ($1, 'integration', $2) RETURNING id`, args: []any{ownerID, scaleID},
			add: func(id string, userID string) error { _, err := games.AddFacilitator(id, userID); return err }},
		{table: "retro", insert: `INSERT INTO thunderdome.retro (owner_id, name) VALUES ($1, 'integration') RETURNING id`,
			args: []any{ownerID},
			add:  func(id string, userID string) error { _, err := retros.RetroFacilitatorAdd(id, userID); return err }},
		{table: "storyboard", insert: `INSERT INTO thunderdome.storyboard (owner_id, name)
			VALUES ($1, 'integration') RETURNING id`, args: []any{ownerID},
			add: func(id string, userID string) error {
				_, err := boards.StoryboardFacilitatorAdd(id, userID)
				return err
			}},
	}

	for _, s := range sessions {
		t.Run(s.table, func(t *testing.T) {
			sessionID := insertID(t, d, s.insert, s.args...)
			strangerID, participantID, memberID := insertUser(t, d), insertUser(t, d), insertUser(t, d)
			teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
			_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
				teamID, memberID)
			require.NoError(t, err)
			_, err = d.DB.Exec(`UPDATE thunderdome.`+s.table+` SET team_id = $2 WHERE id = $1`, sessionID, teamID)
			require.NoError(t, err)
			_, err = d.DB.Exec(`INSERT INTO thunderdome.`+s.table+`_user (`+s.table+`_id, user_id) VALUES ($1, $2)`,
				sessionID, participantID)
			require.NoError(t, err)
			facilitates := func(userID string) int {
				return count(t, d, `SELECT count(*) FROM thunderdome.`+s.table+`_facilitator
					WHERE `+s.table+`_id = $1 AND user_id = $2`, sessionID, userID)
			}

			assert.Error(t, s.add(sessionID, strangerID), "stranger")
			assert.Equal(t, 0, facilitates(strangerID), "stranger")
			for name, userID := range map[string]string{"owner": ownerID, "participant": participantID, "member": memberID} {
				// the storyboard is reloaded after adding, which isn't what is under test
				_ = s.add(sessionID, userID)
				assert.Equal(t, 1, facilitates(userID), name)
			}
		})
	}
}

func TestGroupVotesStayInTheRetro(t *testing.T) {
	d := testDB(t)
	userID := insertUser(t, d)
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	newRetro := func() (string, string) {
		retroID := insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name, phase, max_votes)
			VALUES ($1, 'integration', 'vote', 3) RETURNING id`, userID)

		return retroID, insertID(t, d, `INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id`, retroID)
	}
	retroID, groupID := newRetro()
	_, otherGroupID := newRetro()
	_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id, active) VALUES ($1, $2, TRUE)`,
		retroID, userID)
	require.NoError(t, err)

	_, err = retros.GroupUserVote(retroID, otherGroupID, userID)
	assert.Error(t, err)
	_, err = retros.GroupUserVote(retroID, groupID, userID)
	assert.NoError(t, err)
	assert.Equal(t, 1, count(t, d, `SELECT count(*) FROM thunderdome.retro_group_vote WHERE retro_id = $1`, retroID))
}

func TestGoalPersonasBelongToTheirGoal(t *testing.T) {
	d := testDB(t)
	userID := insertUser(t, d)
	boards := &storyboard.Service{DB: d.DB, Logger: d.Logger}
	newGoal := func() (string, string) {
		boardID := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name)
			VALUES ($1, 'integration') RETURNING id`, userID)

		return boardID, insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
	}
	boardID, _ := newGoal()
	otherBoardID, otherGoalID := newGoal()
	personaID := insertID(t, d, `INSERT INTO thunderdome.storyboard_persona (storyboard_id, name, role, description)
		VALUES ($1, 'private', 'role', '') RETURNING id`, otherBoardID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.storyboard_goal_persona (goal_id, persona_id) VALUES ($1, $2)`,
		otherGoalID, personaID)
	require.NoError(t, err)

	goals := boards.GetStoryboardGoals(boardID)
	require.Len(t, goals, 1)
	assert.Empty(t, goals[0].Personas)

	goals = boards.GetStoryboardGoals(otherBoardID)
	require.Len(t, goals, 1)
	assert.Len(t, goals[0].Personas, 1)
}

func TestExpiredInvitesAreNotFound(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	deptID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'integration') RETURNING id`, orgID)

	teamInvite, err := teams.TeamInviteUser(ctx, teamID, "invited@example.com", "MEMBER")
	require.NoError(t, err)
	deptInvite, err := orgs.DepartmentInviteUser(ctx, deptID, "invited@example.com", "MEMBER")
	require.NoError(t, err)

	_, err = teams.TeamUserGetInviteByID(ctx, teamInvite)
	assert.NoError(t, err)
	_, err = orgs.DepartmentUserGetInviteByID(ctx, deptInvite)
	assert.NoError(t, err)

	for _, table := range []string{"team_user_invite", "department_user_invite"} {
		_, err = d.DB.Exec(`UPDATE thunderdome.` + table + ` SET expire_date = NOW() - INTERVAL '1 minute'`)
		require.NoError(t, err)
	}

	_, err = teams.TeamUserGetInviteByID(ctx, teamInvite)
	assert.Error(t, err)
	_, err = orgs.DepartmentUserGetInviteByID(ctx, deptInvite)
	assert.Error(t, err)
}
