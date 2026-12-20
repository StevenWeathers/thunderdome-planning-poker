package strategy

import (
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type goalRequestBody struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	// ObjectiveID is the objective the goal rolls up to, empty for none
	ObjectiveID string `json:"objectiveId" validate:"omitempty,uuid"`
	// PeriodKind is quarter, whose dates are those of a calendar quarter, or custom
	PeriodKind  string `json:"periodKind" validate:"omitempty,oneof=quarter custom"`
	PeriodStart string `json:"periodStart" validate:"required"`
	PeriodEnd   string `json:"periodEnd" validate:"required"`
	// Visibility is who besides the person and those they report to sees it, leads when empty for no one else
	Visibility string `json:"visibility" validate:"omitempty,oneof=leads team organization"`
} //	@name	http.goalRequestBody

// RegisterGoalRoutes adds the routes of personal goals. The data service decides who sees and changes each one.
func (s *Service) RegisterGoalRoutes(router *http.ServeMux, prefix string) {
	member := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h))
	}
	route := func(method string, path string, h http.HandlerFunc) {
		router.Handle(method+" "+prefix+"/api/organizations/{orgId}"+path, member(s.Guard.OrgUserOnly(h)))
	}

	router.Handle("GET "+prefix+"/api/goal-organizations", member(s.handleGetGoalOrganizations()))
	router.Handle("GET "+prefix+"/api/my-reviews/{pairingId}/goals", member(s.handleGetReviewGoals()))
	route("GET", "/goals", s.handleGetGoals())
	route("POST", "/goals", s.handleCreateGoal())
	route("GET", "/goal-objectives", s.handleGetGoalObjectives())
	route("GET", "/goals/{goalId}", s.handleGetGoal())
	route("PUT", "/goals/{goalId}", s.handleUpdateGoal())
	route("DELETE", "/goals/{goalId}", s.handleDeleteGoal())
	route("POST", "/goals/{goalId}/updates", s.handleGoalCheckIn())
	route("POST", "/goals/{goalId}/key-results", s.handleSaveGoalKeyResult())
	route("PUT", "/goals/{goalId}/key-results/{keyResultId}", s.handleSaveGoalKeyResult())
	route("DELETE", "/goals/{goalId}/key-results/{keyResultId}", s.handleDeleteGoalKeyResult())
}

// rollUpObjectives keeps those of the objectives that OKRs are available for: all with the organization's
// subscription, otherwise those of teams with their own
func (s *Service) rollUpObjectives(r *http.Request, orgID string, objectives []*thunderdome.GoalObjective,
) []*thunderdome.GoalObjective {
	if s.orgHasOKRs(r, orgID) {
		return objectives
	}
	kept := make([]*thunderdome.GoalObjective, 0)
	subscribed := map[string]bool{}
	for _, o := range objectives {
		if o.TeamID == "" {
			continue
		}
		has, known := subscribed[o.TeamID]
		if !known {
			found, err := s.TeamDataSvc.TeamIsSubscribed(r.Context(), o.TeamID)
			has = err == nil && found
			subscribed[o.TeamID] = has
		}
		if has {
			kept = append(kept, o)
		}
	}

	return kept
}

// mayRollUp says whether a goal may newly roll up to the objective
func (s *Service) mayRollUp(r *http.Request, orgID string, objectiveID string) bool {
	if s.orgHasOKRs(r, orgID) {
		return true
	}
	if objectiveID == "" {
		return false
	}
	objectives, err := s.GoalDataSvc.GoalObjectives(r.Context(), web.SessionUserID(r), orgID)
	if err != nil {
		return false
	}

	return slices.ContainsFunc(s.rollUpObjectives(r, orgID, objectives),
		func(o *thunderdome.GoalObjective) bool { return o.ID == objectiveID })
}

// orgHasOKRs says whether OKRs are available across the organization
func (s *Service) orgHasOKRs(r *http.Request, orgID string) bool {
	if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); !s.SubscriptionsEnabled ||
		userType == thunderdome.AdminUserType {
		return true
	}
	subscribed, err := s.OrganizationDataSvc.OrganizationIsSubscribed(r.Context(), orgID)

	return err == nil && subscribed
}

