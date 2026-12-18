package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (f *cycleFixture) peerCycle(kind thunderdome.ScopeFeatureKind, id string, count int, limit int, types ...string) string {
	settings := cycleSettings(append(types, "peer")...)
	settings.PeerCount, settings.PeerCap = count, limit
	cycleID, err := f.s.ReviewCycleCreate(context.Background(), kind, id, f.ids["boss"], settings,
		reviewContent("Questions"), "", 0)
	require.NoError(f.t, err)

	return cycleID
}

func (f *cycleFixture) peers(user string, cycleID string) *thunderdome.ReviewPeers {
	view, err := f.s.ReviewPeers(context.Background(), f.ids[user], cycleID)
	require.NoError(f.t, err)

	return view
}

func peerNames(peers []*thunderdome.ReviewPeer) []string {
	names := make([]string, 0)
	for _, p := range peers {
		names = append(names, p.Name)
	}

	return names
}

func TestReviewPeerNamingAndApproval(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id := f.peerCycle(orgScope, f.org, 2, 2, "reporting")
	name := func(user, peer string) error { return f.s.ReviewPeerName(ctx, f.ids[user], id, f.ids[peer]) }
	approve := func(lead, subject string, peers ...string) error {
		ids := make([]string, 0, len(peers))
		for _, p := range peers {
			ids = append(ids, f.ids[p])
		}

		return f.s.ReviewPeersApprove(ctx, f.ids[lead], id, f.ids[subject], ids)
	}
	shown := func(user string) int {
		list, err := (&notification.Service{DB: f.s.DB, Logger: f.s.Logger}).GetUserNotifications(ctx, f.ids[user], true, true)
		require.NoError(t, err)

		return len(list)
	}

	view := f.peers("dan", id)
	assert.True(t, view.CanName)
	assert.Equal(t, []string{"bob", "boss", "cat", "eve", "fay"}, peerNames(view.Choices),
		"neither themselves, their lead, viewers nor outsiders")
	for _, peer := range []string{"dan", "ann", "viewer", "outsider"} {
		assert.ErrorIs(t, name("dan", peer), thunderdome.ErrReviewPeerUnavailable, peer)
	}

	require.NoError(t, name("dan", "eve"))
	require.NoError(t, name("dan", "bob"))
	assert.ErrorIs(t, name("dan", "cat"), thunderdome.ErrReviewPeerLimit)
	assert.Equal(t, []string{"bob", "eve"}, peerNames(f.peers("dan", id).Named))
	assert.Equal(t, 1, shown("ann"), "the lead is told once")

	// named peers are nobody's reviews until approved, and only the lead sees them
	mine, err := f.s.ReviewParticipations(ctx, f.ids["ann"])
	require.NoError(t, err)
	assert.Equal(t, 2, mine[0].PeersToApprove)
	lead := f.peers("ann", id)
	require.Len(t, lead.ToApprove, 1)
	assert.Equal(t, []string{"bob", "eve"}, peerNames(lead.ToApprove[0].Peers))
	for _, other := range []string{"boss", "eve", "fay"} {
		assert.Empty(t, f.peers(other, id).ToApprove, other)
		assert.ErrorIs(t, approve(other, "dan", "eve"), thunderdome.ErrReviewCycleNotFound, other)
		assert.ErrorIs(t, f.s.ReviewPeerWithdraw(ctx, f.ids[other], id, f.ids["dan"], f.ids["eve"]),
			thunderdome.ErrReviewCycleNotFound, other)
	}
	assert.ErrorIs(t, approve("dan", "dan", "eve"), thunderdome.ErrReviewCycleNotFound, "nobody approves their own")

	// the cap counts those waiting
	require.NoError(t, name("fay", "eve"))
	assert.ErrorIs(t, name("bob", "eve"), thunderdome.ErrReviewPeerUnavailable)
	for _, choice := range f.peers("bob", id).Choices {
		if choice.Name == "eve" {
			assert.Equal(t, 2, choice.Load)
		}
	}

	assert.ErrorIs(t, approve("ann", "dan", "eve", "cat"), thunderdome.ErrReviewPeerUnavailable, "all or none")
	require.NoError(t, approve("ann", "dan", "eve"))
	require.NoError(t, f.s.ReviewPeerWithdraw(ctx, f.ids["ann"], id, f.ids["dan"], f.ids["bob"]))
	named := f.peers("dan", id).Named
	require.Equal(t, []string{"eve"}, peerNames(named))
	assert.True(t, named[0].Approved)
	assert.ErrorIs(t, f.s.ReviewPeerWithdraw(ctx, f.ids["dan"], id, f.ids["dan"], f.ids["eve"]),
		thunderdome.ErrReviewCycleNotFound, "approved peers stay")
	assert.Equal(t, []string{"eve>dan"}, pairNames(f.detail(orgScope, f.org, id).Pairings, "peer"))
	review := f.pairing(id, "peer", "eve", "dan")
	require.NoError(t, f.save(f.ids["eve"], review, true))

	require.NoError(t, f.s.ReviewPeerWithdraw(ctx, f.ids["fay"], id, f.ids["fay"], f.ids["eve"]))
	assert.Equal(t, 0, shown("ann"), "nothing left to approve")

	// with no lead there is no one to ask
	require.NoError(t, name("boss", "dan"))
	assert.True(t, f.peers("boss", id).Named[0].Approved)

	// the owner is not bound by the limits, but is by who may review
	add := func(reviewer, subject string) error {
		return f.s.ReviewCycleAddPairings(ctx, orgScope, f.org, id, f.ids["viewer"],
			[]thunderdome.ReviewPairingKey{f.key("peer", reviewer, subject)})
	}
	require.NoError(t, name("bob", "eve"))
	require.NoError(t, add("eve", "cat"), "past the cap")
	require.NoError(t, add("eve", "bob"), "takes the place of the naming")
	assert.Empty(t, f.peers("boss", id).ToApprove)
	for _, pair := range [][2]string{{"viewer", "dan"}, {"outsider", "dan"}, {"dan", "dan"}, {"dan", "outsider"}} {
		assert.ErrorIs(t, add(pair[0], pair[1]), thunderdome.ErrReviewCyclePairingInvalid, pair)
	}

	// an owner learns nothing of their own peers' progress
	detail, err := f.s.ReviewCycle(ctx, orgScope, f.org, id, f.ids["dan"])
	require.NoError(t, err)
	for _, p := range detail.Pairings {
		if p.Type == "peer" && p.Subject.Name == "dan" {
			assert.Empty(t, p.Status)
		}
	}
	assert.Equal(t, 0, detail.SubmittedCount)

	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, orgScope, f.org, id, true))
	assert.ErrorIs(t, name("fay", "bob"), thunderdome.ErrReviewCycleClosed)
}

