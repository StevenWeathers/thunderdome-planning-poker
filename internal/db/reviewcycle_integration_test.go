package db_test

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/reviewcycle"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type cycleFixture struct {
	t     *testing.T
	exec  func(query string, args ...any)
	s     *reviewcycle.Service
	org   string
	dept  string
	team  string
	loose string
	ids   map[string]string
	names map[string]string
}

// boss leads ann, bob and cat (cat only as a mentor who may not write), ann leads dan, eve and fay. ann, bob, dan, eve
// and fay are in the department, and dan and eve in its team.
func newCycleFixture(t *testing.T) *cycleFixture {
	d := testDB(t)
	f := &cycleFixture{t: t, s: &reviewcycle.Service{DB: d.DB, Logger: d.Logger}, ids: map[string]string{}, names: map[string]string{}}
	f.exec = func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f.org = insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Org') RETURNING id`)
	f.dept = insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Eng') RETURNING id`, f.org)
	f.team = insertID(t, d, `INSERT INTO thunderdome.team (name, department_id) VALUES ('Squad', $1) RETURNING id`, f.dept)
	f.loose = insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Loose') RETURNING id`)
	for _, name := range []string{"ann", "bob", "boss", "cat", "dan", "eve", "fay", "viewer", "outsider"} {
		id := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
		f.ids[name], f.names[id] = id, name
		if name == "outsider" {
			continue
		}
		role := "MEMBER"
		if name == "viewer" {
			role = "VIEWER"
		}
		f.exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`, f.org, id, role)
	}
	for _, name := range []string{"ann", "bob", "dan", "eve", "fay"} {
		f.exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.dept, f.ids[name])
	}
	for _, name := range []string{"dan", "eve"} {
		f.exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, f.ids[name])
	}
	manager := insertID(t, d, `INSERT INTO thunderdome.organization_role (organization_id, name, can_write_reviews)
		VALUES ($1, 'Lead of people', TRUE) RETURNING id`, f.org)
	mentor := insertID(t, d, `INSERT INTO thunderdome.organization_role (organization_id, name, kind)
		VALUES ($1, 'Guide', 'support') RETURNING id`, f.org)
	link := func(user, lead, role, kind string) {
		f.exec(`INSERT INTO thunderdome.organization_reporting_link
			(organization_id, user_id, lead_id, role_id, role_name, role_kind) VALUES ($1, $2, $3, $4, 'Role', $5)`,
			f.org, f.ids[user], f.ids[lead], role, kind)
	}
	for _, user := range []string{"ann", "bob"} {
		link(user, "boss", manager, "reporting")
	}
	link("cat", "boss", mentor, "support")
	for _, user := range []string{"dan", "eve", "fay"} {
		link(user, "ann", manager, "reporting")
	}

	return f
}

func cycleSettings(types ...string) thunderdome.ReviewCycleSettings {
	settings := thunderdome.ReviewCycleSettings{
		Name: "Q1", PeriodKind: "quarter", StartDate: "2027-01-01", EndDate: "2027-03-31", DueDates: map[string]string{},
		PeerCount: thunderdome.ReviewPeerCountDefault, PeerCap: thunderdome.ReviewPeerCapDefault,
	}
	for _, kind := range types {
		settings.DueDates[kind] = "2027-04-09"
	}

	return settings
}

func (f *cycleFixture) create(kind thunderdome.ScopeFeatureKind, id string, types ...string) (string, error) {
	return f.s.ReviewCycleCreate(context.Background(), kind, id, f.ids["boss"], cycleSettings(types...),
		reviewContent("Questions"), "", 0)
}

func (f *cycleFixture) detail(kind thunderdome.ScopeFeatureKind, id string, cycleID string) *thunderdome.ReviewCycleDetail {
	detail, err := f.s.ReviewCycle(context.Background(), kind, id, cycleID, "00000000-0000-0000-0000-000000000000")
	require.NoError(f.t, err)

	return detail
}

func pairNames(pairings []*thunderdome.ReviewPairing, kind string) []string {
	names := make([]string, 0)
	for _, p := range pairings {
		if p.Type == kind {
			names = append(names, fmt.Sprintf("%s>%s", p.Reviewer.Name, p.Subject.Name))
		}
	}
	sort.Strings(names)

	return names
}

func (f *cycleFixture) key(kind, reviewer, subject string) thunderdome.ReviewPairingKey {
	return thunderdome.ReviewPairingKey{Type: kind, ReviewerID: f.ids[reviewer], SubjectID: f.ids[subject]}
}

const orgScope, deptScope, teamScope = thunderdome.ScopeFeatureOrganization, thunderdome.ScopeFeatureDepartment,
	thunderdome.ScopeFeatureTeam

func TestReviewCyclePairingsFollowTheReportingLines(t *testing.T) {
	f := newCycleFixture(t)

	id, err := f.create(orgScope, f.org, "self", "reporting", "upward", "peer")
	require.NoError(t, err)
	detail := f.detail(orgScope, f.org, id)
	assert.Equal(t, []string{"ann>ann", "bob>bob", "boss>boss", "cat>cat", "dan>dan", "eve>eve", "fay>fay"},
		pairNames(detail.Pairings, "self"), "neither viewers nor outsiders")
	assert.Equal(t, []string{"ann>dan", "ann>eve", "ann>fay", "boss>ann", "boss>bob"},
		pairNames(detail.Pairings, "reporting"), "a mentor writes only if allowed")
	assert.Equal(t, []string{"dan>ann", "eve>ann", "fay>ann"}, pairNames(detail.Pairings, "upward"),
		"the boss has only two reports, a mentee isn't one")
	assert.Empty(t, pairNames(detail.Pairings, "peer"), "peers are nominated later")
	assert.Empty(t, detail.Available)
	assert.Equal(t, "Questions", detail.TemplateName)

	id, err = f.create(deptScope, f.dept, "self", "reporting", "upward")
	require.NoError(t, err)
	detail = f.detail(deptScope, f.dept, id)
	assert.Equal(t, []string{"ann>ann", "bob>bob", "dan>dan", "eve>eve", "fay>fay"}, pairNames(detail.Pairings, "self"))
	assert.Contains(t, pairNames(detail.Pairings, "reporting"), "boss>ann", "a lead from outside writes")
	assert.Equal(t, []string{"dan>ann", "eve>ann", "fay>ann"}, pairNames(detail.Pairings, "upward"))

	id, err = f.create(teamScope, f.team, "self", "reporting", "upward")
	require.NoError(t, err)
	detail = f.detail(teamScope, f.team, id)
	assert.Equal(t, []string{"dan>dan", "eve>eve"}, pairNames(detail.Pairings, "self"))
	assert.Equal(t, []string{"ann>dan", "ann>eve"}, pairNames(detail.Pairings, "reporting"))
	assert.Empty(t, pairNames(detail.Pairings, "upward"), "no one in the team is led")

	// a new link doesn't change a cycle already set up, but can be added to it
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		SELECT organization_id, $1, lead_id, role_id, role_name, role_kind
		FROM thunderdome.organization_reporting_link WHERE user_id = $2 LIMIT 1`, f.ids["dan"], f.ids["bob"])
	detail = f.detail(teamScope, f.team, id)
	assert.Equal(t, []string{"ann>dan", "ann>eve"}, pairNames(detail.Pairings, "reporting"))
	assert.Equal(t, []string{"boss>dan"}, pairNames(detail.Available, "reporting"))

	_, err = f.create(teamScope, f.loose, "self")
	assert.ErrorIs(t, err, thunderdome.ErrReviewCycleNoOrganization)
	_, err = f.s.ReviewCycles(context.Background(), teamScope, f.loose, f.ids["viewer"])
	assert.ErrorIs(t, err, thunderdome.ErrReviewCycleNoOrganization)
}

