package strategy

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The objective handlers serve every owner of objectives: a team, a department or an organization. Each is made with
// the name of the path value holding the owner's ID.

type objectiveRequestBody struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	// OwnerID is the person accountable, empty for nobody
	OwnerID string `json:"ownerId" validate:"omitempty,uuid"`
	// ParentID is the objective this one rolls up to, of the same owner or above it
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
	// PeriodKind is quarter, whose dates are those of a calendar quarter, or custom
	PeriodKind  string `json:"periodKind" validate:"omitempty,oneof=quarter custom"`
	PeriodStart string `json:"periodStart" validate:"required"`
	PeriodEnd   string `json:"periodEnd" validate:"required"`
} //	@name	http.objectiveRequestBody

type keyResultRequestBody struct {
	Title string `json:"title" validate:"required"`
	Unit  string `json:"unit"`
	// Source is manual, items, epics, releases or initiatives, manual when empty. The others are the share of work done.
	Source       string  `json:"source" validate:"omitempty,oneof=manual items epics releases initiatives"`
	StartValue   float64 `json:"startValue"`
	TargetValue  float64 `json:"targetValue"`
	CurrentValue float64 `json:"currentValue"`
} //	@name	http.keyResultRequestBody

type objectiveCheckInValueRequestBody struct {
	KeyResultID string  `json:"keyResultId" validate:"required,uuid"`
	Value       float64 `json:"value"`
} //	@name	http.objectiveCheckInValueRequestBody

type objectiveCheckInRequestBody struct {
	Status string `json:"status" validate:"required,oneof=on_track at_risk off_track"`
	Note   string `json:"note"`
	// KeyResults are the new values of manual key results
	KeyResults []objectiveCheckInValueRequestBody `json:"keyResults" validate:"dive"`
	// RiskIDs are the open risks behind an At risk check-in
	RiskIDs []string `json:"riskIds"`
} //	@name	http.objectiveCheckInRequestBody

type objectiveRelatedRequestBody struct {
	// ID is the work item, epic or release the key result counts
	ID string `json:"id" validate:"required,uuid"`
} //	@name	http.objectiveRelatedRequestBody

// objectiveScope reads the owner of the objectives from the route
func (s *Service) objectiveScope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.ObjectiveScope, bool) {
	var scope thunderdome.ObjectiveScope
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return scope, false
	}

	switch pathName {
	case "teamId":
		scope.TeamID = ids[0]
	case "departmentId":
		scope.DepartmentID = ids[0]
	default:
		scope.OrganizationID = ids[0]
	}

	return scope, true
}

// objectiveFailure writes the response matching an objective data service error, logging unexpected ones
func (s *Service) objectiveFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	s.failures().WorkItem(w, r, action, err)
}

// objectiveInput reads and validates the objective in the request body
func (s *Service) objectiveInput(w http.ResponseWriter, r *http.Request) (thunderdome.ObjectiveInput, bool) {
	var input thunderdome.ObjectiveInput
	var body objectiveRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.ObjectiveInput{
		Title:       body.Title,
		Description: body.Description,
		OwnerID:     body.OwnerID,
		ParentID:    body.ParentID,
		PeriodKind:  body.PeriodKind,
		PeriodStart: body.PeriodStart,
		PeriodEnd:   body.PeriodEnd,
	}
	if err := input.Normalize(); err != nil {
		s.objectiveFailure(w, r, "validate objective", err)
		return input, false
	}

	return input, true
}

// checkInInput reads and validates the check-in in the request body
func (s *Service) checkInInput(w http.ResponseWriter, r *http.Request) (thunderdome.ObjectiveCheckIn, bool) {
	var checkIn thunderdome.ObjectiveCheckIn
	var body objectiveCheckInRequestBody
	if !web.DecodeBody(w, r, &body) {
		return checkIn, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return checkIn, false
	}

	checkIn = thunderdome.ObjectiveCheckIn{Status: body.Status, Note: body.Note, RiskIDs: body.RiskIDs}
	for _, value := range body.KeyResults {
		checkIn.Values = append(checkIn.Values, thunderdome.ObjectiveCheckInValue{
			KeyResultID: value.KeyResultID, Value: value.Value,
		})
	}
	if err := checkIn.Normalize(); err != nil {
		s.objectiveFailure(w, r, "validate objective check-in", err)
		return checkIn, false
	}

	return checkIn, true
}

