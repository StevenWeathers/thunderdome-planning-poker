package scim

import (
	"testing"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
)

func directory() Directory {
	return Directory{
		Members: map[string]*Member{
			"admin": {UserID: "admin", Email: "admin@example.org", Role: "ADMIN"},
			"ann":   {UserID: "ann", Email: "ann@example.org", ExternalID: "E1", Role: "MEMBER", Title: "Dev"},
			"bob":   {UserID: "bob", Email: "bob@other.com", ExternalID: "E2", Role: "MEMBER"},
		},
		Accounts:         map[string]string{"cat@other.com": "cat", "eve@example.org": "eve"},
		Domains:          map[string]bool{"example.org": true},
		Departments:      map[string]string{"engineering": "eng", "sales": "sal"},
		BreakGlassUserID: "",
		StructureEnabled: true,
		ReportingRole:    "lead-role",
		LeadRoles:        map[string]string{},
	}
}

func record(id string, email string, change ...func(*thunderdome.OrgSCIMUser)) *thunderdome.OrgSCIMUser {
	r := &thunderdome.OrgSCIMUser{ID: id, UserName: email, Email: email, Active: true}
	for _, c := range change {
		c(r)
	}

	return r
}

func kinds(actions []Action) []string {
	out := make([]string, 0, len(actions))
	for _, a := range actions {
		k := a.Kind
		if a.Reason != "" {
			k += ":" + a.Reason
		}
		out = append(out, k)
	}

	return out
}

func TestPlanMembership(t *testing.T) {
	now := time.Now()
	inactive := func(r *thunderdome.OrgSCIMUser) { r.Active = false }
	deleted := func(r *thunderdome.OrgSCIMUser) { r.Active = false; r.Deleted = &now }
	linked := func(id string) func(*thunderdome.OrgSCIMUser) {
		return func(r *thunderdome.OrgSCIMUser) { r.UserID = id }
	}
	invited := func(r *thunderdome.OrgSCIMUser) { r.Invited, r.InvitedEmail = &now, r.Email }

	tests := []struct {
		name   string
		record *thunderdome.OrgSCIMUser
		setup  func(*Directory)
		want   []string
	}{
		{"takes over a member by external ID", record("r", "x@nowhere.com", func(r *thunderdome.OrgSCIMUser) { r.ExternalID = "e2" }), nil, []string{"link"}},
		{"takes over a member by verified domain email", record("r", "ANN@example.org"), nil, []string{"link"}},
		{"does not take over a member by an unverified domain email", record("r", "bob@other.com"), nil, []string{"skip:member_unmatched"}},
		{"invites the new address of someone invited at another", record("r", "new@other.com", func(r *thunderdome.OrgSCIMUser) { r.Invited, r.InvitedEmail = &now, "old@other.com" }), nil, []string{"invite"}},
		{"invites an account that is not a member", record("r", "cat@other.com"), nil, []string{"invite"}},
		{"invites an account of a verified domain that is not a member", record("r", "eve@example.org"), nil, []string{"invite"}},
		{"creates an account for a new verified domain email", record("r", "new@example.org"), nil, []string{"create"}},
		{"invites a new email of another domain", record("r", "new@other.com"), nil, []string{"invite"}},
		{"doesn't invite twice", record("r", "cat@other.com", invited), nil, []string{}},
		{"links the member who accepted its invitation", record("r", "bob@other.com", invited), nil, []string{"link"}},
		{"adds back the account it made", record("r", "eve@example.org", func(r *thunderdome.OrgSCIMUser) { r.CreatedUserID = "eve" }), nil, []string{"add"}},
		{"leaves out someone inactive", record("r", "new@example.org", inactive), nil, []string{}},
		{"revokes the invitation of someone deactivated", record("r", "cat@other.com", inactive, invited), nil, []string{"revokeInvite"}},
		{"needs an email", record("r", "", func(r *thunderdome.OrgSCIMUser) { r.UserName = "x" }), nil, []string{"skip:no_email"}},
		{"doesn't bring back a member an admin removed", record("r", "gone@example.org", linked("gone")), nil, []string{"skip:removed_by_admin"}},
		{"disables a deactivated member", record("r", "ann@example.org", linked("ann"), inactive), nil, []string{"disable"}},
		{"disables a member it takes over as inactive", record("r", "ann@example.org", inactive), nil, []string{"link", "disable"}},
		{"deletes a deleted member", record("r", "ann@example.org", linked("ann"), deleted), nil, []string{"delete"}},
		{"schedules removal of an already disabled member", record("r", "ann@example.org", linked("ann"), deleted), func(d *Directory) { d.Members["ann"].Disabled = true }, []string{"delete"}},
		{"leaves a disabled member alone", record("r", "ann@example.org", linked("ann"), inactive), func(d *Directory) { d.Members["ann"].Disabled = true }, []string{}},
		{"enables a member it disabled", record("r", "ann@example.org", linked("ann"), func(r *thunderdome.OrgSCIMUser) { r.Disabled = true }), func(d *Directory) { d.Members["ann"].Disabled = true }, []string{"enable"}},
		{"doesn't enable a member an admin disabled", record("r", "ann@example.org", linked("ann")), func(d *Directory) { d.Members["ann"].Disabled = true }, []string{}},
		{"never disables the last admin", record("r", "admin@example.org", linked("admin"), inactive), nil, []string{"skip:last_admin"}},
		{"never disables the break glass user", record("r", "ann@example.org", linked("ann"), inactive), func(d *Directory) { d.BreakGlassUserID = "ann" }, []string{"skip:break_glass"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := directory()
			if tc.setup != nil {
				tc.setup(&d)
			}
			assert.Equal(t, tc.want, kinds(Plan([]*thunderdome.OrgSCIMUser{tc.record}, d)))
		})
	}
}

