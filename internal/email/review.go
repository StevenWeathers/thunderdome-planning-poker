package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// reviewReminderSummary says what is asked of the person, naming the cycle and nothing of whom they review
func reviewReminderSummary(n thunderdome.QueuedItemEmail) string {
	if n.Type == thunderdome.NotificationTypeReviewOverdue {
		return fmt.Sprintf("You have overdue reviews to write in %s.", n.ReviewCycleName)
	}

	return fmt.Sprintf("You have reviews to write in %s that are due soon.", n.ReviewCycleName)
}

// sendReviewReminder emails a person about reviews they have still to write
func (s *Service) sendReviewReminder(n thunderdome.QueuedItemEmail) error {
	emailBody, err := s.generateBody(s.reviewReminderBody(n))
	if err != nil {
		return fmt.Errorf("generate review reminder email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.ReviewCycleName, emailBody)
}

// reviewReminderBody is what a reminder says, linking to the person's own reviews
func (s *Service) reviewReminderBody(n thunderdome.QueuedItemEmail) hermes.Body {
	return hermes.Body{
		Name:   n.UserName,
		Intros: []string{reviewReminderSummary(n)},
		Actions: []hermes.Action{
			{
				Instructions: "Open My work to see your reviews.",
				Button: hermes.Button{
					Color: "#22BC66",
					Text:  "View My Reviews",
					Link:  s.Config.AppURL + "my-work",
				},
			},
		},
		Outros: []string{
			"You get this email because of your Thunderdome notification settings. " +
				"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
		},
	}
}
