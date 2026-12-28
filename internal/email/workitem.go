package email

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/matcornic/hermes/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// notificationSettingsPath opens the profile on the tab where people choose what they are emailed about
const notificationSettingsPath = "profile?tab=notifications"

// itemEmailSummary says what happened to the item, in the way the app's notifications do
func itemEmailSummary(n thunderdome.QueuedItemEmail) string {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}

	switch n.Type {
	case thunderdome.NotificationTypeItemAssigned:
		return actor + " assigned you to a work item."
	case thunderdome.NotificationTypeItemMentioned:
		return actor + " mentioned you in a work item."
	case thunderdome.NotificationTypeItemReply:
		return actor + " replied to your comment on a work item."
	case thunderdome.NotificationTypeItemComment:
		return actor + " commented on a work item you watch."
	case thunderdome.NotificationTypeItemStatus:
		if n.Status != "" {
			return actor + " changed the status of a work item you watch to " + n.Status + "."
		}

		return actor + " changed the status of a work item you watch."
	case thunderdome.NotificationTypeItemArchived:
		return actor + " archived a work item you watch."
	case thunderdome.NotificationTypeItemRestored:
		return actor + " restored a work item you watch."
	case thunderdome.NotificationTypeItemApprovalRequested:
		return actor + " asked you to sign off a requirement."
	case thunderdome.NotificationTypeItemApprovalDecided:
		return actor + " made a decision on the sign off of a requirement."
	default:
		return actor + " updated a work item."
	}
}

// roadmapHealthName is how the health of a roadmap or a project reads in an email
func roadmapHealthName(health string) string {
	switch health {
	case thunderdome.RoadmapHealthOnTrack:
		return "On track"
	case thunderdome.RoadmapHealthAtRisk:
		return "At risk"
	case thunderdome.RoadmapHealthOffTrack:
		return "Off track"
	case thunderdome.RoadmapHealthCompleted:
		return "Completed"
	case thunderdome.RoadmapHealthOnHold:
		return "On hold"
	case thunderdome.RoadmapHealthCancelled:
		return "Cancelled"
	default:
		return health
	}
}

// roadmapPath is where a roadmap is in the app, relative to its address, by its narrowest owner
func roadmapPath(n thunderdome.QueuedItemEmail) string {
	return ownerPath(n) + "/roadmaps/" + n.RoadmapID
}

// ownerPath is where the pages of what the notice names as owner are
func ownerPath(n thunderdome.QueuedItemEmail) string {
	switch {
	case n.OwnerProjectID != "":
		return "projects/" + n.OwnerProjectID
	case n.OwnerTeamID != "" && n.OwnerOrgID != "" && n.OwnerDepartmentID != "":
		return "organization/" + n.OwnerOrgID + "/department/" + n.OwnerDepartmentID + "/team/" + n.OwnerTeamID
	case n.OwnerTeamID != "" && n.OwnerOrgID != "":
		return "organization/" + n.OwnerOrgID + "/team/" + n.OwnerTeamID
	case n.OwnerTeamID != "":
		return "team/" + n.OwnerTeamID
	case n.OwnerDepartmentID != "":
		return "organization/" + n.OwnerOrgID + "/department/" + n.OwnerDepartmentID
	default:
		return "organization/" + n.OwnerOrgID
	}
}

