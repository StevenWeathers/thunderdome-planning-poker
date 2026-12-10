package notification

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	ana = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	bo  = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

func mention(id string) string {
	return `<span data-mention="` + id + `">@someone</span>`
}

func TestNewlyMentioned(t *testing.T) {
	t.Run("only those the edit adds", func(t *testing.T) {
		assert.Equal(t, []string{bo}, NewlyMentioned(mention(ana)+mention(bo), mention(ana), 50))
	})

	t.Run("nobody when nothing was added", func(t *testing.T) {
		assert.Empty(t, NewlyMentioned(mention(ana), mention(ana)+mention(bo), 50))
	})

	t.Run("everyone mentioned in a new comment", func(t *testing.T) {
		assert.Equal(t, []string{ana, bo}, NewlyMentioned(mention(ana)+mention(bo)+mention(ana), "", 50))
	})
}

func TestWithout(t *testing.T) {
	assert.Equal(t, []string{"c"}, Without([]string{"a", "b", "c"}, []string{"a"}, []string{"b"}))
	assert.Equal(t, []string{"a"}, Without([]string{"a"}))
	assert.NotNil(t, Without(nil), "an empty list, not nil")
}

func TestAudienceOf(t *testing.T) {
	for _, types := range [][]string{
		thunderdome.RetroNotificationTypes, thunderdome.StoryboardNotificationTypes,
		thunderdome.CheckinNotificationTypes, thunderdome.ItemNotificationTypes,
	} {
		for _, notificationType := range types {
			audience, err := audienceOf(notificationType)
			require.NoError(t, err, notificationType)
			assert.NotNil(t, audience, notificationType)
		}
	}

	_, err := audienceOf(thunderdome.NotificationTypeTeamInvite)
	assert.Error(t, err, "only comment and work item notices are given this way")
}
