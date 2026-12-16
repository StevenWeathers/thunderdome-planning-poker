package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// agreementEmailSummary says what is asked of the person, in the way the app's notifications do
func agreementEmailSummary(n thunderdome.QueuedItemEmail) string {
	if n.Type == thunderdome.NotificationTypeAgreementReviewDue {
		return fmt.Sprintf("The working agreement of the team %s is due for review.", n.CheckinTeamName)
	}

	return fmt.Sprintf("The team %s asks you to read and acknowledge its working agreement.", n.CheckinTeamName)
}

// sendAgreementNotification emails a person about the working agreement of their team
func (s *Service) sendAgreementNotification(n thunderdome.QueuedItemEmail) error {
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{agreementEmailSummary(n)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the working agreement to read it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Working Agreement",
						Link:  s.Config.AppURL + noticeTeamPath(n) + "/agreement",
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate working agreement email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.CheckinTeamName, emailBody)
}
