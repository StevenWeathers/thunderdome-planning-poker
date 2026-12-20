package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/scopefeature"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/shoutout"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// shoutoutFixture is an organization with a department and its team, and a team outside any organization
type shoutoutFixture struct {
	d *db.Service
	s *shoutout.Service
	// the audiences
	org, dept, team, loose thunderdome.ShoutoutAudience
	// the people: two ordinary team members, the team's admin, an admin of the organization who is on no team,
	// an organization member on no team, and a stranger
	ann, bob, lead, orgAdmin, orgOnly, stranger string
}

func newShoutoutFixture(t *testing.T) shoutoutFixture {
	t.Helper()
	d := testDB(t)
	f := shoutoutFixture{d: d, s: &shoutout.Service{DB: d.DB, Logger: d.Logger}}

	user := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}
	f.ann, f.bob, f.lead = user("Ann"), user("Bob"), user("Lead")
	f.orgAdmin, f.orgOnly, f.stranger = user("OrgAdmin"), user("OrgOnly"), user("Stranger")

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Org') RETURNING id`)
	deptID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'Dept') RETURNING id`, orgID)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, department_id) VALUES ('Squad', $1) RETURNING id`, deptID)
	looseID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Loose') RETURNING id`)
	f.org = thunderdome.ShoutoutAudience{Type: thunderdome.ShoutoutOrganization, ID: orgID, Name: "Org"}
	f.dept = thunderdome.ShoutoutAudience{Type: thunderdome.ShoutoutDepartment, ID: deptID, Name: "Dept"}
	f.team = thunderdome.ShoutoutAudience{Type: thunderdome.ShoutoutTeam, ID: teamID, Name: "Squad"}
	f.loose = thunderdome.ShoutoutAudience{Type: thunderdome.ShoutoutTeam, ID: looseID, Name: "Loose"}

	join := func(table string, column string, id string, userID string, role string) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.`+table+` (`+column+`, user_id, role) VALUES ($1, $2, $3)`,
			id, userID, role)
		require.NoError(t, err)
	}
	for _, userID := range []string{f.ann, f.bob, f.lead, f.orgOnly} {
		join("organization_user", "organization_id", orgID, userID, "MEMBER")
	}
	join("organization_user", "organization_id", orgID, f.orgAdmin, "ADMIN")
	for _, userID := range []string{f.ann, f.bob, f.lead} {
		join("department_user", "department_id", deptID, userID, "MEMBER")
	}
	join("team_user", "team_id", teamID, f.ann, "MEMBER")
	join("team_user", "team_id", teamID, f.bob, "MEMBER")
	join("team_user", "team_id", teamID, f.lead, "ADMIN")
	join("team_user", "team_id", looseID, f.ann, "MEMBER")
	join("team_user", "team_id", looseID, f.stranger, "MEMBER")

	return f
}

func (f shoutoutFixture) praise(t *testing.T, author string, audience thunderdome.ShoutoutAudience, message string, to ...string) string {
	t.Helper()
	id, err := f.s.ShoutoutCreate(context.Background(), author, audience.Type, audience.ID, to, message, nil)
	require.NoError(t, err)

	return id
}

// feed gives the viewer's entries, of everything they are part of or of one audience
func (f shoutoutFixture) feed(t *testing.T, viewer string, audience *thunderdome.ShoutoutAudience) []*thunderdome.Shoutout {
	t.Helper()
	kind, id := "", ""
	if audience != nil {
		kind, id = audience.Type, audience.ID
	}
	entries, count, err := f.s.ShoutoutFeed(context.Background(), viewer, kind, id, "", false, 50, 0)
	require.NoError(t, err)
	assert.Equal(t, len(entries), count)

	return entries
}

func messages(entries []*thunderdome.Shoutout) []string {
	result := make([]string, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry.Message)
	}

	return result
}

func names(users []*thunderdome.ShoutoutUser) []string {
	result := make([]string, 0, len(users))
	for _, user := range users {
		result = append(result, user.Name)
	}

	return result
}

// postable is audiences as listed for those who take part in them
func postable(audiences ...thunderdome.ShoutoutAudience) []*thunderdome.ShoutoutAudience {
	result := make([]*thunderdome.ShoutoutAudience, 0, len(audiences))
	for _, audience := range audiences {
		audience.CanPost = true
		result = append(result, &audience)
	}

	return result
}

func TestShoutoutAudiences(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()

	audiences, err := f.s.ShoutoutAudiences(ctx, f.ann)
	require.NoError(t, err)
	assert.Equal(t, postable(f.org, f.dept, f.loose, f.team), audiences)

	audiences, err = f.s.ShoutoutAudiences(ctx, f.orgAdmin)
	require.NoError(t, err)
	assert.Equal(t, postable(f.org), audiences, "only what they are a member of")

	people, err := f.s.ShoutoutPeople(ctx, f.ann, f.team.Type, f.team.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Bob", "Lead"}, names(people), "everyone in it but yourself")

	for _, userID := range []string{f.orgAdmin, f.stranger} {
		_, err = f.s.ShoutoutPeople(ctx, userID, f.team.Type, f.team.ID)
		assert.ErrorIs(t, err, thunderdome.ErrShoutoutAudienceNotFound, "praise is given from inside")
	}
}

func TestShoutoutCreate(t *testing.T) {
	f := newShoutoutFixture(t)

	tests := []struct {
		name     string
		author   string
		audience thunderdome.ShoutoutAudience
		to       []string
		message  string
		want     error
	}{
		{"not a member of it", f.stranger, f.team, []string{f.ann}, "Nice", thunderdome.ErrShoutoutAudienceNotFound},
		{"an admin of it who is not in it", f.orgAdmin, f.team, []string{f.ann}, "Nice", thunderdome.ErrShoutoutAudienceNotFound},
		{"an unknown kind", f.ann, thunderdome.ShoutoutAudience{Type: "project", ID: f.team.ID}, []string{f.bob}, "Nice", thunderdome.ErrShoutoutAudienceNotFound},
		{"not an ID", f.ann, thunderdome.ShoutoutAudience{Type: "team", ID: "nope"}, []string{f.bob}, "Nice", thunderdome.ErrShoutoutAudienceNotFound},
		{"yourself", f.ann, f.team, []string{f.ann}, "Nice", thunderdome.ErrShoutoutRecipientInvalid},
		{"someone outside it", f.ann, f.team, []string{f.stranger}, "Nice", thunderdome.ErrShoutoutRecipientInvalid},
		{"one of two outside it", f.ann, f.team, []string{f.bob, f.orgOnly}, "Nice", thunderdome.ErrShoutoutRecipientInvalid},
		{"nobody", f.ann, f.team, nil, "Nice", thunderdome.ErrShoutoutInvalid},
		{"no message", f.ann, f.team, []string{f.bob}, "  ", thunderdome.ErrShoutoutInvalid},
		{"too long", f.ann, f.team, []string{f.bob}, strings.Repeat("é", thunderdome.ShoutoutMessageMaxLength+1), thunderdome.ErrShoutoutInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.s.ShoutoutCreate(context.Background(), tt.author, tt.audience.Type, tt.audience.ID, tt.to, tt.message, nil)
			assert.ErrorIs(t, err, tt.want)
		})
	}

	f.praise(t, f.ann, f.team, "  Great demo  ", f.bob, f.lead, f.bob)
	entries := f.feed(t, f.ann, nil)
	require.Len(t, entries, 1)
	assert.Equal(t, "Great demo", entries[0].Message)
	assert.Equal(t, thunderdome.ShoutoutKindShoutout, entries[0].Kind)
	assert.Equal(t, f.team, entries[0].Audience)
	assert.Equal(t, "Ann", entries[0].Author.Name)
	assert.Equal(t, []string{"Bob", "Lead"}, names(entries[0].Recipients))
}

func TestShoutoutsAboutMe(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	f.praise(t, f.ann, f.team, "for bob", f.bob)
	f.praise(t, f.bob, f.team, "from bob", f.ann)
	hidden := f.praise(t, f.lead, f.team, "hidden", f.bob)
	require.NoError(t, f.s.ShoutoutSetHidden(ctx, f.bob, hidden, true))
	kudo := func(target string, comment string) {
		_, err := f.d.DB.Exec(`INSERT INTO thunderdome.team_kudos (team_id, user_id, target_user_id, comment)
			VALUES ($1, $2, $3, $4)`, f.team.ID, f.ann, target, comment)
		require.NoError(t, err)
	}
	kudo(f.bob, "kudo for bob")
	kudo(f.lead, "kudo for lead")

	entries, count, err := f.s.ShoutoutFeed(ctx, f.bob, "", "", "", true, 50, 0)
	require.NoError(t, err)
	assert.Equal(t, []string{"kudo for bob", "for bob"}, messages(entries))
	assert.Equal(t, 2, count)
}

func TestShoutoutVisibility(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	f.praise(t, f.ann, f.team, "team", f.bob)
	f.praise(t, f.ann, f.dept, "dept", f.bob)
	f.praise(t, f.ann, f.org, "org", f.bob)
	f.praise(t, f.ann, f.loose, "loose", f.stranger)

	assert.Equal(t, []string{"loose", "org", "dept", "team"}, messages(f.feed(t, f.ann, nil)), "newest first")
	assert.Equal(t, []string{"org", "dept", "team"}, messages(f.feed(t, f.bob, nil)))
	assert.Equal(t, []string{"org"}, messages(f.feed(t, f.orgOnly, nil)))
	assert.Equal(t, []string{"loose"}, messages(f.feed(t, f.stranger, nil)), "teams outside an organization have them too")
	assert.Equal(t, []string{"team"}, messages(f.feed(t, f.bob, &f.team)))
	assert.Equal(t, []string{"team"}, messages(f.feed(t, f.orgAdmin, &f.team)), "an admin may look in to moderate")
	assert.Equal(t, []string{"org"}, messages(f.feed(t, f.orgAdmin, nil)), "but only their own audiences show unasked")

	for name, viewer := range map[string]string{"stranger": f.stranger, "organization member": f.orgOnly} {
		_, _, err := f.s.ShoutoutFeed(ctx, viewer, f.team.Type, f.team.ID, "", false, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrShoutoutAudienceNotFound, name)
	}

	page, count, err := f.s.ShoutoutFeed(ctx, f.ann, "", "", "", false, 2, 1)
	require.NoError(t, err)
	assert.Equal(t, 4, count)
	assert.Equal(t, []string{"org", "dept"}, messages(page))
}

func TestShoutoutDelete(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()

	tests := []struct {
		name     string
		actor    string
		audience thunderdome.ShoutoutAudience
		want     error
	}{
		{"the author", f.ann, f.team, nil},
		{"a team admin", f.lead, f.team, nil},
		{"an organization admin of the team", f.orgAdmin, f.team, nil},
		{"an organization admin of the department", f.orgAdmin, f.dept, nil},
		{"the organization admin", f.orgAdmin, f.org, nil},
		{"the recipient", f.bob, f.team, thunderdome.ErrShoutoutNotAllowed},
		{"a team admin, of the organization's", f.lead, f.org, thunderdome.ErrShoutoutNotAllowed},
		{"someone who can't see it", f.stranger, f.team, thunderdome.ErrShoutoutNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := f.praise(t, f.ann, tt.audience, tt.name, f.bob)
			err := f.s.ShoutoutDelete(ctx, tt.actor, id)
			assert.ErrorIs(t, err, tt.want)

			var exists bool
			require.NoError(t, f.d.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM thunderdome.shoutout WHERE id = $1)`, id).Scan(&exists))
			assert.Equal(t, tt.want != nil, exists)
		})
	}

	assert.ErrorIs(t, f.s.ShoutoutDelete(ctx, f.ann, "nope"), thunderdome.ErrShoutoutNotFound)

	f.praise(t, f.ann, f.team, "flags", f.bob)
	for viewer, want := range map[string]bool{f.ann: true, f.lead: true, f.bob: false} {
		for _, entry := range f.feed(t, viewer, &f.team) {
			if entry.Message == "flags" {
				assert.Equal(t, want, entry.CanDelete)
				assert.Equal(t, viewer == f.bob, entry.IsRecipient)
			}
		}
	}
}

