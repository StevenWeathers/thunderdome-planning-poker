package orgapi

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type onboardingStepRequestBody struct {
	// ID is that of a step already there, left out for a new one
	ID            string `json:"id" validate:"omitempty,uuid"`
	Text          string `json:"text" validate:"required,max=255"`
	Link          string `json:"link" validate:"max=2048"`
	DueOffsetDays int    `json:"dueOffsetDays" validate:"min=0,max=365"`
} //	@name	http.onboardingStepRequestBody

type onboardingTemplateRequestBody struct {
	Name        string                      `json:"name" validate:"required,max=100"`
	Description string                      `json:"description" validate:"max=1000"`
	Steps       []onboardingStepRequestBody `json:"steps" validate:"max=50,dive"`
	// AutoStart starts a checklist for each member who joins a team the template applies to
	AutoStart bool `json:"autoStart"`
} //	@name	http.onboardingTemplateRequestBody

type onboardingStartRequestBody struct {
	TemplateID string `json:"templateId" validate:"required,uuid"`
	// UserID is the team member the checklist is for
	UserID string `json:"userId" validate:"required,uuid"`
	// BuddyID is the team member who follows along, left out for no one
	BuddyID string `json:"buddyId" validate:"omitempty,uuid"`
	// ProjectID is the project to make a work item in for each step, left out to make none
	ProjectID string `json:"projectId" validate:"omitempty,uuid"`
} //	@name	http.onboardingStartRequestBody

type onboardingStepDoneRequestBody struct {
	Done bool `json:"done"`
} //	@name	http.onboardingStepDoneRequestBody

// onboardingFailure writes the response to what went wrong with onboarding
func (s *Service) onboardingFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrOnboardingInvalid), errors.Is(err, thunderdome.ErrOnboardingNotTeamMember):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrOnboardingNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrOnboardingLimitReached), errors.Is(err, thunderdome.ErrOnboardingAlreadyStarted):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.Any("session_user_id", r.Context().Value(web.ContextKeyUserID)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// onboardingOwner reads who owns the templates from the route
func (s *Service) onboardingOwner(w http.ResponseWriter, r *http.Request, pathName string,
) (thunderdome.OnboardingOwner, bool) {
	var owner thunderdome.OnboardingOwner
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return owner, false
	}

	switch pathName {
	case "teamId":
		owner.TeamID = ids[0]
	case "departmentId":
		owner.DepartmentID = ids[0]
	default:
		owner.OrganizationID = ids[0]
	}

	return owner, true
}

// onboardingTemplateInput reads and validates the template in the request body
func (s *Service) onboardingTemplateInput(w http.ResponseWriter, r *http.Request,
) (thunderdome.OnboardingTemplateInput, bool) {
	var input thunderdome.OnboardingTemplateInput
	var body onboardingTemplateRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.OnboardingTemplateInput{
		Name: body.Name, Description: body.Description, AutoStart: body.AutoStart,
		Steps: make([]*thunderdome.OnboardingTemplateStep, 0, len(body.Steps)),
	}
	for _, step := range body.Steps {
		input.Steps = append(input.Steps, &thunderdome.OnboardingTemplateStep{
			ID: step.ID, Text: step.Text, Link: step.Link, DueOffsetDays: step.DueOffsetDays,
		})
	}
	if err := input.Normalize(); err != nil {
		s.onboardingFailure(w, r, "validate onboarding template", err)
		return input, false
	}

	return input, true
}