func TestReviewCycleOwnerChangesPairings(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "reporting", "upward")
	require.NoError(t, err)

	find := func(kind, reviewer, subject string) string {
		for _, p := range f.detail(orgScope, f.org, id).Pairings {
			if p.Type == kind && p.Reviewer.Name == reviewer && p.Subject.Name == subject {
				return p.ID
			}
		}

		return ""
	}
	add := func(keys ...thunderdome.ReviewPairingKey) error {
		return f.s.ReviewCycleAddPairings(ctx, orgScope, f.org, id, f.ids["viewer"], keys)
	}

	require.NoError(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, id, f.ids["viewer"], find("reporting", "boss", "bob")))
	require.NoError(t, add(f.key("reporting", "boss", "bob")))
	require.NoError(t, add(f.key("reporting", "boss", "bob")), "adding twice changes nothing")

	// nobody is made a reviewer the lines don't allow, nor is a kind the cycle doesn't run
	for name, key := range map[string]thunderdome.ReviewPairingKey{
		"a stranger":    f.key("reporting", "bob", "ann"),
		"an outsider":   f.key("reporting", "outsider", "ann"),
		"a mentor":      f.key("reporting", "boss", "cat"),
		"not run":       f.key("self", "ann", "ann"),
		"two reports":   f.key("upward", "ann", "boss"),
		"the wrong way": f.key("upward", "ann", "dan"),
	} {
		assert.ErrorIs(t, add(key), thunderdome.ErrReviewCyclePairingInvalid, name)
	}
	assert.Len(t, pairNames(f.detail(orgScope, f.org, id).Pairings, "reporting"), 5)

	// upward reviews go together once fewer than three would be left
	require.NoError(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, id, f.ids["viewer"], find("upward", "dan", "ann")))
	assert.Empty(t, pairNames(f.detail(orgScope, f.org, id).Pairings, "upward"))
	assert.ErrorIs(t, add(f.key("upward", "dan", "ann")), thunderdome.ErrReviewCyclePairingInvalid)
	require.NoError(t, add(f.key("upward", "dan", "ann"), f.key("upward", "eve", "ann"), f.key("upward", "fay", "ann")))
	assert.Len(t, pairNames(f.detail(orgScope, f.org, id).Pairings, "upward"), 3)
}

