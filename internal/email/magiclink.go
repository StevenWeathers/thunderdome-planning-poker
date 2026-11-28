package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"
)

// SendMagicLink sends a single use login link to a user
func (s *Service) SendMagicLink(userName string, userEmail string, token string) error {
	return s.sendMagicLinkEmail(userName, userEmail, "Your Thunderdome login link", hermes.Body{
		Name:   userName,
		Intros: []string{"You requested a link to log in to Thunderdome."},
		Actions: []hermes.Action{
			{
				Instructions: "The following link can be used once and expires in 15 minutes.",
				Button: hermes.Button{
					Color: "#22BC66",
					Text:  "Log In",
					Link:  s.Config.AppURL + "magic-link/" + token,
				},
			},
		},
		Outros: []string{"If you didn't request this link you can ignore this email."},
	})
}

// SendRegistrationLink sends a new user the login link that activates their account
func (s *Service) SendRegistrationLink(userName string, userEmail string, token string) error {
	return s.sendMagicLinkEmail(userName, userEmail, "Welcome to the Thunderdome!", hermes.Body{
		Name:   userName,
		Intros: []string{"Welcome to the Thunderdome!"},
		Actions: []hermes.Action{
			{
				Instructions: "Log in to activate your account. The following link can be used once and expires in 15 minutes.",
				Button: hermes.Button{
					Color: "#22BC66",
					Text:  "Activate Account",
					Link:  s.Config.AppURL + "magic-link/" + token,
				},
			},
		},
		Outros: []string{
			"If the link has expired, request a new one from the login page.",
			"If you didn't create this account you can ignore this email.",
		},
	})
}

// SendMagicLinkNoAccount tells the owner of an email address that no account uses it,
// inviting them to register when registration is allowed
func (s *Service) SendMagicLinkNoAccount(userEmail string, allowRegistration bool) error {
	body := hermes.Body{
		Intros: []string{"A Thunderdome login link was requested for this email address, but no account uses it."},
		Outros: []string{"If you didn't request this link you can ignore this email."},
	}
	if allowRegistration {
		body.Actions = []hermes.Action{
			{
				Instructions: "If you'd like an account, you can register one.",
				Button: hermes.Button{
					Color: "#22BC66",
					Text:  "Create Account",
					Link:  s.Config.AppURL + "register",
				},
			},
		}
	}

	return s.sendMagicLinkEmail("", userEmail, "Your Thunderdome login request", body)
}

func (s *Service) sendMagicLinkEmail(userName string, userEmail string, subject string, body hermes.Body) error {
	emailBody, err := s.generateBody(body)
	if err != nil {
		return fmt.Errorf("error generating magic link email: %w", err)
	}

	return s.send(userName, userEmail, subject, emailBody)
}
