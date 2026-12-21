package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgscim"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type scimFixture struct {
	*orgSSOFixture
	t     *testing.T
	store *orgscim.Service
	rc    *scim.Reconciler
	teams *team.OrganizationService
}

func newSCIMFixture(t *testing.T) *scimFixture {
	t.Helper()
	sso := newOrgSSOFixture(t)
	teams := &team.OrganizationService{DB: sso.d.DB, Logger: sso.d.Logger}
	store := &orgscim.Service{DB: sso.d.DB, Logger: sso.d.Logger, Teams: teams, SSO: sso.sso}
	f := &scimFixture{orgSSOFixture: sso, t: t, store: store, teams: teams,
		rc: &scim.Reconciler{Store: store, Logger: sso.d.Logger}}
	_, err := store.CreateToken(context.Background(), f.orgID, f.adminID)
	require.NoError(t, err)

	return f
}

func (f *scimFixture) create(email string, change ...func(*thunderdome.OrgSCIMUser)) *thunderdome.OrgSCIMUser {
	f.t.Helper()
	r := &thunderdome.OrgSCIMUser{UserName: email, Email: email, DisplayName: email, Active: true}
	for _, c := range change {
		c(r)
	}
	created, err := f.store.UserCreate(context.Background(), f.orgID, r)
	require.NoError(f.t, err)
	require.NoError(f.t, f.rc.Reconcile(context.Background(), f.orgID, created.ID))

	return f.record(created.ID)
}

func (f *scimFixture) update(id string, change func(*thunderdome.OrgSCIMUser)) *thunderdome.OrgSCIMUser {
	f.t.Helper()
	ctx := context.Background()
	r, err := f.store.UserGet(ctx, f.orgID, id)
	require.NoError(f.t, err)
	change(r)
	_, err = f.store.UserUpdate(ctx, f.orgID, r)
	require.NoError(f.t, err)
	require.NoError(f.t, f.rc.Reconcile(ctx, f.orgID, id))

	return f.record(id)
}

func (f *scimFixture) record(id string) *thunderdome.OrgSCIMUser {
	f.t.Helper()
	records, err := f.store.Records(context.Background(), f.orgID)
	require.NoError(f.t, err)
	for _, r := range records {
		if r.ID == id {
			return r
		}
	}
	f.t.Fatalf("no record %s", id)

	return nil
}

func (f *scimFixture) apply() {
	f.t.Helper()
	ctx := context.Background()
	preview, err := f.rc.Preview(ctx, f.orgID)
	require.NoError(f.t, err)
	require.NoError(f.t, f.rc.Apply(ctx, f.orgID, f.adminID, preview.Version, func(ctx context.Context) error {
		return f.store.MarkApplied(ctx, f.orgID)
	}))
}

// member returns how the account is a member: absent, active or disabled
func (f *scimFixture) member(userID string) string {
	f.t.Helper()
	var state string
	require.NoError(f.t, f.d.DB.QueryRow(
		`SELECT COALESCE((SELECT CASE WHEN disabled_date IS NULL THEN 'active' ELSE 'disabled' END
			FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2), 'absent')`,
		f.orgID, userID).Scan(&state))

	return state
}

func (f *scimFixture) addMember(email string) string {
	f.t.Helper()
	id := insertAccount(f.t, f.d, email)
	_, err := f.teams.OrganizationAddUser(context.Background(), f.orgID, id, "MEMBER")
	require.NoError(f.t, err)

	return id
}

func inactive(r *thunderdome.OrgSCIMUser) { r.Active = false }