func TestReviewCycleAccess(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	orgCycle, err := f.create(orgScope, f.org, "self")
	require.NoError(t, err)
	teamCycle, err := f.create(teamScope, f.team, "self")
	require.NoError(t, err)

	listed := func(kind thunderdome.ScopeFeatureKind, id string) []string {
		cycles, err := f.s.ReviewCycles(ctx, kind, id, f.ids["viewer"])
		require.NoError(t, err)
		ids := make([]string, 0, len(cycles))
		for _, cycle := range cycles {
			ids = append(ids, cycle.ID)
		}

		return ids
	}
	assert.ElementsMatch(t, []string{orgCycle, teamCycle}, listed(orgScope, f.org))
	assert.Empty(t, listed(deptScope, f.dept))
	assert.Equal(t, []string{teamCycle}, listed(teamScope, f.team))

	for name, scope := range map[string]struct {
		kind thunderdome.ScopeFeatureKind
		id   string
	}{"department": {deptScope, f.dept}, "team": {teamScope, f.team}} {
		_, err := f.s.ReviewCycle(ctx, scope.kind, scope.id, orgCycle, f.ids["viewer"])
		assert.ErrorIs(t, err, thunderdome.ErrReviewCycleNotFound, name)
		assert.ErrorIs(t, f.s.ReviewCycleDelete(ctx, scope.kind, scope.id, orgCycle), thunderdome.ErrReviewCycleNotFound, name)
		assert.ErrorIs(t, f.s.ReviewCycleAddPairings(ctx, scope.kind, scope.id, orgCycle, f.ids["viewer"],
			[]thunderdome.ReviewPairingKey{f.key("self", "ann", "ann")}), thunderdome.ErrReviewCycleNotFound, name)
		assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, scope.kind, scope.id, orgCycle, f.ids["viewer"],
			f.detail(orgScope, f.org, orgCycle).Pairings[0].ID), thunderdome.ErrReviewCycleNotFound, name)
	}
	// nor can a pairing of another cycle be removed through one's own
	assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, teamScope, f.team, teamCycle, f.ids["viewer"],
		f.detail(orgScope, f.org, orgCycle).Pairings[0].ID), thunderdome.ErrReviewCycleNotFound)

	require.NoError(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, teamCycle, []string{f.ids["cat"], f.ids["boss"]}))
	detail := f.detail(teamScope, f.team, teamCycle)
	require.Len(t, detail.HRReviewers, 2)
	assert.Equal(t, "boss", detail.HRReviewers[0].Name)
	for _, name := range []string{"outsider", "viewer"} {
		assert.ErrorIs(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, teamCycle, []string{f.ids[name]}),
			thunderdome.ErrReviewCycleHRInvalid, name)
	}
	assert.Len(t, f.detail(teamScope, f.team, teamCycle).HRReviewers, 2, "kept when refused")
	other := insertOtherOrganization(f)
	assert.ErrorIs(t, f.s.ReviewCycleSetHRReviewers(ctx, other, teamCycle, []string{}), thunderdome.ErrReviewCycleNotFound)

	// the cycle stays with the organization when the team is deleted
	f.exec(`DELETE FROM thunderdome.team WHERE id = $1`, f.team)
	assert.Contains(t, listed(orgScope, f.org), teamCycle)
	assert.Equal(t, orgScope, f.detail(orgScope, f.org, teamCycle).Scope)
}

