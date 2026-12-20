package reviews

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type growthRatingRequestBody struct {
	// UserID is whose rating, the person asking when left out
	UserID       string `json:"userId" validate:"omitempty,uuid"`
	CompetencyID string `json:"competencyId" validate:"required,uuid"`
	// Level is 0 to take a rating back
	Level int `json:"level" validate:"min=0,max=10"`
} //	@name	http.growthRatingRequestBody

type growthActionRequestBody struct {
	UserID       string `json:"userId" validate:"omitempty,uuid"`
	Title        string `json:"title" validate:"required"`
	Note         string `json:"note"`
	CompetencyID string `json:"competencyId"`
	SkillID      string `json:"skillId"`
	DueDate      string `json:"dueDate"`
} //	@name	http.growthActionRequestBody

type growthDoneRequestBody struct {
	UserID string `json:"userId" validate:"omitempty,uuid"`
	Done   bool   `json:"done"`
} //	@name	http.growthDoneRequestBody

// registerGrowthRoutes adds the routes of ratings and growth plans. The data service decides who sees and changes each.
func (s *Service) registerGrowthRoutes(router *http.ServeMux, prefix string) {
	member := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h))
	}
	route := func(method string, path string, h http.HandlerFunc) {
		router.Handle(method+" "+prefix+"/api/organizations/{orgId}"+path, member(s.Guard.OrgUserOnly(h)))
	}

	router.Handle("GET "+prefix+"/api/growth-organizations", member(s.handleGetGrowthOrganizations()))
	route("GET", "/growth", s.handleGetGrowth())
	route("GET", "/growth-people", s.handleGetGrowthPeople())
	route("PUT", "/growth/ratings", s.handleRateGrowth())
	route("POST", "/growth/actions", s.handleAddGrowthAction())
	route("PUT", "/growth/actions/{actionId}", s.handleSetGrowthActionDone())
	route("DELETE", "/growth/actions/{actionId}", s.handleDeleteGrowthAction())
} //	@name	http.growthDoneRequestBody

// growthChange reads a change to someone's growth and answers with their profile once made
func (s *Service) growthChange(w http.ResponseWriter, r *http.Request, action string, body any,
	userID func() string, change func(ctx context.Context, actorID string, orgID string, userID string) error,
) {
	ids, ok := web.PathIDs(w, r, "orgId")
	if !ok {
		return
	}
	if body != nil {
		if !web.DecodeBody(w, r, body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
	}
	whose := userID()
	if whose == "" {
		whose = web.SessionUserID(r)
	} else if err := validate.Var(whose, "uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return
	}
	if change != nil {
		if err := change(r.Context(), web.SessionUserID(r), ids[0], whose); err != nil {
			s.failures().WorkItem(w, r, action, err)
			return
		}
	}
	profile, err := s.GrowthDataSvc.Profile(r.Context(), web.SessionUserID(r), ids[0], whose)
	if err != nil {
		s.failures().WorkItem(w, r, "get growth", err)
		return
	}

	web.Success(w, http.StatusOK, profile, nil)
}

// handleGetGrowthOrganizations lists where the person has a growth plan
//
//	@Summary		Get Growth Organizations
//	@Description	the organizations the person has a growth plan in
//	@Tags			growth
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.GrowthOrganization}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/growth-organizations [get]
func (s *Service) handleGetGrowthOrganizations() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, err := s.GrowthDataSvc.Organizations(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.failures().WorkItem(w, r, "list growth organizations", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetGrowthPeople lists whose growth the person can see
//
//	@Summary		Get Growth People
//	@Description	those besides the person whose ratings and growth plan they can see
//	@Tags			growth
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.GrowthPerson}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/growth-people [get]
func (s *Service) handleGetGrowthPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		found, err := s.GrowthDataSvc.People(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list growth people", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetGrowth gets someone's growth
//
//	@Summary		Get Growth
//	@Description	a person's competency ratings and growth plan: your own, or that of someone who reports to you or whose reviews your role lets you write
//	@Tags			growth
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			userId	query		string	false	"whose, the person asking when left out"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GrowthProfile}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/growth [get]
func (s *Service) handleGetGrowth() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.growthChange(w, r, "get growth", nil, func() string { return r.URL.Query().Get("userId") }, nil)
	}
}

// handleRateGrowth keeps a rating
//
//	@Summary		Rate Competency
//	@Description	rate yourself on a competency, or someone whose reviews your role lets you write
//	@Tags			growth
//	@Produce		json
//	@Param			orgId	path		string					true	"the organization ID"
//	@Param			rating	body		growthRatingRequestBody	true	"rating"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GrowthProfile}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/growth/ratings [put]
func (s *Service) handleRateGrowth() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body growthRatingRequestBody
		s.growthChange(w, r, "rate competency", &body, func() string { return body.UserID },
			func(ctx context.Context, actorID string, orgID string, userID string) error {
				return s.GrowthDataSvc.Rate(ctx, actorID, orgID, userID, body.CompetencyID, body.Level)
			})
	}
}

// handleAddGrowthAction adds to a plan
//
//	@Summary		Add Growth Action
//	@Description	put something on your growth plan, or that of someone whose reviews your role lets you write
//	@Tags			growth
//	@Produce		json
//	@Param			orgId	path		string					true	"the organization ID"
//	@Param			action	body		growthActionRequestBody	true	"action"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GrowthProfile}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/growth/actions [post]
func (s *Service) handleAddGrowthAction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body growthActionRequestBody
		s.growthChange(w, r, "add growth action", &body, func() string { return body.UserID },
			func(ctx context.Context, actorID string, orgID string, userID string) error {
				input := thunderdome.GrowthActionInput{Title: body.Title, Note: body.Note,
					CompetencyID: body.CompetencyID, SkillID: body.SkillID,
					DueDate: body.DueDate}
				if err := input.Normalize(); err != nil {
					return err
				}

				return s.GrowthDataSvc.AddAction(ctx, actorID, orgID, userID, input)
			})
	}
}

// handleSetGrowthActionDone ticks an action
//
//	@Summary		Set Growth Action Done
//	@Description	tick an action of a growth plan off, or open it again
//	@Tags			growth
//	@Produce		json
//	@Param			orgId		path		string					true	"the organization ID"
//	@Param			actionId	path		string					true	"the action ID"
//	@Param			done		body		growthDoneRequestBody	true	"done"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.GrowthProfile}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/growth/actions/{actionId} [put]
func (s *Service) handleSetGrowthActionDone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "actionId")
		if !ok {
			return
		}
		var body growthDoneRequestBody
		s.growthChange(w, r, "set growth action", &body, func() string { return body.UserID },
			func(ctx context.Context, actorID string, orgID string, userID string) error {
				return s.GrowthDataSvc.SetActionDone(ctx, actorID, orgID, userID, ids[0], body.Done)
			})
	}
}

// handleDeleteGrowthAction removes an action
//
//	@Summary		Delete Growth Action
//	@Description	remove an action from a growth plan, which the person or whoever added it can
//	@Tags			growth
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			actionId	path		string	true	"the action ID"
//	@Param			userId		query		string	false	"whose plan, the person asking when left out"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.GrowthProfile}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/growth/actions/{actionId} [delete]
func (s *Service) handleDeleteGrowthAction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "actionId")
		if !ok {
			return
		}
		s.growthChange(w, r, "delete growth action", nil, func() string { return r.URL.Query().Get("userId") },
			func(ctx context.Context, actorID string, orgID string, userID string) error {
				return s.GrowthDataSvc.DeleteAction(ctx, actorID, orgID, userID, ids[0])
			})
	}
}