func TestSCIMFirstSync(t *testing.T) {
	f := newSCIMFixture(t)
	ctx := context.Background()
	member := f.addMember("member@example.org")
	outsider := insertAccount(t, f.d, "outsider@example.org")

	taken := f.create("member@example.org", func(r *thunderdome.OrgSCIMUser) { r.ExternalID = "E1" })
	invited := f.create("outsider@example.org")
	made := f.create("new@example.org")

	t.Run("previews without changing anything", func(t *testing.T) {
		assert.Empty(t, taken.UserID)
		assert.Equal(t, "absent", f.member(outsider))
		preview, err := f.rc.Preview(ctx, f.orgID)
		require.NoError(t, err)
		kinds := map[string]string{}
		for _, a := range preview.Actions {
			kinds[a.Email] = a.Kind
		}
		assert.Equal(t, map[string]string{"member@example.org": scim.ActionLink,
			"outsider@example.org": scim.ActionInvite, "new@example.org": scim.ActionCreate}, kinds)
	})

	f.apply()

	t.Run("takes over, invites and creates", func(t *testing.T) {
		assert.Equal(t, member, f.record(taken.ID).UserID)
		assert.Equal(t, "absent", f.member(outsider), "an account outside the organization has to accept")
		assert.NotNil(t, f.record(invited.ID).Invited)
		assert.Equal(t, "active", f.member(f.record(made.ID).UserID))

		invites, err := f.teams.OrganizationGetUserInvites(ctx, f.orgID)
		require.NoError(t, err)
		require.Len(t, invites, 1)
		assert.Equal(t, "outsider@example.org", invites[0].Email)
	})

	t.Run("can't be applied twice", func(t *testing.T) {
		err := f.rc.Apply(ctx, f.orgID, f.adminID, "", func(context.Context) error { return nil })
		assert.ErrorIs(t, err, thunderdome.ErrSCIMAlreadyApplied)
	})

	t.Run("links the invited once they accept", func(t *testing.T) {
		_, err := f.teams.OrganizationAddUser(ctx, f.orgID, outsider, "MEMBER")
		require.NoError(t, err)
		require.NoError(t, f.rc.Reconcile(ctx, f.orgID))
		assert.Equal(t, outsider, f.record(invited.ID).UserID)
	})

	t.Run("gives the account it made to the first SSO sign in", func(t *testing.T) {
		user, _, provisioned, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-new", "new@example.org"), true, false)
		require.NoError(t, err)
		assert.False(t, provisioned)
		assert.Equal(t, f.record(made.ID).UserID, user.ID)
	})

	t.Run("never gives another account to an SSO sign in", func(t *testing.T) {
		_, _, _, err := f.sso.Login(ctx, f.orgID, f.version, assertion("sub-member", "member@example.org"), true, false)
		assert.ErrorIs(t, err, thunderdome.ErrOrgSSOAccountExists)
	})

	t.Run("deactivating ends the sessions of an account SSO made, and enabling is SCIM's", func(t *testing.T) {
		userID := f.record(made.ID).UserID
		f.update(made.ID, inactive)
		assert.Equal(t, "disabled", f.member(userID))
		var sessions int
		require.NoError(t, f.d.DB.QueryRow(`SELECT count(*) FROM thunderdome.user_session WHERE user_id = $1`,
			userID).Scan(&sessions))
		assert.Zero(t, sessions)

		f.update(made.ID, func(r *thunderdome.OrgSCIMUser) { r.Active = true })
		assert.Equal(t, "active", f.member(userID))

		require.NoError(t, f.teams.OrganizationSetUserDisabled(ctx, f.adminID, f.orgID, userID, true))
		require.NoError(t, f.rc.Reconcile(ctx, f.orgID))
		assert.Equal(t, "disabled", f.member(userID), "a member an admin disabled stays so")
	})

	t.Run("deleting disables at once and removes after 30 days", func(t *testing.T) {
		require.NoError(t, f.store.UserDelete(ctx, f.orgID, taken.ID))
		require.NoError(t, f.rc.Reconcile(ctx, f.orgID, taken.ID))
		assert.Equal(t, "disabled", f.member(member))

		require.NoError(t, f.rc.RemoveDeleted(ctx, f.orgID, time.Now().Add(29*24*time.Hour)))
		assert.Equal(t, "disabled", f.member(member))
		require.NoError(t, f.rc.RemoveDeleted(ctx, f.orgID, time.Now().Add(31*24*time.Hour)))
		assert.Equal(t, "absent", f.member(member))

		var accounts int
		require.NoError(t, f.d.DB.QueryRow(`SELECT count(*) FROM thunderdome.users WHERE id = $1`, member).Scan(&accounts))
		assert.Equal(t, 1, accounts, "accounts are never deleted")
	})
}

func TestSCIMGates(t *testing.T) {
	f := newSCIMFixture(t)
	ctx := context.Background()
	apply := func(version string) error {
		return f.rc.Apply(ctx, f.orgID, f.adminID, version, func(ctx context.Context) error {
			return f.store.MarkApplied(ctx, f.orgID)
		})
	}
	first := f.create("first@example.org")

	assert.ErrorIs(t, f.rc.Approve(ctx, f.orgID, f.adminID, []string{first.ID}), thunderdome.ErrSCIMNotApplied)

	preview, err := f.rc.Preview(ctx, f.orgID)
	require.NoError(t, err)
	f.create("later@example.org")
	assert.ErrorIs(t, apply(preview.Version), thunderdome.ErrSCIMPreviewChanged, "what wasn't previewed isn't applied")

	preview, err = f.rc.Preview(ctx, f.orgID)
	require.NoError(t, err)
	require.NoError(t, apply(preview.Version))
	userID := f.record(first.ID).UserID

	_, err = f.d.DB.Exec(`UPDATE thunderdome.org_sso_config SET enabled = false WHERE organization_id = $1`, f.orgID)
	require.NoError(t, err)
	f.update(first.ID, inactive)
	assert.Equal(t, "active", f.member(userID), "nothing is applied while SSO is off")
	assert.ErrorIs(t, f.rc.Approve(ctx, f.orgID, f.adminID, []string{first.ID}), thunderdome.ErrSCIMRequiresSSO)
}

