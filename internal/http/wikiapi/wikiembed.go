package wikiapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetWikiItems lists the work items a table in a wiki page shows
//
//	@Summary		Get Work Items for a Wiki Page
//	@Description	lists the work items a table in a wiki page asks for, read when the page is shown. The project, by its
//	@Description	key, has to be the wiki owner's or within it, and only the items the person asking can open are listed,
//	@Description	up to 100. A project that isn't found, isn't the owner's or can't be opened gets the same 404.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			project			query		string	true	"the key of the project, such as TD"
//	@Param			status			query		string	false	"a status name, or open or done for each status of that kind"
//	@Param			type			query		string	false	"an item type name"
//	@Param			sprint			query		string	false	"a sprint name, or current for the one running"
//	@Param			release			query		string	false	"a release name"
//	@Param			assignee		query		string	false	"a person's name, or me"
//	@Param			label			query		string	false	"a label"
//	@Param			limit			query		int		false	"how many, up to 100"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiEmbeddedItem}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/items [get]
//	@Router			/teams/{teamId}/wiki/items [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/items [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/items [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/items [get]
//	@Router			/organizations/{orgId}/wiki/items [get]
func (s *Service) handleGetWikiItems(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		params := r.URL.Query()
		limit, _ := strconv.Atoi(params.Get("limit"))
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		query := thunderdome.WikiEmbedQuery{
			Project: params.Get("project"), Status: params.Get("status"), Type: params.Get("type"),
			Sprint: params.Get("sprint"), Release: params.Get("release"), Assignee: params.Get("assignee"),
			Label: params.Get("label"), UserID: userID, Limit: limit,
		}
		items, err := s.WikiDataSvc.EmbeddedItems(r.Context(), wikiID, web.ViewerID(r), query)
		if err != nil {
			s.wikiFailure(w, r, "list wiki embedded items", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
	}
}

// handleGetWikiItemOptions lists what a table of work items can be made from
//
//	@Summary		Get Work Item Table Options for a Wiki
//	@Description	lists the projects of the wiki's owner that the person asking can open, and with a project's key the
//	@Description	names of its statuses, types, sprints, releases, labels and assignees, which a table in a page can be
//	@Description	filtered by. A project that can't be used gets only the projects.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			project			query		string	false	"the key of a project"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiEmbedOptions}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/items/options [get]
//	@Router			/teams/{teamId}/wiki/items/options [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/items/options [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/items/options [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/items/options [get]
//	@Router			/organizations/{orgId}/wiki/items/options [get]
func (s *Service) handleGetWikiItemOptions(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		options, err := s.WikiDataSvc.EmbedOptions(r.Context(), wikiID, web.ViewerID(r), r.URL.Query().Get("project"))
		if err != nil {
			s.wikiFailure(w, r, "get wiki embed options", err)
			return
		}
		if options.ProjectID != "" {
			lookups, err := s.WorkItemDataSvc.GetProjectItemLookups(r.Context(), options.ProjectID)
			if err != nil {
				s.wikiFailure(w, r, "get wiki embed lookups", err)
				return
			}
			// the ones hidden from new use are still on items, and so are still worth a table of
			options.Statuses = lookupNames(lookups.Statuses)
			options.Types = lookupNames(lookups.Types)
		}

		web.Success(w, http.StatusOK, options, nil)
	}
}

// handleGetWikiDiagrams lists the diagrams a page can show
//
//	@Summary		Get Diagrams for a Wiki
//	@Description	lists the diagrams of the projects of the wiki's owner that the person asking can open, each with its
//	@Description	newest published version, which is what a page can show
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiDiagram}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/diagrams [get]
//	@Router			/teams/{teamId}/wiki/diagrams [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/diagrams [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/diagrams [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/diagrams [get]
//	@Router			/organizations/{orgId}/wiki/diagrams [get]
func (s *Service) handleGetWikiDiagrams(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		diagrams, err := s.WikiDataSvc.Diagrams(r.Context(), wikiID, web.ViewerID(r))
		if err != nil {
			s.wikiFailure(w, r, "get wiki diagrams", err)
			return
		}

		web.Success(w, http.StatusOK, diagrams, nil)
	}
}

// handleGetWikiSketchboards lists the sketchboards a page can show
//
//	@Summary		Get Sketchboards for a Wiki
//	@Description	lists the sketchboards of the wiki's owner and of what is under it that the person asking can open,
//	@Description	each with its newest published version, which is what a page can show
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiSketchboard}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/sketchboards [get]
//	@Router			/teams/{teamId}/wiki/sketchboards [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/sketchboards [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/sketchboards [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/sketchboards [get]
//	@Router			/organizations/{orgId}/wiki/sketchboards [get]
func (s *Service) handleGetWikiSketchboards(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		boards, err := s.WikiDataSvc.Sketchboards(r.Context(), wikiID, web.ViewerID(r))
		if err != nil {
			s.wikiFailure(w, r, "get wiki sketchboards", err)
			return
		}

		web.Success(w, http.StatusOK, boards, nil)
	}
}

func lookupNames(lookups []*thunderdome.ItemLookup) []*thunderdome.WikiEmbedLookup {
	names := make([]*thunderdome.WikiEmbedLookup, 0, len(lookups))
	seen := make(map[string]bool, len(lookups))
	for _, lookup := range lookups {
		// a table matches by name, so one name is offered once
		if key := strings.ToLower(lookup.Name); !seen[key] {
			seen[key] = true
			names = append(names, &thunderdome.WikiEmbedLookup{Name: lookup.Name, Key: lookup.Key, IsGlobal: lookup.IsGlobal})
		}
	}

	return names
}

// handleGetWikiReport lists the pages a properties report in a wiki page shows
//
//	@Summary		Get a Properties Report for a Wiki
//	@Description	lists the pages of the wiki that have what a properties report in a page asks for: a label, a review
//	@Description	that is overdue, due within 30 days or not set, and the person asking as the owner, up to 100
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			label			query		string	false	"the name of a wiki label"
//	@Param			review			query		string	false	"overdue, due or none"
//	@Param			owner			query		string	false	"me for the pages of the person asking"
//	@Param			limit			query		int		false	"how many, up to 100"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiReportRow}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/report [get]
//	@Router			/teams/{teamId}/wiki/report [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/report [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/report [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/report [get]
//	@Router			/organizations/{orgId}/wiki/report [get]
func (s *Service) handleGetWikiReport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		params := r.URL.Query()
		limit, _ := strconv.Atoi(params.Get("limit"))
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		rows, err := s.WikiDataSvc.ReportPages(r.Context(), wikiID, thunderdome.WikiReportQuery{
			Label: params.Get("label"), Review: params.Get("review"), Owner: params.Get("owner"), UserID: userID,
			Limit: limit,
		})
		if err != nil {
			s.wikiFailure(w, r, "get wiki report pages", err)
			return
		}

		web.Success(w, http.StatusOK, rows, nil)
	}
}
