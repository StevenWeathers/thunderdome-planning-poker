package reviews

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/reviewstarter"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectReviewTypes are the kinds of review a project peer review runs
var projectReviewTypes = []string{thunderdome.ReviewTypeSelf, thunderdome.ReviewTypePeer}

type projectReviewRequestBody struct {
	Name string `json:"name"`
	// DueDate is the day, as YYYY-MM-DD, the reviews are due
	DueDate string `json:"dueDate"`
	// Anonymous keeps the names of peers from the person reviewed
	Anonymous bool `json:"anonymous"`
	// TemplateID is a saved project review template to copy the questions of, and Starter one that comes with the app.
	// One is given.
	TemplateID string `json:"templateId" validate:"required_without=Starter,excluded_with=Starter,omitempty,uuid"`
	Starter    string `json:"starter"`
	// Locale is the language a starter is taken in
	Locale string `json:"locale"`
} //	@name	http.projectReviewRequestBody

// projectReviewTemplates lists the saved templates for project reviews of whoever owns the project, none without a
// subscription
func (s *Service) projectReviewTemplates(ctx context.Context, projectID string) ([]*thunderdome.ReviewTemplate, error) {
	if ctx.Value(web.ContextKeyUserType) != thunderdome.AdminUserType {
		paid, err := s.Guard.ProjectIsPaid(ctx, projectID)
		if err != nil || !paid {
			return []*thunderdome.ReviewTemplate{}, err
		}
	}
	project, err := s.ProjectDataSvc.GetProjectByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	var kind thunderdome.ScopeFeatureKind
	var owner *string
	switch {
	case project.TeamID != nil:
		kind, owner = thunderdome.ScopeFeatureTeam, project.TeamID
	case project.DepartmentID != nil:
		kind, owner = thunderdome.ScopeFeatureDepartment, project.DepartmentID
	default:
		kind, owner = thunderdome.ScopeFeatureOrganization, project.OrganizationID
	}
	if owner == nil {
		return []*thunderdome.ReviewTemplate{}, nil
	}
	templates, err := s.ReviewTemplateDataSvc.ReviewTemplates(ctx, kind, *owner)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(templates, func(t *thunderdome.ReviewTemplate) bool {
		return !slices.Contains(t.ReviewTypes, thunderdome.ReviewTypeProject)
	}), nil
} //	@name	http.projectReviewRequestBody

// forProjectReview asks a project template's questions of both the reviews a project runs
func forProjectReview(content thunderdome.ReviewTemplateContent) thunderdome.ReviewTemplateContent {
	questions := make([]*thunderdome.ReviewQuestion, 0, len(content.Questions))
	for _, question := range content.Questions {
		if slices.Contains(question.ReviewTypes, thunderdome.ReviewTypeProject) {
			asked := *question
			asked.ReviewTypes = projectReviewTypes
			questions = append(questions, &asked)
		}
	}
	content.ReviewTypes, content.Questions = projectReviewTypes, questions

	return content
}

// handleGetProjectReviews get project reviews
//
//	@Summary		Get Project Reviews
//	@Description	lists the project's peer reviews. Project admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ReviewCycle}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/reviews [get]
func (s *Service) handleGetProjectReviews() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		found, err := s.ReviewCycleDataSvc.ProjectReviews(r.Context(), ids[0], web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetProjectReviews", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetProjectReviewTemplates get project review templates
//
//	@Summary		Get Project Review Templates
//	@Description	lists the saved templates a project review can start from, none without a subscription. Starters are listed at /review-starters. Project admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ReviewTemplate}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/review-templates [get]
func (s *Service) handleGetProjectReviewTemplates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		found, err := s.projectReviewTemplates(r.Context(), ids[0])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetProjectReviewTemplates", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetProjectReviewParticipants counts who a review would include
//
//	@Summary		Get Project Review Participants
//	@Description	counts those a peer review started now would include. Project admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=map[string]int}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/review-participants [get]
func (s *Service) handleGetProjectReviewParticipants() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		count, err := s.ReviewCycleDataSvc.ProjectReviewParticipants(r.Context(), ids[0])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetProjectReviewParticipants", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]int{"count": count}, nil)
	}
}

