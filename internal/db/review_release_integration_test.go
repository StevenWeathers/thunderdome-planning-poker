package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type releaseFixture struct {
	*cycleFixture
	id            string
	open, private string
}

// a cycle of self, reporting, upward and peer reviews, whose managers may read direct reports. Its second question is
// hidden from the person reviewed. cat is its HR reviewer.
func newReleaseFixture(t *testing.T) *releaseFixture {
	f := newCycleFixture(t)
	f.exec(`UPDATE thunderdome.organization_role SET review_access = 'direct' WHERE name = 'Lead of people'`)
	content := thunderdome.ReviewTemplateContent{
		Name: "Q", ReviewTypes: []string{"self", "reporting", "peer", "upward"}, RatingScale: []string{"a", "b", "c"},
		Questions: []*thunderdome.ReviewQuestion{
			{Heading: "Open", AnswerType: "text", ReviewTypes: []string{"self", "reporting", "peer", "upward"}},
			{Heading: "Private", AnswerType: "text", ReviewTypes: []string{"reporting", "peer"}, HiddenFromSubject: true},
		},
	}
	require.NoError(t, content.Normalize())
	id, err := f.s.ReviewCycleCreate(context.Background(), orgScope, f.org, f.ids["boss"],
		cycleSettings("self", "reporting", "upward", "peer"), content, "", 0)
	require.NoError(t, err)
	require.NoError(t, f.s.ReviewCycleSetHRReviewers(context.Background(), f.org, id, []string{f.ids["cat"]}))

	return &releaseFixture{cycleFixture: f, id: id, open: content.Questions[0].ID, private: content.Questions[1].ID}
}

func (f *releaseFixture) addPeers(subject string, reviewers ...string) {
	for _, reviewer := range reviewers {
		require.NoError(f.t, f.s.ReviewCycleAddPairings(context.Background(), orgScope, f.org, f.id, f.ids["viewer"],
			[]thunderdome.ReviewPairingKey{f.key("peer", reviewer, subject)}))
	}
}

func (f *releaseFixture) write(kind, reviewer, subject, words string) {
	pairing := f.pairing(f.id, kind, reviewer, subject)
	var revision int
	require.NoError(f.t, f.s.DB.QueryRow(`SELECT revision FROM thunderdome.review_pairing WHERE id = $1`, pairing).
		Scan(&revision))
	_, err := f.s.ReviewSave(context.Background(), f.ids[reviewer], pairing,
		thunderdome.ReviewAnswers{f.open: {Text: words}, f.private: {Text: "private " + words}}, true, revision)
	require.NoError(f.t, err)
}

func (f *releaseFixture) read(reader, subject string) (*thunderdome.ReviewResults, error) {
	return f.s.ReviewResults(context.Background(), f.ids[reader], f.id, f.ids[subject])
}

func (f *releaseFixture) results(reader, subject string) *thunderdome.ReviewResults {
	results, err := f.read(reader, subject)
	require.NoError(f.t, err, "%s reading %s", reader, subject)

	return results
}

func (f *releaseFixture) hidden(subject string, readers ...string) {
	for _, reader := range readers {
		_, err := f.read(reader, subject)
		assert.ErrorIs(f.t, err, thunderdome.ErrReviewNotFound, "%s reading %s", reader, subject)
	}
}

func (f *releaseFixture) release() {
	require.NoError(f.t, f.s.ReviewCycleRelease(context.Background(), orgScope, f.org, f.id))
}

// reviewers are who is named, and combined the number put together without names, -1 where withheld
func seen(results *thunderdome.ReviewResults, f *releaseFixture) (reviewers []string, combined map[string]int) {
	reviewers, combined = []string{}, map[string]int{}
	for _, review := range results.Reviews {
		reviewers = append(reviewers, review.Type+":"+review.Reviewer.Name)
	}
	for _, c := range results.Combined {
		combined[c.Type] = c.Count
		if c.Withheld {
			combined[c.Type] = -1
		}
	}

	return reviewers, combined
}

