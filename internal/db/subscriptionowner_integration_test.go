package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/subscription"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCreateSubscriptionOwner(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &subscription.Service{DB: d.DB, Logger: d.Logger}

	userOfType := func(userType string) string {
		return insertID(t, d,
			`INSERT INTO thunderdome.users (name, type) VALUES ('integration', $1) RETURNING id`, userType)
	}

	tests := []struct {
		name    string
		userID  string
		wantErr error
	}{
		{name: "registered user", userID: userOfType(thunderdome.RegisteredUserType)},
		{name: "admin", userID: userOfType(thunderdome.AdminUserType)},
		{name: "guest", userID: userOfType(thunderdome.GuestUserType),
			wantErr: thunderdome.ErrSubscriptionUserNotRegistered},
		{name: "user that doesn't exist", userID: "00000000-0000-0000-0000-000000000000",
			wantErr: thunderdome.ErrSubscriptionUserNotRegistered},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub, err := svc.CreateSubscription(ctx, thunderdome.Subscription{
				UserID: tt.userID, CustomerID: "cus_" + tt.name, SubscriptionID: "sub_" + tt.name,
				Type: thunderdome.SubscriptionTypeUser, Expires: time.Now().Add(time.Hour),
			})

			_, count, listErr := svc.GetSubscriptions(ctx, thunderdome.SubscriptionFilter{UserID: tt.userID}, 20, 0)
			require.NoError(t, listErr)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Zero(t, count)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.userID, sub.UserID)
			assert.Equal(t, "sub_"+tt.name, sub.SubscriptionID)
			assert.Equal(t, 1, count)
		})
	}
}

// guests owned subscriptions before they were refused, and deleting the guest would delete what was paid for
func TestCleanGuestsKeepsSubscriptionOwners(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	users := &user.Service{DB: d.DB, Logger: d.Logger}

	oldGuest := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type, last_active)
			VALUES ('integration', 'GUEST', NOW() - INTERVAL '90 days') RETURNING id`)
	}
	subscribed, other := oldGuest(), oldGuest()
	insertID(t, d, `INSERT INTO thunderdome.subscription (user_id, customer_id, subscription_id, type)
		VALUES ($1, 'cus_1', 'sub_1', 'user') RETURNING id`, subscribed)

	_, err := users.CleanGuests(ctx, 30)
	require.NoError(t, err)

	var remaining []string
	rows, err := d.DB.QueryContext(ctx, `SELECT id FROM thunderdome.users WHERE id IN ($1, $2)`, subscribed, other)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var id string
		require.NoError(t, rows.Scan(&id))
		remaining = append(remaining, id)
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, []string{subscribed}, remaining)
}

func TestUpdateSubscriptionOwner(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &subscription.Service{DB: d.DB, Logger: d.Logger}

	userOfType := func(userType string) string {
		return insertID(t, d,
			`INSERT INTO thunderdome.users (name, type) VALUES ('integration', $1) RETURNING id`, userType)
	}
	// a guest from before guests were refused
	owner := userOfType(thunderdome.GuestUserType)
	id := insertID(t, d, `INSERT INTO thunderdome.subscription (user_id, customer_id, subscription_id, type)
		VALUES ($1, 'cus_1', 'sub_1', 'user') RETURNING id`, owner)

	tests := []struct {
		name    string
		userID  string
		wantErr error
	}{
		{name: "no user", userID: ""},
		{name: "owner who is a guest", userID: owner},
		{name: "registered user", userID: userOfType(thunderdome.RegisteredUserType)},
		{name: "another guest", userID: userOfType(thunderdome.GuestUserType),
			wantErr: thunderdome.ErrSubscriptionUserNotRegistered},
		{name: "user that doesn't exist", userID: "00000000-0000-0000-0000-000000000000",
			wantErr: thunderdome.ErrSubscriptionUserNotRegistered},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub, err := svc.UpdateSubscription(ctx, id, thunderdome.Subscription{
				UserID: tt.userID, CustomerID: "cus_1", SubscriptionID: "sub_1",
				Type: thunderdome.SubscriptionTypeUser, Expires: time.Now().Add(time.Hour),
			})

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, owner, sub.UserID)
		})
	}

	t.Run("no such subscription", func(t *testing.T) {
		_, err := svc.UpdateSubscription(ctx, "00000000-0000-0000-0000-000000000000", thunderdome.Subscription{})

		require.Error(t, err)
		assert.NotErrorIs(t, err, thunderdome.ErrSubscriptionUserNotRegistered)
	})
}
