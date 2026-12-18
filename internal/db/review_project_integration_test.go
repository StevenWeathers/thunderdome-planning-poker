package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectReviewFixture struct {
	*releaseFixture
	project string
}

// a project of the team dan and eve are in, with fay and bob added to it, and viewer looking on
func newProjectReviewFixture(t *testing.T, outside bool) *projectReviewFixture {
	f := &projectReviewFixture{releaseFixture: &releaseFixture{cycleFixture: newCycleFixture(t)}}
	f.exec(`UPDATE thunderdome.organization_role SET review_access = 'direct' WHERE name = 'Lead of people'`)
	if outside {
		f.exec(`UPDATE thunderdome.team SET department_id = NULL, organization_id = NULL WHERE id = $1`, f.team)
	}
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('REL', 'Release', $1) RETURNING id`, f.team).Scan(&f.project))
	for user, role := range map[string]string{"fay": "MEMBER", "bob": "MEMBER", "viewer": "VIEWER"} {
		f.exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, $3)`,
			f.project, f.ids[user], role)
	}

	return f
}

func (f *projectReviewFixture) start(anonymous bool) {
	content := thunderdome.ReviewTemplateContent{
		Name: "Q", ReviewTypes: []string{"self", "peer"}, RatingScale: []string{"a", "b", "c"},
		Questions: []*thunderdome.ReviewQuestion{
			{Heading: "Open", AnswerType: "text", ReviewTypes: []string{"self", "peer"}},
			{Heading: "Private", AnswerType: "text", ReviewTypes: []string{"peer"}, HiddenFromSubject: true},
		},
	}
	require.NoError(f.t, content.Normalize())
	settings := thunderdome.ReviewCycleSettings{Name: "Release 1", PeriodKind: "custom", StartDate: "2027-01-01",
		EndDate: "2027-01-01", DueDates: map[string]string{"self": "2027-02-01", "peer": "2027-02-01"}}
	require.NoError(f.t, settings.Normalize())
	// whoever starts it need not be on the project
	id, err := f.s.ProjectReviewCreate(context.Background(), f.project, f.ids["boss"], settings, anonymous, content, "", 0)
	require.NoError(f.t, err)
	f.id, f.open, f.private = id, content.Questions[0].ID, content.Questions[1].ID
}

func (f *projectReviewFixture) release() {
	require.NoError(f.t, f.s.ReviewCycleRelease(context.Background(), thunderdome.ReviewScopeProject, f.project, f.id))
}

func (f *projectReviewFixture) detail(reader string) *thunderdome.ReviewCycleDetail {
	detail, err := f.s.ProjectReview(context.Background(), f.project, f.id, f.ids[reader])
	require.NoError(f.t, err)

	return detail
}