func TestPlanKeepsOneOfTwoAdmins(t *testing.T) {
	d := directory()
	d.Members["ann"].Role = "ADMIN"
	off := func(id string) func(*thunderdome.OrgSCIMUser) {
		return func(r *thunderdome.OrgSCIMUser) { r.UserID = id; r.Active = false }
	}

	got := kinds(Plan([]*thunderdome.OrgSCIMUser{
		record("1", "admin@example.org", off("admin")), record("2", "ann@example.org", off("ann")),
	}, d))

	assert.Equal(t, []string{"disable", "skip:last_admin"}, got)
}

func TestPlanDoesNotMatchTwoRecordsToOneMember(t *testing.T) {
	got := Plan([]*thunderdome.OrgSCIMUser{
		record("1", "ann@example.org"),
		record("2", "other@nowhere.com", func(r *thunderdome.OrgSCIMUser) { r.ExternalID = "E1" }),
	}, directory())

	assert.Equal(t, []string{"link", "invite"}, kinds(got))
}

func TestPlanAttributes(t *testing.T) {
	ann := func(change ...func(*thunderdome.OrgSCIMUser)) *thunderdome.OrgSCIMUser {
		r := record("r", "ann@example.org", change...)
		r.UserID = "ann"
		return r
	}
	mgr := record("m", "boss@example.org")
	managedBy := func(r *thunderdome.OrgSCIMUser) { r.ManagerID = "m" }
	department := func(name string) func(*thunderdome.OrgSCIMUser) {
		return func(r *thunderdome.OrgSCIMUser) { r.Department = name }
	}

	t.Run("overwrites the title", func(t *testing.T) {
		got := Plan([]*thunderdome.OrgSCIMUser{ann(func(r *thunderdome.OrgSCIMUser) { r.Title = "Lead" })}, directory())
		assert.Equal(t, []Action{{Kind: ActionTitle, RecordID: "r", UserID: "ann", Email: "ann@example.org",
			Name: "ann@example.org", From: "Dev", To: "Lead"}}, got)
	})

	t.Run("matches departments by name, ignoring case", func(t *testing.T) {
		got := Plan([]*thunderdome.OrgSCIMUser{ann(department(" Engineering "))}, directory())
		assert.Equal(t, []string{"department"}, kinds(got))
		assert.Equal(t, "eng", got[0].To)
	})

	t.Run("moves from the department it set before", func(t *testing.T) {
		d := directory()
		d.Members["ann"].DepartmentIDs = []string{"eng", "other"}
		r := ann(department("Sales"), func(r *thunderdome.OrgSCIMUser) { r.SyncedDepartmentID = "eng" })
		got := Plan([]*thunderdome.OrgSCIMUser{r}, d)
		assert.Equal(t, "eng", got[0].From)
		assert.Equal(t, "sal", got[0].To)
	})

	t.Run("lists an unmatched department and creates none", func(t *testing.T) {
		got := Plan([]*thunderdome.OrgSCIMUser{ann(department("Legal"))}, directory())
		assert.Equal(t, []string{"skip:department_unmatched"}, kinds(got))
		assert.Equal(t, "Legal", got[0].To)
	})

	t.Run("replaces the primary lead with the manager it adds", func(t *testing.T) {
		d := directory()
		d.Members["ann"].LeadID = "bob"
		got := Plan([]*thunderdome.OrgSCIMUser{ann(managedBy), mgr}, d)
		assert.Equal(t, []string{"create", "manager"}, kinds(got))
		assert.Equal(t, "bob", got[1].From)
		assert.Equal(t, "lead-role", got[1].RoleID, "a manager without a reporting role is given the picked one")
	})

	t.Run("keeps the reporting role a manager holds", func(t *testing.T) {
		d := directory()
		d.LeadRoles["bob"] = "theirs"
		boss := record("m", "bob@other.com")
		boss.UserID = "bob"
		got := Plan([]*thunderdome.OrgSCIMUser{ann(managedBy), boss}, d)
		assert.Equal(t, []string{"manager"}, kinds(got))
		assert.Equal(t, "theirs", got[0].RoleID)
		assert.Equal(t, "bob", got[0].To)
		assert.False(t, got[0].GivesRole)
	})

	t.Run("changes nothing when the manager is the lead or none is sent", func(t *testing.T) {
		d := directory()
		d.Members["ann"].LeadID = "bob"
		boss := record("m", "bob@other.com")
		boss.UserID = "bob"
		assert.Empty(t, Plan([]*thunderdome.OrgSCIMUser{ann(managedBy), boss}, d))
		assert.Empty(t, Plan([]*thunderdome.OrgSCIMUser{ann(), boss}, d))
	})

	skips := []struct {
		name  string
		setup func(*Directory)
		want  string
	}{
		{"needs a role to give", func(d *Directory) { d.ReportingRole = "" }, "skip:no_reporting_role"},
		{"needs organization structure", func(d *Directory) { d.StructureEnabled = false }, "skip:structure_off"},
	}
	for _, tc := range skips {
		t.Run(tc.name, func(t *testing.T) {
			d := directory()
			tc.setup(&d)
			got := kinds(Plan([]*thunderdome.OrgSCIMUser{ann(managedBy), mgr}, d))
			assert.Equal(t, []string{"create", tc.want}, got)
		})
	}

	t.Run("waits for a manager who isn't a member yet", func(t *testing.T) {
		got := Plan([]*thunderdome.OrgSCIMUser{ann(managedBy), record("m", "cat@other.com")}, directory())
		assert.Equal(t, []string{"invite", "skip:manager_unavailable"}, kinds(got))
	})
}

func TestHold(t *testing.T) {
	tests := []struct {
		name                  string
		batch, earlier, total int
		want                  bool
	}{
		{"fewer than the minimum", 4, 0, 10, false},
		{"the minimum and over a tenth", 5, 0, 49, true},
		{"the minimum but a tenth", 5, 0, 50, false},
		{"over a tenth of a large organization", 101, 0, 1000, true},
		{"adds up what was done earlier", 1, 4, 30, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Hold(tc.batch, tc.earlier, tc.total-tc.earlier))
		})
	}
}