func TestShoutoutHide(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	id := f.praise(t, f.ann, f.team, "both", f.bob, f.lead)

	assert.ErrorIs(t, f.s.ShoutoutSetHidden(ctx, f.ann, id, true), thunderdome.ErrShoutoutNotAllowed, "only those praised")
	assert.ErrorIs(t, f.s.ShoutoutSetHidden(ctx, f.stranger, id, true), thunderdome.ErrShoutoutNotFound)

	require.NoError(t, f.s.ShoutoutSetHidden(ctx, f.bob, id, true))
	entries := f.feed(t, f.ann, &f.team)
	require.Len(t, entries, 1)
	assert.Equal(t, []string{"Lead"}, names(entries[0].Recipients), "others no longer see them praised")
	entries = f.feed(t, f.bob, &f.team)
	require.Len(t, entries, 1)
	assert.Equal(t, []string{"Bob", "Lead"}, names(entries[0].Recipients))
	assert.True(t, entries[0].Hidden)

	require.NoError(t, f.s.ShoutoutSetHidden(ctx, f.lead, id, true))
	assert.Len(t, f.feed(t, f.ann, &f.team), 1, "the author still has it, to delete")
	assert.Len(t, f.feed(t, f.bob, &f.team), 1)
	assert.Empty(t, f.feed(t, f.orgAdmin, nil), "gone from everyone else's feed")

	require.NoError(t, f.s.ShoutoutSetHidden(ctx, f.bob, id, false))
	assert.Equal(t, []string{"Bob"}, names(f.feed(t, f.orgAdmin, &f.team)[0].Recipients))
}

