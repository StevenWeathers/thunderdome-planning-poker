package orgapi

import (
	"context"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/stretchr/testify/assert"
)

func TestNotifyAddedToTeam(t *testing.T) {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, notificationUserID)

	t.Run("someone else is notified", func(t *testing.T) {
		stub := &notificationStub{}
		(&Service{NotificationDataSvc: stub}).notifyAddedToTeam(ctx, "t1", "other")

		assert.Equal(t, "other", stub.userID)
		assert.Equal(t, []string{"t1"}, stub.ids)
	})

	t.Run("adding yourself is not", func(t *testing.T) {
		stub := &notificationStub{}
		(&Service{NotificationDataSvc: stub}).notifyAddedToTeam(ctx, "t1", notificationUserID)

		assert.Empty(t, stub.action)
	})
}
