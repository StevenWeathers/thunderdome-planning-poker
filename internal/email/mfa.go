package email

import (
	"fmt"
	"time"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SendMFALockout tells a user that wrong authenticator codes locked their login. Only someone past the
// first login step can enter codes, so the advice depends on which first steps are offered.
func (s *Service) SendMFALockout(userName string, userEmail string, minutes int, passwordLogin bool, magicLinkLogin bool) error {
	outros := []string{
		"If this was you, wait and then log in again. Check that your authenticator device has the correct time.",
		"If this wasn't you, someone else got past the first step of your login.",
	}
	if passwordLogin {
		outros = append(outros, "Change your password now, using Forgot Password on the login page.")
	}
	if magicLinkLogin {
		outros = append(outros, "Login links are sent to this address, so make sure your email account is secure.")
	}

	emailBody, err := s.generateBody(hermes.Body{
		Name: userName,
		Intros: []string{fmt.Sprintf(
			"There were %d incorrect two-factor authentication codes entered for your Thunderdome account. "+
				"Logging in is blocked for %s, and for longer if it happens again.",
			thunderdome.MFAMaxAttempts, lockoutDuration(minutes),
		)},
		Outros: outros,
	})
	if err != nil {
		return fmt.Errorf("error generating MFA lockout email: %w", err)
	}

	return s.send(userName, userEmail, "Your Thunderdome login was temporarily locked", emailBody)
}

func lockoutDuration(minutes int) string {
	switch {
	case minutes == 60:
		return "1 hour"
	case minutes%60 == 0:
		return fmt.Sprintf("%d hours", minutes/60)
	default:
		return fmt.Sprintf("%d minutes", minutes)
	}
}

// SendMFARemoved tells a user that two-factor authentication was turned off on their account
func (s *Service) SendMFARemoved(userName string, userEmail string, when time.Time) error {
	emailBody, err := s.generateBody(hermes.Body{
		Name: userName,
		Intros: []string{fmt.Sprintf(
			"Two-factor authentication was turned off on your Thunderdome account on %s.", when.UTC().Format("2 Jan 2006 15:04 MST"),
		)},
		Outros: []string{"If this wasn't you, change your password now using Forgot Password on the login page, which also removes passkeys and ends other sessions."},
	})
	if err != nil {
		return fmt.Errorf("error generating MFA removed email: %w", err)
	}

	return s.send(userName, userEmail, "Two-factor authentication was turned off", emailBody)
}

// SendAdminMFARemoved tells a user that an admin removed their two-factor authentication
func (s *Service) SendAdminMFARemoved(userName string, userEmail string, when time.Time) error {
	emailBody, err := s.generateBody(hermes.Body{
		Name: userName,
		Intros: []string{fmt.Sprintf(
			"An admin removed two-factor authentication from your Thunderdome account on %s, and you were logged out "+
				"everywhere.", when.UTC().Format("2 Jan 2006 15:04 MST"),
		)},
		Outros: []string{
			"Log in again and set two-factor authentication back up from your profile.",
			"If you weren't expecting this, contact support.",
		},
	})
	if err != nil {
		return fmt.Errorf("error generating admin MFA removed email: %w", err)
	}

	return s.send(userName, userEmail, "An admin removed your two-factor authentication", emailBody)
}
