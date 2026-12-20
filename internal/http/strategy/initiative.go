package strategy

import (
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The initiative handlers serve every owner of initiatives: a team, a department or an organization. Each is made with
// the name of the path value holding the owner's ID.

type initiativeRequestBody struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	// OwnerID is the person accountable, empty for nobody
	OwnerID   string `json:"ownerId" validate:"omitempty,uuid"`
	StartDate string `json:"startDate" validate:"required"`
	EndDate   string `json:"endDate" validate:"required"`
	// Status is planned when empty
	Status string `json:"status" validate:"omitempty,oneof=planned on_track at_risk off_track done"`
} //	@name	http.initiativeRequestBody

type initiativeItemRequestBody struct {
	// ID is the epic or work item to group
	ID string `json:"id" validate:"required,uuid"`
	// TeamID is the team whose column of the planning board it is placed in, empty for none
	TeamID string `json:"teamId" validate:"omitempty,uuid"`
} //	@name	http.initiativeItemRequestBody

type initiativePlacementRequestBody struct {
	// TeamID is the team whose column of the planning board to place in, empty to take out of the columns
	TeamID string `json:"teamId" validate:"omitempty,uuid"`
} //	@name	http.initiativePlacementRequestBody

// handleGetProjectItemInitiatives gets the initiatives that group a work item
//
//	@Summary		Get Project Item Initiatives
//	@Description	get the initiatives that group a work item or its epic, those the person can open
//	@Tags			initiative
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Initiative}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/initiatives [get]
func (s *Service) handleGetProjectItemInitiatives() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		initiatives, err := s.InitiativeDataSvc.ListItemInitiatives(r.Context(), ids[0], ids[1], access.ItemViewer(r))
		if err != nil {
			s.initiativeFailure(w, r, "list item initiatives", err)
			return
		}

		web.Success(w, http.StatusOK, initiatives, nil)
	}
}

// initiativeScope reads the owner of the initiatives from the route
func (s *Service) initiativeScope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.InitiativeScope, bool) {
	return s.objectiveScope(w, r, pathName)
}

// initiativeFailure writes the response matching an initiative data service error, logging unexpected ones
func (s *Service) initiativeFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	s.failures().WorkItem(w, r, action, err)
}

// initiativeInput reads and validates the initiative in the request body
func (s *Service) initiativeInput(w http.ResponseWriter, r *http.Request) (thunderdome.InitiativeInput, bool) {
	var input thunderdome.InitiativeInput
	var body initiativeRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.InitiativeInput{
		Title:       body.Title,
		Description: body.Description,
		OwnerID:     body.OwnerID,
		StartDate:   body.StartDate,
		EndDate:     body.EndDate,
		Status:      body.Status,
	}
	if err := input.Normalize(); err != nil {
		s.initiativeFailure(w, r, "validate initiative", err)
		return input, false
	}

	return input, true
}

