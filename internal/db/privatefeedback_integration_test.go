package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/privatefeedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/scopefeature"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// privateFeedbackFixture uses the people and places of the shoutout fixture
type privateFeedbackFixture struct {
	shoutoutFixture
	fb *privatefeedback.Service
}

func newPrivateFeedbackFixture(t *testing.T) privateFeedbackFixture {
	t.Helper()
	f := newShoutoutFixture(t)

	return privateFeedbackFixture{shoutoutFixture: f, fb: &privatefeedback.Service{DB: f.d.DB, Logger: f.d.Logger}}
}

func (f privateFeedbackFixture) send(t *testing.T, from string, to string, message string) string {
	t.Helper()
	id, err := f.fb.PrivateFeedbackSend(context.Background(), from, to, message, "")
	require.NoError(t, err)

	return id
}

func (f privateFeedbackFixture) list(t *testing.T, userID string, box string) []*thunderdome.PrivateFeedback {
	t.Helper()
	entries, count, err := f.fb.PrivateFeedbackList(context.Background(), userID, box, 20, 0)
	require.NoError(t, err)
	assert.Equal(t, len(entries), count)

	return entries
}

func (f privateFeedbackFixture) colleagues(t *testing.T, userID string) []string {
	t.Helper()
	people, err := f.fb.PrivateFeedbackPeople(context.Background(), userID)
	require.NoError(t, err)
	result := []string{}
	for _, person := range people {
		result = append(result, person.Name)
	}

	return result
}

func (f privateFeedbackFixture) notices(t *testing.T, userID string) []string {
	t.Helper()
	service := &notification.Service{DB: f.d.DB, Logger: f.d.Logger}
	listed, err := service.GetUserNotifications(context.Background(), userID, true, true)
	require.NoError(t, err)
	result := []string{}
	for _, n := range listed {
		result = append(result, n.Type+" "+n.Data["actor"])
	}

	return result
}

func TestPrivateFeedbackColleagues(t *testing.T) {
	f := newPrivateFeedbackFixture(t)

	assert.Equal(t, []string{"Bob", "Lead", "OrgAdmin", "OrgOnly", "Stranger"}, f.colleagues(t, f.ann))
	assert.Equal(t, []string{"Ann"}, f.colleagues(t, f.stranger), "a team outside an organization counts")

	_, err := f.fb.PrivateFeedbackSend(context.Background(), f.stranger, f.bob, "hi", "")
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackRecipientInvalid)
	_, err = f.fb.PrivateFeedbackSend(context.Background(), f.ann, f.ann, "hi", "")
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackRecipientInvalid)
	_, err = f.fb.PrivateFeedbackSend(context.Background(), f.ann, f.bob, "  ", "")
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackInvalid)
	_, err = f.fb.PrivateFeedbackSend(context.Background(), f.ann, f.bob, strings.Repeat("é", 2001), "")
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackInvalid)
}

func TestPrivateFeedbackIsPrivate(t *testing.T) {
	f := newPrivateFeedbackFixture(t)
	ctx := context.Background()
	id := f.send(t, f.ann, f.bob, "Clear demo")

	sent := f.list(t, f.ann, thunderdome.PrivateFeedbackSent)
	require.Len(t, sent, 1)
	assert.Equal(t, "Clear demo", sent[0].Message)
	assert.Equal(t, "Bob", sent[0].Recipient.Name)
	assert.False(t, sent[0].Read)

	received := f.list(t, f.bob, thunderdome.PrivateFeedbackReceived)
	require.Len(t, received, 1)
	assert.Equal(t, "Ann", received[0].Author.Name, "always named")
	assert.Empty(t, received[0].Message, "not shown until opened, so that unread means unread")

	for name, other := range map[string]string{"team admin": f.lead, "organization admin": f.orgAdmin} {
		assert.Empty(t, f.list(t, other, thunderdome.PrivateFeedbackReceived), name)
		assert.Empty(t, f.list(t, other, thunderdome.PrivateFeedbackSent), name)
		_, err := f.fb.PrivateFeedbackRead(ctx, other, id)
		assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound, name)
		assert.ErrorIs(t, f.fb.PrivateFeedbackWithdraw(ctx, other, id), thunderdome.ErrPrivateFeedbackNotFound, name)
	}
	_, err := f.fb.PrivateFeedbackRead(ctx, f.ann, id)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound, "the author can't mark it read")
}

