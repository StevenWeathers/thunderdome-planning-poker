package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// issueNotifier tells everyone in a session that its issues changed
type issueNotifier interface {
	IssueLinksChanged(sessionID string)
	SessionWorkItemsChanged(sessionID string)
}

// issueSession is a kind of session whose records issues can be made from
type issueSession struct {
	kind       string
	sessionID  string // the path value naming the session
	recordID   string // the path value naming the record
	notifier   issueNotifier
	routeTitle string
}

type createIssueRequestBody struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	ContainerKey string `json:"containerKey" validate:"required,max=100"`
	IssueTypeID  string `json:"issueTypeId" validate:"required,max=64"`
	Title        string `json:"title" validate:"required,max=1000"`
	Description  string `json:"description" validate:"max=60000"`
	// AllowAnother makes an issue although there already is one
	AllowAnother bool `json:"allowAnother"`
}

// handleGetConnectionContainers lists where issues can be made
//
//	@Summary		Get Connection Containers
//	@Description	the projects of another tool matching a query, with the user's own connection. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			query			query	string	false	"part of a key or name"
//	@Success		200				object	standardJsonResponse{data=[]thunderdome.Container}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/containers [get]
func (s *Service) handleGetConnectionContainers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		query := r.URL.Query().Get("query")
		if len(query) > 100 {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrIssueInvalid.Error()))
			return
		}
		allowSlowCall(w)

		containers, err := s.IntegrationSvc.Containers(r.Context(), integrationActor(r.Context()),
			r.PathValue("connectionId"), query)
		if err != nil {
			s.connectionFailure(w, r, "handleGetConnectionContainers", err)
			return
		}

		s.Success(w, r, http.StatusOK, containers, nil)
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
//	@Success		200				object	standardJsonResponse{data=[]thunderdome.IssueType}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/containers/{containerKey}/issue-types [get]
func (s *Service) handleGetConnectionIssueTypes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		allowSlowCall(w)

		types, err := s.IntegrationSvc.IssueTypes(r.Context(), integrationActor(r.Context()),
			r.PathValue("connectionId"), r.PathValue("containerKey"))
		if err != nil {
			s.connectionFailure(w, r, "handleGetConnectionIssueTypes", err)
			return
		}

		s.Success(w, r, http.StatusOK, types, nil)
	}
}

// handleGetSessionIssueLinks returns the issues made from a session's records, to those who can see the session
//
//	@Summary		Get Session Issue Links
//	@Description	the issues made in other tools from a retro's action items or a storyboard's stories
//	@Tags			integration
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID"
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.IssueLink}
//	@Failure		403		object	standardJsonResponse{}
//	@Router			/retros/{retroId}/issue-links [get]
//	@Router			/storyboards/{storyboardId}/issue-links [get]
func (s *Service) handleGetSessionIssueLinks(session issueSession) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.sessionID) {
			return
		}
		links, err := s.IntegrationSvc.SessionLinks(r.Context(), session.kind, r.PathValue(session.sessionID))
		if err != nil {
			s.connectionFailure(w, r, "handleGetSessionIssueLinks "+session.routeTitle, err)
			return
		}

		s.Success(w, r, http.StatusOK, links, nil)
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
//	@Success		200			object	standardJsonResponse{data=thunderdome.IssueLink}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		409			object	standardJsonResponse{}
//	@Router			/retros/{retroId}/actions/{actionId}/issues [post]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/issues [post]
func (s *Service) handleCreateSessionIssue(session issueSession) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body createIssueRequestBody
		if !s.validIDs(w, r, session.sessionID, session.recordID) || !s.readConnectionBody(w, r, &body) {
			return
		}
		allowSlowCall(w)
		sessionID := r.PathValue(session.sessionID)

		link, err := s.IntegrationSvc.CreateIssue(r.Context(), integrationActor(r.Context()),
			thunderdome.IssueTarget{Kind: session.kind, SessionID: sessionID, RecordID: r.PathValue(session.recordID)},
			integration.CreateIssueRequest{
				ConnectionID: body.ConnectionID, AllowAnother: body.AllowAnother,
				Issue: thunderdome.NewIssue{
					ContainerKey: body.ContainerKey, TypeID: body.IssueTypeID, Title: body.Title,
					Description: body.Description,
				},
			})
		// everyone sees the new issue, or the note of one that may exist
		session.notifier.IssueLinksChanged(sessionID)
		if err != nil {
			s.connectionFailure(w, r, "handleCreateSessionIssue "+session.routeTitle, err)
			return
		}

		s.Success(w, r, http.StatusOK, link, nil)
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
//	@Success		200		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Router			/retros/{retroId}/issue-links/{linkId} [delete]
//	@Router			/storyboards/{storyboardId}/issue-links/{linkId} [delete]
func (s *Service) handleDismissSessionIssueLink(session issueSession) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.sessionID, "linkId") {
			return
		}
		sessionID := r.PathValue(session.sessionID)
		err := s.IntegrationSvc.DismissLink(r.Context(), session.kind, sessionID, r.PathValue("linkId"))
		if err != nil {
			s.connectionFailure(w, r, "handleDismissSessionIssueLink "+session.routeTitle, err)
			return
		}
		session.notifier.IssueLinksChanged(sessionID)

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
