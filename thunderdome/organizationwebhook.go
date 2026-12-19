package thunderdome

import (
	"slices"
	"strings"
)

// The events an organization can tell an outside endpoint of
const (
	WebhookEventMemberRolesChanged         = "member.roles_changed"
	WebhookEventMemberReportingLineChanged = "member.reporting_line_changed"
	WebhookEventMemberJoined               = "member.joined"
	WebhookEventMemberLeft                 = "member.left"
	WebhookEventMemberDisabled             = "member.disabled"
	WebhookEventMemberEnabled              = "member.enabled"
)

// OrganizationWebhookEvents are the events the endpoint of an organization can choose
var OrganizationWebhookEvents = []string{
	WebhookEventMemberRolesChanged, WebhookEventMemberReportingLineChanged, WebhookEventMemberJoined,
	WebhookEventMemberLeft, WebhookEventMemberDisabled, WebhookEventMemberEnabled,
}

// NormalizeOrganizationWebhookEvents gives the events of an endpoint once each in the order they are listed, or false
// when there are none or one isn't known
func NormalizeOrganizationWebhookEvents(events []string) ([]string, bool) {
	chosen := make([]string, 0, len(events))
	for _, event := range events {
		event = strings.TrimSpace(event)
		if !slices.Contains(OrganizationWebhookEvents, event) {
			return nil, false
		}
		if !slices.Contains(chosen, event) {
			chosen = append(chosen, event)
		}
	}
	slices.SortFunc(chosen, func(a, b string) int {
		return slices.Index(OrganizationWebhookEvents, a) - slices.Index(OrganizationWebhookEvents, b)
	})

	return chosen, len(chosen) > 0
}
