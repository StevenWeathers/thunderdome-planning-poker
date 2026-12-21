package feedbackapi

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The feedback portal of a project has two sides: the admins of the project set it up and moderate it, and anyone with
// its address uses it without signing in.

// feedbackVoterIDPattern is what the ID a browser makes for itself looks like
var feedbackVoterIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

type feedbackMergeRequestBody struct {
	IntoID string `json:"intoId" validate:"required,uuid"`
} //	@name	http.feedbackMergeRequestBody

type feedbackUnsubscribeRequestBody struct {
	Token string `json:"token" validate:"required,max=64"`
} //	@name	http.feedbackUnsubscribeRequestBody

// feedbackPortalProject finds the project of the portal at the address in the route. A portal that is off, or whose
// project isn't subscribed, isn't there. It writes the failure response.
func (s *Service) feedbackPortalProject(w http.ResponseWriter, r *http.Request) (string, bool) {
	slug := strings.ToLower(r.PathValue("slug"))
	if slug == "" || len(slug) > thunderdome.FeedbackSlugMaxLength {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrFeedbackPortalNotFound.Error()))
		return "", false
	}

	projectID, err := s.FeedbackDataSvc.FeedbackPortalProject(r.Context(), slug)
	if err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "find feedback portal", err)
		return "", false
	}
	paid, err := s.Guard.ProjectIsPaid(r.Context(), projectID)
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "check project subscription", err, zap.String("project_id", projectID))
		return "", false
	}
	if !paid {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrFeedbackPortalNotFound.Error()))
		return "", false
	}

	return projectID, true
}

// feedbackAllowed counts a public request against a limiter, by client address. It writes the failure response.
func (s *Service) feedbackAllowed(w http.ResponseWriter, r *http.Request, limiter *ratelimit.Limiter) bool {
	if limiter == nil || limiter.Allow(ratelimit.ClientAddr(r, s.Config.TrustedProxies), time.Now()) {
		return true
	}
	web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, thunderdome.ErrFeedbackRateLimited.Error()))

	return false
}

// feedbackVoter works out who is sending, from the session they may have and what they gave. A signed in person is
// known by their account and any other by the ID their browser made. An address is only for being told of changes, so
// giving another doesn't make another voter.
func (s *Service) feedbackVoter(w http.ResponseWriter, r *http.Request, voterID string, email string,
) (thunderdome.FeedbackVoter, bool) {
	voter := thunderdome.FeedbackVoter{}
	if err := thunderdome.NormalizeFeedbackEmail(&email); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return voter, false
	}
	voter.Email = email

	// signing in is optional, so a session that isn't valid is the same as none
	if sessionID, err := s.Cookie.ValidateSessionCookie(w, r); err == nil && sessionID != "" {
		if user, err := s.AuthDataSvc.GetSessionUserByID(r.Context(), sessionID); err == nil && user != nil &&
			user.Type == thunderdome.RegisteredUserType {
			voter.UserID = user.ID
			voter.Name = user.Name
			voter.Key = "u:" + user.ID
			if user.Verified && user.Email != "" {
				voter.Email = user.Email
			}

			return voter, true
		}
	}

	if voterID != "" {
		if !feedbackVoterIDPattern.MatchString(voterID) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrFeedbackPostInvalid.Error()))
			return voter, false
		}
		voter.Key = "a:" + voterID
	}

	return voter, true
}

// feedbackRequireAccount refuses a voter without an account when the instance or the portal asks for one, which is
// decided by the session and not by anything the client sends. It writes the failure response.
func (s *Service) feedbackRequireAccount(w http.ResponseWriter, r *http.Request, projectID string,
	voter thunderdome.FeedbackVoter,
) bool {
	if voter.UserID != "" {
		return true
	}
	required := s.Config.FeedbackRequireLogin
	if !required {
		var err error
		if required, err = s.FeedbackDataSvc.FeedbackPortalRequiresLogin(r.Context(), projectID); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "check feedback portal login", err)
			return false
		}
	}
	if required {
		web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrFeedbackLoginRequired.Error()))
		return false
	}

	return true
}

// handleGetFeedbackPortalSettings gets how a project's feedback portal is set up
//
//	@Summary		Get Project Feedback Portal Settings
//	@Description	gets whether the project's public feedback portal is on, its address, text and categories. Project admins only.
//	@Tags			feedback
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackPortal}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/portal [get]
func (s *Service) handleGetFeedbackPortalSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		portal, err := s.FeedbackDataSvc.GetFeedbackPortal(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get feedback portal", err)
			return
		}

		portal.RequireLoginLocked = s.Config.FeedbackRequireLogin
		web.Success(w, http.StatusOK, portal, nil)
	}
}