func TestProjectReviewPairsThoseOnTheProject(t *testing.T) {
	f := newProjectReviewFixture(t, false)
	ctx := context.Background()
	f.start(false)

	detail := f.detail("boss")
	// dan, eve, fay and bob each review all four
	assert.Len(t, detail.Pairings, 16)
	assert.Empty(t, detail.Available)
	assert.Equal(t, thunderdome.ReviewScopeProject, thunderdome.ScopeFeatureKind(detail.Scope))

	// the organization and team leave it to the project
	listed, err := f.s.ReviewCycles(ctx, orgScope, f.org, f.ids["viewer"])
	require.NoError(t, err)
	assert.Empty(t, listed)
	assert.ErrorIs(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, f.id, []string{f.ids["cat"]}),
		thunderdome.ErrReviewCycleNotFound)
	listed, err = f.s.ProjectReviews(ctx, f.project, f.ids["boss"])
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "Release", listed[0].ScopeName)

	// pairs can be trimmed and put back, only among those on the project
	trimmed := f.pairing(f.id, "peer", "dan", "eve")
	require.NoError(t, f.s.ReviewCycleRemovePairing(ctx, thunderdome.ReviewScopeProject, f.project, f.id,
		f.ids["boss"], trimmed))
	assert.Len(t, f.detail("boss").Available, 1)
	add := func(reviewer, subject string) error {
		return f.s.ProjectReviewAddPairings(ctx, f.project, f.id, f.ids["boss"],
			[]thunderdome.ReviewPairingKey{f.key("peer", reviewer, subject)})
	}
	require.NoError(t, add("dan", "eve"))
	assert.ErrorIs(t, add("ann", "eve"), thunderdome.ErrReviewCyclePairingInvalid)
	assert.ErrorIs(t, add("viewer", "eve"), thunderdome.ErrReviewCyclePairingInvalid)

	// only peer pairs are trimmed
	assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, thunderdome.ReviewScopeProject, f.project, f.id,
		f.ids["boss"], f.pairing(f.id, "self", "dan", "dan")), thunderdome.ErrReviewCyclePairingInvalid)
	people, err := f.s.ProjectReviewParticipants(ctx, f.project)
	require.NoError(t, err)
	assert.Equal(t, 4, people)
	// a team that no longer takes part brings no one
	var stale string
	require.NoError(t, f.s.DB.QueryRow(`INSERT INTO thunderdome.team (name) VALUES ('Left') RETURNING id`).Scan(&stale))
	f.exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, stale, f.ids["ann"])
	f.exec(`INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)`, f.project, stale)
	assert.ErrorIs(t, add("ann", "eve"), thunderdome.ErrReviewCyclePairingInvalid)

	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'reviews')`, f.team)
	assert.ErrorIs(t, add("dan", "eve"), thunderdome.ErrReviewCycleOff)
}

func TestAnonymousProjectReviewResults(t *testing.T) {
	f := newProjectReviewFixture(t, false)
	ctx := context.Background()
	f.start(true)
	f.write("self", "dan", "dan", "mine")
	for _, peer := range []string{"eve", "fay", "bob"} {
		f.write("peer", peer, "dan", "from "+peer)
	}
	f.write("peer", "dan", "eve", "one")
	form, err := f.s.Review(ctx, f.ids["dan"], f.pairing(f.id, "peer", "dan", "fay"))
	require.NoError(t, err)
	assert.True(t, form.Project)
	assert.True(t, form.Anonymous)
	assert.Equal(t, "Release", form.OrganizationName)

	// nothing until released, to anyone
	f.hidden("dan", "dan", "ann", "boss", "eve", "cat")
	f.release()

	own := f.results("dan", "dan")
	reviewers, combined := seen(own, f.releaseFixture)
	assert.Equal(t, []string{"self:dan"}, reviewers)
	assert.Equal(t, map[string]int{"peer": 3}, combined)
	require.Len(t, own.Questions, 1)
	// the reporting lead has names
	reviewers, _ = seen(f.results("ann", "dan"), f.releaseFixture)
	assert.Equal(t, []string{"self:dan", "peer:bob", "peer:eve", "peer:fay"}, reviewers)
	// the admin, and those reviewed beside them, have nothing
	f.hidden("dan", "boss", "eve", "cat", "viewer")
	_, combined = seen(f.results("eve", "eve"), f.releaseFixture)
	assert.Equal(t, map[string]int{"peer": -1}, combined)
	// nothing more can be paired
	assert.ErrorIs(t, f.s.ProjectReviewAddPairings(ctx, f.project, f.id, f.ids["boss"],
		[]thunderdome.ReviewPairingKey{f.key("peer", "dan", "eve")}), thunderdome.ErrReviewCyclePairingInvalid)

	require.NoError(t, f.s.ReviewAcknowledge(ctx, f.ids["dan"], f.id, "ok"))
}

func TestNamedProjectReviewOutsideAnOrganization(t *testing.T) {
	f := newProjectReviewFixture(t, true)
	ctx := context.Background()
	f.start(false)
	f.write("peer", "eve", "dan", "from eve")
	f.hidden("dan", "dan")
	f.release()

	reviewers, combined := seen(f.results("dan", "dan"), f.releaseFixture)
	assert.Equal(t, []string{"peer:eve"}, reviewers)
	assert.Empty(t, combined)
	f.hidden("dan", "eve", "ann", "boss")

	cycles, err := f.s.ReviewParticipations(ctx, f.ids["dan"])
	require.NoError(t, err)
	require.Len(t, cycles, 1)
	assert.Equal(t, "Release", cycles[0].OrganizationName)
	listed, err := f.s.ReviewResultsList(ctx, f.ids["dan"])
	require.NoError(t, err)
	require.Len(t, listed, 1)

	// leaving the project's teams takes it away
	f.exec(`DELETE FROM thunderdome.team_user WHERE user_id = $1`, f.ids["dan"])
	f.hidden("dan", "dan")
	cycles, err = f.s.ReviewParticipations(ctx, f.ids["dan"])
	require.NoError(t, err)
	assert.Empty(t, cycles)
}

func TestDeletingAProjectTakesItsUnreachableReviews(t *testing.T) {
	for _, tc := range []struct {
		name              string
		outside, released bool
		kept              int
	}{
		{name: "unreleased", kept: 0},
		{name: "released in an organization", released: true, kept: 1},
		{name: "released outside one", outside: true, released: true, kept: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newProjectReviewFixture(t, tc.outside)
			f.start(false)
			if tc.released {
				f.release()
			}
			projects := &project.Service{DB: f.s.DB}
			assert.ErrorIs(t, projects.DeleteTeamProject(context.Background(), f.org, f.project), thunderdome.ErrProjectNotFound)
			require.NoError(t, projects.DeleteTeamProject(context.Background(), f.team, f.project))
			var kept int
			require.NoError(t, f.s.DB.QueryRow(`SELECT count(*) FROM thunderdome.review_cycle WHERE id = $1`,
				f.id).Scan(&kept))
			assert.Equal(t, tc.kept, kept)
		})
	}
}