func TestReviewParticipantsSeeHRReviewers(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "reporting", "upward")
	require.NoError(t, err)
	require.NoError(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, id, []string{f.ids["cat"]}))

	mine := func(name string) []*thunderdome.ReviewParticipation {
		found, err := f.s.ReviewParticipations(ctx, f.ids[name])
		require.NoError(t, err)

		return found
	}
	dan := mine("dan")
	require.Len(t, dan, 1)
	assert.Equal(t, f.org, dan[0].OrganizationID)
	require.Len(t, dan[0].Reviews, 1, "only what dan writes")
	assert.Equal(t, "upward", dan[0].Reviews[0].Type)
	assert.Equal(t, "2027-04-09", dan[0].Reviews[0].DueDate)
	assert.Equal(t, "cat", dan[0].HRReviewers[0].Name)
	require.Len(t, mine("bob"), 1, "reviewed, though bob writes nothing")
	assert.Empty(t, mine("bob")[0].Reviews)
	assert.Empty(t, mine("cat"), "naming someone for HR doesn't make them a participant")
	assert.Empty(t, mine("outsider"))

	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["dan"])
	assert.Empty(t, mine("dan"), "gone with membership")
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`, f.org)
	assert.Empty(t, mine("bob"), "turned off")
}

func TestReviewCycleOwnerGetsNothingAboutThemselves(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "self", "reporting", "upward")
	require.NoError(t, err)

	mine, err := f.s.ReviewCycle(ctx, orgScope, f.org, id, f.ids["ann"])
	require.NoError(t, err)
	assert.Empty(t, pairNames(mine.Pairings, "upward"), "ann isn't told who reviews ann upward")
	for _, p := range mine.Pairings {
		if p.Subject.Name == "ann" {
			assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, id, f.ids["ann"], p.ID),
				thunderdome.ErrReviewCycleOwnReview)
		}
	}
	assert.ErrorIs(t, f.s.ReviewCycleAddPairings(ctx, orgScope, f.org, id, f.ids["ann"],
		[]thunderdome.ReviewPairingKey{f.key("self", "ann", "ann")}), thunderdome.ErrReviewCycleOwnReview)
	assert.Len(t, pairNames(f.detail(orgScope, f.org, id).Pairings, "upward"), 3, "nothing was removed")
}

func TestReviewCycleOfADeletedTeamDoesNotWiden(t *testing.T) {
	f := newCycleFixture(t)
	id, err := f.create(teamScope, f.team, "self")
	require.NoError(t, err)
	f.exec(`DELETE FROM thunderdome.team WHERE id = $1`, f.team)

	detail := f.detail(orgScope, f.org, id)
	assert.Len(t, detail.Pairings, 2, "keeps what it had")
	assert.Empty(t, detail.Available)
	assert.ErrorIs(t, f.s.ReviewCycleAddPairings(context.Background(), orgScope, f.org, id, f.ids["viewer"],
		[]thunderdome.ReviewPairingKey{f.key("self", "boss", "boss")}), thunderdome.ErrReviewCyclePairingInvalid)
}

func TestReviewCycleDepartedHRReviewers(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id, err := f.create(orgScope, f.org, "self")
	require.NoError(t, err)
	require.NoError(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, id, []string{f.ids["cat"], f.ids["boss"]}))
	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["cat"])

	reviewers := f.detail(orgScope, f.org, id).HRReviewers
	require.Len(t, reviewers, 1, "someone who left is no longer one")
	assert.Equal(t, "boss", reviewers[0].Name)
}

func insertOtherOrganization(f *cycleFixture) string {
	var id string
	require.NoError(f.t, f.s.DB.QueryRow(`INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`).Scan(&id))

	return id
}

func TestReviewCycleSwitches(t *testing.T) {
	f := newCycleFixture(t)

	f.exec(`UPDATE thunderdome.organization SET structure_enabled = FALSE WHERE id = $1`, f.org)
	id, err := f.create(orgScope, f.org, "self", "reporting", "upward")
	require.NoError(t, err)
	detail := f.detail(orgScope, f.org, id)
	assert.Empty(t, pairNames(detail.Pairings, "reporting"), "no lines without the structure")
	assert.Empty(t, pairNames(detail.Pairings, "upward"))
	f.exec(`UPDATE thunderdome.organization SET structure_enabled = TRUE WHERE id = $1`, f.org)

	f.exec(`INSERT INTO thunderdome.department_hidden_feature (department_id, feature) VALUES ($1, 'reviews')`, f.dept)
	for name, create := range map[string]func() (string, error){
		"the department": func() (string, error) { return f.create(deptScope, f.dept, "self") },
		"its team":       func() (string, error) { return f.create(teamScope, f.team, "self") },
	} {
		_, err := create()
		assert.ErrorIs(t, err, thunderdome.ErrReviewCycleOff, name)
	}
	id, err = f.create(orgScope, f.org, "self")
	require.NoError(t, err)
	assert.Equal(t, []string{"boss>boss", "cat>cat"}, pairNames(f.detail(orgScope, f.org, id).Pairings, "self"),
		"its people are left out of the organization's")
	id, err = f.create(orgScope, f.org, "reporting")
	require.NoError(t, err)
	assert.Empty(t, pairNames(f.detail(orgScope, f.org, id).Pairings, "reporting"),
		"nor do they review others: the boss's reports and ann's are all in it")
}
