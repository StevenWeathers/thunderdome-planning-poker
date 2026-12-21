package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/subscription"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSubscriptionFilters(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &subscription.Service{DB: d.DB, Logger: d.Logger}

	userID := insertUser(t, d)
	otherUserID := insertUser(t, d)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('o') RETURNING id`)
	deptID := insertID(t, d,
		`INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'd') RETURNING id`, orgID)
	orgTeamID := insertID(t, d,
		`INSERT INTO thunderdome.team (name, organization_id) VALUES ('ot', $1) RETURNING id`, orgID)
	deptTeamID := insertID(t, d,
		`INSERT INTO thunderdome.team (name, department_id) VALUES ('dt', $1) RETURNING id`, deptID)
	loneTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('lt') RETURNING id`)

	add := func(name string, user string, kind string, teamID string, organizationID string, active bool, expires string) {
		insertID(t, d, `INSERT INTO thunderdome.subscription
			(user_id, team_id, organization_id, customer_id, subscription_id, type, active, expires)
			VALUES ($1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, $4::text, $4::text, $5, $6, NOW() + $7::interval)
			RETURNING id`, user, teamID, organizationID, name, kind, active, expires)
	}
	add("active", userID, "user", "", "", true, "90 days")
	add("expiring", userID, "team", loneTeamID, "", true, "10 days")
	add("expired", otherUserID, "team", orgTeamID, "", true, "-1 day")
	add("inactive", otherUserID, "user", "", "", false, "90 days")
	add("org", otherUserID, "organization", "", orgID, true, "31 days")

	tests := []struct {
		name   string
		filter thunderdome.SubscriptionFilter
		want   []string
	}{
		{"everything", thunderdome.SubscriptionFilter{},
			[]string{"active", "expiring", "expired", "inactive", "org"}},
		{"active includes those expiring", thunderdome.SubscriptionFilter{Status: "active"},
			[]string{"active", "expiring", "org"}},
		{"expiring within 30 days", thunderdome.SubscriptionFilter{Status: "expiring"}, []string{"expiring"}},
		{"expired", thunderdome.SubscriptionFilter{Status: "expired"}, []string{"expired"}},
		{"inactive", thunderdome.SubscriptionFilter{Status: "inactive"}, []string{"inactive"}},
		{"type", thunderdome.SubscriptionFilter{Type: "team"}, []string{"expiring", "expired"}},
		{"status and type", thunderdome.SubscriptionFilter{Status: "active", Type: "user"}, []string{"active"}},
		{"bought by a user", thunderdome.SubscriptionFilter{UserID: userID}, []string{"active", "expiring"}},
		{"of an organization", thunderdome.SubscriptionFilter{OrganizationID: orgID}, []string{"org"}},
		{"team of an organization", thunderdome.SubscriptionFilter{TeamID: orgTeamID}, []string{"expired", "org"}},
		{"team of a department", thunderdome.SubscriptionFilter{TeamID: deptTeamID}, []string{"org"}},
		{"team on its own", thunderdome.SubscriptionFilter{TeamID: loneTeamID}, []string{"expiring"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subs, count, err := svc.GetSubscriptions(ctx, tt.filter, 20, 0)
			require.NoError(t, err)

			got := make([]string, 0, len(subs))
			for _, s := range subs {
				got = append(got, s.SubscriptionID)
			}
			assert.ElementsMatch(t, tt.want, got)
			assert.Equal(t, len(tt.want), count)
		})
	}

	t.Run("count is of every match, not the page", func(t *testing.T) {
		subs, count, err := svc.GetSubscriptions(ctx, thunderdome.SubscriptionFilter{Status: "active"}, 1, 1)
		require.NoError(t, err)
		assert.Len(t, subs, 1)
		assert.Equal(t, 3, count)
	})
}
