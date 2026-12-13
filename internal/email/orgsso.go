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

// SendOrgSSOLinkConfirmation asks the owner of an account to confirm linking it to an identity of their
// organization's single sign-on that has another email address, as after the organization renamed its domain. It
// goes to the account's own address and names the identity's, so its owner can tell a link they didn't start. The
// link only works in the browser that signed in.
func (s *Service) SendOrgSSOLinkConfirmation(userName string, userEmail string, organizationName string, identityEmail string, token string) error {
	emailBody, err := s.generateBody(hermes.Body{
		Name: userName,
		Intros: []string{
			fmt.Sprintf("Someone signed in through the single sign-on of %s as %s and asked to link that identity "+
				"to your Thunderdome account.", organizationName, identityEmail),
			"Its email address isn't your account's, so Thunderdome needs you to confirm it is yours.",
		},
		Actions: []hermes.Action{
			{
				Instructions: "If this was you, open the following link in the browser you signed in with. It can be " +
					"used once and expires in 30 minutes.",
				Button: hermes.Button{
					Color: "#22BC66",
					Text:  "Confirm Link",
					Link:  s.Config.AppURL + "sso/confirm/" + token,
				},
			},
		},
		Outros: []string{
			"If this wasn't you, don't open the link: nothing is linked without it. Someone may know your " +
				"password, so change it.",
		},
	})
	if err != nil {
		return fmt.Errorf("error generating sso link confirmation email: %w", err)
	}

	return s.send(userName, userEmail, "Confirm linking your Thunderdome account", emailBody)
}
