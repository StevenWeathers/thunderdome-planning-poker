package workitems

import (
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// itemPageMaxLimit is the most work items one request returns
	itemPageMaxLimit = 1000
	// itemHistoryMaxLimit is the most history entries one request returns
	itemHistoryMaxLimit = 100
)

type ItemRequestBody struct {
	ParentID    string `json:"parentId" validate:"omitempty,uuid"`
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	TypeID      string `json:"typeId" validate:"required,uuid"`
	// StatusID may be left empty to use the first status offered when creating, or keep the current one
	StatusID    string `json:"statusId" validate:"omitempty,uuid"`
	PriorityID  string `json:"priorityId" validate:"omitempty,uuid"`
	StoryPoints string `json:"storyPoints"`
	// OriginalEstimateHours is 0 for none
	OriginalEstimateHours float64 `json:"originalEstimateHours"`
	// TechDebt flags the work as paying down tech debt, DebtImpact and DebtEffort rate it as low, medium or high
	TechDebt   bool   `json:"techDebt"`
	DebtImpact string `json:"debtImpact" validate:"omitempty,oneof=low medium high"`
	DebtEffort string `json:"debtEffort" validate:"omitempty,oneof=low medium high"`
	// StartDate and EndDate are YYYY-MM-DD
	StartDate             string   `json:"startDate"`
	EndDate               string   `json:"endDate"`
	ExternalReferenceID   string   `json:"externalReferenceId"`
	ExternalReferenceLink string   `json:"externalReferenceLink"`
	AssigneeIDs           []string `json:"assigneeIds" validate:"dive,uuid"`
	// ReporterID may be left empty to name whoever creates the item, or keep the current reporter
	ReporterID string   `json:"reporterId" validate:"omitempty,uuid"`
	Labels     []string `json:"labels"`
	// ReleaseID may be left out to keep the current release, or when creating to take the parent's. Empty puts the item
	// in no release.
	ReleaseID *string `json:"releaseId"`
	// SprintID is kept, inherited or cleared as ReleaseID is
	SprintID *string `json:"sprintId"`
	// CooldownSprintID is the sprint whose cooldown the item is in, kept when left out. It takes the item out of its
	// sprint.
	CooldownSprintID *string `json:"cooldownSprintId"`
	// TemplateID is the item template a new item is made from, which adds its sub-items. Updating ignores it.
	TemplateID string `json:"templateId" validate:"omitempty,uuid"`
	// CustomFields are the values of the project's custom fields for a new item, by field ID. Updating ignores them.
	CustomFields map[string]any `json:"customFields" validate:"max=50"`
	// SkillIDs are up to 10 skills of the organization's catalog that the item needs, left out to keep those it has
	SkillIDs *[]string `json:"skillIds"`
} //	@name	http.itemRequestBody

