package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationPeopleExport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	newUser := func(name string, kind string) string {
		return insert(`INSERT INTO thunderdome.users (name, email, type) VALUES ($1::varchar, $1::varchar || '@x.io', $2) RETURNING id`, name, kind)
	}
	admin, ann, ben, dot := newUser("admin", "REGISTERED"), newUser("ann", "REGISTERED"),
		newUser("ben", "REGISTERED"), newUser("dot", "REGISTERED")
	tom, guest := newUser("tom", "REGISTERED"), newUser("guest", "GUEST")

	org, err := orgs.OrganizationCreate(ctx, admin, "export", "")
	require.NoError(t, err)
	for _, id := range []string{ann, ben, dot, guest} {
		_, err = orgs.OrganizationAddUser(ctx, org.ID, id, "MEMBER")
		require.NoError(t, err)
	}
	require.NoError(t, orgs.OrganizationStructureSet(ctx, admin, org.ID, thunderdome.OrganizationStructureSettings{Enabled: true}))
	require.NoError(t, teams.OrganizationProfileSettingsSave(ctx, org.ID, true, 0))

	// departments and teams
	dept := insert(`INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'Eng') RETURNING id`, org.ID)
	deptTeam := insert(`INSERT INTO thunderdome.team (name, department_id) VALUES ('API', $1) RETURNING id`, dept)
	orgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('Ops', $1) RETURNING id`, org.ID)
	elsewhere := insert(`INSERT INTO thunderdome.team (name) VALUES ('Elsewhere') RETURNING id`)
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`,
		dept, ann, dot)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role, title) VALUES ($1, $2, 'ADMIN', 'Team title')`, deptTeam, ann)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER')`, orgTeam, tom, guest)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, elsewhere, ben)

	// titles, which only those who share theirs show
	exec(`UPDATE thunderdome.organization_user SET title = 'Org title', external_id = 'E-' || user_id::text
		WHERE organization_id = $1 AND user_id = ANY($2::text[]::uuid[])`, org.ID, []string{ann, ben, dot})
	exec(`INSERT INTO thunderdome.user_directory_profile (user_id, show_title) VALUES ($1, TRUE), ($2, FALSE), ($3, TRUE)`,
		ann, ben, dot)

	// contact and about fields, one of them for admins only and one hidden by its member
	exec(`DELETE FROM thunderdome.organization_contact_field WHERE organization_id = $1`, org.ID)
	phone := &thunderdome.ContactField{OrganizationID: org.ID, Name: "Phone", Type: "text", Visibility: "members", MemberEditable: true}
	badge := &thunderdome.ContactField{OrganizationID: org.ID, Name: "Badge", Type: "text", Visibility: "admins", Section: "about"}
	require.NoError(t, orgs.OrganizationContactFieldSave(ctx, phone))
	require.NoError(t, orgs.OrganizationContactFieldSave(ctx, badge))
	exec(`INSERT INTO thunderdome.organization_user_contact (organization_id, user_id, field_id, value, hidden)
		VALUES ($1, $2, $3, '555', TRUE), ($1, $2, $4, 'B-2', FALSE), ($1, $5, $3, '777', FALSE)`,
		org.ID, ben, phone.ID, badge.ID, dot)

	// profiles, ben hiding every section
	exec(`INSERT INTO thunderdome.organization_member_profile
		(organization_id, user_id, bio, ask_me_about, start_date, show_bio, show_ask_me_about, show_skills, show_credentials)
		VALUES ($1, $2, 'Ann bio', 'Go', '2024-02-01', TRUE, TRUE, TRUE, TRUE),
			($1, $3, 'Ben bio', 'Rust', '2023-01-01', FALSE, FALSE, FALSE, FALSE),
			($1, $4, 'Dot bio', 'SQL', '2022-01-01', TRUE, TRUE, TRUE, TRUE)`, org.ID, ann, ben, dot)
	goSkill := insert(`INSERT INTO thunderdome.organization_skill (organization_id, name) VALUES ($1, 'Go') RETURNING id`, org.ID)
	newSkill := insert(`INSERT INTO thunderdome.organization_skill (organization_id, name, status, suggested_by)
		VALUES ($1, 'Zig', 'pending', $2) RETURNING id`, org.ID, ann)
	exec(`INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, learning, level, mentor)
		VALUES ($1, $2, $3, FALSE, 4, TRUE), ($1, $2, $4, TRUE, 0, FALSE), ($1, $5, $3, FALSE, 1, FALSE),
			($1, $6, $3, FALSE, 1, FALSE)`, org.ID, ann, goSkill, newSkill, ben, dot)
	exec(`INSERT INTO thunderdome.organization_member_credential (organization_id, user_id, kind, name, admin_record)
		VALUES ($1, $2, 'certification', 'Ann cert', FALSE), ($1, $3, 'certification', 'Ben hidden', FALSE),
			($1, $3, 'certification', 'Ben by admin', TRUE), ($1, $4, 'certification', 'Dot cert', FALSE)`,
		org.ID, ann, ben, dot)

	// roles and reporting lines, one of them ended
	lead := &thunderdome.OrganizationRole{OrganizationID: org.ID, Name: "Export Lead", Kind: thunderdome.OrganizationRoleKindReporting, ReviewAccess: "none"}
	buddy := &thunderdome.OrganizationRole{OrganizationID: org.ID, Name: "Export Buddy", Kind: thunderdome.OrganizationRoleKindSupport, ReviewAccess: "none"}
	require.NoError(t, orgs.OrganizationRoleCreate(ctx, admin, lead))
	require.NoError(t, orgs.OrganizationRoleCreate(ctx, admin, buddy))
	require.NoError(t, orgs.OrganizationUserRoleSet(ctx, admin, org.ID, admin, []string{lead.ID, buddy.ID}, buddy.ID, false))
	require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ann, dot}, admin, lead.ID, true))
	require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ann}, admin, buddy.ID, false))
	require.NoError(t, orgs.OrganizationReportingAdd(ctx, admin, org.ID, []string{ben}, admin, lead.ID, true))
	exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = NOW() WHERE organization_id = $1 AND user_id = $2`,
		org.ID, ben)

	require.NoError(t, orgs.OrganizationSetUserDisabled(ctx, admin, org.ID, dot, true))

	export := func() *thunderdome.OrganizationPeople {
		t.Helper()
		people, err := teams.OrganizationPeopleExport(ctx, org.ID)
		require.NoError(t, err)
		return people
	}
	members := func(people *thunderdome.OrganizationPeople) map[string]thunderdome.OrganizationPerson {
		byName := map[string]thunderdome.OrganizationPerson{}
		for _, m := range people.Members {
			byName[m.Name] = *m
		}
		return byName
	}

	people := export()
	ref := func(id string, name string) thunderdome.OrganizationPersonRef {
		r := thunderdome.OrganizationPersonRef{UserID: id, Name: name, Email: name + "@x.io"}
		if id == ann || id == ben || id == dot {
			r.ExternalID = "E-" + id
		}
		return r
	}

	t.Run("lists members as admins see them, leaving out guests", func(t *testing.T) {
		assert.Equal(t, []string{"Phone", "Badge"}, people.ContactFields)
		require.Len(t, people.Members, 4)
		byName := members(people)

		assert.Equal(t, thunderdome.OrganizationPerson{
			OrganizationPersonRef: ref(ann, "ann"), Role: "MEMBER", Roles: []string{}, JobTitle: "Team title",
			StartDate: "2024-02-01", Bio: "Ann bio", AskMeAbout: "Go", Contacts: map[string]string{},
		}, byName["ann"])
		assert.Equal(t, thunderdome.OrganizationPerson{
			OrganizationPersonRef: ref(ben, "ben"), Role: "MEMBER", Roles: []string{}, StartDate: "2023-01-01",
			Contacts: map[string]string{"Phone": "555", "Badge": "B-2"},
		}, byName["ben"], "hidden contacts and admin only fields are in, hidden profile sections and titles are not")
		assert.Equal(t, thunderdome.OrganizationPerson{
			OrganizationPersonRef: ref(dot, "dot"), Disabled: true, Role: "MEMBER", Roles: []string{},
			Contacts: map[string]string{"Phone": "777"},
		}, byName["dot"], "a disabled member has no profile, nor a place in the directory to show a title")
		assert.Equal(t, "ADMIN", byName["admin"].Role)
		assert.Equal(t, []string{"Export Buddy", "Export Lead"}, byName["admin"].Roles)
	})

	t.Run("lists department and team memberships, those of non members marked", func(t *testing.T) {
		assert.Equal(t, []thunderdome.OrganizationPersonTeam{
			{OrganizationPersonRef: ref(ann, "ann"), OrganizationMember: true, Department: "Eng", Role: "ADMIN"},
			{OrganizationPersonRef: ref(ann, "ann"), OrganizationMember: true, Department: "Eng", Team: "API", Role: "ADMIN"},
			{OrganizationPersonRef: ref(dot, "dot"), OrganizationMember: true, Department: "Eng", Role: "MEMBER", Disabled: true},
			{OrganizationPersonRef: ref(tom, "tom"), Team: "Ops", Role: "MEMBER"},
		}, people.Teams)
	})

	t.Run("lists the lines in place", func(t *testing.T) {
		yes := true
		assert.Equal(t, []thunderdome.OrganizationPersonLead{
			{Person: ref(ann, "ann"), Lead: ref(admin, "admin"), LeadRole: "Export Lead", Primary: &yes},
			{Person: ref(ann, "ann"), Lead: ref(admin, "admin"), LeadRole: "Export Buddy"},
			{Person: ref(dot, "dot"), Lead: ref(admin, "admin"), LeadRole: "Export Lead", Primary: &yes},
		}, people.ReportingLines)
	})

	t.Run("lists the skills and certifications admins see", func(t *testing.T) {
		assert.Equal(t, []thunderdome.OrganizationPersonSkill{
			{OrganizationPersonRef: ref(ann, "ann"), Skill: "Go", Level: "expert", Mentor: true},
			{OrganizationPersonRef: ref(ann, "ann"), Skill: "Zig", Learning: true},
		}, people.Skills)

		names := []string{}
		for _, c := range people.Certifications {
			names = append(names, c.UserID+" "+c.Record.Name)
		}
		assert.Equal(t, []string{ann + " Ann cert", ben + " Ben by admin", dot + " Dot cert"}, names)
	})

	t.Run("leaves out what depends on features switched off", func(t *testing.T) {
		require.NoError(t, orgs.OrganizationStructureSet(ctx, admin, org.ID, thunderdome.OrganizationStructureSettings{}))
		require.NoError(t, teams.OrganizationProfileSettingsSave(ctx, org.ID, false, 0))

		people := export()

		assert.False(t, people.StructureEnabled)
		assert.False(t, people.ProfilesEnabled)
		assert.Empty(t, people.ReportingLines)
		assert.Empty(t, people.Skills)
		assert.Empty(t, people.Certifications)
		byName := members(people)
		assert.Empty(t, byName["admin"].Roles)
		assert.Equal(t, thunderdome.OrganizationPerson{
			OrganizationPersonRef: ref(ann, "ann"), Role: "MEMBER", Roles: []string{}, JobTitle: "Team title",
			Contacts: map[string]string{},
		}, byName["ann"])
		assert.Len(t, people.Teams, 4)
		assert.Equal(t, "B-2", byName["ben"].Contacts["Badge"])
	})

	t.Run("finds no organization", func(t *testing.T) {
		_, err := teams.OrganizationPeopleExport(ctx, dept)
		assert.ErrorIs(t, err, thunderdome.ErrOrganizationNotFound)
	})
}
