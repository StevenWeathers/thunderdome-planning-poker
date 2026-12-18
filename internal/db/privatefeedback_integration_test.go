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
	id, err := f.fb.PrivateFeedbackSend(context.Background(), from, to, message, "", false)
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

	_, err := f.fb.PrivateFeedbackSend(context.Background(), f.stranger, f.bob, "hi", "", false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackRecipientInvalid)
	_, err = f.fb.PrivateFeedbackSend(context.Background(), f.ann, f.ann, "hi", "", false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackRecipientInvalid)
	_, err = f.fb.PrivateFeedbackSend(context.Background(), f.ann, f.bob, "  ", "", false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackInvalid)
	_, err = f.fb.PrivateFeedbackSend(context.Background(), f.ann, f.bob, strings.Repeat("é", 2001), "", false)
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

	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob, f.ann}, "", "", ""),
		thunderdome.ErrPrivateFeedbackRecipientInvalid)
	assert.Empty(t, requests(f.ann).Outgoing, "none are made when one can't be")

	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob, f.lead}, "My demo?", "", ""))
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob}, "My talk?", "", ""), "asking again replaces")
	require.Len(t, requests(f.ann).Outgoing, 2)
	require.Len(t, requests(f.bob).Incoming, 1)
	asked := requests(f.bob).Incoming[0]
	assert.Equal(t, "Ann", asked.Requester.Name)
	assert.Equal(t, "My talk?", asked.Message)
	assert.Empty(t, requests(f.orgAdmin).Incoming)
	assert.Equal(t, []string{thunderdome.NotificationTypePrivateFeedbackRequested + " Ann"}, f.notices(t, f.bob))

	_, err := f.fb.PrivateFeedbackSend(ctx, f.lead, f.ann, "not mine", asked.ID, false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound, "only the one asked answers")
	_, err = f.fb.PrivateFeedbackSend(ctx, f.bob, f.lead, "elsewhere", asked.ID, false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound, "and only to the one who asked")

	_, err = f.fb.PrivateFeedbackSend(ctx, f.bob, f.ann, "Great talk", asked.ID, false)
	require.NoError(t, err)
	assert.Empty(t, requests(f.bob).Incoming)
	assert.Empty(t, f.notices(t, f.bob))
	got := f.list(t, f.ann, thunderdome.PrivateFeedbackReceived)[0]
	assert.True(t, got.Requested)
	assert.Equal(t, "My talk?", got.Prompt)

	remaining := requests(f.lead).Incoming[0]
	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestRemove(ctx, f.bob, remaining.ID), thunderdome.ErrPrivateFeedbackNotFound)
	require.NoError(t, f.fb.PrivateFeedbackRequestRemove(ctx, f.lead, remaining.ID), "declined")
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.lead}, "", "", ""))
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
	_, err := f.fb.PrivateFeedbackSend(ctx, f.ann, f.bob, "After", "", false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackRecipientInvalid)
	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.bob}, "", "", ""),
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

	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.stranger}, "one", "", ""))
	_, err := f.d.DB.Exec(`UPDATE thunderdome.notification SET read_date = NOW() WHERE user_id = $1`, f.stranger)
	require.NoError(t, err)
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.stranger}, "two", "", ""))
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
	assert.ErrorIs(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.ann, []string{f.stranger}, "", "", ""),
		thunderdome.ErrPrivateFeedbackRecipientInvalid)
}

// reportingFixture adds reporting lines: Ann reports to Lead as their manager, and OrgOnly mentors Ann
type reportingFixture struct {
	privateFeedbackFixture
}

func newReportingFixture(t *testing.T) reportingFixture {
	t.Helper()
	f := reportingFixture{newPrivateFeedbackFixture(t)}
	f.link(t, f.ann, f.lead, "Manager", "reporting", true, "")

	return f
}