// handleCreateProjectReview create project review
//
//	@Summary		Create Project Review
//	@Description	starts a peer review in which everyone on the project reviews themselves and each other. Whether it is anonymous is fixed from the start. Project admins only.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			review		body		projectReviewRequestBody	true	"the review"
//	@Success		200			{object}	http.standardJsonResponse{data=map[string]string}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/reviews [post]
func (s *Service) handleCreateProjectReview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		body := projectReviewRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Name, body.DueDate, body.Starter = strings.TrimSpace(body.Name), strings.TrimSpace(body.DueDate),
			strings.TrimSpace(body.Starter)
		today := time.Now().UTC().Format(time.DateOnly)
		settings := thunderdome.ReviewCycleSettings{Name: body.Name, PeriodKind: thunderdome.ReviewPeriodCustom,
			StartDate: today, EndDate: today,
			DueDates: map[string]string{thunderdome.ReviewTypeSelf: body.DueDate, thunderdome.ReviewTypePeer: body.DueDate}}
		err := validate.Struct(body)
		if err == nil {
			err = settings.Normalize()
		}
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		var content thunderdome.ReviewTemplateContent
		version := 0
		if body.TemplateID == "" {
			content, ok = reviewstarter.Content(body.Starter, body.Locale, projectReviewTypes)
			// gives its questions their IDs
			ok = ok && content.Normalize() == nil
		} else {
			templates, err := s.projectReviewTemplates(r.Context(), ids[0])
			if err != nil {
				s.reviewCycleFailure(w, r, "handleCreateProjectReview", err)
				return
			}
			i := slices.IndexFunc(templates, func(t *thunderdome.ReviewTemplate) bool { return t.ID == body.TemplateID })
			if i < 0 {
				s.reviewCycleFailure(w, r, "handleCreateProjectReview", thunderdome.ErrReviewTemplateNotFound)
				return
			}
			content, version = forProjectReview(templates[i].ReviewTemplateContent), templates[i].Version
		}
		if !ok || !asksEveryType(content, projectReviewTypes) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrReviewCycleInvalid.Error()))
			return
		}

		id, err := s.ReviewCycleDataSvc.ProjectReviewCreate(r.Context(), ids[0], web.SessionUserID(r), settings,
			body.Anonymous, content, body.TemplateID, version)
		if err != nil {
			s.reviewCycleFailure(w, r, "handleCreateProjectReview", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handleGetProjectReview get project review
//
//	@Summary		Get Project Review
//	@Description	gets a project's peer review with who reviews whom and how far along they are, never what was written. Project admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			cycleId		path		string	true	"the review ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ReviewCycleDetail}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/reviews/{cycleId} [get]
func (s *Service) handleGetProjectReview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "cycleId")
		if !ok {
			return
		}

		found, err := s.ReviewCycleDataSvc.ProjectReview(r.Context(), ids[0], ids[1], web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetProjectReview", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleAddProjectReviewPairings add project review pairings
//
//	@Summary		Add Project Review Pairings
//	@Description	puts back pairings among those on the project, until the review is released. Project admins only.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			cycleId		path		string						true	"the review ID"
//	@Param			pairings	body		reviewPairingsRequestBody	true	"who reviews whom"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/reviews/{cycleId}/pairings [post]
func (s *Service) handleAddProjectReviewPairings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "cycleId")
		if !ok {
			return
		}
		body := reviewPairingsRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.ReviewCycleDataSvc.ProjectReviewAddPairings(r.Context(), ids[0], ids[1], web.SessionUserID(r),
			body.Pairings); err != nil {
			s.reviewCycleFailure(w, r, "handleAddProjectReviewPairings", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// registerProjectReviewRoutes serves a project's peer reviews to its admins, archived projects included, as a review
// often follows the work
func (s *Service) registerProjectReviewRoutes(router *http.ServeMux, prefix string) {
	const kind = thunderdome.ReviewScopeProject
	for route, h := range map[string]http.HandlerFunc{
		"GET /review-participants":                             s.handleGetProjectReviewParticipants(),
		"GET /review-templates":                                s.handleGetProjectReviewTemplates(),
		"GET /reviews":                                         s.handleGetProjectReviews(),
		"POST /reviews":                                        s.handleCreateProjectReview(),
		"GET /reviews/{cycleId}":                               s.handleGetProjectReview(),
		"DELETE /reviews/{cycleId}":                            s.handleDeleteReviewCycle(kind),
		"POST /reviews/{cycleId}/pairings":                     s.handleAddProjectReviewPairings(),
		"DELETE /reviews/{cycleId}/pairings/{pairingId}":       s.handleRemoveReviewPairing(kind),
		"PUT /reviews/{cycleId}/pairings/{pairingId}/reopened": s.handleReopenReview(kind),
		"POST /reviews/{cycleId}/release":                      s.handleReleaseReviewCycle(kind),
		"PUT /reviews/{cycleId}/closed":                        s.handleSetReviewCycleClosed(kind),
		"DELETE /reviews/{cycleId}/closed":                     s.handleSetReviewCycleClosed(kind),
	} {
		method, path, _ := strings.Cut(route, " ")
		router.Handle(method+" "+prefix+"/api/projects/{projectId}"+path,
			s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.Guard.ProjectAdminOnlyAnyState(h))))
	}
}