// sendSketchboardNotification emails a person about a new version of a sketchboard they watch, a comment on one, or a
// mention or reply in its comments
func (s *Service) sendSketchboardNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	intro := fmt.Sprintf("%s published version %s of the sketchboard %s, which you watch.", actor, n.Version,
		n.SketchboardName)
	link := s.Config.AppURL + ownerPath(n) + "/sketchboards/" + n.SketchboardID
	switch n.Type {
	case thunderdome.NotificationTypeSketchboardPublished:
	case thunderdome.NotificationTypeSketchboardApprovalRequested, thunderdome.NotificationTypeSketchboardApproved,
		thunderdome.NotificationTypeSketchboardChangesRequested:
		summary := "%s asked you to approve version %s of the sketchboard %s."
		switch n.Type {
		case thunderdome.NotificationTypeSketchboardApproved:
			summary = "%s approved version %s of the sketchboard %s."
		case thunderdome.NotificationTypeSketchboardChangesRequested:
			summary = "%s asked for changes to version %s of the sketchboard %s."
		}
		intro = fmt.Sprintf(summary, actor, n.Version, n.SketchboardName)
		link += "?signoff=" + n.Version
	default:
		summary := "%s commented on the sketchboard %s, which you watch."
		switch n.Type {
		case thunderdome.NotificationTypeSketchboardCommentMentioned:
			summary = "%s mentioned you in a comment on the sketchboard %s."
		case thunderdome.NotificationTypeSketchboardCommentReply:
			summary = "%s replied to your comment on the sketchboard %s."
		}
		intro = fmt.Sprintf(summary, actor, n.SketchboardName)
		link += "?comments"
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{intro},
			Actions: []hermes.Action{
				{
					Instructions: "Open the sketchboard to see it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Sketchboard",
						Link:  link,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate sketchboard email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.SketchboardName, emailBody)
}

// sendRiskNotification emails a person about a risk they now own, one due for review, or its comments
func (s *Service) sendRiskNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	intro := fmt.Sprintf("%s commented on the risk %s, which you own.", actor, n.RiskTitle)
	switch n.Type {
	case thunderdome.NotificationTypeRiskAssigned:
		intro = fmt.Sprintf("%s made you the owner of the risk %s.", actor, n.RiskTitle)
	case thunderdome.NotificationTypeRiskReviewDue:
		intro = fmt.Sprintf("The risk %s is due for review.", n.RiskTitle)
	case thunderdome.NotificationTypeRiskCommentMentioned:
		intro = fmt.Sprintf("%s mentioned you in a comment on the risk %s.", actor, n.RiskTitle)
	case thunderdome.NotificationTypeRiskCommentReply:
		intro = fmt.Sprintf("%s replied to your comment on the risk %s.", actor, n.RiskTitle)
	case thunderdome.NotificationTypeRiskWatchedCommented:
		intro = fmt.Sprintf("%s commented on the risk %s, which you watch.", actor, n.RiskTitle)
	case thunderdome.NotificationTypeRiskRated:
		intro = fmt.Sprintf("%s changed the rating of the risk %s, which you watch.", actor, n.RiskTitle)
	case thunderdome.NotificationTypeRiskClosed:
		intro = fmt.Sprintf("%s closed the risk %s, which you watch.", actor, n.RiskTitle)
	case thunderdome.NotificationTypeRiskReopened:
		intro = fmt.Sprintf("%s reopened the risk %s, which you watch.", actor, n.RiskTitle)
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{intro},
			Actions: []hermes.Action{
				{
					Instructions: "Open the risk to see it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Risk",
						Link:  s.Config.AppURL + ownerPath(n) + "/risks/" + n.RiskID,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate risk email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.RiskTitle, emailBody)
}

// sendTestCaseNotification emails a person about a case of a test run that is theirs to run
func (s *Service) sendTestCaseNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{fmt.Sprintf("%s assigned you to run the test case %s.", actor, n.TestCaseTitle)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the test case to record its result.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Test Case",
						Link:  s.Config.AppURL + "projects/" + n.ProjectID + "/tests/runs/" + n.TestRunID + "/cases/" + n.TestCaseID,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate test case email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.TestCaseTitle, emailBody)
}

// sendRoadmapNotification emails a person about a status update on a roadmap
func (s *Service) sendRoadmapNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name: n.UserName,
			Intros: []string{
				fmt.Sprintf("%s posted a status update on the roadmap %s: %s.", actor, n.RoadmapName,
					roadmapHealthName(n.Health)),
			},
			Actions: []hermes.Action{
				{
					Instructions: "Open the roadmap to read the update.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Roadmap",
						Link:  s.Config.AppURL + roadmapPath(n),
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate roadmap email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.RoadmapName, emailBody)
}

// sendProjectNotification emails a person about a status update on a project
func (s *Service) sendProjectNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name: n.UserName,
			Intros: []string{
				fmt.Sprintf("%s posted a status update on the project %s: %s.", actor, n.ProjectName,
					roadmapHealthName(n.Health)),
			},
			Actions: []hermes.Action{
				{
					Instructions: "Open the project to read the update.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Project",
						Link:  s.Config.AppURL + "projects/" + n.ProjectID,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate project email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.ProjectName, emailBody)
}

// wikiPagePath is where a wiki page is in the app, relative to its address, by the wiki's owner
func wikiPagePath(n thunderdome.QueuedItemEmail) string {
	page := "/wiki/" + n.PageID
	// a question is opened in the wiki's list of them
	if slices.Contains(thunderdome.WikiQuestionNotificationTypes, n.Type) {
		page = "/wiki/questions?question=" + n.PageID
	}
	switch {
	case n.OwnerProjectID != "":
		return "projects/" + n.OwnerProjectID + page
	case n.OwnerTeamID != "" && n.OwnerOrgID != "" && n.OwnerDepartmentID != "":
		return "organization/" + n.OwnerOrgID + "/department/" + n.OwnerDepartmentID + "/team/" + n.OwnerTeamID + page
	case n.OwnerTeamID != "" && n.OwnerOrgID != "":
		return "organization/" + n.OwnerOrgID + "/team/" + n.OwnerTeamID + page
	case n.OwnerTeamID != "":
		return "team/" + n.OwnerTeamID + page
	case n.OwnerDepartmentID != "":
		return "organization/" + n.OwnerOrgID + "/department/" + n.OwnerDepartmentID + page
	default:
		return "organization/" + n.OwnerOrgID + page
	}
}

// sendWikiNotification emails a person about being mentioned in a wiki page or its comments, replied to there, or a
// change to a page they watch
func (s *Service) sendWikiNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	summary := "%s mentioned you in the wiki page %s."
	switch n.Type {
	case thunderdome.NotificationTypeWikiCommentMentioned:
		summary = "%s mentioned you in a comment on the wiki page %s."
	case thunderdome.NotificationTypeWikiCommentReply:
		summary = "%s replied to your comment on the wiki page %s."
	case thunderdome.NotificationTypeWikiPageUpdated:
		summary = "%s saved changes to the wiki page %s, which you watch."
	case thunderdome.NotificationTypeWikiPageCommented:
		summary = "%s commented on the wiki page %s, which you watch."
	case thunderdome.NotificationTypeWikiPageMoved:
		summary = "%s moved the wiki page %s, which you watch."
	case thunderdome.NotificationTypeWikiPageDeleted:
		summary = "%s deleted the wiki page %s, which you watch."
	case thunderdome.NotificationTypeWikiPageReviewDue:
		summary = "The wiki page %[2]s, which you own, is due for review."
	case thunderdome.NotificationTypeWikiPageVerifyExpiring:
		summary = "The verification of the wiki page %[2]s, which you own, is about to end."
	case thunderdome.NotificationTypeWikiPageVerifyExpired:
		summary = "The verification of the wiki page %[2]s, which you own, has ended."
	case thunderdome.NotificationTypeWikiQuestionMentioned:
		summary = "%s mentioned you in the wiki question %s."
	case thunderdome.NotificationTypeWikiQuestionAnswered:
		summary = "%s answered the wiki question %s, which you follow."
	case thunderdome.NotificationTypeWikiAnswerAccepted:
		summary = "%s accepted your answer to the wiki question %s."
	case thunderdome.NotificationTypeWikiApprovalRequested:
		summary = "%s asked you to sign off the wiki page %s."
	case thunderdome.NotificationTypeWikiApprovalDecided:
		summary = "%s made a decision on the sign off of the wiki page %s."
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{fmt.Sprintf(summary, actor, n.PageTitle)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the page to read it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Page",
						Link:  s.Config.AppURL + wikiPagePath(n),
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate wiki email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.PageTitle, emailBody)
}

// sendDiagramNotification emails a person about a new version of a diagram they watch, its sign off, a comment on one,
// or a mention or reply in its comments
func (s *Service) sendDiagramNotification(n thunderdome.QueuedItemEmail) error {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}
	intro := fmt.Sprintf("%s published version %s of the diagram %s, which you watch.", actor, n.Version, n.DiagramName)
	link := s.Config.AppURL + ownerPath(n) + "/diagrams/" + n.DiagramID
	switch n.Type {
	case thunderdome.NotificationTypeDiagramApprovalRequested, thunderdome.NotificationTypeDiagramApproved,
		thunderdome.NotificationTypeDiagramChangesRequested:
		summary := "%s asked you to approve version %s of the diagram %s."
		switch n.Type {
		case thunderdome.NotificationTypeDiagramApproved:
			summary = "%s approved version %s of the diagram %s."
		case thunderdome.NotificationTypeDiagramChangesRequested:
			summary = "%s asked for changes to version %s of the diagram %s."
		}
		intro = fmt.Sprintf(summary, actor, n.Version, n.DiagramName)
		link += "?signoff=" + n.Version
	case thunderdome.NotificationTypeDiagramCommented, thunderdome.NotificationTypeDiagramCommentMentioned,
		thunderdome.NotificationTypeDiagramCommentReply:
		summary := "%s commented on the diagram %s, which you watch."
		switch n.Type {
		case thunderdome.NotificationTypeDiagramCommentMentioned:
			summary = "%s mentioned you in a comment on the diagram %s."
		case thunderdome.NotificationTypeDiagramCommentReply:
			summary = "%s replied to your comment on the diagram %s."
		}
		intro = fmt.Sprintf(summary, actor, n.DiagramName)
		link += "?comments"
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{intro},
			Actions: []hermes.Action{
				{
					Instructions: "Open the diagram to see it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Diagram",
						Link:  link,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate diagram email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.DiagramName, emailBody)
}

// SendItemNotification emails a person about something that happened to a work item, with links to the item and to
// where they choose what they are emailed about
func (s *Service) SendItemNotification(n thunderdome.QueuedItemEmail) error {
	if slices.Contains(thunderdome.WikiNotificationTypes, n.Type) || slices.Contains(thunderdome.WikiQuestionNotificationTypes, n.Type) {
		return s.sendWikiNotification(n)
	}
	if n.Type == thunderdome.NotificationTypeRoadmapHealth {
		return s.sendRoadmapNotification(n)
	}
	if slices.Contains(thunderdome.DiagramNotificationTypes, n.Type) {
		return s.sendDiagramNotification(n)
	}
	if slices.Contains(thunderdome.SketchboardNotificationTypes, n.Type) {
		return s.sendSketchboardNotification(n)
	}
	if slices.Contains(thunderdome.RiskNotificationTypes, n.Type) {
		return s.sendRiskNotification(n)
	}
	if n.Type == thunderdome.NotificationTypeTestCaseAssigned {
		return s.sendTestCaseNotification(n)
	}
	if n.Type == thunderdome.NotificationTypeProjectHealth {
		return s.sendProjectNotification(n)
	}
	if slices.Contains(thunderdome.SprintReviewNotificationTypes, n.Type) {
		return s.sendSprintReviewNotification(n)
	}
	if slices.Contains(thunderdome.StoryboardNotificationTypes, n.Type) {
		return s.sendStoryboardNotification(n)
	}
	if slices.Contains(thunderdome.CheckinNotificationTypes, n.Type) {
		return s.sendCheckinNotification(n)
	}
	if slices.Contains(thunderdome.AgreementNotificationTypes, n.Type) {
		return s.sendAgreementNotification(n)
	}
	if slices.Contains(thunderdome.ReviewReminderNotificationTypes, n.Type) {
		return s.sendReviewReminder(n)
	}
	if slices.Contains(thunderdome.RetroNotificationTypes, n.Type) {
		return s.sendRetroNotification(n)
	}
	if n.Type == thunderdome.NotificationTypeOrgCredentialExpiring {
		return s.sendCredentialExpiryNotification(n)
	}

	summary := itemEmailSummary(n)
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{summary, fmt.Sprintf("%s %s, in the project %s.", n.ItemKey, n.ItemTitle, n.ProjectName)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the work item to see more.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Work Item",
						Link:  s.Config.AppURL + "projects/" + n.ProjectID + "/items/" + n.ItemID,
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate work item email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.ItemKey+" "+n.ItemTitle, emailBody)
}

// sprintReviewEmailSummary says what happened in the Sprint Review, in the way the app's notifications do
func sprintReviewEmailSummary(n thunderdome.QueuedItemEmail) string {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}

	if n.Type == thunderdome.NotificationTypeSprintReviewReply {
		return actor + " replied to your feedback in a Sprint Review."
	}

	return actor + " mentioned you in a Sprint Review."
}

// sprintReviewPath is where the review is in the app, relative to its address, with the item the feedback is on open
func sprintReviewPath(n thunderdome.QueuedItemEmail) string {
	if n.SprintReviewItemID != "" {
		return "sprint-review/" + n.SprintReviewID + "?" + url.Values{"item": {n.SprintReviewItemID}}.Encode()
	}

	return "sprint-review/" + n.SprintReviewID
}

// sendSprintReviewNotification emails a person about feedback in a Sprint Review
func (s *Service) sendSprintReviewNotification(n thunderdome.QueuedItemEmail) error {
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{sprintReviewEmailSummary(n), fmt.Sprintf("In the Sprint Review %s.", n.SprintReviewName)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the Sprint Review to read it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Sprint Review",
						Link:  s.Config.AppURL + sprintReviewPath(n),
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate sprint review feedback email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.SprintReviewName, emailBody)
}

// storyboardEmailSummary says what happened on the storyboard, in the way the app's notifications do
func storyboardEmailSummary(n thunderdome.QueuedItemEmail) string {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}

	if n.Type == thunderdome.NotificationTypeStoryboardReply {
		return actor + " replied to your comment on a storyboard story."
	}

	return actor + " mentioned you in a storyboard story comment."
}