// link says who reports to whom, under a role of the organization or of a department
func (f reportingFixture) link(t *testing.T, userID string, leadID string, name string, kind string, canRequest bool,
	departmentID string,
) string {
	t.Helper()
	roleID := insertID(t, f.d, `INSERT INTO thunderdome.organization_role
		(organization_id, name, kind, can_request_feedback, department_id)
		VALUES ($1, $2 || gen_random_uuid()::text, $3, $4, NULLIF($5, '')::uuid) RETURNING id`,
		f.org.ID, name, kind, canRequest, departmentID)

	return insertID(t, f.d, `INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, f.org.ID, userID, leadID, roleID, name, kind)
}

func (f reportingFixture) end(t *testing.T, linkID string) {
	t.Helper()
	_, err := f.d.DB.Exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = NOW()
		WHERE id = $1 OR ($1 = '00000000-0000-0000-0000-000000000000' AND ended_at IS NULL)`, linkID)
	require.NoError(t, err)
}

const allLinks = "00000000-0000-0000-0000-000000000000"

func (f reportingFixture) hide(t *testing.T, kind thunderdome.ScopeFeatureKind, id string, features ...string) {
	t.Helper()
	scopes := &scopefeature.Service{DB: f.d.DB, Logger: f.d.Logger}
	require.NoError(t, scopes.SetScopeFeatures(context.Background(), kind, id, features))
}

func personNames(users []*thunderdome.PrivateFeedbackUser) []string {
	result := []string{}
	for _, user := range users {
		result = append(result, user.Name)
	}

	return result
}

func TestPrivateFeedbackShared(t *testing.T) {
	f := newReportingFixture(t)
	ctx := context.Background()
	f.link(t, f.ann, f.orgOnly, "Mentor", "support", true, "")

	leads := func(from string, of string) []string {
		people, err := f.fb.PrivateFeedbackPeople(ctx, from)
		require.NoError(t, err)
		for _, person := range people {
			if person.ID == of {
				return personNames(person.Leads)
			}
		}
		t.Fatal("not a colleague")

		return nil
	}
	assert.Equal(t, []string{"Lead"}, leads(f.bob, f.ann), "who they report to, not who supports them")
	assert.Empty(t, leads(f.lead, f.ann), "not to the sender themself")
	assert.Empty(t, leads(f.stranger, f.ann), "nor outside the organization")
	_, err := f.fb.PrivateFeedbackSend(ctx, f.stranger, f.ann, "hi", "", true)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNoLead)

	id, err := f.fb.PrivateFeedbackSend(ctx, f.bob, f.ann, "Great demo", "", true)
	require.NoError(t, err)
	got := f.list(t, f.ann, thunderdome.PrivateFeedbackReceived)[0]
	assert.Equal(t, []string{"Lead"}, personNames(got.SharedWith), "the recipient sees it was shared")

	shared := f.list(t, f.lead, thunderdome.PrivateFeedbackShared)
	require.Len(t, shared, 1)
	assert.Equal(t, "Ann", shared[0].Recipient.Name)
	assert.Empty(t, shared[0].Message, "unopened")
	assert.Equal(t, []string{thunderdome.NotificationTypePrivateFeedbackShared + " Bob"}, f.notices(t, f.lead))
	assert.Empty(t, f.list(t, f.orgOnly, thunderdome.PrivateFeedbackShared))
	_, err = f.fb.PrivateFeedbackRead(ctx, f.orgAdmin, id)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound)

	opened, err := f.fb.PrivateFeedbackRead(ctx, f.lead, id)
	require.NoError(t, err)
	assert.Equal(t, "Great demo", opened.Message)
	assert.True(t, f.list(t, f.bob, thunderdome.PrivateFeedbackSent)[0].Read)
	assert.False(t, f.list(t, f.ann, thunderdome.PrivateFeedbackReceived)[0].Read, "the recipient hasn't")
	assert.ErrorIs(t, f.fb.PrivateFeedbackWithdraw(ctx, f.bob, id), thunderdome.ErrPrivateFeedbackAlreadyRead)

	t.Run("a former lead loses it and a new one doesn't get it", func(t *testing.T) {
		f.end(t, allLinks)
		f.link(t, f.ann, f.orgAdmin, "Manager", "reporting", true, "")
		assert.Empty(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared))
		assert.Empty(t, f.notices(t, f.lead))
		_, err := f.fb.PrivateFeedbackRead(ctx, f.lead, id)
		assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound)
		assert.Empty(t, f.list(t, f.orgAdmin, thunderdome.PrivateFeedbackShared))
	})
}