// handleSaveFeedbackPortal sets up a project's feedback portal
//
//	@Summary		Save Project Feedback Portal
//	@Description	turns the project's public feedback portal on or off and sets its address, text and whether new posts
//	@Description	wait for approval. It is off until turned on, and the project must be subscribed when subscriptions are
//	@Description	on. A portal an admin locked can't be turned on, which is refused with 403 PUBLIC_LINK_LOCKED. Project
//	@Description	admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			portal		body		thunderdome.FeedbackPortalInput	true	"the portal"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackPortal}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/portal [put]
func (s *Service) handleSaveFeedbackPortal() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var input thunderdome.FeedbackPortalInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save feedback portal", err)
			return
		}
		if input.Enabled && !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		portal, err := s.FeedbackDataSvc.SaveFeedbackPortal(r.Context(), ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save feedback portal", err)
			return
		}

		portal.RequireLoginLocked = s.Config.FeedbackRequireLogin
		web.Success(w, http.StatusOK, portal, nil)
	}
}

// handleFeedbackCategoryCreate adds a category to the portal
//
//	@Summary		Create Feedback Category
//	@Description	adds a category people sort their posts into. A portal has at most 20. Project admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			category	body		thunderdome.FeedbackCategoryInput	true	"the category"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackCategory}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/categories [post]
func (s *Service) handleFeedbackCategoryCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var input thunderdome.FeedbackCategoryInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create feedback category", err)
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		category, err := s.FeedbackDataSvc.CreateFeedbackCategory(r.Context(), ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create feedback category", err)
			return
		}

		web.Success(w, http.StatusOK, category, nil)
	}
}

// handleFeedbackCategoryUpdate renames a category
//
//	@Summary		Update Feedback Category
//	@Description	renames a category of the portal. Project admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			categoryId	path		string								true	"the category ID"
//	@Param			category	body		thunderdome.FeedbackCategoryInput	true	"the category"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackCategory}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/categories/{categoryId} [put]
func (s *Service) handleFeedbackCategoryUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "categoryId")
		if !ok {
			return
		}
		var input thunderdome.FeedbackCategoryInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update feedback category", err)
			return
		}

		category, err := s.FeedbackDataSvc.UpdateFeedbackCategory(r.Context(), ids[0], ids[1], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update feedback category", err)
			return
		}

		web.Success(w, http.StatusOK, category, nil)
	}
}

// handleFeedbackCategoryDelete removes a category
//
//	@Summary		Delete Feedback Category
//	@Description	removes a category of the portal, leaving its posts without one. Project admins only.
//	@Tags			feedback
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			categoryId	path		string	true	"the category ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/categories/{categoryId} [delete]
func (s *Service) handleFeedbackCategoryDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "categoryId")
		if !ok {
			return
		}

		if err := s.FeedbackDataSvc.DeleteFeedbackCategory(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete feedback category", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetFeedbackPosts lists the posts of a project's portal for its admins
//
//	@Summary		List Feedback Posts
//	@Description	lists the posts of the project's portal, those waiting for approval first and then the most voted. Merged
//	@Description	posts are left out. Project admins only.
//	@Tags			feedback
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			state		query		string	false	"pending, open, closed or merged"
//	@Param			search		query		string	false	"text in the title or body"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.FeedbackPost}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/posts [get]
func (s *Service) handleGetFeedbackPosts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		filter := thunderdome.FeedbackPostFilter{
			State:  r.URL.Query().Get("state"),
			Search: strings.TrimSpace(r.URL.Query().Get("search")),
		}
		switch filter.State {
		case "", thunderdome.FeedbackStatePending, thunderdome.FeedbackStateOpen, thunderdome.FeedbackStateClosed,
			thunderdome.FeedbackStateMerged:
		default:
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrFeedbackPostInvalid.Error()))
			return
		}
		if len(filter.Search) > thunderdome.FeedbackSearchMaxLength {
			filter.Search = filter.Search[:thunderdome.FeedbackSearchMaxLength]
		}

		posts, err := s.FeedbackDataSvc.ListFeedbackPosts(r.Context(), ids[0], filter)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list feedback posts", err)
			return
		}

		web.Success(w, http.StatusOK, posts, nil)
	}
}