// keyResultInput reads and validates the key result in the request body
func (s *Service) keyResultInput(w http.ResponseWriter, r *http.Request) (thunderdome.KeyResultInput, bool) {
	var input thunderdome.KeyResultInput
	var body keyResultRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.KeyResultInput(body)
	if err := input.Normalize(); err != nil {
		s.objectiveFailure(w, r, "validate key result", err)
		return input, false
	}

	return input, true
}

// handleGetObjectives gets the objectives of a team, department or organization
//
//	@Summary		Get Objectives
//	@Description	get the objectives of a team, department or organization and of the teams and departments in it that
//	@Description	the person can open, with how far along each is and the objectives above them that they roll up to
//	@Tags			objective
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's objectives"
//	@Param			departmentId	path		string	false	"the department ID, for a department's objectives"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's objectives"
//	@Param			periodFrom		query		string	false	"only objectives that end on or after the day, YYYY-MM-DD"
//	@Param			periodTo		query		string	false	"only objectives that start on or before the day, YYYY-MM-DD"
//	@Param			ownerId			query		string	false	"only the objectives of the person"
//	@Param			teamIdFilter	query		string	false	"only the objectives of the team"
//	@Param			status			query		string	false	"only the objectives with the status: on_track, at_risk or off_track"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Objective}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives [get]
//	@Router			/organizations/{orgId}/objectives [get]
func (s *Service) handleGetObjectives(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		query := r.URL.Query()
		filter := thunderdome.ObjectiveFilter{
			PeriodFrom: query.Get("periodFrom"),
			PeriodTo:   query.Get("periodTo"),
			OwnerID:    query.Get("ownerId"),
			TeamID:     query.Get("teamIdFilter"),
			Status:     query.Get("status"),
		}
		for _, id := range []string{filter.OwnerID, filter.TeamID} {
			if id == "" {
				continue
			}
			if err := validate.Var(id, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		if err := filter.Normalize(); err != nil {
			s.objectiveFailure(w, r, "validate objective filter", err)
			return
		}

		objectives, err := s.ObjectiveDataSvc.ListObjectives(r.Context(), scope, access.ItemViewer(r), filter)
		if err != nil {
			s.objectiveFailure(w, r, "list objectives", err)
			return
		}

		web.Success(w, http.StatusOK, objectives, nil)
	}
}

// handleGetObjectiveParents gets the objectives an objective may roll up to
//
//	@Summary		Get Objective Parents
//	@Description	get the objectives of a team, department or organization and of the ones above it that the person can
//	@Description	open, which an objective of it may roll up to
//	@Tags			objective
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.Objective}
//	@Failure		400	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objective-parents [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/objective-parents [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objective-parents [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objective-parents [get]
//	@Router			/organizations/{orgId}/objective-parents [get]
func (s *Service) handleGetObjectiveParents(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}

		options, err := s.ObjectiveDataSvc.ListParentOptions(r.Context(), scope, access.ItemViewer(r))
		if err != nil {
			s.objectiveFailure(w, r, "list objective parents", err)
			return
		}

		web.Success(w, http.StatusOK, options, nil)
	}
}

// handleGetObjective gets one objective
//
//	@Summary		Get Objective
//	@Description	get an objective with its key results and the work they count that the person can open, with the
//	@Description	number they can't, the objectives that roll up to it and its check-ins
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string	true	"the objective ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ObjectiveDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId} [get]
//	@Router			/organizations/{orgId}/objectives/{objectiveId} [get]
func (s *Service) handleGetObjective(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId")
		if !ok {
			return
		}

		detail, err := s.ObjectiveDataSvc.GetObjective(r.Context(), scope, access.ItemViewer(r), ids[0])
		if err != nil {
			s.objectiveFailure(w, r, "get objective", err)
			return
		}

		web.Success(w, http.StatusOK, detail, nil)
	}
}

// handleObjectiveCreate adds an objective
//
//	@Summary		Create Objective
//	@Description	adds an objective to a team, department or organization, for admins of a subscribed owner
//	@Tags			objective
//	@Produce		json
//	@Param			objective	body		objectiveRequestBody	true	"the objective"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Objective}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives [post]
//	@Router			/organizations/{orgId}/objectives [post]
func (s *Service) handleObjectiveCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.objectiveInput(w, r)
		if !ok {
			return
		}

		created, err := s.ObjectiveDataSvc.CreateObjective(r.Context(), scope, access.ItemViewer(r), input)
		if err != nil {
			s.objectiveFailure(w, r, "create objective", err)
			return
		}

		web.Success(w, http.StatusOK, created, nil)
	}
}

