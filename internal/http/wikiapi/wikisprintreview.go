package wikiapi

import (
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sprintReviewPageLabels are the headings of a published review, in the language the person reads
type sprintReviewPageLabels struct {
	PresenterLabel   string `json:"presenterLabel" validate:"required,max=100"`
	SkippedLabel     string `json:"skippedLabel" validate:"required,max=100"`
	FeedbackLabel    string `json:"feedbackLabel" validate:"required,max=100"`
	NotesLabel       string `json:"notesLabel" validate:"required,max=100"`
	ActionItemsLabel string `json:"actionItemsLabel" validate:"required,max=100"`
	AttendeesLabel   string `json:"attendeesLabel" validate:"required,max=100"`
} //	@name	http.sprintReviewPageLabels

type publishSprintReviewWikiPageBody struct {
	Title string `json:"title" validate:"required,max=255"`
	sprintReviewPageLabels
} //	@name	http.publishSprintReviewWikiPageBody

type publishSprintReviewPageBody struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	SpaceKey     string `json:"spaceKey" validate:"required,max=255"`
	// ParentID is the page to go under, empty for the top of the space
	ParentID string `json:"parentId" validate:"max=255"`
	Title    string `json:"title" validate:"required,max=255"`
	sprintReviewPageLabels
} //	@name	http.publishSprintReviewPageBody

// publishableSprintReview is a completed review the user facilitates, answering the request when it isn't one
func (s *Service) publishableSprintReview(w http.ResponseWriter, r *http.Request) (*thunderdome.SprintReview, bool) {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	reviewID := r.PathValue("reviewId")

	review, err := s.SprintReviewDataSvc.Get(ctx, reviewID, userID)
	if err != nil {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "SPRINT_REVIEW_NOT_FOUND"))
		return nil, false
	}
	if userType != thunderdome.AdminUserType {
		// which leaves out a facilitator who has been disabled since
		facilitator, _, err := s.SprintReviewDataSvc.ActionRights(ctx, reviewID, userID)
		if err != nil || !facilitator {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return nil, false
		}
	}
	if review.CompletedAt == nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "SPRINT_REVIEW_NOT_COMPLETED"))
		return nil, false
	}

	return review, true
}

// handlePublishSprintReviewWikiPage adds a completed Sprint Review to its team's wiki
//
//	@Summary		Publish Sprint Review to Team Wiki
//	@Description	for facilitators who can edit the team's wiki, makes a page there of a completed Sprint Review: what was
//	@Description	shown, the feedback with its authors' names, the notes, action items and attendees. The page is made from the
//	@Description	review, not from what is sent.
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path		string							true	"the Sprint Review ID"
//	@Param			page		body		publishSprintReviewWikiPageBody	true	"what the page is titled"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.WikiItemPage}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/wiki-page [post]
func (s *Service) handlePublishSprintReviewWikiPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body publishSprintReviewWikiPageBody
		if _, ok := web.PathIDs(w, r, "reviewId"); !ok || !connection.ReadBody(w, r, &body) {
			return
		}
		review, ok := s.publishableSprintReview(w, r)
		if !ok {
			return
		}
		if review.TeamID == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "SPRINT_REVIEW_WITHOUT_TEAM"))
			return
		}
		if !s.confirmTeamWikiWriter(w, r, review.TeamID) {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		input := thunderdome.WikiPageInput{
			Title:    body.Title,
			BodyHTML: retroWikiHTML(sprintReviewPageSections(review, body.sprintReviewPageLabels)),
		}
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate sprint review wiki page", err)
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: review.TeamID})
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		pageID, err := s.WikiDataSvc.CreatePage(ctx, wikiID, userID, nil, input)
		if err != nil {
			s.wikiFailure(w, r, "create sprint review wiki page", err)
			return
		}
		page, err := s.WikiDataSvc.PageLocation(ctx, pageID)
		if err != nil {
			s.wikiFailure(w, r, "locate sprint review wiki page", err)
			return
		}

		s.Logger.Ctx(ctx).Info("sprint review published to team wiki", zap.String("sprint_review_id", review.ID),
			zap.String("session_user_id", userID), zap.String("wiki_page_id", pageID))
		web.Success(w, http.StatusOK, page, nil)
	}
}

