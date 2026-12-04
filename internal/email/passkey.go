package email

import (
	"time"

	"github.com/matcornic/hermes/v2"
)

// SendPasskeyAdded tells the user a passkey was added to their account, so they can act if it wasn't them. Whoever
// added it chose its name, which could copy one of the user's own devices, so when it was added is given too.
func (s *Service) SendPasskeyAdded(userName string, userEmail string, passkeyName string, addedAt time.Time) error {
	return s.sendMagicLinkEmail(userName, userEmail, "A passkey was added to your Thunderdome account", hermes.Body{
		Name: userName,
		Intros: []string{"The passkey \"" + passkeyName + "\" was added to your Thunderdome account on " +
			addedAt.UTC().Format("Monday, January 2, 2006 15:04 MST") +
			". It can be used to log in without your password."},
		Outros: []string{"If this wasn't you, reset your password, which removes all passkeys, and review your account."},
	})
}

// SendPasskeyCloneWarning tells the user a passkey login was refused because the passkey may have been copied
func (s *Service) SendPasskeyCloneWarning(userName string, userEmail string, passkeyName string) error {
	return s.sendMagicLinkEmail(userName, userEmail, "A passkey login on your Thunderdome account was refused", hermes.Body{
		Name:   userName,
		Intros: []string{"A login with the passkey \"" + passkeyName + "\" was refused because the passkey may have been copied."},
		Outros: []string{"Consider removing this passkey from your profile and adding it again, and reset your password if you suspect your account is at risk."},
	})
}
