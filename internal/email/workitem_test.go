package email

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestItemEmailSummary(t *testing.T) {
	tests := []struct {
		name string
		in   thunderdome.QueuedItemEmail
		want string
	}{
		{"assigned", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemAssigned, Actor: "Thor"},
			"Thor assigned you to a work item."},
		{"status", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemStatus, Actor: "Thor", Status: "Done"},
			"Thor changed the status of a work item you watch to Done."},
		{"no actor", thunderdome.QueuedItemEmail{Type: thunderdome.NotificationTypeItemMentioned},
			"Someone mentioned you in a work item."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, itemEmailSummary(tt.in))
		})
	}
}
