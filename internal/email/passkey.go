package email

import "github.com/matcornic/hermes/v2"

// SendPasskeyAdded tells the user a passkey was added to their account, so they can act if it wasn't them
func (s *Service) SendPasskeyAdded(userName string, userEmail string, passkeyName string) error {
	return s.sendMagicLinkEmail(userName, userEmail, "A passkey was added to your Thunderdome account", hermes.Body{
		Name:   userName,
		Intros: []string{"The passkey \"" + passkeyName + "\" was added to your Thunderdome account. It can be used to log in without your password."},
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
