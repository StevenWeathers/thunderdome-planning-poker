package wikiapi

import (
	"context"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiPageTransferRequestBody struct {
	// Kind and ID say whose wiki the page goes to
	Kind string `json:"kind" validate:"required,oneof=project team department organization"`
	ID   string `json:"id" validate:"required,uuid"`
	// ParentID is the page of that wiki it goes under, none for the top
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	// Title is the page's new one, its own when empty
	Title           string `json:"title" validate:"max=1000"`
	IncludeChildren bool   `json:"includeChildren"`
	// Move trashes the pages in this wiki once they are in the other
	Move bool `json:"move"`
} //	@name	http.wikiPageTransferRequestBody

// wikiTransferResult says where a page went
type wikiTransferResult struct {
	// ID is that of the page, which is in the wiki of Target
	ID     string                  `json:"id"`
	Target *thunderdome.WikiTarget `json:"target"`
} //	@name	http.wikiTransferResult

// wikiTargetPaths says where a target's owner is in the API, which its wiki's routes are under, and its wiki in the app
func wikiTargetPaths(t *thunderdome.WikiTarget) {
	switch t.Kind {
	case thunderdome.WikiOwnerProject:
		t.APIPrefix, t.WikiPath = "/api/projects/"+t.ID, "/projects/"+t.ID+"/wiki"
	case thunderdome.WikiOwnerTeam:
		// a team's wiki keeps its API address when the team moves, and the app's names what it is in
		t.APIPrefix, t.WikiPath = "/api/teams/"+t.ID, "/team/"+t.ID+"/wiki"
		if t.OrganizationID != "" {
			above := "/organization/" + t.OrganizationID
			if t.DepartmentID != "" {
				above += "/department/" + t.DepartmentID
			}
			t.WikiPath = above + t.WikiPath
		}
	case thunderdome.WikiOwnerDepartment:
		t.APIPrefix = "/api/organizations/" + t.OrganizationID + "/departments/" + t.ID
		t.WikiPath = "/organization/" + t.OrganizationID + "/department/" + t.ID + "/wiki"
	default:
		t.APIPrefix, t.WikiPath = "/api/organizations/"+t.ID, "/organization/"+t.ID+"/wiki"
	}
}

// CanWriteTarget reports whether the user can write the wiki, as they would through its routes: viewers only read
func (s *Service) CanWriteTarget(ctx context.Context, userID string, userType string, t *thunderdome.WikiTarget) bool {
	if userType == thunderdome.AdminUserType {
		return true
	}
	isAdmin := func(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }

	switch t.Kind {
	case thunderdome.WikiOwnerProject:
		standing, err := access.ProjectStandingOf(ctx, s.ProjectDataSvc, userID, userType, t.ID)
		return err == nil && standing.Edit
	case thunderdome.WikiOwnerTeam:
		roles, err := s.TeamDataSvc.TeamUserRolesByUserID(ctx, userID, t.ID)
		if err != nil || roles == nil {
			return false
		}
		return (roles.AssociationLevel == "TEAM" || isAdmin(roles.DepartmentRole) || isAdmin(roles.OrganizationRole)) &&
			!roles.IsViewer()
	case thunderdome.WikiOwnerDepartment:
		orgRole, departmentRole, err := s.OrganizationDataSvc.DepartmentUserRole(ctx, userID, t.OrganizationID, t.ID)
		if err != nil {
			return false
		}
		return orgRole == thunderdome.AdminUserType ||
			(departmentRole != "" && departmentRole != thunderdome.EntityViewerUserType)
	}
	role, err := s.OrganizationDataSvc.OrganizationUserRole(ctx, userID, t.ID)

	return err == nil && role != thunderdome.EntityViewerUserType
}

// writableWikiTargets gets the wikis of the owners above and below the one in the path that the person can write,
// each with where it is
func (s *Service) writableWikiTargets(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiTarget, error) {
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)

	found, err := s.WikiDataSvc.TransferTargets(ctx, scope)
	if err != nil {
		return nil, err
	}
	targets := make([]*thunderdome.WikiTarget, 0, len(found))
	for _, target := range found {
		if target.Kind == thunderdome.WikiOwnerProject && !s.Config.FeatureProject {
			continue
		}
		if !s.CanWriteTarget(ctx, userID, userType, target) {
			continue
		}
		wikiTargetPaths(target)
		targets = append(targets, target)
	}

	return targets, nil
}

