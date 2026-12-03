package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// itemEmailSummary says what happened to the item, in the way the app's notifications do
func itemEmailSummary(n thunderdome.QueuedItemEmail) string {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}

	switch n.Type {
	case thunderdome.NotificationTypeItemAssigned:
		return actor + " assigned you to a work item."
	case thunderdome.NotificationTypeItemMentioned:
		return actor + " mentioned you in a work item."
	case thunderdome.NotificationTypeItemReply:
		return actor + " replied to your comment on a work item."
	case thunderdome.NotificationTypeItemComment:
		return actor + " commented on a work item you watch."
	case thunderdome.NotificationTypeItemStatus:
		if n.Status != "" {
			return actor + " changed the status of a work item you watch to " + n.Status + "."
		}

		return actor + " changed the status of a work item you watch."
	case thunderdome.NotificationTypeItemArchived:
		return actor + " archived a work item you watch."
	case thunderdome.NotificationTypeItemRestored:
		return actor + " restored a work item you watch."
	default:
		return actor + " updated a work item."
	}
}

// SendItemNotification emails a person about something that happened to a work item, with links to the item and to
// where they choose what they are emailed about
func (s *Service) SendItemNotification(n thunderdome.QueuedItemEmail) error {
	summary := itemEmailSummary(n)
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{summary, fmt.Sprintf("%s %s, in the project %s.", n.ItemKey, n.ItemTitle, n.ProjectName)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the work item to see more.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Work Item",
						Link:  s.Config.AppURL + "projects/" + n.ProjectID + "/items/" + n.ItemID,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + "profile",
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate work item email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.ItemKey+" "+n.ItemTitle, emailBody)
}
