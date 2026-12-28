package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Notifier tells everyone in a session that its issues changed
type Notifier interface {
	IssueLinksChanged(sessionID string)
	SessionWorkItemsChanged(sessionID string)
}

// Session is a kind of session whose records issues can be made from
type Session struct {
	Kind       string
	SessionID  string // the path value naming the session
	RecordID   string // the path value naming the record
	Notifier   Notifier
	RouteTitle string
}

type createIssueRequestBody struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	ContainerKey string `json:"containerKey" validate:"required,max=100"`
	IssueTypeID  string `json:"issueTypeId" validate:"required,max=64"`
	Title        string `json:"title" validate:"required,max=1000"`
	Description  string `json:"description" validate:"max=60000"`
	// AllowAnother makes an issue although there already is one
	AllowAnother bool `json:"allowAnother"`
} //	@name	http.createIssueRequestBody

// handleGetConnectionContainers lists where issues can be made
//
//	@Summary		Get Connection Containers
//	@Description	the projects of another tool matching a query, with the user's own connection. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			query			query	string	false	"part of a key or name"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.Container}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/containers [get]
func (s *Service) handleGetConnectionContainers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		query := r.URL.Query().Get("query")
		if len(query) > 100 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrIssueInvalid.Error()))
			return
		}
		connection.AllowSlowCall(w)

		containers, err := s.IntegrationSvc.Containers(r.Context(), connection.Actor(r.Context()),
			r.PathValue("connectionId"), query)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetConnectionContainers", err)
			return
		}

		web.Success(w, http.StatusOK, containers, nil)
	}
}

// handleGetConnectionIssueTypes lists the kinds of issue a project takes
//
//	@Summary		Get Connection Issue Types
//	@Description	the kinds of issue a project takes, with the user's own connection. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			containerKey	path	string	true	"the project key"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.IssueType}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/containers/{containerKey}/issue-types [get]
func (s *Service) handleGetConnectionIssueTypes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		connection.AllowSlowCall(w)

		types, err := s.IntegrationSvc.IssueTypes(r.Context(), connection.Actor(r.Context()),
			r.PathValue("connectionId"), r.PathValue("containerKey"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetConnectionIssueTypes", err)
			return
		}

		web.Success(w, http.StatusOK, types, nil)
	}
}

// handleGetSessionIssueLinks returns the issues made from a session's records, to those who can see the session
//
//	@Summary		Get Session Issue Links
//	@Description	the issues made in other tools from a retro's action items or a storyboard's stories
//	@Tags			integration
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.IssueLink}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/issue-links [get]
//	@Router			/storyboards/{storyboardId}/issue-links [get]
//	@Router			/sprint-reviews/{reviewId}/issue-links [get]
func (s *Service) handleGetSessionIssueLinks(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.SessionID) {
			return
		}
		links, err := s.IntegrationSvc.SessionLinks(r.Context(), session.Kind, r.PathValue(session.SessionID))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetSessionIssueLinks "+session.RouteTitle, err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleCreateSessionIssue makes an issue in another tool from a record of a session
//
//	@Summary		Create Issue
//	@Description	make an issue from a retro action item or a storyboard story with the user's own connection. Only the
//	@Description	given title and description are sent. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			retroId		path	string					true	"the retro ID"
//	@Param			actionId	path	string					true	"the action item ID"
//	@Param			issue		body	createIssueRequestBody	true	"the issue"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.IssueLink}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/actions/{actionId}/issues [post]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/issues [post]
//	@Router			/sprint-reviews/{reviewId}/feedback/{feedbackId}/issues [post]
func (s *Service) handleCreateSessionIssue(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body createIssueRequestBody
		if !s.validIDs(w, r, session.SessionID, session.RecordID) || !connection.ReadBody(w, r, &body) {
			return
		}
		connection.AllowSlowCall(w)
		sessionID := r.PathValue(session.SessionID)

		link, err := s.IntegrationSvc.CreateIssue(r.Context(), connection.Actor(r.Context()),
			thunderdome.IssueTarget{Kind: session.Kind, SessionID: sessionID, RecordID: r.PathValue(session.RecordID)},
			integration.CreateIssueRequest{
				ConnectionID: body.ConnectionID, AllowAnother: body.AllowAnother,
				Issue: thunderdome.NewIssue{
					ContainerKey: body.ContainerKey, TypeID: body.IssueTypeID, Title: body.Title,
					Description: body.Description,
				},
			})
		// everyone sees the new issue, or the note of one that may exist
		session.Notifier.IssueLinksChanged(sessionID)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleCreateSessionIssue "+session.RouteTitle, err)
			return
		}

		web.Success(w, http.StatusOK, link, nil)
	}
}

// handleDismissSessionIssueLink removes the note of an issue that may have been made, once someone has checked
//
//	@Summary		Dismiss Issue Link
//	@Description	remove the note of an issue whose creation had an unknown outcome. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID"
//	@Param			linkId	path	string	true	"the link ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/issue-links/{linkId} [delete]
//	@Router			/storyboards/{storyboardId}/issue-links/{linkId} [delete]
//	@Router			/sprint-reviews/{reviewId}/issue-links/{linkId} [delete]
func (s *Service) handleDismissSessionIssueLink(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.SessionID, "linkId") {
			return
		}
		sessionID := r.PathValue(session.SessionID)
		err := s.IntegrationSvc.DismissLink(r.Context(), session.Kind, sessionID, r.PathValue("linkId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleDismissSessionIssueLink "+session.RouteTitle, err)
			return
		}
		session.Notifier.IssueLinksChanged(sessionID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}
