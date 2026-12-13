package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"
)

// SendOrgSSOConfirmation asks the owner of an email address to confirm a sign in through their organization's
// single sign-on, which their identity provider didn't vouch the address for. The link only works in the browser
// that signed in.
func (s *Service) SendOrgSSOConfirmation(userName string, userEmail string, organizationName string, token string) error {
	emailBody, err := s.generateBody(hermes.Body{
		Name: userName,
		Intros: []string{
			fmt.Sprintf("You signed in to Thunderdome through the single sign-on of %s.", organizationName),
			"Your identity provider didn't confirm this email address, so Thunderdome needs you to.",
		},
		Actions: []hermes.Action{
			{
				Instructions: "Open the following link in the browser you signed in with. It can be used once and " +
					"expires in 30 minutes.",
				Button: hermes.Button{
					Color: "#22BC66",
					Text:  "Confirm Email",
					Link:  s.Config.AppURL + "sso/confirm/" + token,
				},
			},
		},
		Outros: []string{"If you didn't just sign in, you can ignore this email, nothing happens without the link."},
	})
	if err != nil {
		return fmt.Errorf("error generating sso confirmation email: %w", err)
	}

	return s.send(userName, userEmail, "Confirm your email to sign in to Thunderdome", emailBody)
}
