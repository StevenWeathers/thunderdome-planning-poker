package email

import (
	"fmt"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SendPublicLinkLocked tells someone who manages a wiki page, storyboard, roadmap, diagram or feedback portal that an admin
// locked public sharing of it, why, and where to contest it
func (s *Service) SendPublicLinkLocked(userName string, userEmail string, linkType string, name string,
	reason string,
) error {
	kind := map[string]string{
		thunderdome.PublicLinkWikiPage:       "wiki page",
		thunderdome.PublicLinkStoryboard:     "storyboard",
		thunderdome.PublicLinkRoadmap:        "roadmap",
		thunderdome.PublicLinkDiagram:        "diagram",
		thunderdome.PublicLinkSketchboard:    "sketchboard",
		thunderdome.PublicLinkFeedbackPortal: "feedback portal",
	}[linkType]
	lasts := "It isn't shown by a public link, and none can be made, until it is unlocked."
	if linkType == thunderdome.PublicLinkFeedbackPortal {
		// named after its project, and turned on rather than linked
		lasts = "The public can't see it, post or vote, and it can't be turned on, until it is unlocked."
	}
	subject := fmt.Sprintf("Public sharing of your %s was locked.", kind)
	emailBody, err := s.generateBody(
		hermes.Body{
			Name: userName,
			Intros: []string{
				fmt.Sprintf("An admin locked public sharing of the %s \"%s\".", kind, name),
				"Reason: " + reason,
				lasts,
			},
			Actions: []hermes.Action{
				{
					Instructions: "To contest this, open a support ticket.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "Contact Support",
						Link:  s.Config.AppURL + "support",
					},
				},
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate public link locked email error: %w", err)
	}

	return s.send(userName, userEmail, subject, emailBody)
}
