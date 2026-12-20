package email

import (
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/matcornic/hermes/v2"
	"go.uber.org/zap"
)

// SendNewTicketToAdmins sends the new support ticket email to the admins
func (s *Service) SendNewTicketToAdmins(adminUser thunderdome.User, ticketID string) error {
	emailBody, err := s.generateBody(
		hermes.Body{
			Name: adminUser.Name,
			Intros: []string{
				"There is a New Support Ticket requiring your attention.",
			},
			Actions: []hermes.Action{
				{
					Instructions: "Please take a moment to review the ticket details.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Ticket",
						Link:  s.Config.AppURL + "/admin/support-tickets/" + ticketID,
					},
				},
			},
		},
	)
	if err != nil {
		s.Logger.Error("Error Generating Admin Notification Support Ticket Email HTML", zap.Error(err),
			zap.String("user_email", adminUser.Email))

		return err
	}

	sendErr := s.send(
		adminUser.Name,
		adminUser.Email,
		"There is a New Support Ticket requiring your attention.",
		emailBody,
	)
	if sendErr != nil {
		s.Logger.Error("Error sending Admin Notification Support Ticket Email", zap.Error(sendErr),
			zap.String("user_email", adminUser.Email))
		return sendErr
	}

	return nil
}

// SendSupportTicketReplyToAdmins tells an admin that the submitter of a support ticket replied to it
func (s *Service) SendSupportTicketReplyToAdmins(adminUser thunderdome.User, ticketID string) error {
	const subject = "There is a new reply on a Support Ticket."
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   adminUser.Name,
			Intros: []string{subject},
			Actions: []hermes.Action{
				{
					Instructions: "Please take a moment to read the reply.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Ticket",
						Link:  s.Config.AppURL + "admin/support-tickets/" + ticketID,
					},
				},
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate support ticket reply email error: %w", err)
	}

	return s.send(adminUser.Name, adminUser.Email, subject, emailBody)
}

// SendSupportTicketUpdate tells the submitter of a support ticket that it was replied to or resolved. Nothing typed
// by anyone is included, as the address of a guest is whatever they entered.
func (s *Service) SendSupportTicketUpdate(userEmail string, ticketID string, resolved bool) error {
	subject := "Support replied to your ticket."
	if resolved {
		subject = "Your support ticket was resolved."
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Title:  "Hello,",
			Intros: []string{subject},
			Actions: []hermes.Action{
				{
					Instructions: "Sign in to read it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Ticket",
						Link:  s.Config.AppURL + "support/tickets/" + ticketID,
					},
				},
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate support ticket update email error: %w", err)
	}

	return s.send("Thunderdome user", userEmail, subject, emailBody)
}