func TestPrivateFeedbackAboutSomeone(t *testing.T) {
	f := newReportingFixture(t)
	ctx := context.Background()
	subjects := func(userID string) map[string][]string {
		listed, err := f.fb.PrivateFeedbackSubjects(ctx, userID)
		require.NoError(t, err)
		result := map[string][]string{}
		for _, subject := range listed {
			result[subject.User.Name] = subject.AskIDs
		}

		return result
	}

	assert.ElementsMatch(t, []string{f.bob, f.orgOnly, f.orgAdmin}, subjects(f.lead)["Ann"],
		"others of the organization, not the lead or the subject")
	assert.Empty(t, subjects(f.ann), "a report can't ask about their lead")
	assert.Empty(t, subjects(f.bob))

	ask := func(from string, to string, about string) error {
		return f.fb.PrivateFeedbackRequestCreate(ctx, from, []string{to}, "How is it going?", about, f.org.ID)
	}
	assert.ErrorIs(t, ask(f.bob, f.lead, f.ann), thunderdome.ErrPrivateFeedbackNotFound)
	assert.ErrorIs(t, ask(f.lead, f.ann, f.ann), thunderdome.ErrPrivateFeedbackRecipientInvalid)
	assert.ErrorIs(t, ask(f.lead, f.stranger, f.ann), thunderdome.ErrPrivateFeedbackRecipientInvalid)
	require.NoError(t, ask(f.lead, f.bob, f.ann))
	require.NoError(t, f.fb.PrivateFeedbackRequestCreate(ctx, f.lead, []string{f.bob}, "About me?", "", ""),
		"one about themself is another request")

	requests, err := f.fb.PrivateFeedbackRequests(ctx, f.bob)
	require.NoError(t, err)
	require.Len(t, requests.Incoming, 2)
	var about *thunderdome.PrivateFeedbackRequest
	for _, request := range requests.Incoming {
		if request.About != nil {
			about = request
		}
	}
	require.NotNil(t, about)
	assert.Equal(t, "Ann", about.About.Name)
	assert.True(t, about.CanAnswer)

	_, err = f.fb.PrivateFeedbackSend(ctx, f.bob, f.lead, "Doing well", about.ID, true)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackInvalid, "it isn't shared further")
	id, err := f.fb.PrivateFeedbackSend(ctx, f.bob, f.lead, "Doing well", about.ID, false)
	require.NoError(t, err)

	got := f.list(t, f.lead, thunderdome.PrivateFeedbackReceived)
	require.Len(t, got, 1)
	assert.Equal(t, "Ann", got[0].About.Name)
	assert.Empty(t, f.list(t, f.ann, thunderdome.PrivateFeedbackReceived), "the subject doesn't see it")
	assert.Empty(t, f.list(t, f.ann, thunderdome.PrivateFeedbackShared))
	_, err = f.fb.PrivateFeedbackRead(ctx, f.ann, id)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound)

	require.NoError(t, ask(f.lead, f.orgOnly, f.ann))
	asked, err := f.fb.PrivateFeedbackRequests(ctx, f.orgOnly)
	require.NoError(t, err)
	pending := asked.Incoming[0].ID
	f.end(t, allLinks)
	assert.Empty(t, f.list(t, f.lead, thunderdome.PrivateFeedbackReceived), "a former lead loses it")
	assert.Len(t, f.list(t, f.bob, thunderdome.PrivateFeedbackSent), 1, "its author doesn't")
	_, err = f.fb.PrivateFeedbackRead(ctx, f.lead, id)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound)
	stale, err := f.fb.PrivateFeedbackRequests(ctx, f.orgOnly)
	require.NoError(t, err)
	assert.Empty(t, stale.Incoming, "nor is who it was about still shown")
	_, err = f.fb.PrivateFeedbackSend(ctx, f.orgOnly, f.lead, "late", pending, false)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNotFound)
}

