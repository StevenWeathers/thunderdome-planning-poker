package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiDecisions(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
	user := func(name string) string {
		id := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
		_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			teamID, id)
		require.NoError(t, err)
		return id
	}
	author, reviewer := user("author"), user("reviewer")
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)
	otherWikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: insert(`INSERT INTO thunderdome.team (name) VALUES ('o') RETURNING id`)})
	require.NoError(t, err)

	page := func(wiki string, title string) string {
		id, err := svc.CreatePage(ctx, wiki, author, nil, thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>why</p>"})
		require.NoError(t, err)
		return id
	}
	set := func(id string, status string, supersedes string) error {
		return svc.SetDecision(ctx, wikiID, id, thunderdome.WikiDecisionInput{Status: status, SupersedesID: supersedes})
	}
	get := func(id string) *thunderdome.WikiDecision {
		t.Helper()
		got, err := svc.GetDecision(ctx, wikiID, id)
		require.NoError(t, err)
		return got
	}

	t.Run("a plain page isn't a record, and one made a record is numbered from 1 in the wiki", func(t *testing.T) {
		first, second := page(wikiID, "Use Postgres"), page(wikiID, "Use Kafka")
		assert.Nil(t, get(first))
		require.NoError(t, set(first, "", ""))
		require.NoError(t, set(second, "", ""))
		assert.Equal(t, 1, get(first).Number)
		assert.Equal(t, thunderdome.WikiDecisionProposed, get(first).Status)
		assert.Equal(t, 2, get(second).Number)

		page, err := svc.GetPage(ctx, wikiID, first)
		require.NoError(t, err)
		require.NotNil(t, page.Decision)
		assert.Equal(t, 1, page.Decision.Number)

		// saving again changes the record and keeps its number
		require.NoError(t, set(first, thunderdome.WikiDecisionAccepted, ""))
		assert.Equal(t, 1, get(first).Number)

		other := page2(t, svc, otherWikiID, author)
		require.NoError(t, svc.SetDecision(ctx, otherWikiID, other, thunderdome.WikiDecisionInput{}))
		got, err := svc.GetDecision(ctx, otherWikiID, other)
		require.NoError(t, err)
		assert.Equal(t, 1, got.Number, "each wiki counts its own")
	})

	t.Run("a record decided is dated, and a date given is kept", func(t *testing.T) {
		id := page(wikiID, "Dated")
		require.NoError(t, set(id, thunderdome.WikiDecisionProposed, ""))
		assert.Empty(t, get(id).DecidedOn)
		require.NoError(t, set(id, thunderdome.WikiDecisionAccepted, ""))
		assert.NotEmpty(t, get(id).DecidedOn)
		require.NoError(t, svc.SetDecision(ctx, wikiID, id,
			thunderdome.WikiDecisionInput{Status: thunderdome.WikiDecisionRejected, DecidedOn: "2026-01-02"}))
		assert.Equal(t, "2026-01-02", get(id).DecidedOn)
		assert.ErrorIs(t, set(id, "maybe", ""), thunderdome.ErrWikiDecisionInvalid)
	})

	t.Run("a record that replaces another makes it superseded and both link to each other", func(t *testing.T) {
		old, replacement := page(wikiID, "Old way"), page(wikiID, "New way")
		require.NoError(t, set(old, thunderdome.WikiDecisionAccepted, ""))
		require.NoError(t, set(replacement, thunderdome.WikiDecisionAccepted, old))

		assert.Equal(t, thunderdome.WikiDecisionSuperseded, get(old).Status)
		require.Len(t, get(old).SupersededBy, 1)
		assert.Equal(t, replacement, get(old).SupersededBy[0].PageID)
		require.NotNil(t, get(replacement).Supersedes)
		assert.Equal(t, old, get(replacement).Supersedes.PageID)
		assert.Equal(t, thunderdome.WikiDecisionAccepted, get(replacement).Status)

		t.Run("not itself, not a loop, not a plain page and not another wiki's", func(t *testing.T) {
			assert.ErrorIs(t, set(replacement, "", replacement), thunderdome.ErrWikiDecisionInvalid)
			assert.ErrorIs(t, set(old, "", replacement), thunderdome.ErrWikiDecisionInvalid)
			assert.ErrorIs(t, set(replacement, "", page(wikiID, "Plain")), thunderdome.ErrWikiDecisionInvalid)
			foreign := page2(t, svc, otherWikiID, author)
			require.NoError(t, svc.SetDecision(ctx, otherWikiID, foreign, thunderdome.WikiDecisionInput{}))
			assert.Error(t, set(replacement, "", foreign))
		})
	})

	t.Run("a record with reviewers is accepted only once they approve", func(t *testing.T) {
		id := page(wikiID, "Reviewed")
		require.NoError(t, set(id, "", ""))
		require.NoError(t, svc.SetApproval(ctx, wikiID, id, author,
			thunderdome.WikiApprovalSettings{ReviewerIDs: []string{reviewer}}))
		assert.ErrorIs(t, set(id, thunderdome.WikiDecisionAccepted, ""), thunderdome.ErrWikiDecisionNeedsApproval)
		assert.Equal(t, thunderdome.WikiDecisionProposed, get(id).Status)
		assert.NoError(t, set(id, thunderdome.WikiDecisionRejected, ""), "only accepting needs it")

		require.NoError(t, svc.RequestApproval(ctx, wikiID, id, author))
		current, err := svc.GetApproval(ctx, wikiID, id)
		require.NoError(t, err)
		require.NoError(t, svc.DecideApproval(ctx, wikiID, id, reviewer, thunderdome.WikiApprovalDecisionInput{
			Version: current.Version, Decision: thunderdome.WikiApprovalApprove}))
		assert.NoError(t, set(id, thunderdome.WikiDecisionAccepted, ""))
	})

	t.Run("the log lists records by number, by status and label, without the trashed", func(t *testing.T) {
		logWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: insert(`INSERT INTO thunderdome.team (name) VALUES ('l') RETURNING id`)})
		require.NoError(t, err)
		add := func(title string, status string) string {
			id := page2(t, svc, logWiki, author)
			require.NoError(t, svc.SetDecision(ctx, logWiki, id, thunderdome.WikiDecisionInput{Status: status}))
			_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.wiki_page SET title = $2 WHERE id = $1`, id, title)
			require.NoError(t, err)
			return id
		}
		a, b, c := add("A", "accepted"), add("B", "proposed"), add("C", "accepted")
		label, err := svc.CreateLabel(ctx, logWiki, "Infra")
		require.NoError(t, err)
		require.NoError(t, svc.SetPageLabels(ctx, logWiki, a, []string{label.ID}))
		require.NoError(t, set2(svc, logWiki, b, "", c))

		rows, err := svc.DecisionLog(ctx, logWiki, thunderdome.WikiDecisionQuery{})
		require.NoError(t, err)
		require.Len(t, rows, 3)
		assert.Equal(t, []int{1, 2, 3}, []int{rows[0].Number, rows[1].Number, rows[2].Number})
		assert.Equal(t, []string{"Infra"}, rows[0].Labels)
		assert.NotEmpty(t, rows[0].Date)
		assert.Equal(t, "author", rows[0].OwnerName)
		assert.Equal(t, 2, rows[2].SupersededByNumber, "C is replaced by B")

		rows, err = svc.DecisionLog(ctx, logWiki, thunderdome.WikiDecisionQuery{Status: "accepted", Label: "infra"})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, a, rows[0].PageID)
		_, err = svc.DecisionLog(ctx, logWiki, thunderdome.WikiDecisionQuery{Status: "maybe"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiDecisionInvalid)

		require.NoError(t, svc.DeletePage(ctx, logWiki, a, author, true))
		rows, err = svc.DecisionLog(ctx, logWiki, thunderdome.WikiDecisionQuery{})
		require.NoError(t, err)
		assert.Len(t, rows, 2)
	})

	t.Run("a record made a plain page again keeps its number out of use", func(t *testing.T) {
		id := page(wikiID, "Undone")
		require.NoError(t, set(id, "", ""))
		number := get(id).Number
		require.NoError(t, svc.RemoveDecision(ctx, wikiID, id))
		assert.Nil(t, get(id))
		require.NoError(t, set(id, "", ""))
		assert.Greater(t, get(id).Number, number)
	})
}

func page2(t *testing.T, svc *wiki.Service, wikiID string, userID string) string {
	t.Helper()
	id, err := svc.CreatePage(context.Background(), wikiID, userID, nil,
		thunderdome.WikiPageInput{Title: "Decision", BodyHTML: "<p>why</p>"})
	require.NoError(t, err)
	return id
}

func set2(svc *wiki.Service, wikiID string, id string, status string, supersedes string) error {
	return svc.SetDecision(context.Background(), wikiID, id,
		thunderdome.WikiDecisionInput{Status: status, SupersedesID: supersedes})
}