func TestReviewResultsAreReadOnlyByThoseAllowed(t *testing.T) {
	f := newReleaseFixture(t)
	ctx := context.Background()
	f.addPeers("dan", "bob", "eve", "fay", "boss")
	f.write("self", "dan", "dan", "mine")
	f.write("reporting", "ann", "dan", "lead's")
	for _, peer := range []string{"bob", "eve", "fay"} {
		f.write("peer", peer, "dan", "from "+peer)
	}
	for _, report := range []string{"dan", "eve", "fay"} {
		f.write("upward", report, "ann", "up from "+report)
	}

	// before release only the HR reviewer reads, peers by name but nothing put together
	f.hidden("dan", "dan", "ann", "boss", "viewer", "bob", "eve", "outsider")
	reviewers, combined := seen(f.results("cat", "dan"), f)
	assert.Equal(t, []string{"self:dan", "reporting:ann", "peer:bob", "peer:eve", "peer:fay"}, reviewers)
	assert.Empty(t, combined)
	assert.ErrorIs(t, f.s.ReviewShare(ctx, f.ids["ann"], f.id, f.ids["dan"]), thunderdome.ErrReviewNotReleased)

	f.release()
	// the direct lead reads and sees names. Being an admin, owner, peer or skip level lead shows nothing.
	f.hidden("dan", "dan", "boss", "viewer", "bob", "eve", "outsider")
	lead := f.results("ann", "dan")
	reviewers, _ = seen(lead, f)
	assert.Equal(t, []string{"self:dan", "reporting:ann", "peer:bob", "peer:eve", "peer:fay"}, reviewers)
	assert.True(t, lead.CanShare)
	assert.Len(t, lead.Questions, 2)

	f.exec(`UPDATE thunderdome.organization_role SET review_access = 'all' WHERE name = 'Lead of people'`)
	f.exec(`UPDATE thunderdome.organization_reporting_link SET is_primary = TRUE WHERE role_kind = 'reporting'`)
	skip := f.results("boss", "dan")
	reviewers, combined = seen(skip, f)
	assert.Equal(t, []string{"self:dan", "reporting:ann"}, reviewers, "no peer names above the direct lead")
	assert.Equal(t, map[string]int{"peer": 3}, combined)
	assert.False(t, skip.CanShare)
	f.exec(`UPDATE thunderdome.organization_reporting_link SET is_primary = FALSE WHERE user_id = $1`, f.ids["dan"])
	f.hidden("dan", "boss")

	// the subject reads once their lead shares, without peer names or what is kept from them
	for _, other := range []string{"boss", "dan", "viewer", "cat"} {
		assert.ErrorIs(t, f.s.ReviewShare(ctx, f.ids[other], f.id, f.ids["dan"]), thunderdome.ErrReviewNotFound, other)
	}
	require.NoError(t, f.s.ReviewShare(ctx, f.ids["ann"], f.id, f.ids["dan"]))
	own := f.results("dan", "dan")
	reviewers, combined = seen(own, f)
	assert.Equal(t, []string{"self:dan", "reporting:ann"}, reviewers)
	assert.Equal(t, map[string]int{"peer": 3}, combined)
	require.Len(t, own.Questions, 1)
	assert.Len(t, own.Combined[0].Answers, 1)
	assert.Len(t, own.Combined[0].Answers[f.open], 3)
	assert.NotContains(t, own.Reviews[1].Answers, f.private)

	// what is put together is frozen at release, through later submissions and reopening
	f.write("peer", "boss", "dan", "late")
	require.NoError(t, f.s.ReviewCycleReopen(ctx, orgScope, f.org, f.id, f.ids["viewer"],
		f.pairing(f.id, "peer", "eve", "dan")))
	f.write("peer", "eve", "dan", "changed my mind")
	words := []string{}
	for _, answer := range f.results("dan", "dan").Combined[0].Answers[f.open] {
		words = append(words, answer.Text)
	}
	assert.ElementsMatch(t, []string{"from bob", "from eve", "from fay"}, words)
	assert.Len(t, f.results("ann", "dan").Reviews, 6, "named readers see them all")

	// upward reviews name no one, HR included
	for _, reader := range []string{"cat", "boss"} {
		reviewers, combined = seen(f.results(reader, "ann"), f)
		assert.Empty(t, reviewers, reader)
		assert.Equal(t, 3, combined["upward"], reader)
	}
	require.NoError(t, f.s.ReviewShare(ctx, f.ids["boss"], f.id, f.ids["ann"]))
	reviewers, combined = seen(f.results("ann", "ann"), f)
	assert.Empty(t, reviewers)
	assert.Equal(t, 3, combined["upward"])

	// too few are not put together
	assert.Equal(t, map[string]int{}, func() map[string]int { _, c := seen(f.results("cat", "eve"), f); return c }())

	// acknowledging keeps a response with the review, once
	assert.ErrorIs(t, f.s.ReviewAcknowledge(ctx, f.ids["eve"], f.id, ""), thunderdome.ErrReviewNotFound)
	require.NoError(t, f.s.ReviewAcknowledge(ctx, f.ids["dan"], f.id, "thanks"))
	assert.ErrorIs(t, f.s.ReviewAcknowledge(ctx, f.ids["dan"], f.id, "again"), thunderdome.ErrReviewAcknowledged)
	assert.Equal(t, "thanks", f.results("ann", "dan").Response)

	// HR reads are logged, others aren't
	var reads, readers int
	require.NoError(t, f.s.DB.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT reader_id) FROM thunderdome.review_read_log`).
		Scan(&reads, &readers))
	assert.Equal(t, 3, reads)
	assert.Equal(t, 1, readers)

	// released reviews stay
	assert.ErrorIs(t, f.s.ReviewCycleDelete(ctx, orgScope, f.org, f.id), thunderdome.ErrReviewCycleHasReviews)
	require.NoError(t, f.s.ReviewCycleReopen(ctx, orgScope, f.org, f.id, f.ids["viewer"],
		f.pairing(f.id, "peer", "bob", "dan")))
	assert.ErrorIs(t, f.s.ReviewCycleRemovePairing(ctx, orgScope, f.org, f.id, f.ids["viewer"],
		f.pairing(f.id, "peer", "bob", "dan")), thunderdome.ErrReviewSubmitted)
}

func TestReviewResultsFollowTheReportingLines(t *testing.T) {
	f := newReleaseFixture(t)
	ctx := context.Background()
	f.write("self", "dan", "dan", "mine")
	f.release()
	link := func(user, lead, role, kind string) {
		f.exec(`INSERT INTO thunderdome.organization_reporting_link
			(organization_id, user_id, lead_id, role_id, role_name, role_kind)
			SELECT $1, $2, $3, id, name, $5 FROM thunderdome.organization_role WHERE organization_id = $1 AND name = $4`,
			f.org, f.ids[user], f.ids[lead], role, kind)
	}

	// a supporter reads where their role is allowed to, without peer names
	link("dan", "bob", "Guide", "support")
	f.exec(`UPDATE thunderdome.organization_reporting_link SET started_at = NOW() - INTERVAL '1 day'
		WHERE lead_id = $1`, f.ids["bob"])
	f.hidden("dan", "bob")
	f.exec(`UPDATE thunderdome.organization_role SET review_access = 'direct' WHERE name = 'Guide'`)
	assert.False(t, f.results("bob", "dan").CanShare)

	// a department's role reaches only its department
	other := f.dept
	f.exec(`UPDATE thunderdome.organization_role SET department_id = $1 WHERE name = 'Guide'`, other)
	assert.True(t, f.results("bob", "dan").CanRead)
	f.exec(`DELETE FROM thunderdome.department_user WHERE user_id = $1`, f.ids["dan"])
	f.hidden("dan", "bob")

	// a new lead sees nothing of earlier cycles until granted the history
	link("dan", "boss", "Lead of people", "reporting")
	// they may share, as someone must be able to, but read nothing and are told no names
	newLead := f.results("boss", "dan")
	assert.True(t, newLead.CanShare)
	assert.False(t, newLead.CanRead)
	assert.Empty(t, newLead.Reviews)
	// writing a review in the cycle doesn't get around it
	require.NoError(t, f.s.ReviewCycleAddPairings(ctx, orgScope, f.org, f.id, f.ids["viewer"],
		[]thunderdome.ReviewPairingKey{f.key("reporting", "boss", "dan")}))
	f.write("reporting", "boss", "dan", "added later")
	assert.False(t, f.results("boss", "dan").CanRead)
	var linkID string
	require.NoError(t, f.s.DB.QueryRow(`SELECT id FROM thunderdome.organization_reporting_link
		WHERE user_id = $1 AND lead_id = $2`, f.ids["dan"], f.ids["boss"]).Scan(&linkID))
	structure := &team.OrganizationService{DB: f.s.DB, Logger: f.s.Logger}
	assert.ErrorIs(t, structure.OrganizationReportingSetReviewHistory(ctx, f.ids["boss"], f.org, linkID, true),
		thunderdome.ErrOrganizationReviewHistorySelf)
	require.NoError(t, structure.OrganizationReportingSetReviewHistory(ctx, f.ids["viewer"], f.org, linkID, true))
	assert.True(t, f.results("boss", "dan").CanRead)

	// a former lead keeps only what they wrote
	assert.True(t, f.results("ann", "dan").CanRead)
	f.exec(`UPDATE thunderdome.organization_reporting_link SET ended_at = NOW() WHERE user_id = $1 AND lead_id = $2`,
		f.ids["dan"], f.ids["ann"])
	f.hidden("dan", "ann")

	// turned off, or gone from the organization, it is read no more
	require.NoError(t, f.s.ReviewShare(ctx, f.ids["boss"], f.id, f.ids["dan"]))
	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`, f.org)
	f.hidden("dan", "dan", "boss", "cat")
	f.exec(`DELETE FROM thunderdome.organization_hidden_feature`)
	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["dan"])
	f.hidden("dan", "dan")
	assert.True(t, f.results("cat", "dan").CanRead, "the records stay")
}

