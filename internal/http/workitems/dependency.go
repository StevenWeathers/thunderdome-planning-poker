package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// dependencyScope reads which items a dependency graph is for from the query: the project by default, or a release,
// sprint or item by its ID
func dependencyScope(r *http.Request) (thunderdome.DependencyScope, bool) {
	query := r.URL.Query()
	scope := thunderdome.DependencyScope{Kind: query.Get("scope")}

	switch scope.Kind {
	case "", thunderdome.DependencyScopeProject:
		scope.Kind = thunderdome.DependencyScopeProject
		return scope, true
	case thunderdome.DependencyScopeRelease:
		scope.ID = query.Get("releaseId")
	case thunderdome.DependencyScopeSprint:
		scope.ID = query.Get("sprintId")
	case thunderdome.DependencyScopeItem:
		scope.ID = query.Get("itemId")
	default:
		return scope, false
	}

	return scope, validate.Var(scope.ID, "required,uuid") == nil
}

// handleGetProjectDependencyGraph draws the blocks links around a project, release, sprint or work item
//
//	@Summary		Get Project Dependency Graph
//	@Description	get the work items that block or are blocked by others as a directed graph, with the blocked chains,
//	@Description	what blocks the most work, cycles and the critical path. Chains reach into other projects; items in
//	@Description	projects the user can't open are marked restricted and give only their key.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			scope		query		string	false	"project (default), release, sprint or item"
//	@Param			releaseId	query		string	false	"the release, for the release scope"
//	@Param			sprintId	query		string	false	"the sprint, for the sprint scope"
//	@Param			itemId		query		string	false	"the work item, for the item scope"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DependencyGraph}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/dependency-graph [get]
func (s *Service) handleGetProjectDependencyGraph() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		scope, ok := dependencyScope(r)
		if !ok {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrDependencyScopeInvalid.Error()))
			return
		}

		graph, err := s.WorkItemDataSvc.GetDependencyGraph(r.Context(), ids[0], scope, access.ItemViewer(r))
		if err != nil {
			s.failures().WorkItem(w, r, "get dependency graph", err)
			return
		}

		web.Success(w, http.StatusOK, graph, nil)
	}
}

// handleGetProjectItemBlockers names what blocks the project's blocked work items
//
//	@Summary		Get Project Item Blockers
//	@Description	get, by item ID, the unfinished items that block each of the project's unfinished work items. Items
//	@Description	in projects the user can't open are marked restricted and give only their key.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=map[string][]thunderdome.LinkedItem}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-blockers [get]
func (s *Service) handleGetProjectItemBlockers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		blockers, err := s.WorkItemDataSvc.ListItemBlockers(r.Context(), ids[0], access.ItemViewer(r))
		if err != nil {
			s.failures().WorkItem(w, r, "list item blockers", err)
			return
		}

		web.Success(w, http.StatusOK, blockers, nil)
	}
}