// handleGetInitiatives gets the initiatives of a team, department or organization
//
//	@Summary		Get Initiatives
//	@Description	get the initiatives of a team, department or organization and of the teams and departments in it that
//	@Description	the person can open, with how far along each is and the teams it is placed in on the planning board.
//	@Description	Ordered by start date, which is what the cross project roadmap by initiative is drawn from.
//	@Tags			initiative
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's initiatives"
//	@Param			departmentId	path		string	false	"the department ID, for a department's initiatives"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's initiatives"
//	@Param			periodFrom		query		string	false	"only initiatives that end on or after the day, YYYY-MM-DD"
//	@Param			periodTo		query		string	false	"only initiatives that start on or before the day, YYYY-MM-DD"
//	@Param			ownerId			query		string	false	"only the initiatives of the person"
//	@Param			status			query		string	false	"only the initiatives with the status: planned, on_track, at_risk, off_track or done"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Initiative}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives [get]
//	@Router			/organizations/{orgId}/initiatives [get]
func (s *Service) handleGetInitiatives(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		query := r.URL.Query()
		filter := thunderdome.InitiativeFilter{
			PeriodFrom: query.Get("periodFrom"),
			PeriodTo:   query.Get("periodTo"),
			OwnerID:    query.Get("ownerId"),
			Status:     query.Get("status"),
		}
		if filter.OwnerID != "" {
			if err := validate.Var(filter.OwnerID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		if err := filter.Normalize(); err != nil {
			s.initiativeFailure(w, r, "validate initiative filter", err)
			return
		}

		initiatives, err := s.InitiativeDataSvc.ListInitiatives(r.Context(), scope, access.ItemViewer(r), filter)
		if err != nil {
			s.initiativeFailure(w, r, "list initiatives", err)
			return
		}

		web.Success(w, http.StatusOK, initiatives, nil)
	}
}

// handleGetInitiativePlan gets the planning board of a period
//
//	@Summary		Get Initiative Plan
//	@Description	get the planning board of a quarter or custom period: a column for each team of the owner that the
//	@Description	person can open, with the initiatives and points placed in it and the capacity its sprints of the
//	@Description	period give, taking their allocation, focus, working days, time off and holidays from it and counting
//	@Description	the days of a sprint that fall in the period. The initiatives placed in no column are listed apart. The
//	@Description	current quarter when no period is given.
//	@Tags			initiative
//	@Produce		json
//	@Param			periodFrom	query		string	false	"the first day of the period, YYYY-MM-DD"
//	@Param			periodTo	query		string	false	"the last day of the period, YYYY-MM-DD"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.InitiativePlan}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiative-plan [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiative-plan [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiative-plan [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiative-plan [get]
//	@Router			/organizations/{orgId}/initiative-plan [get]
func (s *Service) handleGetInitiativePlan(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		query := r.URL.Query()
		from, to := query.Get("periodFrom"), query.Get("periodTo")
		if from == "" && to == "" {
			now := time.Now().UTC()
			start := time.Date(now.Year(), now.Month()-(now.Month()-1)%3, 1, 0, 0, 0, 0, time.UTC)
			from, to = start.Format(time.DateOnly), start.AddDate(0, 3, -1).Format(time.DateOnly)
		}

		plan, err := s.InitiativeDataSvc.GetInitiativePlan(r.Context(), scope, access.ItemViewer(r), from, to)
		if err != nil {
			s.initiativeFailure(w, r, "get initiative plan", err)
			return
		}

		web.Success(w, http.StatusOK, plan, nil)
	}
}

// handleGetInitiative gets one initiative
//
//	@Summary		Get Initiative
//	@Description	get an initiative with the work it groups that the person can open, and the number they can't
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.InitiativeDetail}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId} [get]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId} [get]
func (s *Service) handleGetInitiative(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}

		detail, err := s.InitiativeDataSvc.GetInitiative(r.Context(), scope, access.ItemViewer(r), ids[0])
		if err != nil {
			s.initiativeFailure(w, r, "get initiative", err)
			return
		}

		web.Success(w, http.StatusOK, detail, nil)
	}
}

// handleInitiativeCreate adds an initiative
//
//	@Summary		Create Initiative
//	@Description	adds an initiative to a team, department or organization, for admins of a subscribed owner
//	@Tags			initiative
//	@Produce		json
//	@Param			initiative	body		initiativeRequestBody	true	"the initiative"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Initiative}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives [post]
//	@Router			/organizations/{orgId}/initiatives [post]
func (s *Service) handleInitiativeCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.initiativeInput(w, r)
		if !ok {
			return
		}

		created, err := s.InitiativeDataSvc.CreateInitiative(r.Context(), scope, access.ItemViewer(r), input)
		if err != nil {
			s.initiativeFailure(w, r, "create initiative", err)
			return
		}

		web.Success(w, http.StatusOK, created, nil)
	}
}

// handleInitiativeUpdate replaces an initiative
//
//	@Summary		Update Initiative
//	@Description	replaces what an initiative says of itself, its owner, dates and status, for admins of a subscribed
//	@Description	owner. The work it groups and where it is placed stay.
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string					true	"the initiative ID"
//	@Param			initiative		body		initiativeRequestBody	true	"the initiative"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Initiative}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId} [put]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId} [put]
func (s *Service) handleInitiativeUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}
		input, ok := s.initiativeInput(w, r)
		if !ok {
			return
		}

		updated, err := s.InitiativeDataSvc.UpdateInitiative(r.Context(), scope, access.ItemViewer(r), ids[0], input)
		if err != nil {
			s.initiativeFailure(w, r, "update initiative", err)
			return
		}

		web.Success(w, http.StatusOK, updated, nil)
	}
}