// handleGetOnboardingTemplates handles getting the onboarding checklist templates of an owner
//
//	@Summary		Get Onboarding Templates
//	@Description	Gets the onboarding checklist templates of an organization, department or team, by name. A team's include those of its department and organization it can start, told apart by their scope.
//	@Tags			onboarding
//	@Produce		json
//	@Param			orgId			path	string	false	"the organization ID, of an organization's templates"
//	@Param			departmentId	path	string	false	"the department ID, of a department's templates"
//	@Param			teamId			path	string	false	"the team ID, of a team's templates"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.OnboardingTemplate}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/onboarding/templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/onboarding/templates [get]
//	@Router			/teams/{teamId}/onboarding/templates [get]
func (s *Service) handleGetOnboardingTemplates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := s.onboardingOwner(w, r, pathName)
		if !ok {
			return
		}

		var templates []*thunderdome.OnboardingTemplate
		var err error
		if pathName == "teamId" {
			templates, err = s.OnboardingDataSvc.OnboardingTemplatesForTeam(r.Context(), owner.TeamID)
		} else {
			templates, err = s.OnboardingDataSvc.OnboardingTemplateList(r.Context(), owner)
		}
		if err != nil {
			s.onboardingFailure(w, r, "handleGetOnboardingTemplates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// handleOnboardingTemplateCreate handles making an onboarding checklist template
//
//	@Summary		Create Onboarding Template
//	@Description	Makes an onboarding checklist template for an organization, department or team, which its admins may do. A template has at most 50 steps, each with text, an optional link to a web address or a page of the app, and an optional due date as days after the checklist starts.
//	@Tags			onboarding
//	@Accept			json
//	@Produce		json
//	@Param			orgId			path	string							false	"the organization ID"
//	@Param			departmentId	path	string							false	"the department ID"
//	@Param			teamId			path	string							false	"the team ID"
//	@Param			template		body	onboardingTemplateRequestBody	true	"the template"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.OnboardingTemplate}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/onboarding/templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/onboarding/templates [post]
//	@Router			/teams/{teamId}/onboarding/templates [post]
func (s *Service) handleOnboardingTemplateCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := s.onboardingOwner(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.onboardingTemplateInput(w, r)
		if !ok {
			return
		}

		template, err := s.OnboardingDataSvc.OnboardingTemplateCreate(r.Context(), owner, input)
		if err != nil {
			s.onboardingFailure(w, r, "handleOnboardingTemplateCreate", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleOnboardingTemplateUpdate handles changing an onboarding checklist template
//
//	@Summary		Update Onboarding Template
//	@Description	Changes a template of an organization, department or team. Checklists already started keep the steps they were started with.
//	@Tags			onboarding
//	@Accept			json
//	@Produce		json
//	@Param			orgId			path	string							false	"the organization ID"
//	@Param			departmentId	path	string							false	"the department ID"
//	@Param			teamId			path	string							false	"the team ID"
//	@Param			templateId		path	string							true	"the template ID"
//	@Param			template		body	onboardingTemplateRequestBody	true	"the template"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.OnboardingTemplate}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/onboarding/templates/{templateId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/onboarding/templates/{templateId} [put]
//	@Router			/teams/{teamId}/onboarding/templates/{templateId} [put]
func (s *Service) handleOnboardingTemplateUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := s.onboardingOwner(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "templateId")
		if !ok {
			return
		}
		input, ok := s.onboardingTemplateInput(w, r)
		if !ok {
			return
		}

		template, err := s.OnboardingDataSvc.OnboardingTemplateUpdate(r.Context(), owner, ids[0], input)
		if err != nil {
			s.onboardingFailure(w, r, "handleOnboardingTemplateUpdate", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleOnboardingTemplateDelete handles removing an onboarding checklist template
//
//	@Summary		Delete Onboarding Template
//	@Description	Removes a template of an organization, department or team. Checklists already started are kept.
//	@Tags			onboarding
//	@Produce		json
//	@Param			orgId			path	string	false	"the organization ID"
//	@Param			departmentId	path	string	false	"the department ID"
//	@Param			teamId			path	string	false	"the team ID"
//	@Param			templateId		path	string	true	"the template ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/onboarding/templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/onboarding/templates/{templateId} [delete]
//	@Router			/teams/{teamId}/onboarding/templates/{templateId} [delete]
func (s *Service) handleOnboardingTemplateDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := s.onboardingOwner(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "templateId")
		if !ok {
			return
		}

		if err := s.OnboardingDataSvc.OnboardingTemplateDelete(r.Context(), owner, ids[0]); err != nil {
			s.onboardingFailure(w, r, "handleOnboardingTemplateDelete", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// isTeamManager is whether the requester is an admin of the team, its department or its organization, or of the app
func isTeamManager(ctx context.Context) bool {
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	roles, _ := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)

	return userType == thunderdome.AdminUserType || (roles != nil && (web.IsAdminRole(roles.TeamRole) ||
		web.IsAdminRole(roles.DepartmentRole) || web.IsAdminRole(roles.OrganizationRole)))
}

// handleGetOnboardings handles getting the onboarding checklists in progress of a team
//
//	@Summary		Get Team Onboarding Checklists
//	@Description	Gets the onboarding checklists in progress of a team with their steps, the longest running first, with how many steps are done and overdue. Admins of the team see all of them, other members those they are the new member or the buddy of.
//	@Tags			onboarding
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Onboarding}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/onboarding [get]
func (s *Service) handleGetOnboardings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		list, err := s.OnboardingDataSvc.OnboardingList(r.Context(), ids[0], userID, isTeamManager(r.Context()))
		if err != nil {
			s.onboardingFailure(w, r, "handleGetOnboardings", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleGetUserOnboardings handles getting the onboarding checklists in progress of a person
//
//	@Summary		Get User Onboarding Checklists
//	@Description	Gets the onboarding checklists in progress that a person is the new member or the buddy of, in all their teams
//	@Tags			onboarding
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Onboarding}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/onboarding [get]
func (s *Service) handleGetUserOnboardings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}

		list, err := s.OnboardingDataSvc.OnboardingListForUser(r.Context(), ids[0])
		if err != nil {
			s.onboardingFailure(w, r, "handleGetUserOnboardings", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// onboardingProject confirms the person starting may add work items to the project and the new member is in it,
// writing the failure response. Global admins may add to any project.
func (s *Service) onboardingProject(w http.ResponseWriter, r *http.Request, projectID string, memberID string) bool {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)

	starter, err := access.ProjectStandingOf(ctx, s.ProjectDataSvc, userID, userType, projectID)
	if err != nil || !starter.Edit {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
		return false
	}
	// the new member gets no bypass for being an application admin
	member, err := access.ProjectStandingOf(ctx, s.ProjectDataSvc, memberID, thunderdome.RegisteredUserType, projectID)
	if err != nil || !member.Edit {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOnboardingInvalid.Error()))
		return false
	}

	return true
}

// onboardingWorkItems makes a work item in the project for each step of the checklist, assigned to the new member. A
// step whose item can't be made is logged and left without, as the checklist is started.
func (s *Service) onboardingWorkItems(ctx context.Context, onboarding *thunderdome.Onboarding, projectID string,
	starterID string, userType string,
) {
	lookups, err := s.WorkItemDataSvc.GetProjectItemLookups(ctx, projectID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("onboarding work item types error", zap.Error(err), zap.String("project_id", projectID))
		return
	}
	// the type of standard work, or the first there is
	var typeID string
	for _, itemType := range lookups.Types {
		if itemType.Hidden || itemType.IsRequirement {
			continue
		}
		if typeID == "" || itemType.HierarchyLevel == 1 {
			typeID = itemType.ID
		}
		if itemType.HierarchyLevel == 1 {
			break
		}
	}
	if typeID == "" {
		return
	}

	for _, step := range onboarding.Steps {
		input := thunderdome.ItemInput{
			Title: step.Text, TypeID: typeID, AssigneeIDs: []string{onboarding.Member.ID}, EndDate: step.DueOn,
			ActorID: starterID, ActorIsAdmin: userType == thunderdome.AdminUserType,
		}
		if len(step.Link) > 0 && step.Link[0] != '/' {
			input.ExternalReferenceLink = step.Link
		}
		if err := input.Normalize(); err != nil {
			continue
		}
		item, err := s.WorkItemDataSvc.CreateItem(ctx, projectID, starterID, input)
		if err == nil {
			err = s.OnboardingDataSvc.OnboardingSetStepWorkItem(ctx, onboarding.ID, step.ID, projectID, item.ID)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("onboarding work item error", zap.Error(err), zap.String("project_id", projectID),
				zap.String("onboarding_id", onboarding.ID))
			continue
		}
		step.ProjectID, step.WorkItemID = projectID, item.ID
	}
}

// handleOnboardingStart handles starting an onboarding checklist for a member of a team
//
//	@Summary		Start Onboarding Checklist
//	@Description	Starts a checklist for a member of the team from a template the team can use, which admins of the team may do. The steps are copied from the template, a due offset becoming a due date from today. A buddy who follows along can be named, and a project to make a work item in for each step, assigned to the member.
//	@Tags			onboarding
//	@Accept			json
//	@Produce		json
//	@Param			teamId		path	string						true	"the team ID"
//	@Param			onboarding	body	onboardingStartRequestBody	true	"who it is for"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Onboarding}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/onboarding [post]
func (s *Service) handleOnboardingStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}
		var body onboardingStartRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)

		if body.ProjectID != "" && !s.onboardingProject(w, r, body.ProjectID, body.UserID) {
			return
		}

		onboarding, err := s.OnboardingDataSvc.OnboardingStart(ctx, ids[0], userID, thunderdome.OnboardingStartInput{
			TemplateID: body.TemplateID, UserID: body.UserID, BuddyID: body.BuddyID, ProjectID: body.ProjectID,
		})
		if err != nil {
			s.onboardingFailure(w, r, "handleOnboardingStart", err)
			return
		}
		if body.ProjectID != "" {
			s.onboardingWorkItems(ctx, onboarding, body.ProjectID, userID, userType)
		}

		web.Success(w, http.StatusOK, onboarding, nil)
	}
}

// handleOnboardingStepDone handles checking a step of an onboarding checklist off, or putting it back
//
//	@Summary		Set Onboarding Step Done
//	@Description	Checks a step of a checklist off or puts it back, which the new member, the buddy and admins of the team may do. The checklist is complete once every step is.
//	@Tags			onboarding
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path	string							true	"the team ID"
//	@Param			onboardingId	path	string							true	"the checklist ID"
//	@Param			stepId			path	string							true	"the step ID"
//	@Param			step			body	onboardingStepDoneRequestBody	true	"whether it is done"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Onboarding}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/onboarding/{onboardingId}/steps/{stepId} [put]
func (s *Service) handleOnboardingStepDone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "teamId", "onboardingId", "stepId")
		if !ok {
			return
		}
		var body onboardingStepDoneRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		current, err := s.OnboardingDataSvc.OnboardingGet(ctx, ids[0], ids[1])
		if err != nil {
			s.onboardingFailure(w, r, "handleOnboardingStepDone", err)
			return
		}
		follows := []string{current.Member.ID}
		if current.Buddy != nil {
			follows = append(follows, current.Buddy.ID)
		}
		if !isTeamManager(ctx) && !slices.Contains(follows, userID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_ONBOARDING_PARTICIPANT"))
			return
		}

		updated, err := s.OnboardingDataSvc.OnboardingSetStep(ctx, ids[0], ids[1], ids[2], body.Done, userID)
		if err != nil {
			s.onboardingFailure(w, r, "handleOnboardingStepDone", err)
			return
		}

		web.Success(w, http.StatusOK, updated, nil)
	}
}

// handleOnboardingDelete handles removing an onboarding checklist
//
//	@Summary		Delete Onboarding Checklist
//	@Description	Removes a checklist of a team, which admins of the team may do
//	@Tags			onboarding
//	@Produce		json
//	@Param			teamId			path	string	true	"the team ID"
//	@Param			onboardingId	path	string	true	"the checklist ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/onboarding/{onboardingId} [delete]
func (s *Service) handleOnboardingDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId", "onboardingId")
		if !ok {
			return
		}

		if err := s.OnboardingDataSvc.OnboardingDelete(r.Context(), ids[0], ids[1]); err != nil {
			s.onboardingFailure(w, r, "handleOnboardingDelete", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
