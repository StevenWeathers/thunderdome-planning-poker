package http

import (
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemLookupRequestBody struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"max=500"`
	// Color is one of the item colors, or empty for none
	Color string `json:"color"`
	// SortOrder is a status's position or a priority's level, lower comes first
	SortOrder int `json:"sortOrder" validate:"min=0,max=100000"`
	// Category is a status's: todo (the default), in_progress or done
	Category string `json:"category"`
	// NotDelivered marks a done status as closing work without delivering it, ignored for other statuses
	NotDelivered bool `json:"notDelivered"`
}

type itemLookupHiddenRequestBody struct {
	Hidden *bool `json:"hidden" validate:"required"`
}

var itemLookupKinds = map[string]thunderdome.ItemLookupKind{
	"types":      thunderdome.ItemLookupType,
	"statuses":   thunderdome.ItemLookupStatus,
	"priorities": thunderdome.ItemLookupPriority,
}

// workItemErrors maps the work item domain errors to the response they get
var workItemErrors = []struct {
	err    error
	status int
	code   string
}{
	{thunderdome.ErrItemLookupNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrItemNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrItemLocked, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrImageNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrCommentNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrCommentEmpty, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCommentReplyInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCommentForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrCommentReactionInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCommentReactionNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrImageInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrImageTooLarge, http.StatusRequestEntityTooLarge, EINVALID},
	{thunderdome.ErrImageDimensions, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrImageQuotaReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrAttachmentNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrAttachmentInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrAttachmentTooLarge, http.StatusRequestEntityTooLarge, EINVALID},
	{thunderdome.ErrAttachmentQuotaReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrAttachmentForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrAttachmentsUnavailable, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemFlagInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCustomFieldNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrCustomFieldInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCustomFieldValueInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCustomFieldExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCustomFieldLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCustomFieldTeamInOrganization, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSessionRecordNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrSessionWorkItemExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSessionWorkItemNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrWebLinkNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrWebLinkInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrWebLinkExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrWebLinkLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrChecklistEntryNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrChecklistEntryInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrChecklistLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrChecklistNoSubItemType, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrChecklistEntryFromDefinition, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrAcceptanceCriterionNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrAcceptanceCriterionInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrAcceptanceLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrDefinitionCriterionNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrDefinitionInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrDefinitionLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrScoringInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrScoringFieldInUse, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCodeEventInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCodeWebhookNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrItemTemplateNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrItemTemplateInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemTemplateExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemTemplateLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemFormRateLimited, http.StatusTooManyRequests, EINVALID},
	{thunderdome.ErrAutomationInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrWebhookNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrWebhookDeliveryNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrWebhookInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrWebhookLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrWorklogNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrWorklogInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrWorklogForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrWorklogLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrTimesheetInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrProjectNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrProjectArchived, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemLookupExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemPriorityLevelExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemLookupInUse, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemLookupRequired, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemLookupInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemWorkflowInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemTransitionNotAllowed, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemExportInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrBoardLimitInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrBoardNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrBoardExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrBoardInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrBoardDefault, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrBoardLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCodeStatusRuleInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrBoardColumnModeInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrBoardHideDoneInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrBoardBacklogStatusInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemQueryInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrQueryViewNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrQueryViewInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrQueryViewExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrQueryViewLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrQueryViewForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrItemViewNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrItemViewInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemViewExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemViewLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemViewSharedLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemViewForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrItemMoveInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemMoveMappingRequired, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemDatesInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemLinkInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemTypeUnavailable, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemStatusUnavailable, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemPriorityUnavailable, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemParentInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemChildrenInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemAssigneeInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemSkillInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemRankInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemLabelInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrProjectLabelNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrProjectLabelInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrProjectLabelExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrProjectLabelLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemReporterInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemDeleteForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrItemArchived, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemParentArchived, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrRoadmapNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrRoadmapExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrRoadmapInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrRoadmapItemNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrRoadmapItemExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrRoadmapItemInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrRoadmapFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrRoadmapViewNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrRoadmapViewInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrRoadmapViewExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrRoadmapViewLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrRoadmapUpdateInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrForecastInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrReleaseNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrReleaseExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrReleaseInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrReleaseReleased, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrReleaseRemoveForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrSprintNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrSprintExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSprintInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrSprintCompleted, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSprintActive, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSprintNotActive, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSprintNotCompleted, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrSprintCapacityInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrWorkloadInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrSprintCapacityMemberInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemRelationNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrItemRelationInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemRelationExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemApprovalInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrItemApprovalUnavailable, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemApprovalNotReviewer, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrItemApprovalNotRequested, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrItemApprovalVersionChanged, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrDependencyScopeInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrGameItemInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrProjectTemplateNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrProjectTemplateExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrProjectTemplateInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrProjectTemplateTooManyItems, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrProjectTemplateSubscriptionRequired, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrIncidentNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrIncidentInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrIncidentEventNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrIncidentEventInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrIncidentLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrIncidentPostmortemInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrFeedbackPortalNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrFeedbackPortalInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrFeedbackSlugTaken, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrFeedbackPostNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrFeedbackPostInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrFeedbackPostClosed, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrFeedbackQueueFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrFeedbackCategoryNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrFeedbackCategoryInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrFeedbackCategoryExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrFeedbackLimitReached, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrFeedbackMergeInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrFeedbackLinkInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrFeedbackPostLinked, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrFeedbackRateLimited, http.StatusTooManyRequests, EINVALID},
	{thunderdome.ErrIncidentRunbookInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCatalogServiceNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrCatalogServiceExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCatalogServiceInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCatalogRelatedInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrGrowthNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrGrowthInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrGrowthReadOnly, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrGrowthFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCompetencyNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrCompetencyInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrCompetencyExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCompetencyLimit, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCompetencyLevelInUse, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrOneOnOneNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrOneOnOneInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrOneOnOneUnavailable, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrOneOnOneReadOnly, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrOneOnOneExists, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrOneOnOneFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrGoalNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrGoalInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrGoalUnavailable, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrGoalFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrGoalRollUp, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrObjectiveNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrObjectiveInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrObjectiveForbidden, http.StatusForbidden, EUNAUTHORIZED},
	{thunderdome.ErrObjectiveRelatedInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrObjectiveRelatedFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrObjectiveKeyResultsFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrCatalogRelatedFull, http.StatusConflict, ECONFLICT},
	{thunderdome.ErrInitiativeNotFound, http.StatusNotFound, ENOTFOUND},
	{thunderdome.ErrInitiativeInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrInitiativeItemInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrInitiativeTeamInvalid, http.StatusBadRequest, EINVALID},
	{thunderdome.ErrInitiativeItemsFull, http.StatusConflict, ECONFLICT},
}

// workItemFailure writes the response matching a work item data service error, logging unexpected ones
func (s *Service) workItemFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	// the message names the fields, for the person to fill in
	// the message says where the query went wrong
	var badQuery *thunderdome.ItemQueryError
	if errors.As(err, &badQuery) {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, badQuery.Error()))
		return
	}
	var required *thunderdome.ItemFieldsRequiredError
	if errors.As(err, &required) {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, required.Error()))
		return
	}
	var unmet *thunderdome.DefinitionUnmetError
	if errors.As(err, &unmet) {
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, unmet.Error()))
		return
	}
	var full *thunderdome.BoardColumnFullError
	if errors.As(err, &full) {
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, full.Error()))
		return
	}
	for _, known := range workItemErrors {
		if errors.Is(err, known.err) {
			s.Failure(w, r, known.status, Errorf(known.code, known.err.Error()))
			return
		}
	}

	ctx := r.Context()
	sessionUserID, _ := ctx.Value(contextKeyUserID).(string)
	s.Logger.Ctx(ctx).Error(action+" error", zap.Error(err),
		zap.String("session_user_id", sessionUserID),
		zap.String("organization_id", r.PathValue("orgId")),
		zap.String("department_id", r.PathValue("departmentId")),
		zap.String("team_id", r.PathValue("teamId")),
		zap.String("project_id", r.PathValue("projectId")),
		zap.String("item_id", r.PathValue("itemId")),
		zap.String("lookup_id", r.PathValue("lookupId")),
		zap.String("link_id", r.PathValue("linkId")),
		zap.String("release_id", r.PathValue("releaseId")),
		zap.String("roadmap_id", r.PathValue("roadmapId")),
		zap.String("sprint_id", r.PathValue("sprintId")),
		zap.String("comment_id", r.PathValue("commentId")),
		zap.String("worklog_id", r.PathValue("worklogId")))
	s.Failure(w, r, http.StatusInternalServerError, err)
}

// itemScope reads the owning organization, department, team or project from the route
func (s *Service) itemScope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.ItemScope, bool) {
	var scope thunderdome.ItemScope
	ids, ok := s.pathIDs(w, r, pathName)
	if !ok {
		return scope, false
	}

	switch pathName {
	case "projectId":
		scope.ProjectID = ids[0]
	case "teamId":
		scope.TeamID = ids[0]
	case "departmentId":
		scope.DepartmentID = ids[0]
	default:
		scope.OrganizationID = ids[0]
	}

	return scope, true
}

// itemLookupKind reads which list the route is for
func (s *Service) itemLookupKind(w http.ResponseWriter, r *http.Request) (thunderdome.ItemLookupKind, bool) {
	kind, ok := itemLookupKinds[r.PathValue("kind")]
	if !ok {
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrItemLookupNotFound.Error()))
	}

	return kind, ok
}

func (s *Service) listItemLookups(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.itemScope(w, r, pathName)
		if !ok {
			return
		}

		lookups, err := s.WorkItemDataSvc.GetItemLookups(r.Context(), scope)
		if err != nil {
			s.workItemFailure(w, r, "list item lookups", err)
			return
		}

		s.Success(w, r, http.StatusOK, lookups, nil)
	}
}

// saveItemLookup creates a custom entry, or updates it when the route includes its ID
func (s *Service) saveItemLookup(pathName string, update bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.itemScope(w, r, pathName)
		if !ok {
			return
		}
		kind, ok := s.itemLookupKind(w, r)
		if !ok {
			return
		}
		var id string
		if update {
			ids, ok := s.pathIDs(w, r, "lookupId")
			if !ok {
				return
			}
			id = ids[0]
		}

		var body itemLookupRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		body.Name = strings.TrimSpace(body.Name)
		body.Description = strings.TrimSpace(body.Description)
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		entry := &thunderdome.ItemLookup{
			ID: id, Name: body.Name, Description: body.Description, Color: body.Color,
			SortOrder: body.SortOrder, Category: body.Category,
			NotDelivered: body.NotDelivered,
		}
		if err := thunderdome.NormalizeItemLookup(entry); err != nil {
			s.workItemFailure(w, r, "save item lookup", err)
			return
		}

		var err error
		if update {
			err = s.WorkItemDataSvc.UpdateItemLookup(r.Context(), scope, kind, entry)
		} else {
			err = s.WorkItemDataSvc.CreateItemLookup(r.Context(), scope, kind, entry)
		}
		if err != nil {
			s.workItemFailure(w, r, "save item lookup", err)
			return
		}

		s.Success(w, r, http.StatusOK, entry, nil)
	}
}

func (s *Service) deleteItemLookup(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.itemScope(w, r, pathName)
		if !ok {
			return
		}
		kind, ok := s.itemLookupKind(w, r)
		if !ok {
			return
		}
		ids, ok := s.pathIDs(w, r, "lookupId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteItemLookup(r.Context(), scope, kind, ids[0]); err != nil {
			s.workItemFailure(w, r, "delete item lookup", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

func (s *Service) setItemLookupHidden(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.itemScope(w, r, pathName)
		if !ok {
			return
		}
		kind, ok := s.itemLookupKind(w, r)
		if !ok {
			return
		}
		ids, ok := s.pathIDs(w, r, "lookupId")
		if !ok {
			return
		}

		var body itemLookupHiddenRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if err := s.WorkItemDataSvc.SetItemLookupHidden(r.Context(), scope, kind, ids[0], *body.Hidden); err != nil {
			s.workItemFailure(w, r, "set item lookup hidden", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleGetOrganizationItemLookups gets an organization's item types, statuses and priorities
//
//	@Summary		Get Organization Item Lookups
//	@Description	get the item types, statuses and priorities available to an organization, including hidden ones
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups [get]
func (s *Service) handleGetOrganizationItemLookups() http.HandlerFunc {
	return s.listItemLookups("orgId")
}

// handleOrganizationItemLookupCreate creates a custom item type, status or priority for an organization
//
//	@Summary		Create Organization Item Lookup
//	@Description	creates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string					true	"the organization ID"
//	@Param			kind	path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry	body		itemLookupRequestBody	true	"the new entry"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400		{object}	standardJsonResponse{}
//	@Failure		409		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind} [post]
func (s *Service) handleOrganizationItemLookupCreate() http.HandlerFunc {
	return s.saveItemLookup("orgId", false)
}

// handleOrganizationItemLookupUpdate updates a custom item type, status or priority of an organization
//
//	@Summary		Update Organization Item Lookup
//	@Description	updates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string					true	"the organization ID"
//	@Param			kind		path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string					true	"the entry ID"
//	@Param			entry		body		itemLookupRequestBody	true	"the entry"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleOrganizationItemLookupUpdate() http.HandlerFunc {
	return s.saveItemLookup("orgId", true)
}

// handleOrganizationItemLookupDelete deletes a custom item type, status or priority of an organization
//
//	@Summary		Delete Organization Item Lookup
//	@Description	deletes a custom item type, status or priority that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			kind		path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string	true	"the entry ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleOrganizationItemLookupDelete() http.HandlerFunc {
	return s.deleteItemLookup("orgId")
}

// handleOrganizationItemLookupHidden hides or shows an item type, status or priority for an organization
//
//	@Summary		Hide Organization Item Lookup
//	@Description	stops or resumes offering an entry in the organization and everything under it
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string						true	"the organization ID"
//	@Param			kind		path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string						true	"the entry ID"
//	@Param			hidden		body		itemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleOrganizationItemLookupHidden() http.HandlerFunc {
	return s.setItemLookupHidden("orgId")
}

// handleGetDepartmentItemLookups gets a department's item types, statuses and priorities
//
//	@Summary		Get Department Item Lookups
//	@Description	get the item types, statuses and priorities available to a department, including hidden ones
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups [get]
func (s *Service) handleGetDepartmentItemLookups() http.HandlerFunc {
	return s.listItemLookups("departmentId")
}

// handleDepartmentItemLookupCreate creates a custom item type, status or priority for a department
//
//	@Summary		Create Department Item Lookup
//	@Description	creates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string					true	"the organization ID"
//	@Param			departmentId	path		string					true	"the department ID"
//	@Param			kind			path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry			body		itemLookupRequestBody	true	"the new entry"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind} [post]
func (s *Service) handleDepartmentItemLookupCreate() http.HandlerFunc {
	return s.saveItemLookup("departmentId", false)
}

// handleDepartmentItemLookupUpdate updates a custom item type, status or priority of a department
//
//	@Summary		Update Department Item Lookup
//	@Description	updates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string					true	"the organization ID"
//	@Param			departmentId	path		string					true	"the department ID"
//	@Param			kind			path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId		path		string					true	"the entry ID"
//	@Param			entry			body		itemLookupRequestBody	true	"the entry"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleDepartmentItemLookupUpdate() http.HandlerFunc {
	return s.saveItemLookup("departmentId", true)
}

// handleDepartmentItemLookupDelete deletes a custom item type, status or priority of a department
//
//	@Summary		Delete Department Item Lookup
//	@Description	deletes a custom item type, status or priority that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			kind			path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId		path		string	true	"the entry ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleDepartmentItemLookupDelete() http.HandlerFunc {
	return s.deleteItemLookup("departmentId")
}

// handleDepartmentItemLookupHidden hides or shows an item type, status or priority for a department
//
//	@Summary		Hide Department Item Lookup
//	@Description	stops or resumes offering an entry in the department and its teams
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string						true	"the organization ID"
//	@Param			departmentId	path		string						true	"the department ID"
//	@Param			kind			path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId		path		string						true	"the entry ID"
//	@Param			hidden			body		itemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleDepartmentItemLookupHidden() http.HandlerFunc {
	return s.setItemLookupHidden("departmentId")
}

// handleGetTeamItemLookups gets a team's item types, statuses and priorities
//
//	@Summary		Get Team Item Lookups
//	@Description	get the item types, statuses and priorities available to a team, including hidden ones
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups [get]
func (s *Service) handleGetTeamItemLookups() http.HandlerFunc {
	return s.listItemLookups("teamId")
}

// handleTeamItemLookupCreate creates a custom item type, status or priority for a team
//
//	@Summary		Create Team Item Lookup
//	@Description	creates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string					true	"the team ID"
//	@Param			kind	path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry	body		itemLookupRequestBody	true	"the new entry"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400		{object}	standardJsonResponse{}
//	@Failure		409		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind} [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind} [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind} [post]
func (s *Service) handleTeamItemLookupCreate() http.HandlerFunc {
	return s.saveItemLookup("teamId", false)
}

// handleTeamItemLookupUpdate updates a custom item type, status or priority of a team
//
//	@Summary		Update Team Item Lookup
//	@Description	updates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string					true	"the team ID"
//	@Param			kind		path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string					true	"the entry ID"
//	@Param			entry		body		itemLookupRequestBody	true	"the entry"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind}/{lookupId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleTeamItemLookupUpdate() http.HandlerFunc {
	return s.saveItemLookup("teamId", true)
}

// handleTeamItemLookupDelete deletes a custom item type, status or priority of a team
//
//	@Summary		Delete Team Item Lookup
//	@Description	deletes a custom item type, status or priority that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			kind		path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string	true	"the entry ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind}/{lookupId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleTeamItemLookupDelete() http.HandlerFunc {
	return s.deleteItemLookup("teamId")
}

// handleTeamItemLookupHidden hides or shows an item type, status or priority for a team
//
//	@Summary		Hide Team Item Lookup
//	@Description	stops or resumes offering an entry in the team's projects
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string						true	"the team ID"
//	@Param			kind		path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string						true	"the entry ID"
//	@Param			hidden		body		itemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind}/{lookupId}/hidden [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind}/{lookupId}/hidden [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleTeamItemLookupHidden() http.HandlerFunc {
	return s.setItemLookupHidden("teamId")
}