// handleFeedbackPostUpdate edits a post
//
//	@Summary		Update Feedback Post
//	@Description	edits a post of the portal, approves it, closes it or sets its status. Only what is sent changes. A
//	@Description	post tied to work has the status of that work. Those who follow the post are emailed when its status
//	@Description	changes. Project admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			postId		path		string							true	"the post ID"
//	@Param			post		body		thunderdome.FeedbackPostPatch	true	"what to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackPost}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/posts/{postId} [put]
func (s *Service) handleFeedbackPostUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "postId")
		if !ok {
			return
		}
		var patch thunderdome.FeedbackPostPatch
		if !web.DecodeBody(w, r, &patch) {
			return
		}
		if err := patch.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update feedback post", err)
			return
		}

		post, err := s.FeedbackDataSvc.UpdateFeedbackPost(r.Context(), ids[0], ids[1], patch)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, post, nil)
	}
}

// handleFeedbackPostLink ties a post to work
//
//	@Summary		Link Feedback Post
//	@Description	ties a post to a work item or a release of the project, so that its status follows the work, or to
//	@Description	neither to untie it. Project admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			postId		path		string							true	"the post ID"
//	@Param			link		body		thunderdome.FeedbackLinkInput	true	"the work item or release"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackPost}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/posts/{postId}/link [put]
func (s *Service) handleFeedbackPostLink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "postId")
		if !ok {
			return
		}
		var input thunderdome.FeedbackLinkInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := validate.Struct(input); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		post, err := s.FeedbackDataSvc.LinkFeedbackPost(r.Context(), ids[0], ids[1], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "link feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, post, nil)
	}
}

// feedbackWorkItemResponse is the work item made for a post, and the post tied to it
type feedbackWorkItemResponse struct {
	Item *thunderdome.Item         `json:"item"`
	Post *thunderdome.FeedbackPost `json:"post"`
} //	@name	http.feedbackWorkItemResponse

// handleFeedbackPostWorkItem creates a work item for a post
//
//	@Summary		Create Work Item From Feedback Post
//	@Description	creates a work item in the project and ties the post to it in one step, so that a failure leaves
//	@Description	neither done. Takes the same body as creating an item. The post then takes the status of the item.
//	@Description	A post that is already tied to work is refused. Project admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			postId		path		string						true	"the post ID"
//	@Param			item		body		workitems.ItemRequestBody	true	"the new item"
//	@Success		200			{object}	http.standardJsonResponse{data=feedbackWorkItemResponse}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/posts/{postId}/work-item [post]
func (s *Service) handleFeedbackPostWorkItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "postId")
		if !ok {
			return
		}
		input, ok := s.WorkItems().ItemInput(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		itemID, err := s.WorkItemDataSvc.CreateItemForFeedbackPost(ctx, ids[0], ids[1], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create item for feedback post", err)
			return
		}
		item, err := s.WorkItemDataSvc.GetItem(ctx, ids[0], itemID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get item for feedback post", err)
			return
		}
		if err := s.FeedbackDataSvc.SyncFeedbackStatuses(ctx); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "sync feedback statuses", err)
			return
		}
		post, err := s.FeedbackDataSvc.GetFeedbackPost(ctx, ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, feedbackWorkItemResponse{Item: item, Post: post}, nil)
	}
}

// handleFeedbackPostMerge folds a post into another
//
//	@Summary		Merge Feedback Posts
//	@Description	folds a post into another that asks for the same. The other takes its votes and followers, and the
//	@Description	merged post is no longer shown. Project admins only.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			postId		path		string						true	"the post to fold in"
//	@Param			merge		body		feedbackMergeRequestBody	true	"the post to merge into"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackPost}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/posts/{postId}/merge [post]
func (s *Service) handleFeedbackPostMerge() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "postId")
		if !ok {
			return
		}
		var body feedbackMergeRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		post, err := s.FeedbackDataSvc.MergeFeedbackPost(r.Context(), ids[0], ids[1], body.IntoID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "merge feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, post, nil)
	}
}

// handleFeedbackPostDelete removes a post
//
//	@Summary		Delete Feedback Post
//	@Description	removes a post of the portal, with its votes and followers. Project admins only.
//	@Tags			feedback
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			postId		path		string	true	"the post ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/feedback/posts/{postId} [delete]
func (s *Service) handleFeedbackPostDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "postId")
		if !ok {
			return
		}

		if err := s.FeedbackDataSvc.DeleteFeedbackPost(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetItemFeedback counts what the portal's posts linked to a work item got
//
//	@Summary		Get Work Item Feedback
//	@Description	counts the posts of the project's feedback portal that are tied to the work item, their votes and the
//	@Description	people who asked for it. Nothing of the posts themselves is given.
//	@Tags			feedback
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackItemSummary}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/feedback [get]
func (s *Service) handleGetItemFeedback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		summary, err := s.FeedbackDataSvc.GetItemFeedbackSummary(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get item feedback", err)
			return
		}

		web.Success(w, http.StatusOK, summary, nil)
	}
}