func TestShoutoutReactions(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	id := f.praise(t, f.ann, f.team, "react", f.bob)

	require.NoError(t, f.s.ShoutoutReact(ctx, f.bob, id, "🎉"))
	require.NoError(t, f.s.ShoutoutReact(ctx, f.bob, id, "🎉"), "reacting again changes nothing")
	require.NoError(t, f.s.ShoutoutReact(ctx, f.lead, id, "🎉"))
	assert.ErrorIs(t, f.s.ShoutoutReact(ctx, f.stranger, id, "🎉"), thunderdome.ErrShoutoutNotFound)
	assert.ErrorIs(t, f.s.ShoutoutReact(ctx, f.bob, id, " "), thunderdome.ErrShoutoutInvalid)
	assert.ErrorIs(t, f.s.ShoutoutReact(ctx, f.bob, id, strings.Repeat("a", 33)), thunderdome.ErrShoutoutInvalid)

	reactions := f.feed(t, f.ann, nil)[0].Reactions
	require.Len(t, reactions, 2)
	var bobs string
	for _, reaction := range reactions {
		if reaction.UserID == f.bob {
			bobs = reaction.ID
		}
	}

	assert.ErrorIs(t, f.s.ShoutoutUnreact(ctx, f.lead, id, bobs), thunderdome.ErrShoutoutNotFound, "only your own")
	require.NoError(t, f.s.ShoutoutUnreact(ctx, f.bob, id, bobs))
	assert.Len(t, f.feed(t, f.ann, nil)[0].Reactions, 1)
}

