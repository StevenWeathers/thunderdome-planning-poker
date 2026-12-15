package http

import (
	"net/http"
	"strconv"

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
//	@Success		200				{object}	standardJsonResponse{data=[]thunderdome.WikiEmbeddedItem}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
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
		userID, _ := r.Context().Value(contextKeyUserID).(string)
		query := thunderdome.WikiEmbedQuery{
			Project: params.Get("project"), Status: params.Get("status"), Type: params.Get("type"),
			Sprint: params.Get("sprint"), Release: params.Get("release"), Assignee: params.Get("assignee"),
			Label: params.Get("label"), UserID: userID, Limit: limit,
		}
		items, err := s.WikiDataSvc.EmbeddedItems(r.Context(), wikiID, viewerID(r), query)
		if err != nil {
			s.wikiFailure(w, r, "list wiki embedded items", err)
			return
		}

		s.Success(w, r, http.StatusOK, items, nil)
	}
}
