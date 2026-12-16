package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiQuestions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
	user := func(name string, member bool) string {
		id := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
		if member {
			exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		}
		return id
	}
	asker, helper, other, outsider := user("asker", true), user("helper", true), user("other", true), user("outsider", false)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)
	// as a person who is let in to the pages they may read
	as := func(id string) context.Context {
		return thunderdome.WithWikiViewer(ctx, thunderdome.WikiViewer{UserID: id})
	}

	ask := func(by string, title string, input thunderdome.WikiQuestionInput) string {
		t.Helper()
		input.Title = title
		require.NoError(t, input.Normalize())
		id, err := svc.CreateQuestion(as(by), wikiID, by, input)
		require.NoError(t, err)
		return id
	}
	titles := func(by string, params thunderdome.WikiQuestionParams) []string {
		t.Helper()
		params.Limit = 50
		found, _, err := svc.ListQuestions(as(by), wikiID, by, params)
		require.NoError(t, err)
		names := make([]string, 0, len(found))
		for _, q := range found {
			names = append(names, q.Title)
		}
		return names
	}
	types := func(id string) []string {
		list, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)
		found := make([]string, 0, len(list))
		for _, n := range list {
			found = append(found, n.Type)
		}
		return found
	}
	forget := func() { exec(`DELETE FROM thunderdome.notification`) }

	page, err := svc.CreatePage(ctx, wikiID, asker, nil, thunderdome.WikiPageInput{Title: "Deploys", BodyHTML: "<p>Old</p>"})
	require.NoError(t, err)
	label, err := svc.CreateLabel(ctx, wikiID, "Ops")
	require.NoError(t, err)

	t.Run("a question is asked and listed with its labels and page", func(t *testing.T) {
		id := ask(asker, "How do we deploy on Friday?", thunderdome.WikiQuestionInput{
			BodyHTML: "<p>Is it <strong>allowed</strong>?</p><script>alert(1)</script>", PageID: page, LabelIDs: []string{label.ID},
		})

		got, err := svc.GetQuestion(as(helper), wikiID, id, helper)
		require.NoError(t, err)
		assert.Equal(t, "How do we deploy on Friday?", got.Title)
		assert.Equal(t, "asker", got.AskerName)
		assert.Equal(t, page, got.PageID)
		assert.Equal(t, "Deploys", got.PageTitle)
		assert.Equal(t, []string{label.ID}, got.LabelIDs)
		assert.NotContains(t, got.BodyHTML, "script")
		assert.Contains(t, got.BodyHTML, "<strong>allowed</strong>")
		assert.True(t, got.Watching == false, "only the asker and those who answer watch")

		mine, err := svc.GetQuestion(as(asker), wikiID, id, asker)
		require.NoError(t, err)
		assert.True(t, mine.Watching, "the asker is told of the answers")

		_, err = svc.GetQuestion(ctx, wikiID, "00000000-0000-0000-0000-000000000000", asker)
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionNotFound)
		_, err = svc.GetQuestion(ctx, wikiID, "not-an-id", asker)
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionNotFound)
	})

	t.Run("a question can't name a page or label that isn't the wiki's", func(t *testing.T) {
		otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('o') RETURNING id`)
		otherWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: otherTeam})
		require.NoError(t, err)
		foreign, err := svc.CreateLabel(ctx, otherWiki, "Foreign")
		require.NoError(t, err)

		input := thunderdome.WikiQuestionInput{Title: "Bad", LabelIDs: []string{foreign.ID}}
		_, err = svc.CreateQuestion(as(asker), wikiID, asker, input)
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionInvalid)
		input = thunderdome.WikiQuestionInput{Title: "Bad", PageID: "00000000-0000-0000-0000-000000000000"}
		_, err = svc.CreateQuestion(as(asker), wikiID, asker, input)
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionInvalid)
	})

	t.Run("the list is filtered and searched", func(t *testing.T) {
		answered := ask(helper, "Where are the logs?", thunderdome.WikiQuestionInput{BodyHTML: "<p>Kubernetes pods</p>"})
		_, err := svc.AddAnswer(as(other), wikiID, answered, other, "<p>In Loki</p>")
		require.NoError(t, err)

		assert.ElementsMatch(t, []string{"How do we deploy on Friday?", "Where are the logs?"},
			titles(asker, thunderdome.WikiQuestionParams{}))
		assert.Equal(t, []string{"How do we deploy on Friday?"},
			titles(asker, thunderdome.WikiQuestionParams{Filter: thunderdome.WikiQuestionFilterUnanswered}))
		assert.Equal(t, []string{"Where are the logs?"},
			titles(asker, thunderdome.WikiQuestionParams{Filter: thunderdome.WikiQuestionFilterAnswered}))
		assert.Equal(t, []string{"Where are the logs?"},
			titles(helper, thunderdome.WikiQuestionParams{Filter: thunderdome.WikiQuestionFilterMine}))
		assert.Equal(t, []string{"Where are the logs?"}, titles(asker, thunderdome.WikiQuestionParams{Search: "kubernetes"}),
			"the text is searched")
		assert.Equal(t, []string{"How do we deploy on Friday?"}, titles(asker, thunderdome.WikiQuestionParams{Search: "deploy"}))
		assert.Equal(t, []string{"How do we deploy on Friday?"}, titles(asker, thunderdome.WikiQuestionParams{Search: "#ops"}),
			"a label is searched with a #")
		assert.Equal(t, []string{"How do we deploy on Friday?"}, titles(asker, thunderdome.WikiQuestionParams{PageID: page}))
		assert.Empty(t, titles(asker, thunderdome.WikiQuestionParams{Search: "kubernetes deploy"}), "every word is needed")
	})

	t.Run("a question about a page that is restricted is left out for those who can't read it", func(t *testing.T) {
		secret, err := svc.CreatePage(ctx, wikiID, asker, nil, thunderdome.WikiPageInput{Title: "Secret"})
		require.NoError(t, err)
		id := ask(asker, "What is in the vault?", thunderdome.WikiQuestionInput{PageID: secret})
		require.NoError(t, svc.SetPageRestriction(as(asker), wikiID, secret, asker, false,
			thunderdome.WikiRestrictionInput{ReadRestricted: true,
				People: []thunderdome.WikiRestrictionPersonInput{{UserID: helper, CanEdit: false}}}))

		assert.Contains(t, titles(asker, thunderdome.WikiQuestionParams{}), "What is in the vault?")
		assert.Contains(t, titles(helper, thunderdome.WikiQuestionParams{}), "What is in the vault?")
		assert.NotContains(t, titles(other, thunderdome.WikiQuestionParams{}), "What is in the vault?")
		assert.NotContains(t, titles(outsider, thunderdome.WikiQuestionParams{}), "What is in the vault?")
		_, err = svc.GetQuestion(as(other), wikiID, id, other)
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionNotFound, "its being there isn't told")
		_, err = svc.AddAnswer(as(other), wikiID, id, other, "<p>Guess</p>")
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionNotFound)
		assert.ErrorIs(t, svc.SetQuestionWatch(ctx, other, other, id, true), thunderdome.ErrWikiQuestionNotFound)
		assert.NoError(t, svc.SetQuestionWatch(ctx, helper, helper, id, true))

		forget()
		_, err = svc.AddAnswer(as(helper), wikiID, id, helper, "<p>Gold</p>")
		require.NoError(t, err)
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiQuestionAnswered}, types(asker))
		assert.Empty(t, types(other))
	})

}

func TestWikiQuestionAnswers(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
	user := func(name string) string {
		id := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		return id
	}
	asker, helper, other := user("asker"), user("helper"), user("other")
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)
	as := func(id string) context.Context {
		return thunderdome.WithWikiViewer(ctx, thunderdome.WikiViewer{UserID: id})
	}
	types := func(id string) []string {
		list, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)
		found := make([]string, 0, len(list))
		for _, n := range list {
			found = append(found, n.Type)
		}
		return found
	}
	question, err := svc.CreateQuestion(as(asker), wikiID, asker, thunderdome.WikiQuestionInput{Title: "Who owns the pager?"})
	require.NoError(t, err)
	first, err := svc.AddAnswer(as(helper), wikiID, question, helper, "<p>The platform team</p>")
	require.NoError(t, err)
	second, err := svc.AddAnswer(as(other), wikiID, question, other, "<p>Ask in ops</p>")
	require.NoError(t, err)
	answers := func(by string) []*thunderdome.WikiAnswer {
		got, err := svc.GetQuestion(as(by), wikiID, question, by)
		require.NoError(t, err)
		return got.Answers
	}

	t.Run("those who ask and answer are told of the answers", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.notification`)
		_, err := svc.AddAnswer(as(other), wikiID, question, other, "<p>Or the wiki</p>")
		require.NoError(t, err)
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiQuestionAnswered}, types(asker))
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiQuestionAnswered}, types(helper))
		assert.Empty(t, types(other), "never the one who answered")
		list, err := notifications.GetUserNotifications(ctx, asker, true, true)
		require.NoError(t, err)
		assert.Equal(t, "Who owns the pager?", list[0].Data["name"])
		assert.Equal(t, "other", list[0].Data["actor"])
		assert.Equal(t, teamID, list[0].Data["teamId"])

		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 50)
		require.NoError(t, err)
		require.NotEmpty(t, queued)
		assert.Equal(t, question, queued[0].PageID, "a question is named where a page is")
		assert.Equal(t, "Who owns the pager?", queued[0].PageTitle)
		assert.Equal(t, teamID, queued[0].OwnerTeamID)
	})

	t.Run("a person stops being told, and it is kept", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.notification`)
		require.NoError(t, svc.SetQuestionWatch(ctx, helper, helper, question, false))
		_, err := svc.AddAnswer(as(other), wikiID, question, other, "<p>Still</p>")
		require.NoError(t, err)
		_, err = svc.AddAnswer(as(helper), wikiID, question, helper, "<p>Me too</p>")
		require.NoError(t, err)
		assert.Empty(t, types(helper))
		assert.Len(t, types(asker), 1)
		require.NoError(t, svc.SetQuestionWatch(ctx, helper, helper, question, true))
	})

	t.Run("an answer is voted once, never by its writer", func(t *testing.T) {
		assert.ErrorIs(t, svc.VoteAnswer(as(helper), wikiID, first, helper, true), thunderdome.ErrWikiAnswerOwnVote)
		require.NoError(t, svc.VoteAnswer(as(asker), wikiID, first, asker, true))
		require.NoError(t, svc.VoteAnswer(as(asker), wikiID, first, asker, true), "again is as good as done")
		require.NoError(t, svc.VoteAnswer(as(other), wikiID, first, other, true))
		require.NoError(t, svc.VoteAnswer(as(asker), wikiID, second, asker, true))

		got := answers(asker)
		assert.Equal(t, first, got[0].ID, "the most voted comes first")
		assert.Equal(t, 2, got[0].Votes)
		assert.True(t, got[0].Voted)
		assert.False(t, answers(helper)[0].Voted)

		require.NoError(t, svc.VoteAnswer(as(other), wikiID, first, other, false))
		assert.Equal(t, 1, answers(asker)[0].Votes)
		assert.ErrorIs(t, svc.VoteAnswer(as(asker), wikiID, "00000000-0000-0000-0000-000000000000", asker, true),
			thunderdome.ErrWikiAnswerNotFound)
	})

	t.Run("an answer is accepted and the one who wrote it told", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.notification`)
		require.NoError(t, svc.AcceptAnswer(as(asker), wikiID, question, second, asker, false))
		got, err := svc.GetQuestion(as(asker), wikiID, question, asker)
		require.NoError(t, err)
		assert.Equal(t, second, got.AcceptedAnswerID)
		assert.True(t, got.Accepted)
		assert.Equal(t, second, got.Answers[0].ID, "the accepted answer comes first")
		assert.True(t, got.Answers[0].Accepted)
		assert.Equal(t, []string{thunderdome.NotificationTypeWikiAnswerAccepted}, types(other))
		assert.Empty(t, types(helper))

		// another is chosen in its place
		require.NoError(t, svc.AcceptAnswer(as(asker), wikiID, question, first, asker, false))
		got, err = svc.GetQuestion(as(asker), wikiID, question, asker)
		require.NoError(t, err)
		assert.Equal(t, first, got.AcceptedAnswerID)

		assert.ErrorIs(t, svc.AcceptAnswer(as(asker), wikiID, question, "00000000-0000-0000-0000-000000000000", asker, false),
			thunderdome.ErrWikiAnswerNotFound)
		require.NoError(t, svc.AcceptAnswer(as(asker), wikiID, question, "", asker, false))
		got, err = svc.GetQuestion(as(asker), wikiID, question, asker)
		require.NoError(t, err)
		assert.False(t, got.Accepted)
		require.NoError(t, svc.AcceptAnswer(as(asker), wikiID, question, first, asker, false))
	})

	t.Run("an answer is changed and deleted by its writer or an admin", func(t *testing.T) {
		assert.ErrorIs(t, svc.EditAnswer(as(other), wikiID, first, other, false, "<p>Mine now</p>"),
			thunderdome.ErrWikiQuestionForbidden)
		require.NoError(t, svc.EditAnswer(as(helper), wikiID, first, helper, false, "<p>The platform team, <em>always</em></p>"))
		assert.Contains(t, answers(asker)[0].BodyHTML, "<em>always</em>")
		assert.ErrorIs(t, svc.EditAnswer(as(helper), wikiID, first, helper, false, "  "), thunderdome.ErrWikiQuestionInvalid)

		assert.ErrorIs(t, svc.DeleteAnswer(as(other), wikiID, first, other, false), thunderdome.ErrWikiQuestionForbidden)
		third, err := svc.AddAnswer(as(other), wikiID, question, other, "<p>Spam</p>")
		require.NoError(t, err)
		require.NoError(t, svc.DeleteAnswer(as(asker), wikiID, third, asker, true), "an admin may")
		assert.ErrorIs(t, svc.DeleteAnswer(as(other), wikiID, third, other, false), thunderdome.ErrWikiAnswerNotFound)
	})

	t.Run("a closed question takes no more answers until it is opened", func(t *testing.T) {
		require.NoError(t, svc.SetQuestionClosed(as(asker), wikiID, question, asker, false, true))
		got, err := svc.GetQuestion(as(asker), wikiID, question, asker)
		require.NoError(t, err)
		assert.True(t, got.Closed)
		assert.Equal(t, "asker", got.ClosedByName)
		_, err = svc.AddAnswer(as(other), wikiID, question, other, "<p>Late</p>")
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionClosed)

		require.NoError(t, svc.SetQuestionClosed(as(asker), wikiID, question, asker, false, false))
		_, err = svc.AddAnswer(as(other), wikiID, question, other, "<p>On time</p>")
		assert.NoError(t, err)
	})

	t.Run("an accepted answer is promoted to a new page, or added to one", func(t *testing.T) {
		require.NoError(t, svc.AcceptAnswer(as(asker), wikiID, question, first, asker, false))
		assert.ErrorIs(t, func() error {
			_, err := svc.PromoteAnswer(as(asker), wikiID, question, second, asker, thunderdome.WikiPromoteTarget{})
			return err
		}(), thunderdome.ErrWikiQuestionInvalid, "only the accepted answer")

		created, err := svc.PromoteAnswer(as(asker), wikiID, question, first, asker, thunderdome.WikiPromoteTarget{})
		require.NoError(t, err)
		page, err := svc.GetPage(ctx, wikiID, created)
		require.NoError(t, err)
		assert.Equal(t, "Who owns the pager?", page.Title)
		assert.Contains(t, page.BodyHTML, "always")

		runbook, err := svc.CreatePage(ctx, wikiID, asker, nil,
			thunderdome.WikiPageInput{Title: "Runbook", BodyHTML: "<p>Start</p>"})
		require.NoError(t, err)
		appended, err := svc.PromoteAnswer(as(asker), wikiID, question, first, asker,
			thunderdome.WikiPromoteTarget{PageID: runbook})
		require.NoError(t, err)
		assert.Equal(t, runbook, appended)
		page, err = svc.GetPage(ctx, wikiID, runbook)
		require.NoError(t, err)
		assert.Equal(t, "<p>Start</p><h2>Who owns the pager?</h2><p>The platform team, <em>always</em></p>", page.BodyHTML)
		assert.Equal(t, 2, page.Version)

		got := answers(asker)
		assert.Equal(t, runbook, got[0].PromotedPageID)
		assert.Equal(t, "Runbook", got[0].PromotedPageTitle)
	})

	t.Run("a question is changed by anyone who can write, and deleted by its asker or an admin", func(t *testing.T) {
		require.NoError(t, svc.UpdateQuestion(as(other), wikiID, question, other, false,
			thunderdome.WikiQuestionInput{Title: "Who is on call?"}))
		got, err := svc.GetQuestion(as(asker), wikiID, question, asker)
		require.NoError(t, err)
		assert.Equal(t, "Who is on call?", got.Title)

		assert.ErrorIs(t, svc.DeleteQuestion(as(other), wikiID, question, other, false), thunderdome.ErrWikiQuestionForbidden)
		require.NoError(t, svc.DeleteQuestion(as(asker), wikiID, question, asker, false))
		_, err = svc.GetQuestion(as(asker), wikiID, question, asker)
		assert.ErrorIs(t, err, thunderdome.ErrWikiQuestionNotFound)
		var left int
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_question_answer WHERE question_id = $1`, question).Scan(&left))
		assert.Zero(t, left)
	})
}
