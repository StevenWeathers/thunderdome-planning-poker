package wikiapi

import (
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type publishRetroPageBody struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	SpaceKey     string `json:"spaceKey" validate:"required,max=255"`
	// ParentID is the page to go under, empty for the top of the space
	ParentID string `json:"parentId" validate:"max=255"`
	Title    string `json:"title" validate:"required,max=255"`
	// ActionItemsLabel is what the action items are headed with, in the language the person reads
	ActionItemsLabel string `json:"actionItemsLabel" validate:"required,max=100"`
} //	@name	http.publishRetroPageBody

// handleGetConnectionSpaces lists the spaces of a wiki
//
//	@Summary		Get Connection Spaces
//	@Description	the spaces of a wiki matching a query, with the user's own connection. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			query			query	string	false	"part of a key or name"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.Container}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/spaces [get]
func (s *Service) handleGetConnectionSpaces() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "userId", "connectionId"); !ok {
			return
		}
		query := r.URL.Query().Get("query")
		if len(query) > 100 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrPageInvalid.Error()))
			return
		}
		connection.AllowSlowCall(w)

		spaces, err := s.IntegrationSvc.Spaces(r.Context(), connection.Actor(r.Context()), r.PathValue("connectionId"), query)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetConnectionSpaces", err)
			return
		}

		web.Success(w, http.StatusOK, spaces, nil)
	}
}

// handleGetConnectionSpacePages lists the pages of a space a page could go under
//
//	@Summary		Get Connection Space Pages
//	@Description	the pages of a wiki's space matching a title query, with the user's own connection. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			spaceKey		path	string	true	"the space key"
//	@Param			query			query	string	false	"part of a title"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.PageParent}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/spaces/{spaceKey}/pages [get]
func (s *Service) handleGetConnectionSpacePages() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "userId", "connectionId"); !ok {
			return
		}
		query := r.URL.Query().Get("query")
		if len(query) > 100 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrPageInvalid.Error()))
			return
		}
		connection.AllowSlowCall(w)

		pages, err := s.IntegrationSvc.Pages(r.Context(), connection.Actor(r.Context()), r.PathValue("connectionId"),
			r.PathValue("spaceKey"), query)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetConnectionSpacePages", err)
			return
		}

		web.Success(w, http.StatusOK, pages, nil)
	}
}

// handlePublishRetroPage publishes the results of a completed retro as a page of a wiki
//
//	@Summary		Publish Retro Page
//	@Description	for facilitators, makes a page of a completed retro's feedback and action items in a wiki such as Confluence,
//	@Description	with the user's own connection. The page is made from the retro, not from what is sent. API keys can't be used.
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string					true	"the retro ID"
//	@Param			page	body	publishRetroPageBody	true	"where the page goes"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.PublishedPage}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/pages [post]
func (s *Service) handlePublishRetroPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body publishRetroPageBody
		if _, ok := web.PathIDs(w, r, "retroId"); !ok || !connection.ReadBody(w, r, &body) {
			return
		}
		ctx := r.Context()
		actor := connection.Actor(ctx)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)

		retro, err := s.RetroDataSvc.RetroGetByID(r.PathValue("retroId"), actor.UserID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_NOT_FOUND"))
			return
		}
		if userType != thunderdome.AdminUserType && !slices.Contains(retro.Facilitators, actor.UserID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
		if retro.Phase != "completed" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "RETRO_NOT_COMPLETED"))
			return
		}
		connection.AllowSlowCall(w)

		published, err := s.IntegrationSvc.PublishPage(ctx, actor, body.ConnectionID, thunderdome.NewPage{
			SpaceKey: strings.TrimSpace(body.SpaceKey), ParentID: strings.TrimSpace(body.ParentID),
			Title: body.Title, Sections: retroPageSections(retro, body.ActionItemsLabel),
		})
		if err != nil {
			s.Logger.Ctx(ctx).Info("retro page not published", zap.String("retro_id", retro.ID),
				zap.String("session_user_id", actor.UserID), zap.Error(err))
			connection.Failure(s.Logger, w, r, "handlePublishRetroPage", err)
			return
		}

		web.Success(w, http.StatusOK, published, nil)
	}
}

// retroPageSections lists what a retro's participants wrote under each column of its template, then its action items,
// as the retro's export shows them
func retroPageSections(retro *thunderdome.Retro, actionItemsLabel string) []thunderdome.PageSection {
	sections := make([]thunderdome.PageSection, 0)
	if retro.Template.Format != nil {
		for _, column := range retro.Template.Format.Columns {
			section := thunderdome.PageSection{Heading: column.Label}
			for _, item := range retro.Items {
				if item.Type == column.Name {
					section.Items = append(section.Items, thunderdome.PageItem{Text: item.Content, Tags: item.Tags})
				}
			}
			sections = append(sections, section)
		}
	}

	actions := thunderdome.PageSection{Heading: actionItemsLabel}
	for _, action := range retro.ActionItems {
		done := action.Completed
		item := thunderdome.PageItem{Text: action.Content, Done: &done}
		for _, assignee := range action.Assignees {
			item.Assignees = append(item.Assignees, assignee.Name)
		}
		actions.Items = append(actions.Items, item)
	}

	return append(sections, actions)
}