// handlePublishSprintReviewPage publishes a completed Sprint Review as a page of a wiki
//
//	@Summary		Publish Sprint Review Page
//	@Description	for facilitators, makes a page of a completed Sprint Review, feedback authors' names included, in a wiki such
//	@Description	as Confluence, with the user's own connection. The page is made from the review, not from what is sent. API
//	@Description	keys can't be used.
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string						true	"the Sprint Review ID"
//	@Param			page		body	publishSprintReviewPageBody	true	"where the page goes"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.PublishedPage}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Router			/sprint-reviews/{reviewId}/pages [post]
func (s *Service) handlePublishSprintReviewPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body publishSprintReviewPageBody
		if _, ok := web.PathIDs(w, r, "reviewId"); !ok || !connection.ReadBody(w, r, &body) {
			return
		}
		review, ok := s.publishableSprintReview(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		actor := connection.Actor(ctx)
		connection.AllowSlowCall(w)

		published, err := s.IntegrationSvc.PublishPage(ctx, actor, body.ConnectionID, thunderdome.NewPage{
			SpaceKey: strings.TrimSpace(body.SpaceKey), ParentID: strings.TrimSpace(body.ParentID),
			Title: body.Title, Sections: sprintReviewPageSections(review, body.sprintReviewPageLabels),
		})
		if err != nil {
			s.Logger.Ctx(ctx).Info("sprint review page not published", zap.String("sprint_review_id", review.ID),
				zap.String("session_user_id", actor.UserID), zap.Error(err))
			connection.Failure(s.Logger, w, r, "handlePublishSprintReviewPage", err)
			return
		}

		web.Success(w, http.StatusOK, published, nil)
	}
}

// sprintReviewPageSections lists the items shown with who presented them and what was said, the items skipped, then the
// feedback on the review, the notes, action items and attendees. Parts with nothing in them are left out.
func sprintReviewPageSections(review *thunderdome.SprintReview,
	labels sprintReviewPageLabels,
) []thunderdome.PageSection {
	sections := make([]thunderdome.PageSection, 0)
	add := func(heading string, items []thunderdome.PageItem) {
		if len(items) > 0 {
			sections = append(sections, thunderdome.PageSection{Heading: heading, Items: items})
		}
	}
	feedbackOf := func(itemID string) []thunderdome.PageItem {
		items := make([]thunderdome.PageItem, 0)
		// each thread is its comment and then the replies to it. A page's entries are single lines of plain text.
		write := func(mark string, f *thunderdome.SprintReviewFeedback) {
			said := strings.Join(strings.Fields(sanitize.PlainText(f.Content)), " ")
			items = append(items, thunderdome.PageItem{Text: mark + f.UserName + ": " + said})
		}
		for _, f := range review.Feedback {
			if f.ItemID != itemID || f.ParentID != "" {
				continue
			}
			write("", f)
			for _, reply := range review.Feedback {
				if reply.ParentID == f.ID {
					write("↳ ", reply)
				}
			}
		}

		return items
	}
	title := func(item *thunderdome.SprintReviewItem) string {
		return strings.TrimSpace(item.ItemKey + " " + item.Title)
	}

	skipped := make([]thunderdome.PageItem, 0)
	for _, item := range review.Items {
		feedback := feedbackOf(item.ID)
		if item.Status == thunderdome.SprintReviewItemSkipped && len(feedback) == 0 {
			skipped = append(skipped, thunderdome.PageItem{Text: title(item)})
			continue
		}
		heading := title(item)
		if item.PresenterName != "" {
			heading += " (" + labels.PresenterLabel + ": " + item.PresenterName + ")"
		}
		if item.Status == thunderdome.SprintReviewItemSkipped {
			heading += " (" + labels.SkippedLabel + ")"
		}
		// an item nobody said anything about is still one that was shown
		sections = append(sections, thunderdome.PageSection{Heading: heading, Items: feedback})
	}
	add(labels.SkippedLabel, skipped)
	add(labels.FeedbackLabel, feedbackOf(""))

	notes := make([]thunderdome.PageItem, 0)
	for _, line := range strings.Split(sanitize.PlainText(review.Notes), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			notes = append(notes, thunderdome.PageItem{Text: line})
		}
	}
	add(labels.NotesLabel, notes)

	actions := make([]thunderdome.PageItem, 0, len(review.Actions))
	for _, action := range review.Actions {
		done := action.Completed
		item := thunderdome.PageItem{Text: action.Content, Done: &done}
		for _, assignee := range action.Assignees {
			item.Assignees = append(item.Assignees, assignee.Name)
		}
		actions = append(actions, item)
	}
	add(labels.ActionItemsLabel, actions)

	attendees := make([]thunderdome.PageItem, 0, len(review.Users))
	names := make([]string, 0, len(review.Users))
	for _, user := range review.Users {
		names = append(names, user.Name)
	}
	slices.Sort(names)
	for _, name := range names {
		attendees = append(attendees, thunderdome.PageItem{Text: name})
	}
	add(labels.AttendeesLabel, attendees)

	return sections
}

// RegisterSprintReviewPageRoute adds the route of publishing a completed Sprint Review to another tool
func (s *Service) RegisterSprintReviewPageRoute(router *http.ServeMux, prefix string,
	connections func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle("POST "+prefix+"/api/sprint-reviews/{reviewId}/pages", connections(s.handlePublishSprintReviewPage()))
}

// RegisterSprintReviewRoutes adds the route of publishing a completed Sprint Review to its team's wiki
func (s *Service) RegisterSprintReviewRoutes(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/sprint-reviews/{reviewId}/wiki-page",
		s.Guard.UserOnly(s.handlePublishSprintReviewWikiPage()))
}