// storyboardPath is where the storyboard is in the app, relative to its address, with the story the comment is on open
func storyboardPath(n thunderdome.QueuedItemEmail) string {
	if n.StoryID != "" {
		return "storyboard/" + n.StoryboardID + "?story=" + n.StoryID
	}

	return "storyboard/" + n.StoryboardID
}

// sendStoryboardNotification emails a person about a comment on a storyboard story
func (s *Service) sendStoryboardNotification(n thunderdome.QueuedItemEmail) error {
	intros := []string{storyboardEmailSummary(n)}
	if n.StoryName != "" {
		intros = append(intros, fmt.Sprintf("%s, on the storyboard %s.", n.StoryName, n.StoryboardName))
	} else {
		intros = append(intros, fmt.Sprintf("On the storyboard %s.", n.StoryboardName))
	}
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: intros,
			Actions: []hermes.Action{
				{
					Instructions: "Open the storyboard to read the comment.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Storyboard",
						Link:  s.Config.AppURL + storyboardPath(n),
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate storyboard email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.StoryboardName, emailBody)
}

// retroEmailSummary says what happened in the retro, in the way the app's notifications do
func retroEmailSummary(n thunderdome.QueuedItemEmail) string {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}

	if n.Type == thunderdome.NotificationTypeRetroReply {
		return actor + " replied to your comment in a retro."
	}

	return actor + " mentioned you in a retro comment."
}