// handleInitiativeDelete removes an initiative
//
//	@Summary		Delete Initiative
//	@Description	removes an initiative, and not the work it grouped, for admins
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId} [delete]
func (s *Service) handleInitiativeDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}

		if err := s.InitiativeDataSvc.DeleteInitiative(r.Context(), scope, ids[0]); err != nil {
			s.initiativeFailure(w, r, "delete initiative", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetInitiativeCandidates finds the work an initiative can group
//
//	@Summary		Get Initiative Candidates
//	@Description	find the epics and work items an initiative can group: those of the projects the owner has that the
//	@Description	person can open and it doesn't group yet
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Param			q				query		string	false	"text found in its title or key"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.InitiativeItem}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/candidates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/candidates [get]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/candidates [get]
func (s *Service) handleGetInitiativeCandidates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}

		candidates, err := s.InitiativeDataSvc.ListInitiativeCandidates(r.Context(), scope, access.ItemViewer(r), ids[0],
			r.URL.Query().Get("q"))
		if err != nil {
			s.initiativeFailure(w, r, "list initiative candidates", err)
			return
		}

		web.Success(w, http.StatusOK, candidates, nil)
	}
}

// handleInitiativeItemAdd makes an initiative group an epic or work item
//
//	@Summary		Add Initiative Item
//	@Description	makes an initiative group an epic or work item of the owner that the person can open, placing it in a
//	@Description	team's column of the planning board when a team is given, for admins of a subscribed owner
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string						true	"the initiative ID"
//	@Param			item			body		initiativeItemRequestBody	true	"the work to group"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/items [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/items [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/items [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/items [post]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/items [post]
func (s *Service) handleInitiativeItemAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}
		var body initiativeItemRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.InitiativeDataSvc.AddInitiativeItem(r.Context(), scope, access.ItemViewer(r), ids[0], body.ID,
			body.TeamID); err != nil {
			s.initiativeFailure(w, r, "add initiative item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleInitiativeItemPlace moves an item of an initiative to a team's column
//
//	@Summary		Place Initiative Item
//	@Description	moves a work item of an initiative to a team's column of the planning board, or out of the columns
//	@Description	when no team is given, for admins of a subscribed owner
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string							true	"the initiative ID"
//	@Param			itemId			path		string							true	"the item ID"
//	@Param			placement		body		initiativePlacementRequestBody	true	"the team"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/items/{itemId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/items/{itemId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/items/{itemId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/items/{itemId} [put]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/items/{itemId} [put]
func (s *Service) handleInitiativeItemPlace(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId", "itemId")
		if !ok {
			return
		}
		var body initiativePlacementRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.InitiativeDataSvc.PlaceInitiativeItem(r.Context(), scope, access.ItemViewer(r), ids[0], ids[1],
			body.TeamID); err != nil {
			s.initiativeFailure(w, r, "place initiative item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleInitiativeItemRemove stops an initiative grouping an item
//
//	@Summary		Remove Initiative Item
//	@Description	stops an initiative grouping an epic or work item, for admins
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Param			itemId			path		string	true	"the item ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/items/{itemId} [delete]
func (s *Service) handleInitiativeItemRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId", "itemId")
		if !ok {
			return
		}

		if err := s.InitiativeDataSvc.RemoveInitiativeItem(r.Context(), scope, ids[0], ids[1]); err != nil {
			s.initiativeFailure(w, r, "remove initiative item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleInitiativeTeamPlace places an initiative in a team's column
//
//	@Summary		Place Initiative
//	@Description	places an initiative in a team's column of the planning board, for admins of a subscribed owner
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Param			planTeamId		path		string	true	"the team ID of the column"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/teams/{planTeamId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/teams/{planTeamId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/teams/{planTeamId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/teams/{planTeamId} [put]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/teams/{planTeamId} [put]
func (s *Service) handleInitiativeTeamPlace(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId", "planTeamId")
		if !ok {
			return
		}

		if err := s.InitiativeDataSvc.PlaceInitiativeTeam(r.Context(), scope, access.ItemViewer(r), ids[0], ids[1]); err != nil {
			s.initiativeFailure(w, r, "place initiative", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleInitiativeTeamRemove takes an initiative out of a team's column
//
//	@Summary		Unplace Initiative
//	@Description	takes an initiative, and its work placed there, out of a team's column of the planning board, for
//	@Description	admins
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Param			planTeamId		path		string	true	"the team ID of the column"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/teams/{planTeamId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/teams/{planTeamId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/teams/{planTeamId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/teams/{planTeamId} [delete]
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/teams/{planTeamId} [delete]
func (s *Service) handleInitiativeTeamRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId", "planTeamId")
		if !ok {
			return
		}

		if err := s.InitiativeDataSvc.RemoveInitiativeTeam(r.Context(), scope, ids[0], ids[1]); err != nil {
			s.initiativeFailure(w, r, "unplace initiative", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
