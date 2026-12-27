// Package sprintreviewapi holds the REST handlers of Sprint Reviews. The websocket service of a running one is in
// internal/http/sprintreview.
package sprintreviewapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// DataSvc is what the handlers need of the data service
type DataSvc interface {
	Create(ctx context.Context, ownerID string, in thunderdome.SprintReviewCreate) (*thunderdome.SprintReview, error)
	Get(ctx context.Context, reviewID string, userID string) (*thunderdome.SprintReview, error)
	Delete(ctx context.Context, reviewID string) error
	CanDelete(ctx context.Context, reviewID string, userID string) (bool, error)
	ActionRights(ctx context.Context, reviewID string, userID string) (facilitator bool, member bool, err error)
	CreateAction(ctx context.Context, reviewID string, feedbackID string, content string, dueDate string,
		assigneeIDs []string) error
	UpdateAction(ctx context.Context, reviewID string, actionID string, content string, completed bool,
		dueDate *string) error
	DeleteAction(ctx context.Context, reviewID string, actionID string) error
	AddActionAssignee(ctx context.Context, reviewID string, actionID string, userID string) error
	RemoveActionAssignee(ctx context.Context, reviewID string, actionID string, userID string) error
	ActiveStatus(ctx context.Context, reviewID string, userID string) error
	SprintProjectID(ctx context.Context, sprintID string) (string, error)
	ItemLinks(ctx context.Context, reviewID string, userID string) ([]*thunderdome.SprintReviewItemLink, error)
	Mentionable(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewMentionable, error)
	ListByUser(ctx context.Context, userID string, limit int, offset int) ([]*thunderdome.SprintReview, int, error)
	ListByTeam(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.SprintReview, int, error)
	ListByProject(ctx context.Context, projectID string, sprintID string, limit int, offset int) ([]*thunderdome.SprintReview, int, error)
}

// Live is the running reviews
type Live interface {
	// Refresh tells those in a review how it stands
	Refresh(ctx context.Context, reviewID string)
	APIEvent(ctx context.Context, reviewID string, userID string, eventType string, value string) (any, error)
	// Deleted tells those in a review that it is gone
	Deleted(reviewID string)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard        *access.Guard
	Logger       *otelzap.Logger
	RequireTeams bool
	Data         DataSvc
	Live         Live
}

// CreateRequestBody is a new Sprint Review
type CreateRequestBody struct {
	Name            string `json:"name" example:"Sprint 10 review" validate:"required,max=256"`
	JoinCode        string `json:"joinCode" example:"iammadmax"`
	FacilitatorCode string `json:"facilitatorCode" example:"likeaboss"`
	// SprintID is a sprint whose finished items are copied in
	SprintID    string                              `json:"sprintId" validate:"omitempty,uuid"`
	ProjectIDs  []string                            `json:"projectIds" validate:"dive,uuid"`
	Items       []thunderdome.SprintReviewItemInput `json:"items"`
	WorkItemIDs []string                            `json:"workItemIds" validate:"dive,uuid"`
} //	@name	http.sprintReviewCreateRequestBody

// AddItemsRequestBody is what is added to a Sprint Review
type AddItemsRequestBody struct {
	Items       []thunderdome.SprintReviewItemInput `json:"items"`
	WorkItemIDs []string                            `json:"workItemIds" validate:"dive,uuid"`
	// Sprint adds the items of the review's sprint finished since they were last copied
	Sprint bool `json:"sprint"`
} //	@name	http.sprintReviewAddItemsRequestBody

// fail answers an error of the data service or a live review
func (s *Service) fail(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrSprintReviewNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrSprintReviewNotAllowed), errors.Is(err, thunderdome.ErrViewerReadOnly),
		errors.Is(err, thunderdome.ErrMemberDisabled):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
	case errors.Is(err, thunderdome.ErrSprintReviewCompleted):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrSprintReviewInvalid), errors.Is(err, thunderdome.ErrSprintReviewItemInvalid),
		errors.Is(err, thunderdome.ErrSprintReviewTooManyItems),
		errors.Is(err, thunderdome.ErrSprintReviewSprintInvalid),
		errors.Is(err, thunderdome.ErrSprintReviewActionInvalid),
		errors.Is(err, thunderdome.ErrSprintReviewFeedbackInvalid),
		errors.Is(err, thunderdome.ErrRetroActionDueDateInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("sprint_review_id", r.PathValue("reviewId")))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// pathID is a path value that must be a UUID