// retroPath is where the retro is in the app, relative to its address, with the comments of the feedback item or
// action item the notification is about open
func retroPath(n thunderdome.QueuedItemEmail) string {
	path := "retro/" + n.RetroID
	switch {
	case n.RetroItemID != "":
		return path + "?" + url.Values{"item": {n.RetroItemID}}.Encode()
	case n.RetroActionID != "":
		return path + "?" + url.Values{"action": {n.RetroActionID}}.Encode()
	default:
		return path
	}
}

// sendRetroNotification emails a person about a comment in a retro
func (s *Service) sendRetroNotification(n thunderdome.QueuedItemEmail) error {
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{retroEmailSummary(n), fmt.Sprintf("In the retro %s.", n.RetroName)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the retro to read the comment.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Retro",
						Link:  s.Config.AppURL + retroPath(n),
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate retro email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.RetroName, emailBody)
}

// checkinEmailSummary says what happened on the check-in, in the way the app's notifications do
func checkinEmailSummary(n thunderdome.QueuedItemEmail) string {
	actor := n.Actor
	if actor == "" {
		actor = "Someone"
	}

	if n.Type == thunderdome.NotificationTypeCheckinParkingAssigned {
		return actor + " assigned you a parking lot item on a team check-in page."
	}
	if n.Type == thunderdome.NotificationTypeCheckinHelpOffered {
		return actor + " offered to help with your blocker on a team check-in."
	}
	if n.Type == thunderdome.NotificationTypeCheckinReply {
		return actor + " replied to your comment on a team check-in."
	}

	return actor + " mentioned you in a team check-in comment."
}

