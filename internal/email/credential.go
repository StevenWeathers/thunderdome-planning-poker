package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// credentialExpirySummary says which record expires and when
func credentialExpirySummary(n thunderdome.QueuedItemEmail) string {
	return fmt.Sprintf("%s on your profile in %s expires on %s.", n.CredentialName, n.OrganizationName, n.CredentialExpiry)
}

// sendCredentialExpiryNotification emails a person about a certification of theirs that is about to expire
func (s *Service) sendCredentialExpiryNotification(n thunderdome.QueuedItemEmail) error {
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{credentialExpirySummary(n)},
			Actions: []hermes.Action{
				{
					Instructions: "Open your profile to update the record once you have renewed it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Profile",
						Link:  s.Config.AppURL + "organization/" + n.OwnerOrgID + "/people/" + n.ProfileUserID,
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
		return fmt.Errorf("generate certification expiry email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, "A certification is about to expire", emailBody)
}
