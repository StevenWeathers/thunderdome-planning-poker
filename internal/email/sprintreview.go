package email

import (
	"fmt"
	"html"
	"strings"

	"github.com/matcornic/hermes/v2"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SendSprintReviewSummary sends the summary of a completed Sprint Review to someone who was in it
func (s *Service) SendSprintReviewSummary(review *thunderdome.SprintReview, userName string, userEmail string) error {
	subject := fmt.Sprintf("Here is your %s Sprint Review summary", review.Name)
	emailBody, err := s.generateBody(hermes.Body{
		Name:         userName,
		Intros:       []string{subject},
		FreeMarkdown: hermes.Markdown(sprintReviewMarkdown(review)),
	})
	if err != nil {
		s.Logger.Error("Error Generating Sprint Review Summary Email HTML", zap.Error(err),
			zap.String("user_email", userEmail))

		return err
	}

	if sendErr := s.send(userName, userEmail, subject, emailBody); sendErr != nil {
		s.Logger.Error("Error sending Sprint Review Summary Email", zap.Error(sendErr),
			zap.String("user_email", userEmail))

		return sendErr
	}

	return nil
}

// mdText is what someone wrote as one line of markdown, which can't add HTML, links or structure of its own
func mdText(text string) string {
	text = strings.Join(strings.Fields(html.EscapeString(text)), " ")

	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`, "*", `\*`, "_", `\_`, "`", "\\`", "#", `\#`).Replace(text)
}

// sprintReviewMarkdown is what the summary says: the items with who presented them and what was said, then what was
// said of the review as a whole, the facilitator's notes and who was there
func sprintReviewMarkdown(review *thunderdome.SprintReview) string {
	var b strings.Builder
	feedbackOf := func(itemID string) {
		write := func(indent string, f *thunderdome.SprintReviewFeedback) {
			fmt.Fprintf(&b, "%s- %s: %s\n", indent, mdText(f.UserName), mdText(htmlToText(f.Content)))
		}
		for _, f := range review.Feedback {
			if f.ItemID != itemID || f.ParentID != "" {
				continue
			}
			write("", f)
			for _, reply := range review.Feedback {
				if reply.ParentID == f.ID {
					write("  ", reply)
				}
			}
		}
		b.WriteString("\n")
	}

	for _, status := range []struct{ status, heading string }{
		{thunderdome.SprintReviewItemShown, "Shown"},
		{thunderdome.SprintReviewItemSkipped, "Skipped"},
	} {
		first := true
		for _, item := range review.Items {
			if item.Status != status.status {
				continue
			}
			if first {
				fmt.Fprintf(&b, "\n## %s\n\n", status.heading)
				first = false
			}
			title := mdText(item.Title)
			if item.ItemKey != "" {
				title = mdText(item.ItemKey) + " " + title
			}
			fmt.Fprintf(&b, "### %s\n\n", title)
			if item.PresenterName != "" {
				fmt.Fprintf(&b, "Presented by %s\n\n", mdText(item.PresenterName))
			}
			feedbackOf(item.ID)
		}
	}

	b.WriteString("\n## Feedback on the review\n\n")
	feedbackOf("")

	if len(review.Actions) > 0 {
		b.WriteString("## Action items\n\n")
		for _, action := range review.Actions {
			fmt.Fprintf(&b, "- %s", mdText(action.Content))
			names := make([]string, 0, len(action.Assignees))
			for _, user := range action.Assignees {
				names = append(names, mdText(user.Name))
			}
			if len(names) > 0 {
				fmt.Fprintf(&b, " (%s)", strings.Join(names, ", "))
			}
			if action.DueDate != "" {
				fmt.Fprintf(&b, ", due %s", mdText(action.DueDate))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if notes := strings.TrimSpace(htmlToText(review.Notes)); notes != "" {
		fmt.Fprintf(&b, "## Notes\n\n%s\n\n", mdText(notes))
	}

	names := make([]string, 0, len(review.Users))
	for _, user := range review.Users {
		names = append(names, mdText(user.Name))
	}
	fmt.Fprintf(&b, "## Attendees\n\n%s\n", strings.Join(names, ", "))

	return b.String()
}