func TestSCIMLeavesAMemberItMayNotTakeOver(t *testing.T) {
	f := newSCIMFixture(t)
	ctx := context.Background()
	member := f.addMember("member@elsewhere.com")
	f.apply()

	r := f.create("member@elsewhere.com", func(r *thunderdome.OrgSCIMUser) { r.Title = "Changed" })
	require.NoError(t, f.rc.Reconcile(ctx, f.orgID))
	f.update(r.ID, inactive)

	assert.Empty(t, f.record(r.ID).UserID)
	assert.Nil(t, f.record(r.ID).Invited)
	assert.Equal(t, "active", f.member(member))
}

func TestSCIMHoldsManyDeactivations(t *testing.T) {
	f := newSCIMFixture(t)
	ctx := context.Background()
	f.apply()

	records := make([]*thunderdome.OrgSCIMUser, 0, 6)
	for i := range 6 {
		records = append(records, f.create(fmt.Sprintf("u%d@example.org", i)))
	}
	for _, r := range records {
		f.update(r.ID, inactive)
	}

	var held []string
	for i, r := range records {
		got := f.record(r.ID)
		want := "disabled"
		if i >= 4 {
			want = "active"
			held = append(held, r.ID)
		}
		assert.Equal(t, want, f.member(got.UserID), "member %d", i)
		assert.Equal(t, i >= 4, got.Held, "member %d", i)
	}

	require.NoError(t, f.rc.Approve(ctx, f.orgID, f.adminID, held[:1]))
	assert.Equal(t, "disabled", f.member(f.record(held[0]).UserID))
	assert.Equal(t, "active", f.member(f.record(held[1]).UserID), "only what the admin saw is approved")

	f.update(held[1], func(r *thunderdome.OrgSCIMUser) { r.Active = true })
	assert.False(t, f.record(held[1]).Held)
}

func TestSCIMDepartmentsTitlesAndManagers(t *testing.T) {
	f := newSCIMFixture(t)
	ctx := context.Background()
	_, err := f.d.DB.Exec(`UPDATE thunderdome.organization SET structure_enabled = true WHERE id = $1`, f.orgID)
	require.NoError(t, err)
	department := insertID(t, f.d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Engineering') RETURNING id`, f.orgID)
	role := insertID(t, f.d, `INSERT INTO thunderdome.organization_role (organization_id, name, kind)
		VALUES ($1, 'SCIM Manager', 'reporting') RETURNING id`, f.orgID)
	require.NoError(t, f.store.SetReportingRole(ctx, f.orgID, f.adminID, role))
	f.apply()

	first := f.create("first@example.org")
	second := f.create("second@example.org")
	report := f.create("report@example.org", func(r *thunderdome.OrgSCIMUser) {
		r.Title, r.Department, r.ManagerID = "Engineer", "engineering", first.ID
	})

	lead := func() (current string, ended int) {
		require.NoError(t, f.d.DB.QueryRow(`SELECT
			COALESCE((SELECT lead_id::text FROM thunderdome.organization_reporting_link
				WHERE user_id = $1 AND ended_at IS NULL AND is_primary), ''),
			(SELECT count(*) FROM thunderdome.organization_reporting_link WHERE user_id = $1 AND ended_at IS NOT NULL)`,
			report.UserID).Scan(&current, &ended))
		return current, ended
	}

	current, _ := lead()
	assert.Equal(t, first.UserID, current)
	synced, err := f.store.SyncedFields(ctx, f.orgID, report.UserID)
	require.NoError(t, err)
	require.Len(t, synced, 1)
	assert.Equal(t, &thunderdome.SCIMSyncedFields{UserID: report.UserID, Title: "Engineer",
		DepartmentID: department, LeadID: first.UserID}, synced[0])

	assert.ErrorIs(t, f.store.RefuseTitleChange(ctx, f.orgID, report.UserID, "Boss"), thunderdome.ErrSCIMManagedField)
	assert.NoError(t, f.store.RefuseTitleChange(ctx, f.orgID, report.UserID, "Engineer"))
	assert.ErrorIs(t, f.store.RefuseDepartmentRemove(ctx, f.orgID, department, report.UserID),
		thunderdome.ErrSCIMManagedField)
	assert.ErrorIs(t, f.store.RefusePrimaryLead(ctx, f.orgID, []string{report.UserID}, second.UserID),
		thunderdome.ErrSCIMManagedField)

	f.update(report.ID, func(r *thunderdome.OrgSCIMUser) { r.ManagerID = second.ID })
	current, ended := lead()
	assert.Equal(t, second.UserID, current)
	assert.Equal(t, 1, ended, "the old line stays in the history")

	f.update(report.ID, func(r *thunderdome.OrgSCIMUser) { r.ManagerID, r.Department = "", "Legal" })
	current, _ = lead()
	assert.Equal(t, second.UserID, current, "no manager sent changes nothing")
	preview, err := f.rc.Preview(ctx, f.orgID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Legal"}, preview.UnmatchedDepartments)
}
