package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var feedbackStatusNames = map[string]string{
	thunderdome.FeedbackStatusUnderReview: "under review",
	thunderdome.FeedbackStatusPlanned:     "planned",
	thunderdome.FeedbackStatusInProgress:  "in progress",
	thunderdome.FeedbackStatusShipped:     "shipped",
	thunderdome.FeedbackStatusDeclined:    "declined",
}

// SendFeedbackStatus tells someone who follows a post of a feedback portal that its status changed. It has a link to
// stop the emails, and shows nothing of the project but its name.
func (s *Service) SendFeedbackStatus(n thunderdome.QueuedFeedbackEmail) error {
	status := feedbackStatusNames[n.Status]
	if status == "" {
		status = n.Status
	}

	button := hermes.Action{
		Instructions: "See what else is being worked on.",
		Button: hermes.Button{
			Color: "#22BC66",
			Text:  "View Feedback",
			Link:  s.Config.AppURL + "feedback/" + n.PortalSlug,
		},
	}
	if n.ReleaseNotesID != "" {
		button.Instructions = "See what shipped."
		button.Button.Text = "Read the release notes"
		button.Button.Link += "/whats-new/" + n.ReleaseNotesID
	}

	emailBody, err := s.generateBody(hermes.Body{
		Name:      "there",
		Greeting:  "Hello",
		Signature: "Thanks",
		Intros: []string{
			fmt.Sprintf("The status of \"%s\", which you asked for or voted for in the feedback of %s, is now %s.",
				n.PostTitle, n.ProjectName, status),
		},
		Actions: []hermes.Action{button},
		Outros: []string{
			"You get this email because you gave your address to follow this post. " +
				"To stop emails about the feedback of " + n.ProjectName + ", open: " +
				s.Config.AppURL + "feedback/unsubscribe/" + n.Token,
		},
	})
	if err != nil {
		return fmt.Errorf("generate feedback email error: %w", err)
	}

	return s.send(n.Email, n.Email, fmt.Sprintf("%s is now %s", n.PostTitle, status), emailBody)
}