// handleObjectiveUpdate replaces an objective
//
//	@Summary		Update Objective
//	@Description	replaces what an objective says of itself, its owner, parent and period, for admins of a subscribed
//	@Description	owner. Its key results and check-ins stay.
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string					true	"the objective ID"
//	@Param			objective	body		objectiveRequestBody	true	"the objective"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Objective}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId} [put]
//	@Router			/organizations/{orgId}/objectives/{objectiveId} [put]
func (s *Service) handleObjectiveUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId")
		if !ok {
			return
		}
		input, ok := s.objectiveInput(w, r)
		if !ok {
			return
		}

		updated, err := s.ObjectiveDataSvc.UpdateObjective(r.Context(), scope, access.ItemViewer(r), ids[0], input)
		if err != nil {
			s.objectiveFailure(w, r, "update objective", err)
			return
		}

		web.Success(w, http.StatusOK, updated, nil)
	}
}

// handleObjectiveDelete removes an objective
//
//	@Summary		Delete Objective
//	@Description	removes an objective with its key results and check-ins, not the work they counted, for admins. The
//	@Description	objectives that rolled up to it are left without a parent.
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string	true	"the objective ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId} [delete]
//	@Router			/organizations/{orgId}/objectives/{objectiveId} [delete]
func (s *Service) handleObjectiveDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId")
		if !ok {
			return
		}

		if err := s.ObjectiveDataSvc.DeleteObjective(r.Context(), scope, ids[0]); err != nil {
			s.objectiveFailure(w, r, "delete objective", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleObjectiveCheckIn records a check-in
//
//	@Summary		Check In To Objective
//	@Description	records how sure the owner is that the objective will be met, a note, and new values of its manual key
//	@Description	results. Only the objective's owner and the admins of its owner may check in, and the owner must be
//	@Description	subscribed.
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string						true	"the objective ID"
//	@Param			checkIn		body		objectiveCheckInRequestBody	true	"the check-in"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ObjectiveUpdate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/updates [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/updates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/updates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/updates [post]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/updates [post]
func (s *Service) handleObjectiveCheckIn(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId")
		if !ok {
			return
		}
		checkIn, ok := s.checkInInput(w, r)
		if !ok {
			return
		}

		update, err := s.ObjectiveDataSvc.CheckIn(r.Context(), scope, access.ItemViewer(r), ids[0], checkIn)
		if err != nil {
			s.objectiveFailure(w, r, "check in to objective", err)
			return
		}

		web.Success(w, http.StatusOK, update, nil)
	}
}

// handleKeyResultCreate adds a key result
//
//	@Summary		Create Key Result
//	@Description	adds a key result to an objective, for admins of a subscribed owner
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string					true	"the objective ID"
//	@Param			keyResult	body		keyResultRequestBody	true	"the key result"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ObjectiveKeyResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/key-results [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/key-results [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/key-results [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/key-results [post]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/key-results [post]
func (s *Service) handleKeyResultCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId")
		if !ok {
			return
		}
		input, ok := s.keyResultInput(w, r)
		if !ok {
			return
		}

		created, err := s.ObjectiveDataSvc.AddKeyResult(r.Context(), scope, ids[0], input)
		if err != nil {
			s.objectiveFailure(w, r, "create key result", err)
			return
		}

		web.Success(w, http.StatusOK, created, nil)
	}
}

// handleKeyResultUpdate replaces a key result
//
//	@Summary		Update Key Result
//	@Description	replaces a key result's title, unit, how it is measured and its values, for admins of a subscribed
//	@Description	owner. The work it counts is dropped when it is measured another way.
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string					true	"the objective ID"
//	@Param			keyResultId	path		string					true	"the key result ID"
//	@Param			keyResult	body		keyResultRequestBody	true	"the key result"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ObjectiveKeyResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/key-results/{keyResultId} [put]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/key-results/{keyResultId} [put]
func (s *Service) handleKeyResultUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId", "keyResultId")
		if !ok {
			return
		}
		input, ok := s.keyResultInput(w, r)
		if !ok {
			return
		}

		updated, err := s.ObjectiveDataSvc.UpdateKeyResult(r.Context(), scope, ids[0], ids[1], input)
		if err != nil {
			s.objectiveFailure(w, r, "update key result", err)
			return
		}

		web.Success(w, http.StatusOK, updated, nil)
	}
}