func TestPrivateFeedbackLineRespectsRolesAndSwitches(t *testing.T) {
	f := newReportingFixture(t)
	ctx := context.Background()
	f.end(t, allLinks)
	subjects := func(userID string) []*thunderdome.PrivateFeedbackSubject {
		listed, err := f.fb.PrivateFeedbackSubjects(ctx, userID)
		require.NoError(t, err)

		return listed
	}

	f.link(t, f.ann, f.lead, "Tech Lead", "reporting", false, "")
	assert.Empty(t, subjects(f.lead), "the role doesn't allow it")

	f.link(t, f.bob, f.lead, "Dept Lead", "reporting", true, f.dept.ID)
	require.Len(t, subjects(f.lead), 1)
	assert.Equal(t, []string{f.ann}, subjects(f.lead)[0].AskIDs, "a department role stays in its department")

	f.hide(t, thunderdome.ScopeFeatureDepartment, f.dept.ID, thunderdome.ScopeFeaturePrivateFeedback)
	assert.Empty(t, subjects(f.lead))
	_, err := f.fb.PrivateFeedbackSend(ctx, f.orgOnly, f.bob, "hi", "", true)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNoLead)
	_, err = f.fb.PrivateFeedbackSend(ctx, f.orgOnly, f.ann, "hi", "", true)
	require.NoError(t, err, "the organization's own roles carry on")

	f.hide(t, thunderdome.ScopeFeatureOrganization, f.org.ID, thunderdome.ScopeFeaturePrivateFeedback)
	assert.Empty(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared))
	f.hide(t, thunderdome.ScopeFeatureOrganization, f.org.ID)
	assert.Len(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared), 1)

	_, err = f.d.DB.Exec(`UPDATE thunderdome.organization SET structure_enabled = FALSE WHERE id = $1`, f.org.ID)
	require.NoError(t, err)
	assert.Empty(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared))
	_, err = f.fb.PrivateFeedbackSend(ctx, f.orgOnly, f.ann, "hi", "", true)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNoLead)
}

// TestPrivateFeedbackLostStaysLost checks that a link made again doesn't bring back what ending it took away, while
// one replaced without a break, as when roles change, keeps it
func TestPrivateFeedbackLostStaysLost(t *testing.T) {
	f := newReportingFixture(t)
	ctx := context.Background()
	_, err := f.fb.PrivateFeedbackSend(ctx, f.bob, f.ann, "Great demo", "", true)
	require.NoError(t, err)

	tx, err := f.d.DB.Begin()
	require.NoError(t, err)
	_, err = tx.Exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = NOW() WHERE ended_at IS NULL`)
	require.NoError(t, err)
	_, err = tx.Exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind, started_at)
		SELECT organization_id, user_id, lead_id, role_id, role_name, role_kind, NOW()
		FROM thunderdome.organization_reporting_link`)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	assert.Len(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared), 1, "replaced without a break")

	f.end(t, allLinks)
	f.link(t, f.ann, f.lead, "Manager", "reporting", true, "")
	assert.Empty(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared))
	assert.Empty(t, f.notices(t, f.lead))
}