func TestShoutoutKudos(t *testing.T) {
	f := newShoutoutFixture(t)
	insertID(t, f.d, `INSERT INTO thunderdome.team_kudos (team_id, user_id, target_user_id, comment, kudos_date)
		VALUES ($1, $2, $3, 'kudos', CURRENT_DATE) RETURNING id`, f.team.ID, f.ann, f.bob)

	entries := f.feed(t, f.lead, nil)
	require.Len(t, entries, 1)
	assert.Equal(t, thunderdome.ShoutoutKindKudo, entries[0].Kind)
	assert.Equal(t, "kudos", entries[0].Message)
	assert.Equal(t, "Ann", entries[0].Author.Name)
	assert.Equal(t, []string{"Bob"}, names(entries[0].Recipients))
	assert.False(t, entries[0].CanDelete, "kudos are changed on the check-in page")

	assert.Len(t, f.feed(t, f.bob, &f.team), 1)
	assert.Empty(t, f.feed(t, f.orgOnly, nil))
	assert.Empty(t, f.feed(t, f.orgAdmin, &f.team), "kudos stay with their team")
	assert.Empty(t, f.feed(t, f.lead, &f.dept))
}

// TestShoutoutTurnedOff checks that turning shoutouts off takes them from the level that does and those under it
func TestShoutoutTurnedOff(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	features := &scopefeature.Service{DB: f.d.DB, Logger: f.d.Logger}
	id := f.praise(t, f.ann, f.team, "team", f.bob)
	f.praise(t, f.ann, f.dept, "dept", f.bob)
	f.praise(t, f.ann, f.org, "org", f.bob)
	f.praise(t, f.ann, f.loose, "loose", f.stranger)

	tests := []struct {
		kind thunderdome.ScopeFeatureKind
		off  thunderdome.ShoutoutAudience
		want []string
	}{
		{thunderdome.ScopeFeatureTeam, f.team, []string{"loose", "org", "dept"}},
		{thunderdome.ScopeFeatureDepartment, f.dept, []string{"loose", "org"}},
		{thunderdome.ScopeFeatureOrganization, f.org, []string{"loose"}},
	}
	for _, tt := range tests {
		t.Run(tt.off.Type, func(t *testing.T) {
			require.NoError(t, features.SetScopeFeatures(ctx, tt.kind, tt.off.ID, []string{thunderdome.ScopeFeatureShoutouts}))
			t.Cleanup(func() { require.NoError(t, features.SetScopeFeatures(ctx, tt.kind, tt.off.ID, []string{})) })

			assert.Equal(t, tt.want, messages(f.feed(t, f.ann, nil)))
			_, _, err := f.s.ShoutoutFeed(ctx, f.ann, f.team.Type, f.team.ID, "", false, 50, 0)
			assert.ErrorIs(t, err, thunderdome.ErrShoutoutAudienceNotFound)
			_, err = f.s.ShoutoutCreate(ctx, f.ann, f.team.Type, f.team.ID, []string{f.bob}, "no", nil)
			assert.ErrorIs(t, err, thunderdome.ErrShoutoutAudienceNotFound)
			assert.ErrorIs(t, f.s.ShoutoutReact(ctx, f.bob, id, "🎉"), thunderdome.ErrShoutoutNotFound)
		})
	}

	assert.Len(t, f.feed(t, f.ann, nil), 4, "turning it back on brings them back")
}

