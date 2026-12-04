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