// noticeTeamPath is where the team a notification is about is in the app, relative to its address
func noticeTeamPath(n thunderdome.QueuedItemEmail) string {
	switch {
	case n.OwnerOrgID != "" && n.OwnerDepartmentID != "":
		return "organization/" + n.OwnerOrgID + "/department/" + n.OwnerDepartmentID + "/team/" + n.CheckinTeamID
	case n.OwnerOrgID != "":
		return "organization/" + n.OwnerOrgID + "/team/" + n.CheckinTeamID
	default:
		return "team/" + n.CheckinTeamID
	}
}

// checkinPath is where the team's check-ins are in the app, relative to its address, on the day of the check-in the
// comment is on with its comments open when they are known
func checkinPath(n thunderdome.QueuedItemEmail) string {
	path := noticeTeamPath(n) + "/checkin"
	if n.CheckinID == "" || n.CheckinDate == "" {
		return path
	}

	return path + "?" + url.Values{"date": {n.CheckinDate}, "checkin": {n.CheckinID}}.Encode()
}

// sendCheckinNotification emails a person about a comment or parking lot item on a team's check-ins
func (s *Service) sendCheckinNotification(n thunderdome.QueuedItemEmail) error {
	emailBody, err := s.generateBody(
		hermes.Body{
			Name:   n.UserName,
			Intros: []string{checkinEmailSummary(n), fmt.Sprintf("On the check-ins of the team %s.", n.CheckinTeamName)},
			Actions: []hermes.Action{
				{
					Instructions: "Open the check-ins to see it.",
					Button: hermes.Button{
						Color: "#22BC66",
						Text:  "View Check-ins",
						Link:  s.Config.AppURL + checkinPath(n),
					},
				},
			},
			Outros: []string{
				"You get this email because of your Thunderdome notification settings. " +
					"Choose what you are emailed about on your profile: " + s.Config.AppURL + notificationSettingsPath,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("generate check-in email error: %w", err)
	}

	return s.send(n.UserName, n.UserEmail, n.CheckinTeamName, emailBody)
}