// TestShoutoutAccountDeletion checks that praise outlives its author, and goes with the last of those praised
func TestShoutoutAccountDeletion(t *testing.T) {
	f := newShoutoutFixture(t)
	f.praise(t, f.ann, f.team, "kept", f.bob)

	_, err := f.d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, f.ann)
	require.NoError(t, err)
	entries := f.feed(t, f.lead, &f.team)
	require.Len(t, entries, 1)
	assert.Nil(t, entries[0].Author)

	_, err = f.d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, f.bob)
	require.NoError(t, err)
	assert.Empty(t, f.feed(t, f.lead, &f.team))
}

// TestShoutoutViewers checks that a viewer reads what a member does and changes nothing but how they are shown
func TestShoutoutViewers(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	id := f.praise(t, f.ann, f.team, "watched", f.bob)
	require.NoError(t, f.s.ShoutoutReact(ctx, f.bob, id, "🎉"))
	own := f.praise(t, f.bob, f.team, "before", f.ann)
	_, err := f.d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'VIEWER' WHERE team_id = $1 AND user_id = $2`,
		f.team.ID, f.bob)
	require.NoError(t, err)

	entries := f.feed(t, f.bob, &f.team)
	require.Len(t, entries, 2)
	for _, entry := range entries {
		assert.False(t, entry.CanReact)
		assert.False(t, entry.CanDelete)
	}
	assert.True(t, f.feed(t, f.ann, &f.team)[0].CanReact)

	audiences, err := f.s.ShoutoutAudiences(ctx, f.bob)
	require.NoError(t, err)
	for _, audience := range audiences {
		assert.Equal(t, audience.ID != f.team.ID, audience.CanPost, audience.Name)
	}

	_, err = f.s.ShoutoutCreate(ctx, f.bob, f.team.Type, f.team.ID, []string{f.ann}, "no", nil)
	assert.ErrorIs(t, err, thunderdome.ErrShoutoutNotAllowed)
	_, err = f.s.ShoutoutPeople(ctx, f.bob, f.team.Type, f.team.ID)
	assert.ErrorIs(t, err, thunderdome.ErrShoutoutNotAllowed)
	assert.ErrorIs(t, f.s.ShoutoutReact(ctx, f.bob, id, "👏"), thunderdome.ErrShoutoutNotAllowed)
	assert.ErrorIs(t, f.s.ShoutoutUnreact(ctx, f.bob, id, f.feed(t, f.ann, &f.team)[1].Reactions[0].ID),
		thunderdome.ErrShoutoutNotAllowed)
	assert.ErrorIs(t, f.s.ShoutoutDelete(ctx, f.bob, own), thunderdome.ErrShoutoutNotAllowed)
	assert.NoError(t, f.s.ShoutoutSetHidden(ctx, f.bob, id, true), "their own name is theirs to hide")

	f.praise(t, f.ann, f.team, "to a viewer", f.bob)
}

// TestShoutoutHiddenStaysModerated checks that hiding every name doesn't put praise beyond those who run its audience
func TestShoutoutHiddenStaysModerated(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	id := f.praise(t, f.ann, f.team, "hidden", f.bob)
	require.NoError(t, f.s.ShoutoutSetHidden(ctx, f.bob, id, true))

	for name, admin := range map[string]string{"team admin": f.lead, "organization admin": f.orgAdmin} {
		entries := f.feed(t, admin, &f.team)
		require.Len(t, entries, 1, name)
		assert.Empty(t, entries[0].Recipients, name)
		assert.True(t, entries[0].CanDelete, name)
	}
	assert.Empty(t, f.feed(t, f.lead, nil), "it is off everyone's own feed all the same")
	_, err := f.d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'MEMBER' WHERE team_id = $1 AND user_id = $2`,
		f.team.ID, f.lead)
	require.NoError(t, err)
	assert.Empty(t, f.feed(t, f.lead, &f.team), "nor shown to other members")
	_, err = f.d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'ADMIN' WHERE team_id = $1 AND user_id = $2`,
		f.team.ID, f.lead)
	require.NoError(t, err)
	require.NoError(t, f.s.ShoutoutDelete(ctx, f.lead, id))
}

// TestShoutoutHideAfterLeaving checks that someone who has left can still take their name off
func TestShoutoutHideAfterLeaving(t *testing.T) {
	f := newShoutoutFixture(t)
	ctx := context.Background()
	id := f.praise(t, f.ann, f.team, "left", f.bob, f.lead)
	_, err := f.d.DB.Exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team.ID, f.bob)
	require.NoError(t, err)

	require.NoError(t, f.s.ShoutoutSetHidden(ctx, f.bob, id, true))
	assert.Equal(t, []string{"Lead"}, names(f.feed(t, f.ann, &f.team)[0].Recipients))
	assert.ErrorIs(t, f.s.ShoutoutSetHidden(ctx, f.stranger, id, true), thunderdome.ErrShoutoutNotFound)
}