func TestPrivateFeedbackRestrictedTreeAndTwoOrganizations(t *testing.T) {
	f := newReportingFixture(t)
	ctx := context.Background()

	_, err := f.d.DB.Exec(`UPDATE thunderdome.organization SET structure_tree_admins_only = TRUE WHERE id = $1`, f.org.ID)
	require.NoError(t, err)
	_, err = f.fb.PrivateFeedbackSend(ctx, f.bob, f.ann, "hi", "", true)
	assert.ErrorIs(t, err, thunderdome.ErrPrivateFeedbackNoLead, "members aren't told who others report to")
	people, err := f.fb.PrivateFeedbackPeople(ctx, f.bob)
	require.NoError(t, err)
	for _, person := range people {
		assert.Empty(t, person.Leads, person.Name)
	}
	_, err = f.fb.PrivateFeedbackSend(ctx, f.orgAdmin, f.ann, "hi", "", true)
	require.NoError(t, err, "its admins see the tree")
	_, err = f.d.DB.Exec(`UPDATE thunderdome.organization SET structure_tree_admins_only = FALSE WHERE id = $1`, f.org.ID)
	require.NoError(t, err)

	// a second organization, where Bob isn't, in which Ann reports to Lead and to Stranger
	other := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`)
	for _, userID := range []string{f.ann, f.lead, f.stranger, f.orgOnly} {
		_, err := f.d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'MEMBER')`, other, userID)
		require.NoError(t, err)
	}
	for _, leadID := range []string{f.lead, f.stranger} {
		roleID := insertID(t, f.d, `INSERT INTO thunderdome.organization_role (organization_id, name, kind)
			VALUES ($1, 'Lead ' || gen_random_uuid()::text, 'reporting') RETURNING id`, other)
		_, err := f.d.DB.Exec(`INSERT INTO thunderdome.organization_reporting_link
			(organization_id, user_id, lead_id, role_id, role_name, role_kind)
			VALUES ($1, $2, $3, $4, 'Lead', 'reporting')`, other, f.ann, leadID, roleID)
		require.NoError(t, err)
	}
	_, err = f.fb.PrivateFeedbackSend(ctx, f.orgOnly, f.ann, "both", "", true)
	require.NoError(t, err)
	_, err = f.d.DB.Exec(`DELETE FROM thunderdome.organization_user WHERE organization_id = $1 AND user_id = $2`,
		other, f.orgOnly)
	require.NoError(t, err)

	assert.Equal(t, []string{"Lead", "Stranger"},
		personNames(f.list(t, f.ann, thunderdome.PrivateFeedbackReceived)[0].SharedWith), "each once")
	assert.Equal(t, []string{"Lead", "Stranger"},
		personNames(f.list(t, f.stranger, thunderdome.PrivateFeedbackShared)[0].SharedWith))
	_, err = f.d.DB.Exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = NOW()
		WHERE organization_id = $1 AND lead_id = $2`, f.org.ID, f.lead)
	require.NoError(t, err)
	assert.NotEmpty(t, f.list(t, f.lead, thunderdome.PrivateFeedbackShared), "still their lead in the other")
}

// TestPrivateFeedbackSharedWithStaysInOrganization checks that a lead isn't told of leads in organizations they're
// not in
func TestPrivateFeedbackSharedWithStaysInOrganization(t *testing.T) {
	f := newReportingFixture(t)
	ctx := context.Background()
	other := insertID(t, f.d, `INSERT INTO thunderdome.organization (name) VALUES ('Other') RETURNING id`)
	for _, userID := range []string{f.ann, f.stranger, f.orgOnly} {
		_, err := f.d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'MEMBER')`, other, userID)
		require.NoError(t, err)
	}
	roleID := insertID(t, f.d, `INSERT INTO thunderdome.organization_role (organization_id, name, kind)
		VALUES ($1, 'Lead', 'reporting') RETURNING id`, other)
	_, err := f.d.DB.Exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		VALUES ($1, $2, $3, $4, 'Lead', 'reporting')`, other, f.ann, f.stranger, roleID)
	require.NoError(t, err)
	_, err = f.fb.PrivateFeedbackSend(ctx, f.orgOnly, f.ann, "both", "", true)
	require.NoError(t, err)

	assert.Equal(t, []string{"Lead"}, personNames(f.list(t, f.lead, thunderdome.PrivateFeedbackShared)[0].SharedWith))
	assert.Equal(t, []string{"Stranger"},
		personNames(f.list(t, f.stranger, thunderdome.PrivateFeedbackShared)[0].SharedWith))
	assert.Equal(t, []string{"Lead", "Stranger"},
		personNames(f.list(t, f.orgOnly, thunderdome.PrivateFeedbackSent)[0].SharedWith))
}