// handleGetPublicFeedbackPortal gets a feedback portal for anyone who has its address
//
//	@Summary		Get Public Feedback Portal
//	@Description	gets the title, text and categories of a project's public feedback portal. Nothing of the project is
//	@Description	given beyond its name.
//	@Tags			feedback
//	@Produce		json
//	@Param			slug	path		string	true	"the portal's address"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.FeedbackPublicPortal}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug} [get]
func (s *Service) handleGetPublicFeedbackPortal() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.ReadLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}

		portal, err := s.FeedbackDataSvc.GetPublicFeedbackPortal(r.Context(), projectID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get public feedback portal", err)
			return
		}

		if s.Config.FeedbackGuard.Token {
			portal.FormToken = s.Config.FeedbackGuard.IssueToken(projectID, time.Now())
			portal.FormMinSeconds = s.Config.FeedbackGuard.MinSeconds
		}
		portal.RequireLogin = portal.RequireLogin || s.Config.FeedbackRequireLogin

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, portal, nil)
	}
}

// handleGetPublicFeedbackPosts lists the posts of a feedback portal for anyone who has its address
//
//	@Summary		List Public Feedback Posts
//	@Description	lists the posts of a public feedback portal that were approved, with their votes and status. Posts
//	@Description	waiting for approval and merged ones are left out, and so are the addresses of those who posted.
//	@Tags			feedback
//	@Produce		json
//	@Param			slug		path		string	true	"the portal's address"
//	@Param			sort		query		string	false	"votes (the default) or recent"
//	@Param			search		query		string	false	"text in the title or body"
//	@Param			categoryId	query		string	false	"only this category"
//	@Param			status		query		string	false	"only this status"
//	@Param			limit		query		int		false	"how many, at most 50"
//	@Param			offset		query		int		false	"how many to skip"
//	@Param			voterId		query		string	false	"the ID the browser made for itself, to mark what it voted for"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackPublicPage}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		429			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug}/posts [get]
func (s *Service) handleGetPublicFeedbackPosts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.ReadLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}

		q := r.URL.Query()
		query := thunderdome.FeedbackPublicQuery{
			Sort: q.Get("sort"), Search: q.Get("search"), CategoryID: q.Get("categoryId"), Status: q.Get("status"),
		}
		query.Limit, _ = strconv.Atoi(q.Get("limit"))
		query.Offset, _ = strconv.Atoi(q.Get("offset"))
		if query.CategoryID != "" {
			if err := validate.Var(query.CategoryID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		voter, ok := s.feedbackVoter(w, r, q.Get("voterId"), "")
		if !ok {
			return
		}
		query.VoterKey = voter.Key

		page, err := s.FeedbackDataSvc.ListPublicFeedbackPosts(r.Context(), projectID, query)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list public feedback posts", err)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, page, nil)
	}
}

// handlePublicFeedbackPostCreate takes a post from anyone who has the portal's address
//
//	@Summary		Create Public Feedback Post
//	@Description	adds a post to a public feedback portal, which waits for approval when the portal asks for it. The one
//	@Description	who posts votes for it, and is emailed when it changes status when they gave an address, which is never
//	@Description	shown. The number of posts one client may send is limited. When the instance or the portal requires sign in,
//	@Description	a request without a session is refused with 401.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			slug	path		string							true	"the portal's address"
//	@Param			post	body		thunderdome.FeedbackPostInput	true	"the post"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.FeedbackSubmission}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		401		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug}/posts [post]
func (s *Service) handlePublicFeedbackPostCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.PostLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}
		var input thunderdome.FeedbackPostInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		guard := s.Config.FeedbackGuard
		// a program fills in every field it finds. It is told the post was taken, and nothing is kept.
		if guard.Honeypot && input.Website != "" {
			s.feedbackTurnedAway(w, r, projectID, thunderdome.FeedbackBlockHoneypot, nil)
			web.Success(w, http.StatusOK, &thunderdome.FeedbackSubmission{Pending: true}, nil)
			return
		}
		// who is sending comes first, so a visitor who must sign in is told so rather than about the token
		voter, ok := s.feedbackVoter(w, r, input.VoterID, input.AuthorEmail)
		if !ok {
			return
		}
		if !s.feedbackRequireAccount(w, r, projectID, voter) {
			return
		}
		if guard.Token {
			if err := guard.checkToken(input.Token, projectID, time.Now(), true); err != nil {
				reason := thunderdome.FeedbackBlockToken
				if errors.Is(err, thunderdome.ErrFeedbackTooFast) {
					reason = thunderdome.FeedbackBlockTooFast
				}
				s.feedbackTurnedAway(w, r, projectID, reason, err)
				return
			}
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create public feedback post", err)
			return
		}
		if input.CategoryID != "" {
			if err := validate.Var(input.CategoryID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		texts := []string{input.Title, input.Body, input.AuthorName}
		if reason := guard.checkContent(texts...); reason != "" {
			s.feedbackTurnedAway(w, r, projectID, reason, nil)
			if guard.ContentAction != FeedbackContentHold {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrFeedbackContentRejected.Error()))
				return
			}
			input.Hold = true
		}
		if s.Duplicates.repeated(ratelimit.ClientAddr(r, s.Config.TrustedProxies), projectID, texts, time.Now()) {
			s.feedbackTurnedAway(w, r, projectID, thunderdome.FeedbackBlockDuplicate, thunderdome.ErrFeedbackDuplicate)
			return
		}

		submission, err := s.FeedbackDataSvc.CreateFeedbackPost(r.Context(), projectID, input, voter)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create public feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, submission, nil)
	}
}