func pathID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	id := r.PathValue(name)
	if err := validate.Var(id, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", false
	}

	return id, true
}

// readBody reads and validates a JSON request body
func readBody(w http.ResponseWriter, r *http.Request, body any) bool {
	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// handleCreate makes a Sprint Review
//
//	@Summary		Create Sprint Review
//	@Description	Create a Sprint Review the user facilitates, with the finished items of a sprint, picked work items or typed ones
//	@Tags			sprint-review
//	@Produce		json
//	@Param			userId			path	string								true	"the user ID"
//	@Param			orgId			path	string								false	"the organization ID"
//	@Param			departmentId	path	string								false	"the department ID"
//	@Param			teamId			path	string								false	"the team ID"
//	@Param			review			body	sprintreviewapi.CreateRequestBody	true	"new Sprint Review"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.SprintReview}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/sprint-reviews [post]
//	@Router			/teams/{teamId}/users/{userId}/sprint-reviews [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/users/{userId}/sprint-reviews [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/sprint-reviews [post]
func (s *Service) handleCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := pathID(w, r, "userId")
		if !ok {
			return
		}
		teamID := r.PathValue("teamId")
		if teamID == "" && s.RequireTeams {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "SPRINT_REVIEW_CREATION_REQUIRES_TEAM"))
			return
		}
		var body CreateRequestBody
		if !readBody(w, r, &body) {
			return
		}
		name, err := thunderdome.ParseSprintReviewName(body.Name)
		if err != nil {
			s.fail(w, r, "handleCreate", err)
			return
		}
		if teamID != "" && !access.IsTeamUserOrAnAdmin(r) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
			return
		}
		projectIDs := body.ProjectIDs
		// a review of a sprint is listed with its project, which only those who may add to it can have it be
		if body.SprintID != "" {
			projectID, err := s.Data.SprintProjectID(ctx, body.SprintID)
			if err != nil {
				s.fail(w, r, "handleCreate", err)
				return
			}
			projectIDs = append(projectIDs, projectID)
		}
		if !s.Guard.ConfirmProjectAccess(w, r, projectIDs) {
			return
		}

		review, err := s.Data.Create(ctx, userID, thunderdome.SprintReviewCreate{
			TeamID: teamID, Name: name, JoinCode: body.JoinCode, FacilitatorCode: body.FacilitatorCode,
			SprintID: body.SprintID, ProjectIDs: body.ProjectIDs,
			SprintReviewAddItems: thunderdome.SprintReviewAddItems{Items: body.Items, WorkItemIDs: body.WorkItemIDs},
		})
		if err != nil {
			s.fail(w, r, "handleCreate", err)
			return
		}

		web.Success(w, http.StatusOK, review, nil)
	}
}

// handleGet gets a Sprint Review with its items, feedback and attendees
//
//	@Summary		Get Sprint Review
//	@Description	Get a Sprint Review, which is its summary once completed
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string	true	"the Sprint Review ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.SprintReview}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId} [get]
func (s *Service) handleGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reviewID, ok := s.readable(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		review, err := s.Data.Get(ctx, reviewID, ctx.Value(web.ContextKeyUserID).(string))
		if err != nil {
			s.fail(w, r, "handleGet", err)
			return
		}

		web.Success(w, http.StatusOK, review, nil)
	}
}