func TestPrivateFeedbackWithdrawnOnlyUntilRead(t *testing.T) {
	f := newPrivateFeedbackFixture(t)
	ctx := context.Background()

	id := f.send(t, f.ann, f.bob, "Never mind")
	assert.Equal(t, []string{thunderdome.NotificationTypePrivateFeedbackReceived + " Ann"}, f.notices(t, f.bob))
	assert.ErrorIs(t, f.fb.PrivateFeedbackWithdraw(ctx, f.bob, id), thunderdome.ErrPrivateFeedbackNotFound)
	require.NoError(t, f.fb.PrivateFeedbackWithdraw(ctx, f.ann, id))
	assert.Empty(t, f.list(t, f.bob, thunderdome.PrivateFeedbackReceived))
	assert.Empty(t, f.notices(t, f.bob))

	id = f.send(t, f.ann, f.bob, "Read me")
	opened, err := f.fb.PrivateFeedbackRead(ctx, f.bob, id)
	require.NoError(t, err)
	assert.Equal(t, "Read me", opened.Message)
	assert.True(t, opened.Read)
	assert.ErrorIs(t, f.fb.PrivateFeedbackWithdraw(ctx, f.ann, id), thunderdome.ErrPrivateFeedbackAlreadyRead)
	assert.Equal(t, "Read me", f.list(t, f.bob, thunderdome.PrivateFeedbackReceived)[0].Message)
}

func TestPrivateFeedbackRequests(t *testing.T) {
	f := newPrivateFeedbackFixture(t)
	ctx := context.Background()
	requests := func(userID string) *thunderdome.PrivateFeedbackRequests {
		result, err := f.fb.PrivateFeedbackRequests(ctx, userID)
		require.NoError(t, err)

		return result
	}

	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob, f.ann}, ""),
		thunderdome.ErrPrivateFeedbackRecipientInvalid)
	assert.Empty(t, requests(f.ann).Outgoing, "none are made when one can't be")

	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob, f.lead}, "My demo?"))
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob}, "My talk?"), "asking again replaces")
	require.Len(t, requests(f.ann).Outgoing, 2)
	require.Len(t, requests(f.bob).Incoming, 1)
	asked := requests(f.bob).Incoming[0]
	assert.Equal(t, "Ann", asked.Requester.Name)
	assert.Equal(t, "My talk?", asked.Message)
	assert.Empty(t, requests(f.orgAdmin).Incoming)
	assert.Equal(t, []string{thunderdome.NotificationTypePrivateFeedbackRequested + " Ann"}, f.notices(t, f.bob))

	_, err := f.fb.PrivateFeedbackSend(ctx, f.lead, f.ann, "not mine", asked.ID)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound, "only the one asked answers")
	_, err = f.fb.PrivateFeedbackSend(ctx, f.bob, f.lead, "elsewhere", asked.ID)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound, "and only to the one who asked")

	_, err = f.fb.PrivateFeedbackSend(ctx, f.bob, f.ann, "Great talk", asked.ID)
	require.NoError(t, err)
	assert.Empty(t, requests(f.bob).Incoming)
	assert.Empty(t, f.notices(t, f.bob))
	got := f.list(t, f.ann, thunderdome.PrivateFeedbackReceived)[0]
	assert.True(t, got.Requested)
	assert.Equal(t, "My talk?", got.Prompt)

	remaining := requests(f.lead).Incoming[0]
	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestRemove(ctx, f.bob, remaining.ID), thunderdome.ErrPrivateFeedbackNotFound)
	require.NoError(t, f.fb.PrivateFeedbackRequestRemove(ctx, f.lead, remaining.ID), "declined")
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.lead}, ""))
	require.NoError(t, f.fb.PrivateFeedbackRequestRemove(ctx, f.ann, requests(f.ann).Outgoing[0].ID), "cancelled")
	assert.Empty(t, requests(f.lead).Incoming)
}