func (s *Service) goalInput(w http.ResponseWriter, r *http.Request) (thunderdome.GoalInput, bool) {
	var input thunderdome.GoalInput
	var body goalRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.GoalInput{ObjectiveID: body.ObjectiveID, Visibility: body.Visibility,
		ObjectiveInput: thunderdome.ObjectiveInput{Title: body.Title, Description: body.Description,
			PeriodKind: body.PeriodKind, PeriodStart: body.PeriodStart, PeriodEnd: body.PeriodEnd}}
	if err := input.Normalize(); err != nil {
		s.failures().WorkItem(w, r, "validate goal", err)
		return input, false
	}

	return input, true
}

// handleGetGoalOrganizations lists where goals can be kept
//
//	@Summary		Get Goal Organizations
//	@Description	the organizations the person can keep personal goals in
//	@Tags			goal
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.GoalOrganization}
//	@Failure		400	{object}	http.standardJsonResponse{}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/goal-organizations [get]
func (s *Service) handleGetGoalOrganizations() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, err := s.GoalDataSvc.GoalOrganizations(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.failures().WorkItem(w, r, "list goal organizations", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetGoals lists the goals of someone
//
//	@Summary		Get Personal Goals
//	@Description	the personal goals of a member that the person can see: their own, those of people who report to them and those shared with them
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			userId	query		string	false	"whose goals, the person asking when left out"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.Goal}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals [get]
func (s *Service) handleGetGoals() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		userID := r.URL.Query().Get("userId")
		if userID == "" {
			userID = web.SessionUserID(r)
		} else if err := validate.Var(userID, "uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		found, err := s.GoalDataSvc.Goals(r.Context(), web.SessionUserID(r), ids[0], userID)
		if err != nil {
			s.failures().WorkItem(w, r, "list goals", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetGoal gets a goal
//
//	@Summary		Get Personal Goal
//	@Description	a personal goal with its key results and check-ins
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			goalId	path		string	true	"the goal ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GoalDetail}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals/{goalId} [get]
func (s *Service) handleGetGoal() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "goalId")
		if !ok {
			return
		}

		found, err := s.GoalDataSvc.Goal(r.Context(), web.SessionUserID(r), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "get goal", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleCreateGoal adds a goal of the person's own
//
//	@Summary		Create Personal Goal
//	@Description	adds a personal goal. Rolling up to an objective needs OKRs.
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string			true	"the organization ID"
//	@Param			goal	body		goalRequestBody	true	"the goal"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GoalDetail}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals [post]
func (s *Service) handleCreateGoal() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		input, ok := s.goalInput(w, r)
		if !ok {
			return
		}

		id, err := s.GoalDataSvc.CreateGoal(r.Context(), web.SessionUserID(r), ids[0], input,
			s.mayRollUp(r, ids[0], input.ObjectiveID))
		if err != nil {
			s.failures().WorkItem(w, r, "create goal", err)
			return
		}
		s.respondGoal(w, r, ids[0], id)
	}
}

// respondGoal answers a change with the goal as it now is
func (s *Service) respondGoal(w http.ResponseWriter, r *http.Request, orgID string, goalID string) {
	found, err := s.GoalDataSvc.Goal(r.Context(), web.SessionUserID(r), orgID, goalID)
	if err != nil {
		s.failures().WorkItem(w, r, "get goal", err)
		return
	}

	web.Success(w, http.StatusOK, found, nil)
}

// handleUpdateGoal replaces what the person's goal says
//
//	@Summary		Update Personal Goal
//	@Description	replaces what the person's own goal says, keeping its key results and check-ins
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string			true	"the organization ID"
//	@Param			goalId	path		string			true	"the goal ID"
//	@Param			goal	body		goalRequestBody	true	"the goal"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GoalDetail}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals/{goalId} [put]
func (s *Service) handleUpdateGoal() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "goalId")
		if !ok {
			return
		}
		input, ok := s.goalInput(w, r)
		if !ok {
			return
		}

		if err := s.GoalDataSvc.UpdateGoal(r.Context(), web.SessionUserID(r), ids[0], ids[1], input,
			s.mayRollUp(r, ids[0], input.ObjectiveID)); err != nil {
			s.failures().WorkItem(w, r, "update goal", err)
			return
		}
		s.respondGoal(w, r, ids[0], ids[1])
	}
}

