package db_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgwebhook"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type peopleEvent struct {
	Event        string `json:"event"`
	Organization struct {
		ID string `json:"id"`
	} `json:"organization"`
	Member struct {
		ID string `json:"id"`
	} `json:"member"`
}

func TestOrganizationWebhooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &orgwebhook.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "test-aes-key"}
	organizations := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	wikis := &wiki.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "test-aes-key"}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	f := newProjectFixture(insert)
	other := insert(`INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
	admin, lead, joiner := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	exec(`UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = ANY($1::text[]::uuid[])`,
		[]string{admin, lead, joiner})
	for userID, role := range map[string]string{admin: "ADMIN", lead: "MEMBER"} {
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
			f.org, userID, role)
	}
	role := insert(`INSERT INTO thunderdome.organization_role (organization_id, name, kind)
		VALUES ($1, 'Lead', 'reporting') RETURNING id`, f.org)

	// queued gives what was queued for an endpoint since it was last asked, as event and member
	queued := func(webhookID string) []string {
		t.Helper()
		require.NoError(t, svc.Collect(ctx))
		rows, err := d.DB.Query(`DELETE FROM thunderdome.project_webhook_delivery WHERE webhook_id = $1
			RETURNING payload`, webhookID)
		require.NoError(t, err)
		defer rows.Close()
		events := []string{}
		for rows.Next() {
			var payload []byte
			require.NoError(t, rows.Scan(&payload))
			var e peopleEvent
			require.NoError(t, json.Unmarshal(payload, &e))
			assert.Equal(t, f.org, e.Organization.ID)
			events = append(events, e.Event+" "+e.Member.ID)
		}
		require.NoError(t, rows.Err())

		return events
	}

	all := thunderdome.OrganizationWebhookEvents
	hook, err := svc.CreateOrganizationWebhook(ctx, f.org, admin, "https://example.com/hook", all)
	require.NoError(t, err)
	assert.Equal(t, f.org, hook.OrganizationID)
	assert.Contains(t, hook.Secret, "whsec_")
	assert.Empty(t, queued(hook.ID), "those already there didn't just join")

	_, err = organizations.OrganizationAddUser(ctx, f.org, joiner, "MEMBER")
	require.NoError(t, err)
	assert.Equal(t, []string{"member.joined " + joiner}, queued(hook.ID))

	require.NoError(t, organizations.OrganizationUserRoleSet(ctx, admin, f.org, lead, []string{role}, role, false))
	assert.Equal(t, []string{"member.roles_changed " + lead}, queued(hook.ID))
	require.NoError(t, organizations.OrganizationUserRoleSet(ctx, admin, f.org, lead, []string{role}, role, false))
	assert.Empty(t, queued(hook.ID), "saving the same roles changes nothing")

	require.NoError(t, organizations.OrganizationReportingAdd(ctx, admin, f.org, []string{joiner}, lead, role, true))
	assert.Equal(t, []string{"member.reporting_line_changed " + joiner}, queued(hook.ID))

	require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, joiner, true))
	assert.Equal(t, []string{"member.disabled " + joiner}, queued(hook.ID))
	require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, joiner, false))
	assert.Equal(t, []string{"member.enabled " + joiner}, queued(hook.ID))

	// removed by the database along with the account, as well as by the app
	require.NoError(t, organizations.OrganizationRemoveUser(ctx, f.org, joiner))
	assert.Equal(t, []string{"member.left " + joiner}, queued(hook.ID))
	_, err = organizations.OrganizationAddUser(ctx, f.org, joiner, "MEMBER")
	require.NoError(t, err)
	queued(hook.ID)
	exec(`DELETE FROM thunderdome.users WHERE id = $1`, joiner)
	assert.Equal(t, []string{"member.left " + joiner}, queued(hook.ID))

	t.Run("an endpoint gets only the events it chose", func(t *testing.T) {
		only, err := svc.CreateOrganizationWebhook(ctx, f.org, admin, "https://example.com/roles",
			[]string{thunderdome.WebhookEventMemberRolesChanged})
		require.NoError(t, err)
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, lead, true))
		require.NoError(t, organizations.OrganizationUserRoleSet(ctx, admin, f.org, admin, []string{role}, role, false))
		assert.Equal(t, []string{"member.roles_changed " + admin}, queued(only.ID))
		assert.ElementsMatch(t, []string{"member.disabled " + lead, "member.roles_changed " + admin}, queued(hook.ID))
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, lead, false))
		queued(hook.ID)
		require.NoError(t, svc.DeleteOrganizationWebhook(ctx, f.org, only.ID))
	})

	t.Run("an organization's webhooks are its own, apart from its wiki's", func(t *testing.T) {
		_, err := svc.UpdateOrganizationWebhook(ctx, other, hook.ID, "https://example.com/x", all, true)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)
		assert.ErrorIs(t, svc.DeleteOrganizationWebhook(ctx, other, hook.ID), thunderdome.ErrWebhookNotFound)
		_, err = svc.RotateOrganizationWebhookSecret(ctx, other, hook.ID)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)
		assert.ErrorIs(t, svc.PingOrganizationWebhook(ctx, other, hook.ID), thunderdome.ErrWebhookNotFound)
		_, _, err = svc.ListOrganizationWebhookDeliveries(ctx, other, hook.ID, 10, 0)
		assert.ErrorIs(t, err, thunderdome.ErrWebhookNotFound)

		listed, err := wikis.ListWikiWebhooks(ctx, thunderdome.WikiScope{OrganizationID: f.org})
		require.NoError(t, err)
		assert.Empty(t, listed)
		assert.ErrorIs(t, wikis.DeleteWikiWebhook(ctx, thunderdome.WikiScope{OrganizationID: f.org}, hook.ID),
			thunderdome.ErrWebhookNotFound)
		_, err = svc.CreateOrganizationWebhook(ctx, f.org, admin, "https://example.com/hook",
			[]string{thunderdome.WebhookEventWikiPageCreated})
		assert.ErrorIs(t, err, thunderdome.ErrWebhookInvalid, "wiki events aren't the people's")
	})

	t.Run("what happens while no endpoint is on is never told", func(t *testing.T) {
		_, err := svc.UpdateOrganizationWebhook(ctx, f.org, hook.ID, hook.URL, all, false)
		require.NoError(t, err)
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, lead, true))
		_, err = svc.UpdateOrganizationWebhook(ctx, f.org, hook.ID, hook.URL, all, true)
		require.NoError(t, err)
		assert.Empty(t, queued(hook.ID))
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, lead, false))
		assert.Equal(t, []string{"member.enabled " + lead}, queued(hook.ID))
	})

	t.Run("a snapshot that went missing is taken again", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.organization_webhook_snapshot WHERE organization_id = $1`, f.org)
		assert.Empty(t, queued(hook.ID))
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, lead, true))
		assert.Equal(t, []string{"member.disabled " + lead}, queued(hook.ID))
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, lead, false))
		queued(hook.ID)
	})

	t.Run("an unsubscribed organization's deliveries wait on the hosted service", func(t *testing.T) {
		require.NoError(t, svc.PingOrganizationWebhook(ctx, f.org, hook.ID))
		sender := &workitem.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "test-aes-key", SubscriptionsEnabled: true}
		claimed, err := sender.WebhookDeliveryClaim(ctx, time.Minute, 10)
		require.NoError(t, err)
		assert.Empty(t, claimed)

		exec(`INSERT INTO thunderdome.subscription (user_id, organization_id, customer_id, subscription_id, type,
			expires) VALUES ($1, $2, 'c', 's', 'organization', NOW() + INTERVAL '1 day')`, admin, f.org)
		claimed, err = sender.WebhookDeliveryClaim(ctx, time.Minute, 10)
		require.NoError(t, err)
		require.Len(t, claimed, 1)
		assert.Equal(t, thunderdome.WebhookEventPing, claimed[0].Event)
		assert.Contains(t, claimed[0].Secret, "whsec_")
	})
}