// readable rejects those who may not open the review: the disabled, and those who haven't joined one with a join code
func (s *Service) readable(w http.ResponseWriter, r *http.Request) (string, bool) {
	ctx := r.Context()
	reviewID, ok := pathID(w, r, "reviewId")
	if !ok {
		return "", false
	}
	userID := ctx.Value(web.ContextKeyUserID).(string)
	if !s.Guard.ConfirmSessionReader(w, r, thunderdome.SessionTypeSprintReview, reviewID) {
		return "", false
	}
	review, err := s.Data.Get(ctx, reviewID, userID)
	if err != nil {
		s.fail(w, r, "readable", err)
		return "", false
	}
	if review.JoinCode != "" && ctx.Value(web.ContextKeyUserType).(string) != thunderdome.AdminUserType {
		status := s.Data.ActiveStatus(ctx, reviewID, userID)
		if status != nil && status.Error() != "DUPLICATE_SPRINT_REVIEW_USER" {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_SPRINT_REVIEW"))
			return "", false
		}
	}

	return reviewID, true
}

// handleItemLinks gets where the work items of a review's items are, for those who can open their projects
//
//	@Summary		Get Sprint Review Item Links
//	@Description	Get the work items of a Sprint Review's items that the user can open
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string	true	"the Sprint Review ID"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.SprintReviewItemLink}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/item-links [get]
func (s *Service) handleItemLinks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reviewID, ok := s.readable(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		links, err := s.Data.ItemLinks(ctx, reviewID, ctx.Value(web.ContextKeyUserID).(string))
		if err != nil {
			s.fail(w, r, "handleItemLinks", err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleMentionable gets who can be mentioned in a Sprint Review's feedback
//
//	@Summary		Get Sprint Review Mentionable People
//	@Description	Gets those who joined the review and, when it has no join code, its team members
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string	true	"the Sprint Review ID"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.SprintReviewMentionable}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/mentionable [get]
func (s *Service) handleMentionable() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reviewID, ok := s.readable(w, r)
		if !ok {
			return
		}
		people, err := s.Data.Mentionable(r.Context(), reviewID)
		if err != nil {
			s.fail(w, r, "handleMentionable", err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}

// handleDelete deletes a Sprint Review, for its facilitators and its team's admins
//
//	@Summary		Delete Sprint Review
//	@Description	Delete a Sprint Review
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string	true	"the Sprint Review ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId} [delete]
func (s *Service) handleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		reviewID, ok := pathID(w, r, "reviewId")
		if !ok {
			return
		}
		userID := ctx.Value(web.ContextKeyUserID).(string)
		if ctx.Value(web.ContextKeyUserType).(string) != thunderdome.AdminUserType {
			allowed, err := s.Data.CanDelete(ctx, reviewID, userID)
			if err == nil && !allowed {
				err = thunderdome.ErrSprintReviewNotAllowed
			}
			if err != nil {
				s.fail(w, r, "handleDelete", err)
				return
			}
		}
		if err := s.Data.Delete(ctx, reviewID); err != nil {
			s.fail(w, r, "handleDelete", err)
			return
		}
		s.Live.Deleted(reviewID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAddItems adds items to a running Sprint Review
//
//	@Summary		Add Sprint Review Items
//	@Description	Add typed items, work items or the sprint's newly finished items to a Sprint Review the user facilitates
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string								true	"the Sprint Review ID"
//	@Param			items		body	sprintreviewapi.AddItemsRequestBody	true	"items to add"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/items [post]
func (s *Service) handleAddItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		reviewID, ok := pathID(w, r, "reviewId")
		if !ok {
			return
		}
		var body AddItemsRequestBody
		if !readBody(w, r, &body) {
			return
		}
		value, _ := json.Marshal(body)
		if _, err := s.Live.APIEvent(ctx, reviewID, ctx.Value(web.ContextKeyUserID).(string), "item_add",
			string(value)); err != nil {
			s.fail(w, r, "handleAddItems", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// list answers a page of reviews
func (s *Service) list(w http.ResponseWriter, r *http.Request, action string,
	get func(limit int, offset int) ([]*thunderdome.SprintReview, int, error),
) {
	limit, offset := web.LimitOffset(r)
	reviews, count, err := get(limit, offset)
	if err != nil {
		s.fail(w, r, action, err)
		return
	}

	web.Success(w, http.StatusOK, reviews, &web.Pagination{Count: count, Offset: offset, Limit: limit})
}

// handleListByUser lists a user's Sprint Reviews
//
//	@Summary		Get User Sprint Reviews
//	@Description	List the Sprint Reviews the user joined and those of their teams
//	@Tags			sprint-review
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.SprintReview}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/sprint-reviews [get]
func (s *Service) handleListByUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := pathID(w, r, "userId")
		if !ok {
			return
		}
		s.list(w, r, "handleListByUser", func(limit int, offset int) ([]*thunderdome.SprintReview, int, error) {
			return s.Data.ListByUser(r.Context(), userID, limit, offset)
		})
	}
}

// handleListByTeam lists a team's Sprint Reviews
//
//	@Summary		Get Team Sprint Reviews
//	@Description	List a team's Sprint Reviews
//	@Tags			sprint-review
//	@Produce		json
//	@Param			orgId			path	string	false	"the organization ID"
//	@Param			departmentId	path	string	false	"the department ID"
//	@Param			teamId			path	string	true	"the team ID"
//	@Param			limit			query	int		false	"Max number of results to return"
//	@Param			offset			query	int		false	"Starting point to return rows from"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.SprintReview}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sprint-reviews [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sprint-reviews [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sprint-reviews [get]
func (s *Service) handleListByTeam() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		teamID, ok := pathID(w, r, "teamId")
		if !ok {
			return
		}
		s.list(w, r, "handleListByTeam", func(limit int, offset int) ([]*thunderdome.SprintReview, int, error) {
			return s.Data.ListByTeam(r.Context(), teamID, limit, offset)
		})
	}
}

// handleListByProject lists a project's Sprint Reviews
//
//	@Summary		Get Project Sprint Reviews
//	@Description	List a project's Sprint Reviews, or those of one of its sprints
//	@Tags			sprint-review
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			sprintId	query	string	false	"only those of this sprint"
//	@Param			limit		query	int		false	"Max number of results to return"
//	@Param			offset		query	int		false	"Starting point to return rows from"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.SprintReview}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprint-reviews [get]
func (s *Service) handleListByProject() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, ok := pathID(w, r, "projectId")
		if !ok {
			return
		}
		sprintID := r.URL.Query().Get("sprintId")
		if err := validate.Var(sprintID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		s.list(w, r, "handleListByProject", func(limit int, offset int) ([]*thunderdome.SprintReview, int, error) {
			return s.Data.ListByProject(r.Context(), projectID, sprintID, limit, offset)
		})
	}
}