// handlePublicFeedbackVote counts or takes back a vote on a post
//
//	@Summary		Vote For Public Feedback Post
//	@Description	counts a vote for a post of a public feedback portal, once per voter, which is a signed in user or the
//	@Description	browser. An address is for being emailed when the post changes status, and is never shown. A closed post
//	@Description	takes no more votes. When the instance or the portal requires sign in, a request without a session is
//	@Description	refused with 401.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			slug	path		string							true	"the portal's address"
//	@Param			postId	path		string							true	"the post ID"
//	@Param			vote	body		thunderdome.FeedbackVoteInput	true	"who votes"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.FeedbackPublicPost}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		401		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug}/posts/{postId}/vote [put]
//	@Router			/shared/feedback/{slug}/posts/{postId}/vote [delete]
func (s *Service) handlePublicFeedbackVote(add bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.VoteLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "postId")
		if !ok {
			return
		}
		var input thunderdome.FeedbackVoteInput
		if r.ContentLength != 0 && !web.DecodeBody(w, r, &input) {
			return
		}
		guard := s.Config.FeedbackGuard
		if guard.Honeypot && input.Website != "" {
			s.feedbackTurnedAway(w, r, projectID, thunderdome.FeedbackBlockHoneypot, nil)
			web.Success(w, http.StatusOK, nil, nil)
			return
		}
		voter, ok := s.feedbackVoter(w, r, input.VoterID, input.Email)
		if !ok {
			return
		}
		if !s.feedbackRequireAccount(w, r, projectID, voter) {
			return
		}
		if guard.Token {
			if err := guard.checkToken(input.Token, projectID, time.Now(), false); err != nil {
				s.feedbackTurnedAway(w, r, projectID, thunderdome.FeedbackBlockToken, err)
				return
			}
		}
		if voter.Key == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrFeedbackPostInvalid.Error()))
			return
		}
		if !s.VoterLimiter.Allow(voter.Key, time.Now()) {
			s.feedbackTurnedAway(w, r, projectID, thunderdome.FeedbackBlockVoter, thunderdome.ErrFeedbackRateLimited)
			return
		}

		var post *thunderdome.FeedbackPublicPost
		var err error
		if add {
			post, err = s.FeedbackDataSvc.VoteFeedbackPost(r.Context(), projectID, ids[0], voter)
		} else {
			post, err = s.FeedbackDataSvc.RemoveFeedbackVote(r.Context(), projectID, ids[0], voter.Key)
		}
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "vote for public feedback post", err)
			return
		}

		web.Success(w, http.StatusOK, post, nil)
	}
}

// handleFeedbackUnsubscribe stops the emails an unsubscribe link is for
//
//	@Summary		Unsubscribe From Feedback Emails
//	@Description	stops the emails about the status of posts of a feedback portal to the address the unsubscribe link in
//	@Description	one of them was sent to. Anyone who has the link may use it.
//	@Tags			feedback
//	@Accept			json
//	@Produce		json
//	@Param			unsubscribe	body		feedbackUnsubscribeRequestBody	true	"the token of the link"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		429			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback-unsubscribe [post]
func (s *Service) handleFeedbackUnsubscribe() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.VoteLimiter) {
			return
		}
		var body feedbackUnsubscribeRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.FeedbackDataSvc.UnsubscribeFeedback(r.Context(), body.Token); err != nil {
			if errors.Is(err, thunderdome.ErrFeedbackUnsubscribeNotFound) {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "unsubscribe from feedback", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