func TestReviewReleaseSharingAndNotices(t *testing.T) {
	f := newReleaseFixture(t)
	ctx := context.Background()
	shown := func(user string) []string {
		list, err := (&notification.Service{DB: f.s.DB, Logger: f.s.Logger}).GetUserNotifications(ctx, f.ids[user], true, true)
		require.NoError(t, err)
		kinds := make([]string, 0)
		for _, n := range list {
			kinds = append(kinds, n.Type)
		}

		return kinds
	}
	listed := func(user string) []string {
		cycles, err := f.s.ReviewResultsList(ctx, f.ids[user])
		require.NoError(t, err)
		names := make([]string, 0)
		for _, c := range cycles {
			for _, p := range c.People {
				names = append(names, p.Name)
			}
		}

		return names
	}
	f.write("self", "dan", "dan", "mine")
	assert.Empty(t, listed("ann"))
	assert.Len(t, listed("cat"), 6, "an HR reviewer has everyone but themselves")

	f.release()
	// with no lead, there is no one to wait for
	assert.Contains(t, listed("boss"), "boss")
	assert.Contains(t, shown("boss"), thunderdome.NotificationTypeReviewShared)
	assert.Equal(t, []string{"dan", "eve", "fay"}, listed("ann"), "their own not yet shared")
	assert.Equal(t, []string{thunderdome.NotificationTypeReviewToShare}, shown("ann"))
	assert.Empty(t, listed("viewer"))

	detail := f.detail(orgScope, f.org, f.id)
	require.NotNil(t, detail.ReleasedDate)
	waiting := map[string]string{}
	for _, row := range detail.Sharing {
		if !row.Shared {
			require.Len(t, row.Leads, 1, row.Subject.Name)
			waiting[row.Subject.Name] = row.Leads[0].Name
		}
	}
	assert.Equal(t, map[string]string{"ann": "boss", "bob": "boss", "dan": "ann", "eve": "ann", "fay": "ann"}, waiting,
		"a mentor alone is no lead")

	for _, report := range []string{"dan", "eve", "fay"} {
		require.NoError(t, f.s.ReviewShare(ctx, f.ids["ann"], f.id, f.ids[report]))
	}
	require.NoError(t, f.s.ReviewShare(ctx, f.ids["ann"], f.id, f.ids["dan"]), "sharing again changes nothing")
	assert.Empty(t, shown("ann"))
	assert.Contains(t, shown("dan"), thunderdome.NotificationTypeReviewShared)
	assert.Contains(t, listed("dan"), "dan")

	require.NoError(t, f.s.ReviewCycleReopen(ctx, orgScope, f.org, f.id, f.ids["viewer"],
		f.pairing(f.id, "self", "dan", "dan")))
	assert.Contains(t, shown("dan"), thunderdome.NotificationTypeReviewReopened)
	for _, review := range f.results("ann", "dan").Reviews {
		assert.NotEqual(t, "self", review.Type, "reopened reviews are unfinished again")
	}
	assert.ErrorIs(t, f.s.ReviewCycleReopen(ctx, orgScope, f.org, f.id, f.ids["dan"],
		f.pairing(f.id, "self", "dan", "dan")), thunderdome.ErrReviewCycleOwnReview)

	// deleting an account keeps what it wrote of others, without a name
	users := &user.Service{DB: f.s.DB, Logger: f.s.Logger}
	f.write("reporting", "ann", "dan", "kept")
	require.NoError(t, users.DeleteUser(ctx, f.ids["ann"]))
	kept := f.results("cat", "dan").Reviews
	require.NotEmpty(t, kept)
	assert.Equal(t, "", kept[len(kept)-1].Reviewer.Name)
}

