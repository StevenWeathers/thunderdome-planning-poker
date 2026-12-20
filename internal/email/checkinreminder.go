package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"
)

// SendCheckinReminder emails a member that their team is waiting on their check-in
func (s *Service) SendCheckinReminder(teamID string, teamName string, userName string, userEmail string) error {
	body, err := s.generateBody(hermes.Body{
		Name:   userName,
		Intros: []string{fmt.Sprintf("You haven't checked in with %s yet today.", teamName)},
		Actions: []hermes.Action{{
			Instructions: "Share what you did, what you're doing and what's in your way.",
			Button: hermes.Button{
				Color: "#22BC66", Text: "Check In", Link: s.Config.AppURL + "team/" + teamID + "/checkin",
			},
		}},
		Outros: []string{
			"Your team's admins turned this reminder on. You can turn check-in reminders off on your profile: " +
				s.Config.AppURL + notificationSettingsPath,
		},
	})
	if err != nil {
		return fmt.Errorf("generate checkin reminder email error: %w", err)
	}

	return s.send(userName, userEmail, "Time to check in with "+teamName, body)
}