// handleGetWikiTransferTargets gets the wikis a page of a wiki can be sent to
//
//	@Summary		Get Wiki Transfer Targets
//	@Description	get the wikis of the owners above and below the wiki's owner, whether a project, team, department or
//	@Description	organization, that the person can write, which pages can be moved or cloned to. Viewers have none.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiTarget}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/transfer-targets [get]
//	@Router			/teams/{teamId}/wiki/transfer-targets [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/transfer-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/transfer-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/transfer-targets [get]
//	@Router			/organizations/{orgId}/wiki/transfer-targets [get]
func (s *Service) handleGetWikiTransferTargets(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		if access.viewer {
			web.Success(w, http.StatusOK, make([]*thunderdome.WikiTarget, 0), nil)
			return
		}
		targets, err := s.writableWikiTargets(r.Context(), access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki transfer targets", err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}

// handleWikiPageTransfer moves or clones a page to another wiki
//
//	@Summary		Move or Clone Wiki Page to Another Wiki
//	@Description	copies a page, and those below it when asked, to the wiki of an owner above or below this wiki's
//	@Description	owner that the person can write, under a page of it or at the top. The copies have the page's content,
//	@Description	format, icon and cover and start their history again. Its images and files are copied to the other
//	@Description	wiki, which has to have room for them, and links to pages that aren't copied become text. All of it is
//	@Description	done or none. With move the pages are trashed here once they are copied, which only an admin may do
//	@Description	to pages that others made.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			pageId		path		string						true	"the page ID"
//	@Param			transfer	body		wikiPageTransferRequestBody	true	"where it goes"
//	@Success		200			{object}	http.standardJsonResponse{data=wikiTransferResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/transfer [post]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/transfer [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/transfer [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/transfer [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/transfer [post]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/transfer [post]
func (s *Service) handleWikiPageTransfer(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var body wikiPageTransferRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)

		// a wiki that isn't above or below this one, or that the person can't write, is the same to them
		targets, err := s.writableWikiTargets(ctx, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki transfer targets", err)
			return
		}
		var target *thunderdome.WikiTarget
		for _, found := range targets {
			if found.Kind == body.Kind && found.ID == body.ID {
				target = found
			}
		}
		if target == nil {
			s.wikiFailure(w, r, "transfer wiki page", thunderdome.ErrWikiTransferInvalid)
			return
		}

		destWikiID, err := s.WikiDataSvc.EnsureWiki(ctx, target.Scope())
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		paid := userType == thunderdome.AdminUserType
		if !paid {
			if paid, err = s.OwnerPaid(ctx, target.Scope(), target.OrganizationID); err != nil {
				s.wikiFailure(w, r, "transfer wiki page", err)
				return
			}
		}
		maxImages, err := s.WikiImagesLimit(ctx, target.Scope(), target.OrganizationID)
		if err != nil {
			s.wikiFailure(w, r, "transfer wiki page", err)
			return
		}

		newID, err := s.WikiDataSvc.TransferPage(ctx, thunderdome.WikiTransfer{
			SourceWikiID: wikiID, PageID: pageID, DestWikiID: destWikiID, DestScope: target.Scope(),
			ParentID: body.ParentID, Title: body.Title, IncludeChildren: body.IncludeChildren, Move: body.Move,
			UserID: userID, Admin: access.admin,
			FilesAddress: target.APIPrefix + "/wiki", PagesAddress: target.WikiPath,
			MaxImagesBytes: maxImages, MaxAttachmentsBytes: s.Config.ProjectAttachmentsMaxBytes,
			AttachmentsAllowed: s.Config.FeatureProjectAttachments && paid,
		})
		if err != nil {
			s.wikiTransferFailure(w, r, err)
			return
		}
		s.Logger.Ctx(ctx).Info("wiki page transferred", zap.String("session_user_id", userID),
			zap.String("wiki_page_id", pageID), zap.String("new_wiki_page_id", newID),
			zap.String("target_kind", target.Kind), zap.String("target_id", target.ID), zap.Bool("move", body.Move))

		web.Success(w, http.StatusOK, wikiTransferResult{ID: newID, Target: target}, nil)
	}
}

// wikiTransferFailure writes the response for a failed transfer, which can fail for want of room for images and files
func (s *Service) wikiTransferFailure(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, thunderdome.ErrImageQuotaReached) || errors.Is(err, thunderdome.ErrAttachmentQuotaReached) ||
		errors.Is(err, thunderdome.ErrAttachmentsUnavailable) || errors.Is(err, thunderdome.ErrProjectArchived) ||
		errors.Is(err, thunderdome.ErrProjectNotFound) {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "transfer wiki page", err)
		return
	}

	s.wikiFailure(w, r, "transfer wiki page", err)
}
