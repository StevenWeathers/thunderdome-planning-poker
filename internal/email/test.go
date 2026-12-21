package email

import (
	"errors"
	"fmt"
	"strings"

	"github.com/matcornic/hermes/v2"
)

// SendTest sends an email that only shows that email works. The error says what the mail server answered, without the
// password it was given.
func (s *Service) SendTest(userName string, userEmail string) error {
	body, err := s.generateBody(hermes.Body{
		Name:   userName,
		Intros: []string{"This is a test email. If you are reading it, Thunderdome can send email."},
	})
	if err != nil {
		return fmt.Errorf("generate test email: %w", err)
	}

	if err := s.send(userName, userEmail, "Thunderdome test email", body); err != nil {
		// only the password goes: the admin who runs the mail server needs the rest of what it said
		message := err.Error()
		if s.Config.SmtpPass != "" {
			message = strings.ReplaceAll(message, s.Config.SmtpPass, "[redacted]")
		}

		return errors.New(message)
	}

	return nil
}
