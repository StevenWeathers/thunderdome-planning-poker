package db_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDisabledMembersInReportingLinesAndLists(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	organizations := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	storyboards := &storyboard.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	f := newProjectFixture(insert)
	admin, lead, report := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	// guests are never offered for mentions
	exec(t, `UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = ANY($1::text[]::uuid[])`,
		[]string{admin, lead, report})
	for userID, role := range map[string]string{admin: "ADMIN", lead: "MEMBER", report: "MEMBER"} {
		exec(t, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
			f.org, userID, role)
		exec(t, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, userID)
	}
	exec(t, `INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.dept, lead)
	role := insert(`INSERT INTO thunderdome.organization_role (organization_id, department_id, name, kind)
		VALUES ($1, $2, 'Lead', 'reporting') RETURNING id`, f.org, f.dept)
	exec(t, `INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
		VALUES ($1, $2, $3, $4, 'Lead', 'reporting', TRUE)`, f.org, report, lead, role)

	// a retro and storyboard of the team that the lead joined, with an action given to them
	retroID := insert(`INSERT INTO thunderdome.retro (name, owner_id, team_id) VALUES ('integration', $1, $2)
		RETURNING id`, admin, f.team)
	exec(t, `INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, retroID, lead)
	actionID := insert(`INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, 'action') RETURNING id`,
		retroID)
	exec(t, `INSERT INTO thunderdome.retro_action_assignee (action_id, user_id) VALUES ($1, $2)`, actionID, lead)
	boardID := insert(`INSERT INTO thunderdome.storyboard (name, owner_id, team_id) VALUES ('integration', $1, $2)
		RETURNING id`, admin, f.team)
	exec(t, `INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`, boardID, lead)

	exec(t, `INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id) VALUES ($1, $2, $3)`,
		f.org, lead, role)

	// an item the lead reported and was given
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	input := thunderdome.ItemInput{
		Title: "reported", TypeID: findLookup(lookups.Types, "story").ID, AssigneeIDs: []string{lead}, ActorID: lead,
	}
	require.NoError(t, input.Normalize())
	item, err := items.CreateItem(ctx, f.teamProject, lead, input)
	require.NoError(t, err)

	parked, err := (&team.CheckinService{DB: d.DB, Logger: d.Logger}).ParkingLotCreate(ctx, f.team, admin,
		thunderdome.ParkingLotItemInput{Title: "parked", OwnerID: lead, Severity: "low"})
	require.NoError(t, err)

	check := func(t *testing.T, disabled bool) {
		require.NoError(t, d.DB.QueryRow(`SELECT `+db.DisabledInTeam("$1::uuid", "$2::uuid"), f.team, lead).Scan(new(bool)))
		lot, _, err := (&team.CheckinService{DB: d.DB, Logger: d.Logger}).ParkingLotList(ctx, f.team, false, 20, 0)
		require.NoError(t, err)
		require.Len(t, lot, 1)
		assert.Equal(t, parked.ID, lot[0].ID)
		require.NotNil(t, lot[0].Owner)
		assert.Equal(t, disabled, lot[0].Owner.Disabled, "parking lot owner")

		reporters, err := items.SearchItemReporters(ctx, f.teamProject, admin, true, "")
		require.NoError(t, err)
		assert.Equal(t, !disabled, slices.ContainsFunc(reporters, func(p *thunderdome.ItemAssignee) bool {
			return p.ID == lead
		}), "offered as reporter")

		if disabled {
			assert.Error(t, organizations.OrganizationReportingAdd(ctx, f.org, admin, []string{admin}, lead, role, false),
				"disabled lead assigned")
		}

		t.Helper()

		var linked bool
		require.NoError(t, d.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM `+db.FeedbackLinks+`
			WHERE l.organization_id = $1 AND l.user_id = $2 AND l.lead_id = $3)`, f.org, report, lead).Scan(&linked))
		assert.Equal(t, !disabled, linked, "the link grants access")

		// those who manage members are told who is disabled, others aren't shown the link
		links, err := organizations.OrganizationReportingList(ctx, f.org, admin, false)
		require.NoError(t, err)
		require.Len(t, links, 1)
		assert.Equal(t, disabled, links[0].LeadDisabled, "lead disabled")
		assert.False(t, links[0].UserDisabled)
		links, err = organizations.OrganizationReportingList(ctx, f.org, report, false)
		require.NoError(t, err)
		assert.Len(t, links, map[bool]int{true: 0, false: 1}[disabled], "as a member sees them")

		mentionable, err := retros.GetRetroMentionable(ctx, retroID)
		require.NoError(t, err)
		ids := make([]string, 0, len(mentionable))
		for _, p := range mentionable {
			ids = append(ids, p.ID)
		}
		boardMentionable, err := storyboards.GetStoryboardMentionable(ctx, boardID)
		require.NoError(t, err)
		boardIDs := make([]string, 0, len(boardMentionable))
		for _, p := range boardMentionable {
			boardIDs = append(boardIDs, p.ID)
		}
		if disabled {
			assert.NotContains(t, ids, lead, "retro mentions")
			assert.NotContains(t, boardIDs, lead, "storyboard mentions")
		} else {
			assert.Contains(t, ids, lead, "retro mentions")
			assert.Contains(t, boardIDs, lead, "storyboard mentions")
		}

		var inProject bool
		require.NoError(t, d.DB.QueryRow(`SELECT `+db.DisabledInProject("$1::uuid", "$2::uuid"), f.teamProject, lead).Scan(&inProject))
		assert.Equal(t, disabled, inProject, "work item assignee")

		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.NotNil(t, got.Reporter)
		assert.Equal(t, disabled, got.Reporter.Disabled, "reporter")
		require.Len(t, got.Assignees, 1)
		assert.Equal(t, disabled, got.Assignees[0].Disabled, "assignee")

		actions := retros.GetRetroActions(retroID)
		require.Len(t, actions, 1)
		require.Len(t, actions[0].Assignees, 1)
		assert.Equal(t, disabled, actions[0].Assignees[0].MemberDisabled, "retro action assignee")

		var marked bool
		users, _, err := teams.TeamUserList(ctx, f.team, 50, 0)
		require.NoError(t, err)
		for _, u := range users {
			if u.ID == lead {
				marked = u.Disabled
			}
		}
		assert.Equal(t, disabled, marked, "team member list")
	}
	for name, table := range map[string]string{"organization": "organization_user", "department of the role": "department_user"} {
		column, id := "organization_id", f.org
		if table == "department_user" {
			column, id = "department_id", f.dept
		}
		t.Run(name, func(t *testing.T) {
			check(t, false)
			set := `UPDATE thunderdome.` + table + ` SET disabled_date = CASE WHEN $3 THEN NOW() END
				WHERE ` + column + ` = $1 AND user_id = $2`
			exec(t, set, id, lead, true)
			check(t, true)
			// one person looked up in the directory, which settles who the MCP people tools show: disabled in the
			// organization they are left out, even for an admin, while a department's disable leaves them in it
			entries, err := teams.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: f.org},
				thunderdome.DirectoryFilter{IDs: []string{lead}, ViewerID: admin})
			require.NoError(t, err)
			assert.Len(t, entries, map[bool]int{true: 0, false: 1}[table == "organization_user"])
			exec(t, set, id, lead, false)
			check(t, false)
		})
	}
}