func TestAMentorLinkDoesNotCoverALaterReportingLine(t *testing.T) {
	f := newReleaseFixture(t)
	f.write("self", "dan", "dan", "mine")
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind, started_at)
		SELECT $1, $2, $3, id, name, kind, NOW() - INTERVAL '1 day' FROM thunderdome.organization_role
		WHERE organization_id = $1 AND name = 'Guide'`, f.org, f.ids["dan"], f.ids["bob"])
	f.release()
	f.exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_id, role_name, role_kind)
		SELECT $1, $2, $3, id, name, kind FROM thunderdome.organization_role
		WHERE organization_id = $1 AND name = 'Lead of people'`, f.org, f.ids["dan"], f.ids["bob"])

	assert.False(t, f.results("bob", "dan").CanRead)
}

func TestReopeningGivesNothingAwayAndKeepsTheRecord(t *testing.T) {
	f := newReleaseFixture(t)
	ctx := context.Background()
	f.write("upward", "dan", "ann", "up")
	submitted := f.detail(orgScope, f.org, f.id).SubmittedCount

	for _, report := range []string{"dan", "eve"} {
		require.NoError(t, f.s.ReviewCycleReopen(ctx, orgScope, f.org, f.id, f.ids["viewer"],
			f.pairing(f.id, "upward", report, "ann")))
		assert.Equal(t, submitted, f.detail(orgScope, f.org, f.id).SubmittedCount, report)
	}

	// it was submitted, so it can't be removed, the cycle deleted, or an HR reviewer slipped in
	assert.ErrorIs(t, f.s.ReviewCycleDelete(ctx, orgScope, f.org, f.id), thunderdome.ErrReviewCycleHasReviews)
	assert.ErrorIs(t, f.s.ReviewCycleSetHRReviewers(ctx, f.org, f.id, []string{f.ids["cat"], f.ids["viewer"]}),
		thunderdome.ErrReviewCycleHRLate)
}