// handleDeleteGoal removes the person's goal
//
//	@Summary		Delete Personal Goal
//	@Description	removes the person's own goal with its key results and check-ins
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			goalId	path		string	true	"the goal ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals/{goalId} [delete]
func (s *Service) handleDeleteGoal() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "goalId")
		if !ok {
			return
		}

		if err := s.GoalDataSvc.DeleteGoal(r.Context(), web.SessionUserID(r), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete goal", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGoalCheckIn records how a goal is going
//
//	@Summary		Check In On Personal Goal
//	@Description	records how the person's own goal is going, with new values for its key results
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string						true	"the organization ID"
//	@Param			goalId	path		string						true	"the goal ID"
//	@Param			checkIn	body		objectiveCheckInRequestBody	true	"the check-in"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.GoalDetail}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals/{goalId}/updates [post]
func (s *Service) handleGoalCheckIn() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "goalId")
		if !ok {
			return
		}
		checkIn, ok := s.checkInInput(w, r)
		if !ok {
			return
		}

		if err := s.GoalDataSvc.CheckInGoal(r.Context(), web.SessionUserID(r), ids[0], ids[1], checkIn); err != nil {
			s.failures().WorkItem(w, r, "check in to goal", err)
			return
		}
		s.respondGoal(w, r, ids[0], ids[1])
	}
}

// handleSaveGoalKeyResult adds or replaces a key result
//
//	@Summary		Save Personal Goal Key Result
//	@Description	adds a key result to the person's own goal, or with an ID replaces one
//	@Tags			goal
//	@Produce		json
//	@Param			orgId		path		string					true	"the organization ID"
//	@Param			goalId		path		string					true	"the goal ID"
//	@Param			keyResult	body		keyResultRequestBody	true	"the key result, moved by hand"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.GoalDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals/{goalId}/key-results [post]
//	@Router			/organizations/{orgId}/goals/{goalId}/key-results/{keyResultId} [put]
func (s *Service) handleSaveGoalKeyResult() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "goalId")
		if !ok {
			return
		}
		keyResultID := r.PathValue("keyResultId")
		if keyResultID != "" {
			if err := validate.Var(keyResultID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		input, ok := s.keyResultInput(w, r)
		if !ok {
			return
		}

		if err := s.GoalDataSvc.SaveGoalKeyResult(r.Context(), web.SessionUserID(r), ids[0], ids[1], keyResultID,
			input); err != nil {
			s.failures().WorkItem(w, r, "save goal key result", err)
			return
		}
		s.respondGoal(w, r, ids[0], ids[1])
	}
}

// handleDeleteGoalKeyResult removes a key result
//
//	@Summary		Delete Personal Goal Key Result
//	@Description	removes a key result of the person's own goal
//	@Tags			goal
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			goalId		path		string	true	"the goal ID"
//	@Param			keyResultId	path		string	true	"the key result ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.GoalDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goals/{goalId}/key-results/{keyResultId} [delete]
func (s *Service) handleDeleteGoalKeyResult() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "goalId", "keyResultId")
		if !ok {
			return
		}

		if err := s.GoalDataSvc.DeleteGoalKeyResult(r.Context(), web.SessionUserID(r), ids[0], ids[1],
			ids[2]); err != nil {
			s.failures().WorkItem(w, r, "delete goal key result", err)
			return
		}
		s.respondGoal(w, r, ids[0], ids[1])
	}
}

// handleGetGoalObjectives lists what a goal can roll up to
//
//	@Summary		Get Goal Roll Up Objectives
//	@Description	the objectives of the organization, and of the person's departments and teams in it, that a personal goal can roll up to. Empty without OKRs.
//	@Tags			goal
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.GoalObjective}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/goal-objectives [get]
func (s *Service) handleGetGoalObjectives() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		found, err := s.GoalDataSvc.GoalObjectives(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list goal objectives", err)
			return
		}

		web.Success(w, http.StatusOK, s.rollUpObjectives(r, ids[0], found), nil)
	}
}

// handleGetReviewGoals lists the goals beside a review
//
//	@Summary		Get Review Goals
//	@Description	the goals, of the period of a review the person writes, of the person reviewed that they can see
//	@Tags			goal
//	@Produce		json
//	@Param			pairingId	path		string	true	"the pairing ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Goal}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-reviews/{pairingId}/goals [get]
func (s *Service) handleGetReviewGoals() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "pairingId")
		if !ok {
			return
		}

		found, err := s.GoalDataSvc.ReviewGoals(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list review goals", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}