// handleKeyResultDelete removes a key result
//
//	@Summary		Delete Key Result
//	@Description	removes a key result from an objective, not the work it counted, for admins
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string	true	"the objective ID"
//	@Param			keyResultId	path		string	true	"the key result ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/key-results/{keyResultId} [delete]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/key-results/{keyResultId} [delete]
func (s *Service) handleKeyResultDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId", "keyResultId")
		if !ok {
			return
		}

		if err := s.ObjectiveDataSvc.DeleteKeyResult(r.Context(), scope, ids[0], ids[1]); err != nil {
			s.objectiveFailure(w, r, "delete key result", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetKeyResultCandidates finds what a key result can count
//
//	@Summary		Get Key Result Candidates
//	@Description	find the work items, epics or releases, as its source needs, that a key result can count: those of the
//	@Description	owner that the person can open and it doesn't count yet
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string	true	"the objective ID"
//	@Param			keyResultId	path		string	true	"the key result ID"
//	@Param			q			query		string	false	"text found in its title or key"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ObjectiveRelated}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/candidates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/key-results/{keyResultId}/candidates [get]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/key-results/{keyResultId}/candidates [get]
func (s *Service) handleGetKeyResultCandidates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId", "keyResultId")
		if !ok {
			return
		}

		candidates, err := s.ObjectiveDataSvc.ListCandidates(r.Context(), scope, access.ItemViewer(r), ids[0], ids[1],
			r.URL.Query().Get("q"))
		if err != nil {
			s.objectiveFailure(w, r, "list key result candidates", err)
			return
		}

		web.Success(w, http.StatusOK, candidates, nil)
	}
}

// handleKeyResultRelatedAdd makes a key result count a work item, epic or release
//
//	@Summary		Link Key Result
//	@Description	makes a key result count a work item, epic or release, as its source needs, of the owner that the
//	@Description	person can open, for admins of a subscribed owner
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string						true	"the objective ID"
//	@Param			keyResultId	path		string						true	"the key result ID"
//	@Param			related		body		objectiveRelatedRequestBody	true	"what to count"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/related [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/related [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/related [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/key-results/{keyResultId}/related [post]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/key-results/{keyResultId}/related [post]
func (s *Service) handleKeyResultRelatedAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId", "keyResultId")
		if !ok {
			return
		}
		var body objectiveRelatedRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.ObjectiveDataSvc.AddRelated(r.Context(), scope, access.ItemViewer(r), ids[0], ids[1], body.ID); err != nil {
			s.objectiveFailure(w, r, "link key result", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleKeyResultRelatedRemove stops a key result counting something
//
//	@Summary		Unlink Key Result
//	@Description	stops a key result counting a work item, epic or release, for admins
//	@Tags			objective
//	@Produce		json
//	@Param			objectiveId	path		string	true	"the objective ID"
//	@Param			keyResultId	path		string	true	"the key result ID"
//	@Param			targetId	path		string	true	"the ID of what it counts"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/related/{targetId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/related/{targetId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/objectives/{objectiveId}/key-results/{keyResultId}/related/{targetId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/objectives/{objectiveId}/key-results/{keyResultId}/related/{targetId} [delete]
//	@Router			/organizations/{orgId}/objectives/{objectiveId}/key-results/{keyResultId}/related/{targetId} [delete]
func (s *Service) handleKeyResultRelatedRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.objectiveScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "objectiveId", "keyResultId", "targetId")
		if !ok {
			return
		}

		if err := s.ObjectiveDataSvc.RemoveRelated(r.Context(), scope, ids[0], ids[1], ids[2]); err != nil {
			s.objectiveFailure(w, r, "unlink key result", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectItemObjectives gets the objectives that count a work item
//
//	@Summary		Get Project Item Objectives
//	@Description	get the objectives whose key results count a work item, its epic or its release, those the person can
//	@Description	open
//	@Tags			objective
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Objective}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/objectives [get]
func (s *Service) handleGetProjectItemObjectives() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		objectives, err := s.ObjectiveDataSvc.ListItemObjectives(r.Context(), ids[0], ids[1], access.ItemViewer(r))
		if err != nil {
			s.objectiveFailure(w, r, "list item objectives", err)
			return
		}

		web.Success(w, http.StatusOK, objectives, nil)
	}
}