func TestReviewHistoryAndExport(t *testing.T) {
	f := newReleaseFixture(t)
	ctx := context.Background()
	f.addPeers("dan", "bob", "eve", "fay")
	f.write("self", "dan", "dan", "mine")
	f.write("reporting", "ann", "dan", "lead's")
	for _, peer := range []string{"bob", "eve", "fay"} {
		f.write("peer", peer, "dan", "from "+peer)
	}
	export := func(user string) []*thunderdome.ReviewExport {
		found, err := f.s.ReviewExport(ctx, f.ids[user])
		require.NoError(t, err)

		return found
	}
	assert.Empty(t, export("dan"), "nothing before release")
	f.release()
	assert.Empty(t, export("dan"), "nor before it is shared")
	require.NoError(t, f.s.ReviewShare(ctx, f.ids["ann"], f.id, f.ids["dan"]))

	history, err := f.s.ReviewResultsList(ctx, f.ids["dan"])
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Regexp(t, `^\d{4}-\d{2}-\d{2}$`, history[0].PeriodStart)
	assert.Regexp(t, `^\d{4}-\d{2}-\d{2}$`, history[0].PeriodEnd)

	mine := export("dan")
	require.Len(t, mine, 1)
	assert.Equal(t, history[0].PeriodStart, mine[0].PeriodStart)
	assert.NotEmpty(t, mine[0].OrganizationName)
	// as on screen: what is kept from the person stays kept, and peers have no names
	assert.Equal(t, f.results("dan", "dan").Questions, mine[0].Questions)
	reviewers, combined := seen(mine[0].ReviewResults, f)
	assert.Equal(t, []string{"self:dan", "reporting:ann"}, reviewers)
	assert.Equal(t, map[string]int{"peer": 3}, combined)

	// what one reads of others is not one's own to take
	for _, found := range export("ann") {
		assert.Equal(t, f.ids["ann"], found.Subject.ID)
	}

	// a reviewer since deleted is kept without a name
	users := &user.Service{DB: f.s.DB, Logger: f.s.Logger}
	require.NoError(t, users.DeleteUser(ctx, f.ids["ann"]))
	for _, review := range export("dan")[0].Reviews {
		if review.Type == thunderdome.ReviewTypeReporting {
			assert.Empty(t, review.Reviewer.Name)
		}
	}

	f.exec(`INSERT INTO thunderdome.organization_hidden_feature (organization_id, feature) VALUES ($1, 'reviews')`,
		f.org)
	assert.Empty(t, export("dan"), "nothing while reviews are off")
	f.exec(`DELETE FROM thunderdome.organization_hidden_feature`)

	f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, f.ids["dan"])
	assert.Empty(t, export("dan"), "leaving ends it")
}
