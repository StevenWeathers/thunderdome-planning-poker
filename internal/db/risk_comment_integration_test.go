package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// told gets who has a notification of the type about the reference
func (f riskFixture) told(t *testing.T, kind string, riskID string) []string {
	rows, err := f.db.DB.Query(
		`SELECT user_id FROM thunderdome.notification WHERE type = $1 AND reference_id = $2`, kind, riskID)
	require.NoError(t, err)
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		require.NoError(t, rows.Scan(&id))
		ids = append(ids, id)
	}
	require.NoError(t, rows.Err())

	return ids
}

// person adds a registered user, who can be told of things, to what the table names
func (f riskFixture) person(table string, column string, id string, role string) string {
	userID := f.member(table, column, id, role)
	f.exec(`UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, userID)

	return userID
}

func mentionOf(userID string) string {
	return `<p><span data-mention="` + userID + `">@someone</span> look</p>`
}

func TestRiskComments(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	owner := f.person("team_user", "team_id", f.team, "MEMBER")
	writer := f.person("team_user", "team_id", f.team, "MEMBER")
	admin := f.person("team_user", "team_id", f.team, "ADMIN")
	viewer := f.person("team_user", "team_id", f.team, "VIEWER")
	scope := thunderdome.RiskScope{TeamID: f.team}
	input := riskInput("Talked about", 2, 2)
	input.OwnerID = owner
	risk, err := f.risks.CreateRisk(ctx, scope, riskWriter(writer), input)
	require.NoError(t, err)
	asViewer := thunderdome.RiskActor{UserID: viewer}

	t.Run("anyone but a viewer comments, and the owner is told", func(t *testing.T) {
		assert.ErrorIs(t, f.risks.AddRiskComment(ctx, scope, asViewer, risk.ID, "<p>no</p>", ""),
			thunderdome.ErrRiskForbidden)
		require.NoError(t, f.risks.AddRiskComment(ctx, scope, riskWriter(writer), risk.ID, "<p>first</p>", ""))

		list, err := f.risks.ListRiskComments(ctx, scope, asViewer, risk.ID)
		require.NoError(t, err)
		assert.False(t, list.CanComment)
		assert.False(t, list.CanModerate)
		require.Len(t, list.Comments, 1)
		assert.Equal(t, "<p>first</p>", list.Comments[0].Comment)
		assert.Equal(t, []string{owner}, f.told(t, thunderdome.NotificationTypeRiskCommented, risk.ID))
	})

	t.Run("those mentioned and replied to are told once", func(t *testing.T) {
		list, err := f.risks.ListRiskComments(ctx, scope, riskWriter(owner), risk.ID)
		require.NoError(t, err)
		require.NoError(t, f.risks.AddRiskComment(ctx, scope, riskWriter(owner), risk.ID, mentionOf(admin),
			list.Comments[0].ID))
		assert.Equal(t, []string{admin}, f.told(t, thunderdome.NotificationTypeRiskCommentMentioned, risk.ID))
		assert.Equal(t, []string{writer}, f.told(t, thunderdome.NotificationTypeRiskCommentReply, risk.ID))
	})

	t.Run("authors edit and delete their own, admins delete others'", func(t *testing.T) {
		list, err := f.risks.ListRiskComments(ctx, scope, riskAdmin(admin), risk.ID)
		require.NoError(t, err)
		assert.True(t, list.CanComment && list.CanModerate)
		first := list.Comments[0].ID

		assert.ErrorIs(t, f.risks.UpdateRiskComment(ctx, scope, riskAdmin(admin), risk.ID, first, "<p>theirs</p>"),
			thunderdome.ErrCommentForbidden)
		require.NoError(t, f.risks.UpdateRiskComment(ctx, scope, riskWriter(writer), risk.ID, first, "<p>mine</p>"))
		assert.ErrorIs(t, f.risks.DeleteRiskComment(ctx, scope, riskWriter(owner), risk.ID, first),
			thunderdome.ErrCommentForbidden)
		require.NoError(t, f.risks.AddRiskCommentReaction(ctx, scope, riskWriter(owner), risk.ID, first, "+1"))
		require.NoError(t, f.risks.DeleteRiskComment(ctx, scope, riskAdmin(admin), risk.ID, first))
		list, err = f.risks.ListRiskComments(ctx, scope, riskAdmin(admin), risk.ID)
		require.NoError(t, err)
		assert.Empty(t, list.Comments)
	})

	t.Run("comments move with the risk", func(t *testing.T) {
		require.NoError(t, f.risks.AddRiskComment(ctx, scope, riskWriter(writer), risk.ID, "<p>stays</p>", ""))
		target := thunderdome.RiskScope{ProjectID: f.teamProject}
		require.NoError(t, f.risks.MoveRisk(ctx, scope, riskAdmin(admin), risk.ID, target))
		list, err := f.risks.ListRiskComments(ctx, target, riskAdmin(admin), risk.ID)
		require.NoError(t, err)
		assert.Len(t, list.Comments, 1)
		_, err = f.risks.ListRiskComments(ctx, scope, riskAdmin(admin), risk.ID)
		assert.ErrorIs(t, err, thunderdome.ErrRiskNotFound)
	})
}

func TestRiskNotices(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	creator := f.person("team_user", "team_id", f.team, "MEMBER")
	owner := f.person("team_user", "team_id", f.team, "MEMBER")
	scope := thunderdome.RiskScope{TeamID: f.team}
	due := thunderdome.NotificationTypeRiskReviewDue
	assigned := thunderdome.NotificationTypeRiskAssigned

	create := func(t *testing.T, ownerID string, date string) string {
		input := riskInput("Watched", 3, 3)
		input.OwnerID, input.ReviewDate = ownerID, date
		r, err := f.risks.CreateRisk(ctx, scope, riskWriter(creator), input)
		require.NoError(t, err)

		return r.ID
	}
	remind := func(t *testing.T) {
		_, err := f.risks.NotifyDueRiskReviews(ctx)
		require.NoError(t, err)
	}
	forget := func() { f.exec(`DELETE FROM thunderdome.notification`) }

	t.Run("someone made owner is told, once, and not of what they did themselves", func(t *testing.T) {
		own := create(t, creator, "")
		assert.Empty(t, f.told(t, assigned, own))

		id := create(t, "", "")
		input := riskInput("Watched", 3, 3)
		input.OwnerID = owner
		_, err := f.risks.UpdateRisk(ctx, scope, riskWriter(creator), id, input)
		require.NoError(t, err)
		assert.Equal(t, []string{owner}, f.told(t, assigned, id))

		forget()
		_, err = f.risks.UpdateRisk(ctx, scope, riskWriter(creator), id, input)
		require.NoError(t, err)
		assert.Empty(t, f.told(t, assigned, id), "the owner didn't change")
		assert.Equal(t, []string{owner}, f.told(t, assigned, create(t, owner, "")))
	})

	t.Run("a review is reminded once for each date", func(t *testing.T) {
		id := create(t, owner, "2020-01-01")
		later := create(t, owner, "2999-01-01")
		remind(t)
		assert.Equal(t, []string{owner}, f.told(t, due, id))
		assert.Empty(t, f.told(t, due, later))

		forget()
		remind(t)
		assert.Empty(t, f.told(t, due, id))

		input := riskInput("Watched", 3, 3)
		input.OwnerID, input.ReviewDate = owner, "2020-02-02"
		_, err := f.risks.UpdateRisk(ctx, scope, riskWriter(creator), id, input)
		require.NoError(t, err)
		remind(t)
		assert.Equal(t, []string{owner}, f.told(t, due, id))
	})

	t.Run("without an owner the creator is told, and no one of closed risks or without access", func(t *testing.T) {
		unowned := create(t, "", "2020-01-01")
		closed := create(t, owner, "2020-01-01")
		_, err := f.risks.SetRiskClosed(ctx, scope, riskWriter(creator), closed, true)
		require.NoError(t, err)
		lost := f.person("team_user", "team_id", f.team, "MEMBER")
		abandoned := create(t, lost, "2020-01-01")
		f.exec(`DELETE FROM thunderdome.team_user WHERE user_id = $1`, lost)

		forget()
		remind(t)
		assert.Equal(t, []string{creator}, f.told(t, due, unowned))
		assert.Empty(t, f.told(t, due, closed))
		assert.Empty(t, f.told(t, due, abandoned))
	})

	t.Run("another owner is reminded of a date already reminded of", func(t *testing.T) {
		id := create(t, "", "2020-01-01")
		remind(t)
		input := riskInput("Watched", 3, 3)
		input.OwnerID, input.ReviewDate = owner, "2020-01-01"
		_, err := f.risks.UpdateRisk(ctx, scope, riskWriter(creator), id, input)
		require.NoError(t, err)
		forget()
		remind(t)
		assert.Equal(t, []string{owner}, f.told(t, due, id))
	})

	t.Run("project risks wait while Projects is off", func(t *testing.T) {
		input := riskInput("Watched", 3, 3)
		input.ReviewDate = "2020-01-01"
		admin := f.person("project_user", "project_id", f.teamProject, "ADMIN")
		r, err := f.risks.CreateRisk(ctx, thunderdome.RiskScope{ProjectID: f.teamProject}, riskAdmin(admin), input)
		require.NoError(t, err)
		forget()
		off := *f.risks
		off.ProjectsOff = true
		_, err = off.NotifyDueRiskReviews(ctx)
		require.NoError(t, err)
		assert.Empty(t, f.told(t, due, r.ID))
		remind(t)
		assert.Equal(t, []string{admin}, f.told(t, due, r.ID))
	})

	t.Run("notices are listed with where the risk is now, while it can be read", func(t *testing.T) {
		forget()
		id := create(t, owner, "")
		notifications := &notification.Service{DB: f.db.DB, Logger: f.db.Logger}
		listed, err := notifications.GetUserNotifications(ctx, owner, true, true)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, id, *listed[0].ReferenceID)
		assert.Equal(t, "Watched", listed[0].Data["name"])
		assert.Equal(t, f.team, listed[0].Data["teamId"])

		claimed, err := notifications.ItemEmailClaim(ctx, 3, 0, 10)
		require.NoError(t, err)
		// the test users have no verified email, so nothing waits to be sent
		assert.Empty(t, claimed)
		f.exec(`UPDATE thunderdome.notification SET email_pending = TRUE`)
		f.exec(`UPDATE thunderdome.users SET email = id || '@example.com' WHERE id = $1`, owner)
		claimed, err = notifications.ItemEmailClaim(ctx, 3, 0, 10)
		require.NoError(t, err)
		require.Len(t, claimed, 1)
		assert.Equal(t, "Watched", claimed[0].RiskTitle)
		assert.Equal(t, f.team, claimed[0].OwnerTeamID)

		f.exec(`DELETE FROM thunderdome.team_user WHERE user_id = $1`, owner)
		listed, err = notifications.GetUserNotifications(ctx, owner, true, true)
		require.NoError(t, err)
		assert.Empty(t, listed)
	})
}