func TestReviewPeersFollowTheCycle(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()

	// only those the cycle covers are reviewed, by anyone in the organization
	id := f.peerCycle(teamScope, f.team, 3, 5)
	assert.Contains(t, peerNames(f.peers("dan", id).Choices), "boss")
	_, err := f.s.ReviewPeers(ctx, f.ids["bob"], id)
	assert.ErrorIs(t, err, thunderdome.ErrReviewCycleNotFound)
	assert.ErrorIs(t, f.s.ReviewPeerName(ctx, f.ids["bob"], id, f.ids["dan"]), thunderdome.ErrReviewCycleNotFound)

	// a cycle of only peer reviews still shows to those who name them, and their lead comes from the reporting lines
	mine, err := f.s.ReviewParticipations(ctx, f.ids["dan"])
	require.NoError(t, err)
	require.Len(t, mine, 1)
	assert.True(t, mine[0].Peers)
	require.NoError(t, f.s.ReviewPeerName(ctx, f.ids["dan"], id, f.ids["fay"]))
	require.NoError(t, f.s.ReviewPeersApprove(ctx, f.ids["ann"], id, f.ids["dan"], []string{f.ids["fay"]}))

	other := f.peerCycle(orgScope, f.org, 3, 5)
	require.NoError(t, f.s.ReviewPeerName(ctx, f.ids["dan"], other, f.ids["fay"]))
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`, f.org)
	_, err = f.s.ReviewPeers(ctx, f.ids["dan"], other)
	assert.ErrorIs(t, err, thunderdome.ErrReviewCycleNotFound)
	assert.ErrorIs(t, f.s.ReviewPeerName(ctx, f.ids["dan"], other, f.ids["eve"]), thunderdome.ErrReviewCycleNotFound)
	assert.ErrorIs(t, f.s.ReviewPeersApprove(ctx, f.ids["ann"], other, f.ids["dan"], []string{f.ids["fay"]}),
		thunderdome.ErrReviewCycleNotFound)
}

func TestReviewPeersWhenPeopleMoveOn(t *testing.T) {
	f := newCycleFixture(t)
	ctx := context.Background()
	id := f.peerCycle(orgScope, f.org, 1, 5, "reporting")
	name := func(user, peer string) error { return f.s.ReviewPeerName(ctx, f.ids[user], id, f.ids[peer]) }
	load := func(person string) int {
		for _, choice := range f.peers("boss", id).Choices {
			if choice.Name == person {
				return choice.Load
			}
		}
		t.Fatal("not a choice " + person)

		return 0
	}
	shown := func(user string) int {
		list, err := (&notification.Service{DB: f.s.DB, Logger: f.s.Logger}).GetUserNotifications(ctx, f.ids[user], true, true)
		require.NoError(t, err)

		return len(list)
	}

	// a peer who becomes the lead can't approve themselves, and the new lead is told of the rest
	require.NoError(t, name("dan", "boss"))
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		SELECT organization_id, $1, lead_id, role_id, role_name, role_kind
		FROM thunderdome.organization_reporting_link WHERE user_id = $2 LIMIT 1`, f.ids["dan"], f.ids["bob"])
	require.NoError(t, f.s.ReviewCycleReassign(ctx, orgScope, f.org, id, f.ids["viewer"],
		f.pairing(id, "reporting", "ann", "dan"), f.ids["boss"]))
	_, err := f.s.ReviewPeers(ctx, f.ids["dan"], id)
	require.NoError(t, err)
	assert.Empty(t, f.peers("boss", id).ToApprove)
	assert.ErrorIs(t, f.s.ReviewPeersApprove(ctx, f.ids["boss"], id, f.ids["dan"], []string{f.ids["boss"]}),
		thunderdome.ErrReviewPeerUnavailable)
	assert.Empty(t, f.peers("dan", id).Named, "so their place is free")

	require.NoError(t, name("eve", "fay"))
	require.NoError(t, f.s.ReviewCycleReassign(ctx, orgScope, f.org, id, f.ids["viewer"],
		f.pairing(id, "reporting", "boss", "dan"), f.ids["ann"]))

	// the owner sees what is waiting, save their own
	pending := func(reader string) []string {
		detail, err := f.s.ReviewCycle(ctx, orgScope, f.org, id, f.ids[reader])
		require.NoError(t, err)

		return pairNames(detail.PeerPending, "peer")
	}
	assert.Equal(t, []string{"boss>dan", "fay>eve"}, pending("viewer"), "boss no longer leads dan, so is waiting again")
	assert.Equal(t, []string{"boss>dan"}, pending("eve"))

	// someone who has left holds nobody's place
	require.NoError(t, name("bob", "cat"))
	assert.Equal(t, 1, load("cat"))
	assert.Equal(t, 1, shown("boss"))
	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["bob"])
	assert.Equal(t, 0, load("cat"))
	assert.Equal(t, 0, shown("boss"))

	// nor does a deleted reviewer
	require.NoError(t, f.s.ReviewPeersApprove(ctx, f.ids["ann"], id, f.ids["eve"], []string{f.ids["fay"]}))
	require.NoError(t, f.save(f.ids["fay"], f.pairing(id, "peer", "fay", "eve"), true))
	users := &user.Service{DB: f.s.DB, Logger: f.s.Logger}
	require.NoError(t, users.DeleteUser(ctx, f.ids["fay"]))
	require.NoError(t, name("eve", "cat"))

	require.NoError(t, f.s.ReviewCycleSetClosed(ctx, orgScope, f.org, id, true))
	assert.ErrorIs(t, f.s.ReviewPeerName(ctx, f.ids["outsider"], id, f.ids["cat"]), thunderdome.ErrReviewCycleNotFound,
		"an outsider isn't told the cycle is closed")
}