// RegisterRoutes adds the Sprint Review routes. The projects' list is added when projectUser is given.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string,
	projectUser func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle("POST "+prefix+"/api/users/{userId}/sprint-reviews", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleCreate())))
	router.Handle("GET "+prefix+"/api/users/{userId}/sprint-reviews", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleListByUser())))
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		path := prefix + teamPath
		router.Handle("GET "+path+"/sprint-reviews", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleListByTeam())))
		router.Handle("POST "+path+"/users/{userId}/sprint-reviews", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handleCreate()))))
	}
	router.Handle("GET "+prefix+"/api/sprint-reviews/{reviewId}", s.Guard.UserOnly(s.handleGet()))
	router.Handle("DELETE "+prefix+"/api/sprint-reviews/{reviewId}", s.Guard.UserOnly(s.handleDelete()))
	router.Handle("POST "+prefix+"/api/sprint-reviews/{reviewId}/items", s.Guard.UserOnly(s.handleAddItems()))
	router.Handle("GET "+prefix+"/api/sprint-reviews/{reviewId}/item-links", s.Guard.UserOnly(s.handleItemLinks()))
	router.Handle("GET "+prefix+"/api/sprint-reviews/{reviewId}/mentionable", s.Guard.UserOnly(s.handleMentionable()))
	s.followUpRoutes(router, prefix)
	if projectUser != nil {
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprint-reviews", projectUser(s.handleListByProject()))
	}
}