// ItemPatchRequestBody holds the fields of a work item to change, those left out stay as they are
type ItemPatchRequestBody struct {
	// ParentID is empty to remove the parent
	ParentID    *string `json:"parentId"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	TypeID      *string `json:"typeId"`
	StatusID    *string `json:"statusId"`
	PriorityID  *string `json:"priorityId"`
	StoryPoints *string `json:"storyPoints"`
	// OriginalEstimateHours is 0 to clear it
	OriginalEstimateHours *float64 `json:"originalEstimateHours"`
	// TechDebt flags or unflags the items, DebtImpact and DebtEffort are low, medium, high or empty to clear
	TechDebt   *bool   `json:"techDebt"`
	DebtImpact *string `json:"debtImpact"`
	DebtEffort *string `json:"debtEffort"`
	// StartDate and EndDate are YYYY-MM-DD
	StartDate             *string   `json:"startDate"`
	EndDate               *string   `json:"endDate"`
	ExternalReferenceID   *string   `json:"externalReferenceId"`
	ExternalReferenceLink *string   `json:"externalReferenceLink"`
	AssigneeIDs           *[]string `json:"assigneeIds"`
	ReporterID            *string   `json:"reporterId"`
	Labels                *[]string `json:"labels"`
	// SkillIDs replaces the skills the item needs, up to 10 of the organization's catalog
	SkillIDs *[]string `json:"skillIds"`
	// ReleaseID and SprintID are empty to take the item out of its release or sprint
	ReleaseID *string `json:"releaseId"`
	SprintID  *string `json:"sprintId"`
	// CooldownSprintID is empty to take the item out of its cooldown
	CooldownSprintID *string `json:"cooldownSprintId"`
} //	@name	http.itemPatchRequestBody

// itemPatch reads and validates the changes to a work item in the request body
func (s *Service) itemPatch(w http.ResponseWriter, r *http.Request) (thunderdome.ItemPatch, bool) {
	var patch thunderdome.ItemPatch
	var body ItemPatchRequestBody
	if !web.DecodeBody(w, r, &body) {
		return patch, false
	}
	if body.Title != nil {
		*body.Title = strings.TrimSpace(*body.Title)
	}

	invalid := func(value *string, rules string) error {
		if value == nil {
			return nil
		}

		return validate.Var(*value, rules)
	}
	errs := []error{
		invalid(body.Title, "required"), invalid(body.TypeID, "required,uuid"),
		invalid(body.ParentID, "omitempty,uuid"), invalid(body.StatusID, "omitempty,uuid"),
		invalid(body.PriorityID, "omitempty,uuid"), invalid(body.ReporterID, "omitempty,uuid"),
		invalid(body.ReleaseID, "omitempty,uuid"), invalid(body.SprintID, "omitempty,uuid"),
		invalid(body.CooldownSprintID, "omitempty,uuid"),
	}
	if body.AssigneeIDs != nil {
		errs = append(errs, validate.Var(*body.AssigneeIDs, "dive,uuid"))
	}
	if body.SkillIDs != nil {
		errs = append(errs, validate.Var(*body.SkillIDs, "dive,uuid"))
	}
	if err := errors.Join(errs...); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return patch, false
	}

	patch = thunderdome.ItemPatch{
		ParentID: body.ParentID, Title: body.Title, Description: body.Description, TypeID: body.TypeID,
		StatusID: body.StatusID, PriorityID: body.PriorityID, StoryPoints: body.StoryPoints,
		StartDate: body.StartDate, EndDate: body.EndDate, ExternalReferenceID: body.ExternalReferenceID,
		ExternalReferenceLink: body.ExternalReferenceLink, AssigneeIDs: body.AssigneeIDs,
		ReporterID: body.ReporterID, Labels: body.Labels, ReleaseID: body.ReleaseID, SprintID: body.SprintID,
		CooldownSprintID:      body.CooldownSprintID,
		OriginalEstimateHours: body.OriginalEstimateHours, SkillIDs: body.SkillIDs,
		TechDebt: body.TechDebt, DebtImpact: body.DebtImpact, DebtEffort: body.DebtEffort,
	}
	patch.ActorID, _ = r.Context().Value(web.ContextKeyUserID).(string)
	userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
	patch.ActorIsAdmin = userType == thunderdome.AdminUserType
	patch.ActorIsProjectAdmin = access.ContextIsProjectAdmin(r.Context())

	return patch, true
}

// handleProjectItemPatch changes some of a work item's fields
//
//	@Summary		Patch Project Item
//	@Description	changes the fields of a work item that are sent, leaving the others as they are
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			item		body		ItemPatchRequestBody	true	"the fields to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId} [patch]
func (s *Service) handleProjectItemPatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		patch, ok := s.itemPatch(w, r)
		if !ok {
			return
		}

		item, err := s.WorkItemDataSvc.PatchItem(r.Context(), ids[0], ids[1], patch)
		if err != nil {
			s.failures().WorkItem(w, r, "patch item", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

type itemRankRequestBody struct {
	// AfterID is the item to place this one directly after
	AfterID string `json:"afterId" validate:"omitempty,uuid"`
	// BeforeID is the item to place this one before, used when there is no AfterID
	BeforeID string `json:"beforeId" validate:"required_without=AfterID,omitempty,uuid"`
} //	@name	http.itemRankRequestBody

type itemMoveRequestBody struct {
	// StatusID is the status to give the item, empty to keep its own
	StatusID string `json:"statusId" validate:"required_without_all=AfterID BeforeID,omitempty,uuid"`
	// AfterID is the item to place this one directly after
	AfterID string `json:"afterId" validate:"omitempty,uuid"`
	// BeforeID is the item to place this one before, used when there is no AfterID
	BeforeID string `json:"beforeId" validate:"omitempty,uuid"`
} //	@name	http.itemMoveRequestBody

// ItemInput reads and validates the work item in the request body
func (s *Service) ItemInput(w http.ResponseWriter, r *http.Request) (thunderdome.ItemInput, bool) {
	var input thunderdome.ItemInput
	var body ItemRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	body.Title = strings.TrimSpace(body.Title)
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	if body.SkillIDs != nil {
		if err := validate.Var(*body.SkillIDs, "dive,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return input, false
		}
	}
	for _, id := range []*string{body.ReleaseID, body.SprintID, body.CooldownSprintID} {
		if id == nil {
			continue
		}
		if err := validate.Var(*id, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return input, false
		}
	}

	input = thunderdome.ItemInput{
		ParentID: body.ParentID, Title: body.Title, Description: body.Description, TypeID: body.TypeID,
		StatusID: body.StatusID, PriorityID: body.PriorityID, StoryPoints: body.StoryPoints,
		StartDate: body.StartDate, EndDate: body.EndDate, ExternalReferenceID: body.ExternalReferenceID,
		ExternalReferenceLink: body.ExternalReferenceLink, AssigneeIDs: body.AssigneeIDs,
		ReporterID: body.ReporterID, Labels: body.Labels, ReleaseID: body.ReleaseID,
		SprintID: body.SprintID, CooldownSprintID: body.CooldownSprintID, TemplateID: body.TemplateID, OriginalEstimateHours: body.OriginalEstimateHours,
		TechDebt: body.TechDebt, DebtImpact: body.DebtImpact, DebtEffort: body.DebtEffort,
		CustomFields: body.CustomFields, SkillIDs: body.SkillIDs,
	}
	input.ActorID, _ = r.Context().Value(web.ContextKeyUserID).(string)
	userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
	input.ActorIsAdmin = userType == thunderdome.AdminUserType
	input.ActorIsProjectAdmin = access.ContextIsProjectAdmin(r.Context())
	if err := input.Normalize(); err != nil {
		s.failures().WorkItem(w, r, "validate item", err)
		return input, false
	}

	return input, true
}

type itemBulkRequestBody struct {
	// ItemIDs holds at most thunderdome.ItemBulkMaxItems
	ItemIDs []string `json:"itemIds" validate:"required,min=1,dive,uuid"`
	// StatusID, ReleaseID, SprintID and AssigneeIDs are left out to keep what each item has
	StatusID *string `json:"statusId"`
	// ReleaseID and SprintID are empty to take the items out of their release or sprint
	ReleaseID *string `json:"releaseId"`
	SprintID  *string `json:"sprintId"`
	// CooldownSprintID is empty to take the item out of its cooldown
	CooldownSprintID *string `json:"cooldownSprintId"`
	// AssigneeIDs replaces the assignees, empty unassigns everyone
	AssigneeIDs *[]string `json:"assigneeIds"`
	// TypeID is the type to give the items, left out to keep what each has
	TypeID *string `json:"typeId"`
	// PriorityID and ParentID are empty to take the priority or parent off the items
	PriorityID *string `json:"priorityId"`
	ParentID   *string `json:"parentId"`
	// StartDate and EndDate are YYYY-MM-DD, empty to clear them
	StartDate *string `json:"startDate"`
	EndDate   *string `json:"endDate"`
	// OriginalEstimateHours is 0 to clear the estimates
	OriginalEstimateHours *float64 `json:"originalEstimateHours"`
	// TechDebt flags or unflags the items, DebtImpact and DebtEffort are low, medium, high or empty to clear
	TechDebt   *bool   `json:"techDebt"`
	DebtImpact *string `json:"debtImpact"`
	DebtEffort *string `json:"debtEffort"`
	// CustomFields are the values to set by field ID, null clearing a field
	CustomFields map[string]any `json:"customFields" validate:"max=50"`
	AddLabels    []string       `json:"addLabels" validate:"max=10"`
	RemoveLabels []string       `json:"removeLabels" validate:"max=100"`
	// Archive archives the items and those under them, after any other changes
	Archive bool `json:"archive"`
} //	@name	http.itemBulkRequestBody

// handleProjectItemBulk changes several work items at once
//
//	@Summary		Bulk Change Project Items
//	@Description	makes the same changes to up to 500 work items, or archives them. They can be given a
//	@Description	status, type, priority, parent, release, sprint, assignees, dates, original estimate and custom field values, and
//	@Description	labels can be added or removed. Nothing changes when any item can't be changed.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			change		body		itemBulkRequestBody	true	"the items and what to change"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-bulk [put]
func (s *Service) handleProjectItemBulk() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body itemBulkRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}

		errs := []error{validate.Struct(body)}
		if len(body.ItemIDs) > thunderdome.ItemBulkMaxItems {
			errs = append(errs, errors.New("too many items"))
		}
		for value, rules := range map[*string]string{
			body.StatusID: "required,uuid", body.ReleaseID: "omitempty,uuid", body.SprintID: "omitempty,uuid",
			body.CooldownSprintID: "omitempty,uuid",
			body.TypeID:           "required,uuid", body.PriorityID: "omitempty,uuid", body.ParentID: "omitempty,uuid",
		} {
			if value != nil {
				errs = append(errs, validate.Var(*value, rules))
			}
		}
		if body.AssigneeIDs != nil {
			errs = append(errs, validate.Var(*body.AssigneeIDs, "max=20,dive,uuid"))
		}

		change := thunderdome.ItemBulkChange{
			StatusID: body.StatusID, ReleaseID: body.ReleaseID, SprintID: body.SprintID,
			CooldownSprintID: body.CooldownSprintID,
			AssigneeIDs:      body.AssigneeIDs, AddLabels: body.AddLabels, RemoveLabels: body.RemoveLabels,
			Archive: body.Archive, TypeID: body.TypeID, PriorityID: body.PriorityID, ParentID: body.ParentID,
			StartDate: body.StartDate, EndDate: body.EndDate, OriginalEstimateHours: body.OriginalEstimateHours,
			TechDebt: body.TechDebt, DebtImpact: body.DebtImpact, DebtEffort: body.DebtEffort,
			CustomFields: body.CustomFields,
		}
		if !change.Edits() && !change.Archive {
			errs = append(errs, errors.New("nothing to change"))
		}
		if err := errors.Join(errs...); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		change.ActorID, _ = r.Context().Value(web.ContextKeyUserID).(string)
		userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
		change.ActorIsAdmin = userType == thunderdome.AdminUserType
		change.ActorIsProjectAdmin = access.ContextIsProjectAdmin(r.Context())

		if err := s.WorkItemDataSvc.ChangeItems(r.Context(), ids[0], body.ItemIDs, change); err != nil {
			s.failures().WorkItem(w, r, "bulk change items", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectWorkSummary counts a project's work items by how far along they are
//
//	@Summary		Get Project Work Summary
//	@Description	counts the active work items by the category of their status, adding up their story points
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemProgress}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/work-summary [get]
func (s *Service) handleGetProjectWorkSummary() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		summary, err := s.WorkItemDataSvc.GetWorkSummary(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get work summary", err)
			return
		}

		web.Success(w, http.StatusOK, summary, nil)
	}
}

// handleGetProjectEpicTimeline gives what the project timeline draws on its epics
//
//	@Summary		Get Project Epic Timeline
//	@Description	gives the progress of the work directly under each epic and which epics block which, by item ID
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.EpicTimeline}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/epic-timeline [get]
func (s *Service) handleGetProjectEpicTimeline() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		timeline, err := s.WorkItemDataSvc.GetEpicTimeline(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get epic timeline", err)
			return
		}

		web.Success(w, http.StatusOK, timeline, nil)
	}
}

// handleGetProjectItemOptions gets the types, statuses and priorities of a project's work items
//
//	@Summary		Get Project Item Options
//	@Description	get the item types, statuses and priorities of a project, hidden entries are not for new use
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-options [get]
func (s *Service) handleGetProjectItemOptions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		lookups, err := s.WorkItemDataSvc.GetProjectItemLookups(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get project item options", err)
			return
		}

		web.Success(w, http.StatusOK, lookups, nil)
	}
}

// handleGetProjectAssignableUsers gets who a project's work items can be assigned to
//
//	@Summary		Get Project Assignable Users
//	@Description	get everyone with access to the project, who its work items can be assigned to
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemAssignee}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/assignable-users [get]
func (s *Service) handleGetProjectAssignableUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		users, err := s.WorkItemDataSvc.GetItemAssignableUsers(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get assignable users", err)
			return
		}

		web.Success(w, http.StatusOK, users, nil)
	}
}

// handleGetProjectItems gets a page of a project's work items
//
//	@Summary		Get Project Items
//	@Description	get a project's work items in rank order unless sorted otherwise, without their descriptions
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId			path		string	true	"the project ID"
//	@Param			limit				query		int		false	"Max number of results to return, at most 1000"
//	@Param			offset				query		int		false	"Starting point to return rows from"
//	@Param			typeId				query		string	false	"only items of this type"
//	@Param			statusId			query		string	false	"only items with this status"
//	@Param			priorityId			query		string	false	"only items with this priority"
//	@Param			assigneeId			query		string	false	"only items assigned to this user"
//	@Param			reporterId			query		string	false	"only items raised by this user"
//	@Param			parentId			query		string	false	"only children of this item"
//	@Param			level				query		int		false	"only items of types on this level: 0 epic, 1 standard, 2 sub-task"
//	@Param			label				query		string	false	"only items with this label"
//	@Param			search				query		string	false	"words in the key, title, external reference, description or comments"
//	@Param			archived			query		bool	false	"the archived items instead of the active ones"
//	@Param			open				query		bool	false	"only unfinished items"
//	@Param			flagged				query		bool	false	"only flagged items"
//	@Param			unmetAcceptance		query		bool	false	"only items with acceptance criteria that are not met"
//	@Param			techDebt			query		bool	false	"only items flagged as tech debt"
//	@Param			approval			query		string	false	"only requirements in this state of sign off: draft, in_review, approved or changes_requested"
//	@Param			scheduledFrom		query		string	false	"only items planned on or after this day, YYYY-MM-DD, by their start and end dates"
//	@Param			scheduledTo			query		string	false	"only items planned on or before this day, YYYY-MM-DD"
//	@Param			unscheduled			query		bool	false	"only items with no start or end date"
//	@Param			cooldownSprintId	query		string	false	"items in the cooldown after this sprint"
//	@Param			hideOldDone			query		bool	false	"leave out the done items the board hides: those of completed sprints, and others done longer than the board settings say"
//	@Param			hideBacklog			query		bool	false	"leave out the items in a backlog status of the board settings, unless one sprint's items are asked for"
//	@Param			hideUnbetPitches	query		bool	false	"leave out the pitches that are in no sprint, and everything under them, as backlogs and boards do"
//	@Param			boardId				query		string	false	"the board whose settings hideOldDone, hideBacklog and stage follow, the default board when not given. Its filters narrow the list over those asked for."
//	@Param			stage				query		string	false	"backlog for the items in a backlog status, ready for the other To do ones"
//	@Param			cf.{fieldId}		query		string	false	"only items whose custom field has this value: a word for text or a web address, a choice or one of several choices, a user ID for a person, true or false for a checkbox, and for a number or date one value or a range written 5..10, 5.. or ..10. Up to 10 fields at once"
//	@Param			query				query		string	false	"a query for what the filters can't say, such as type in (Bug, Story) AND (assignee = me() OR reporter = me()) AND updated >= -7d ORDER BY priority DESC. It narrows the list beside the other parameters, and its ORDER BY replaces sort. At most 1000 characters. See the Projects guide."
//	@Param			tz					query		string	false	"the IANA time zone, such as Europe/Paris, that the days of a query are in, UTC when not given"
//	@Param			sort				query		string	false	"rank, key, title, type, status, priority, points, assignee, sprint, release, startDate, endDate, created or updated, which alone lists the most recently changed first, or cf.{fieldId} for a custom field"
//	@Param			order				query		string	false	"asc or desc, for the sort"
//	@Param			groupBy				query		string	false	"type, status, priority, assignee, sprint, release or parent, listed first, or cf.{fieldId} for a choice or checkbox custom field"
//	@Success		200					{object}	http.standardJsonResponse{data=[]thunderdome.Item}
//	@Failure		400					{object}	http.standardJsonResponse{}
//	@Failure		500					{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items [get]
func (s *Service) handleGetProjectItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, itemPageMaxLimit)

		query := r.URL.Query()
		// a board's own filters narrow what it lists, over what the request asks for
		if boardID := query.Get("boardId"); boardID != "" && validate.Var(boardID, "uuid") == nil {
			board, err := s.WorkItemDataSvc.GetBoard(r.Context(), ids[0], boardID)
			if err != nil {
				s.failures().WorkItem(w, r, "get board", err)
				return
			}
			var boardFilters map[string]string
			if len(board.Filters) > 0 && json.Unmarshal(board.Filters, &boardFilters) == nil {
				query = maps.Clone(query)
				for name, value := range boardFilters {
					if slices.Contains(thunderdome.BoardFilterNames, name) {
						query.Set(name, value)
					}
				}
			}
		}
		filter := thunderdome.ItemFilter{
			BoardID: query.Get("boardId"),
			TypeID:  query.Get("typeId"), StatusID: query.Get("statusId"), PriorityID: query.Get("priorityId"),
			AssigneeID: query.Get("assigneeId"), ParentID: query.Get("parentId"), ReporterID: query.Get("reporterId"),
			Label: strings.TrimSpace(query.Get("label")), Search: strings.TrimSpace(query.Get("search")),
			Archived: query.Get("archived") == "true", ReleaseID: query.Get("releaseId"),
			SprintID: query.Get("sprintId"), CooldownSprintID: query.Get("cooldownSprintId"),
			Backlog: query.Get("backlog") == "true",
			Level:   query.Get("level"), Open: query.Get("open") == "true",
			Flagged: query.Get("flagged") == "true", TechDebt: query.Get("techDebt") == "true", UnmetAcceptance: query.Get("unmetAcceptance") == "true", Approval: query.Get("approval"), Scored: query.Get("scored"), MinScore: strings.TrimSpace(query.Get("minScore")), Sort: query.Get("sort"), GroupBy: query.Get("groupBy"),
			Descending: query.Get("order") == "desc", HideOldDone: query.Get("hideOldDone") == "true",
			HideBacklog: query.Get("hideBacklog") == "true", Stage: query.Get("stage"),
			HideUnbetPitches: query.Get("hideUnbetPitches") == "true",
			ScheduledFrom:    query.Get("scheduledFrom"), ScheduledTo: query.Get("scheduledTo"),
			Unscheduled: query.Get("unscheduled") == "true",
		}
		filter.Query = strings.TrimSpace(query.Get("query"))
		filter.QueryTimeZone = query.Get("tz")
		filter.QueryUserID, _ = r.Context().Value(web.ContextKeyUserID).(string)
		for name, values := range query {
			if _, ok := thunderdome.ParseCustomFieldRef(name); ok && len(values) > 0 && strings.TrimSpace(values[0]) != "" {
				if filter.CustomFields == nil {
					filter.CustomFields = make(map[string]string)
				}
				ref, _ := thunderdome.ParseCustomFieldRef(name)
				filter.CustomFields[thunderdome.CustomFieldRef(ref)] = strings.TrimSpace(values[0])
			}
		}
		sortField, sortsByField := thunderdome.ParseCustomFieldRef(filter.Sort)
		groupField, groupsByField := thunderdome.ParseCustomFieldRef(filter.GroupBy)
		if sortsByField {
			filter.Sort = thunderdome.CustomFieldRef(sortField)
		}
		if groupsByField {
			filter.GroupBy = thunderdome.CustomFieldRef(groupField)
		}
		if !slices.Contains([]string{"", "asc", "desc"}, query.Get("order")) ||
			!slices.Contains([]string{"", thunderdome.ItemStageBacklog, thunderdome.ItemStageReady}, filter.Stage) ||
			(filter.Sort != "" && !sortsByField && !slices.Contains(thunderdome.ItemSorts, filter.Sort)) ||
			(filter.GroupBy != "" && !groupsByField && !slices.Contains(thunderdome.ItemGroups, filter.GroupBy)) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid sort, order or groupBy"))
			return
		}
		// updated alone has always meant the newest first
		if filter.Sort == "updated" && query.Get("order") == "" {
			filter.Sort, filter.RecentFirst = "", true
		}
		if err := validate.Var(filter.Level, "omitempty,oneof=0 1 2"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Var(filter.CooldownSprintID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if filter.SprintID != thunderdome.ItemFilterNoSprint {
			if err := validate.Var(filter.SprintID, "omitempty,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		if filter.ReleaseID != thunderdome.ItemFilterNoRelease {
			if err := validate.Var(filter.ReleaseID, "omitempty,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		for _, id := range []string{
			filter.TypeID, filter.StatusID, filter.PriorityID, filter.AssigneeID, filter.ParentID, filter.ReporterID,
		} {
			if err := validate.Var(id, "omitempty,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		for _, day := range []string{filter.ScheduledFrom, filter.ScheduledTo} {
			if _, err := time.Parse(time.DateOnly, day); day != "" && err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid scheduledFrom or scheduledTo"))
				return
			}
		}
		if err := validate.Var(filter.Scored, "omitempty,oneof=true false"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid scored"))
			return
		}
		if minScore, err := strconv.ParseFloat(filter.MinScore, 64); filter.MinScore != "" && (err != nil || math.IsNaN(minScore) || math.IsInf(minScore, 0)) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid minScore"))
			return
		}
		if err := validate.Var(filter.Label+filter.Search, "max=305"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		items, count, err := s.WorkItemDataSvc.ListItems(r.Context(), ids[0], filter, limit, offset)
		if err != nil {
			s.failures().WorkItem(w, r, "list items", err)
			return
		}

		web.Success(w, http.StatusOK, items, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleGetProjectItem gets one of a project's work items
//
//	@Summary		Get Project Item
//	@Description	get a work item
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId} [get]
func (s *Service) handleGetProjectItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		item, err := s.WorkItemDataSvc.GetItem(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "get item", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleProjectItemCreate creates a work item
//
//	@Summary		Create Project Item
//	@Description	creates a work item at the end of the project's order
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string			true	"the project ID"
//	@Param			item		body		ItemRequestBody	true	"the new item"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items [post]
func (s *Service) handleProjectItemCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.ItemInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		item, err := s.WorkItemDataSvc.CreateItem(r.Context(), ids[0], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "create item", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleProjectItemUpdate updates a work item
//
//	@Summary		Update Project Item
//	@Description	replaces the values of a work item, fields left out are cleared except the status
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string			true	"the project ID"
//	@Param			itemId		path		string			true	"the item ID"
//	@Param			item		body		ItemRequestBody	true	"the item"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId} [put]
func (s *Service) handleProjectItemUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		input, ok := s.ItemInput(w, r)
		if !ok {
			return
		}

		item, err := s.WorkItemDataSvc.UpdateItem(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failures().WorkItem(w, r, "update item", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleProjectItemDelete deletes a work item
//
//	@Summary		Delete Project Item
//	@Description	deletes a work item, only for project admins and its creator. Its children are kept.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId} [delete]
func (s *Service) handleProjectItemDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.DeleteItem(ctx, ids[0], ids[1], userID, access.ContextIsProjectAdmin(ctx)); err != nil {
			s.failures().WorkItem(w, r, "delete item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemArchive archives a work item
//
//	@Summary		Archive Project Item
//	@Description	archives a work item and the items under it, keeping them and their history. Archived items are left out
//	@Description	of listings and are read only until restored.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/archive [put]
func (s *Service) handleProjectItemArchive() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.ArchiveItem(r.Context(), ids[0], ids[1], userID); err != nil {
			s.failures().WorkItem(w, r, "archive item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemRestore restores an archived work item
//
//	@Summary		Restore Project Item
//	@Description	restores an archived work item along with the items archived with it, once its parent is not archived
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/restore [put]
func (s *Service) handleProjectItemRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.RestoreItem(r.Context(), ids[0], ids[1], userID); err != nil {
			s.failures().WorkItem(w, r, "restore item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemRank moves a work item within the project's order
//
//	@Summary		Rank Project Item
//	@Description	moves a work item directly after or before another
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			itemId		path		string				true	"the item ID"
//	@Param			rank		body		itemRankRequestBody	true	"where to move it"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}	"someone else is dragging the item"
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/rank [put]
func (s *Service) handleProjectItemRank() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemRankRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.WorkItemDataSvc.RankItem(r.Context(), ids[0], ids[1], body.AfterID, body.BeforeID); err != nil {
			s.failures().WorkItem(w, r, "rank item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemMove changes a work item's status, place in the order, or both
//
//	@Summary		Move Project Item
//	@Description	changes a work item's status and place in the project's order in one step, as on a board
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			itemId		path		string				true	"the item ID"
//	@Param			move		body		itemMoveRequestBody	true	"the new status and neighbors"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}	"someone else is dragging the item"
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/move [put]
func (s *Service) handleProjectItemMove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemMoveRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		err := s.WorkItemDataSvc.MoveItem(r.Context(), ids[0], ids[1], userID, body.StatusID, body.AfterID,
			body.BeforeID)
		if err != nil {
			s.failures().WorkItem(w, r, "move item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectItemHistory gets the changes made to a work item
//
//	@Summary		Get Project Item History
//	@Description	get the changes made to a work item, newest first, one entry for each field changed
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			limit		query		int		false	"Max number of results to return, at most 100"
//	@Param			offset		query		int		false	"Starting point to return rows from"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemHistoryEntry}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/history [get]
func (s *Service) handleGetProjectItemHistory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, itemHistoryMaxLimit)

		entries, count, err := s.WorkItemDataSvc.ListItemHistory(r.Context(), ids[0], ids[1], limit, offset)
		if err != nil {
			s.failures().WorkItem(w, r, "list item history", err)
			return
		}

		web.Success(w, http.StatusOK, entries, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleGetProjectItemLabels gets the labels in use on a project's work items
//
//	@Summary		Get Project Item Labels
//	@Description	get the labels the project's work items use, to suggest when labelling
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]string}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-labels [get]
func (s *Service) handleGetProjectItemLabels() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		labels, err := s.WorkItemDataSvc.ListItemLabels(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list item labels", err)
			return
		}

		web.Success(w, http.StatusOK, labels, nil)
	}
}

// handleGetProjectReporterCandidates searches who can be named as the reporter of a work item
//
//	@Summary		Search Reporter Candidates
//	@Description	search by name who can be named reporter: people with access to the project, and for members of its
//	@Description	organization everyone in the organization (the team, for a project without one)
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			search		query		string	false	"text in the name"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemAssignee}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/reporter-candidates [get]
func (s *Service) handleGetProjectReporterCandidates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		search := strings.TrimSpace(r.URL.Query().Get("search"))
		if err := validate.Var(search, "max=100"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)

		users, err := s.WorkItemDataSvc.SearchItemReporters(ctx, ids[0], userID, userType == thunderdome.AdminUserType,
			search)
		if err != nil {
			s.failures().WorkItem(w, r, "search item reporters", err)
			return
		}

		web.Success(w, http.StatusOK, users, nil)
	}
}