func TestPrivateFeedbackTurnedOffAndViewers(t *testing.T) {
	f := newPrivateFeedbackFixture(t)
	ctx := context.Background()
	id := f.send(t, f.ann, f.bob, "Before")

	scopes := &scopefeature.Service{DB: f.d.DB, Logger: f.d.Logger}
	require.NoError(t, scopes.SetScopeFeatures(ctx, thunderdome.ScopeFeatureOrganization, f.org.ID,
		[]string{thunderdome.ScopeFeaturePrivateFeedback}))

	assert.Equal(t, []string{"Stranger"}, f.colleagues(t, f.ann), "off for all under the organization")
	_, err := f.fb.PrivateFeedbackSend(ctx, f.ann, f.bob, "After", "")
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackRecipientInvalid)
	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob}, ""),
		thunderdome.ErrPrivateFeedbackRecipientInvalid)
	opened, err := f.fb.PrivateFeedbackRead(ctx, f.bob, id)
	require.NoError(t, err, "what was already sent stays with the two of them")
	assert.Equal(t, "Before", opened.Message)

	_, err = f.d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'VIEWER' WHERE team_id = $1 AND user_id = $2`,
		f.loose.ID, f.ann)
	require.NoError(t, err)
	assert.Empty(t, f.colleagues(t, f.ann), "viewers only look on")
	assert.Equal(t, []string{"Ann"}, f.colleagues(t, f.stranger), "but can be sent to")
}

func TestPrivateFeedbackAccountDeletion(t *testing.T) {
	f := newPrivateFeedbackFixture(t)
	f.send(t, f.ann, f.bob, "Stays")
	f.send(t, f.bob, f.ann, "Goes")

	_, err := f.d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, f.ann)
	require.NoError(t, err)

	received := f.list(t, f.bob, thunderdome.PrivateFeedbackReceived)
	require.Len(t, received, 1)
	assert.Nil(t, received[0].Author)
	assert.Empty(t, f.list(t, f.bob, thunderdome.PrivateFeedbackSent))
}

// TestPrivateFeedbackNoDeadEnds checks that nobody is asked who couldn't answer, that a request which can no longer
// be answered says so, and that asking again doesn't tell them again
func TestPrivateFeedbackNoDeadEnds(t *testing.T) {
	f := newPrivateFeedbackFixture(t)
	ctx := context.Background()

	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.stranger}, "one"))
	_, err := f.d.DB.Exec(`UPDATE thunderdome.notification SET read_date = NOW() WHERE user_id = $1`, f.stranger)
	require.NoError(t, err)
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.stranger}, "two"))
	var unread int
	require.NoError(t, f.d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.notification
		WHERE user_id = $1 AND read_date IS NULL`, f.stranger).Scan(&unread))
	assert.Zero(t, unread)

	incoming := func() *thunderdome.PrivateFeedbackRequest {
		requests, err := f.fb.PrivateFeedbackRequests(ctx, f.stranger)
		require.NoError(t, err)
		require.Len(t, requests.Incoming, 1)

		return requests.Incoming[0]
	}
	assert.True(t, incoming().CanAnswer)

	_, err = f.d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'VIEWER' WHERE team_id = $1 AND user_id = $2`,
		f.loose.ID, f.stranger)
	require.NoError(t, err)
	assert.False(t, incoming().CanAnswer)

	people, err := f.fb.PrivateFeedbackPeople(ctx, f.ann)
	require.NoError(t, err)
	for _, person := range people {
		assert.Equal(t, person.ID != f.stranger, person.CanAsk, person.Name)
	}
	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.stranger}, ""),
		thunderdome.ErrPrivateFeedbackRecipientInvalid)
}
