package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetSessionWorkItems gets the work items made from a session's records
//
//	@Summary		Get Session Work Items
//	@Description	the work items made from a retro's action items or a storyboard's stories, with their status. Of one in
//	@Description	a project the user can't open only the key is given, marked restricted.
//	@Tags			workItem
//	@Produce		json
//	@Param			retroId	path	string	true	"the retro ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.SessionWorkItem}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/work-items [get]
//	@Router			/storyboards/{storyboardId}/work-items [get]
//	@Router			/sprint-reviews/{reviewId}/work-items [get]
func (s *Service) handleGetSessionWorkItems(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.SessionID) {
			return
		}

		links, err := s.WorkItemDataSvc.SessionWorkItems(r.Context(), session.Kind, r.PathValue(session.SessionID),
			access.ItemViewer(r))
		if err != nil {
			s.failures().WorkItem(w, r, "get session work items "+session.RouteTitle, err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleCreateSessionWorkItem makes a work item from a record of a session
//
//	@Summary		Create Session Work Item
//	@Description	makes a work item in a project the user is a member of from a retro action item or a storyboard story.
//	@Description	The record gives it its title and description, which also names the session with a link back to it.
//	@Description	A record has one work item.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			retroId		path	string								true	"the retro ID"
//	@Param			actionId	path	string								true	"the action item ID"
//	@Param			workItem	body	thunderdome.SessionWorkItemInput	true	"the project the item goes in"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.SessionWorkItem}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/actions/{actionId}/work-item [post]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/work-item [post]
//	@Router			/sprint-reviews/{reviewId}/feedback/{feedbackId}/work-item [post]
func (s *Service) handleCreateSessionWorkItem(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.SessionID, session.RecordID) {
			return
		}
		var body thunderdome.SessionWorkItemInput
		if !web.DecodeBody(w, r, &body) {
			return
		}
		// the person has to be able to add to the project
		if !s.Guard.ConfirmProjectAccess(w, r, []string{body.ProjectID}) {
			return
		}
		sessionID := r.PathValue(session.SessionID)

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		link, err := s.WorkItemDataSvc.CreateSessionWorkItem(r.Context(), body.ProjectID, userID,
			thunderdome.IssueTarget{Kind: session.Kind, SessionID: sessionID, RecordID: r.PathValue(session.RecordID),
				TechDebt: body.TechDebt},
			s.PathPrefix)
		if err != nil {
			s.failures().WorkItem(w, r, "create session work item "+session.RouteTitle, err)
			return
		}
		session.Notifier.SessionWorkItemsChanged(sessionID)

		web.Success(w, http.StatusOK, link, nil)
	}
}

// handleUnlinkSessionWorkItem takes the link between a record of a session and its work item away
//
//	@Summary		Unlink Session Work Item
//	@Description	takes the link between a retro action item or a storyboard story and its work item away. The work item
//	@Description	stays as it is.
//	@Tags			workItem
//	@Produce		json
//	@Param			retroId		path	string	true	"the retro ID"
//	@Param			actionId	path	string	true	"the action item ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Router			/retros/{retroId}/actions/{actionId}/work-item [delete]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/work-item [delete]
//	@Router			/sprint-reviews/{reviewId}/feedback/{feedbackId}/work-item [delete]
func (s *Service) handleUnlinkSessionWorkItem(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, session.SessionID, session.RecordID) {
			return
		}
		sessionID := r.PathValue(session.SessionID)

		err := s.WorkItemDataSvc.UnlinkSessionWorkItem(r.Context(),
			thunderdome.IssueTarget{Kind: session.Kind, SessionID: sessionID, RecordID: r.PathValue(session.RecordID)})
		if err != nil {
			s.failures().WorkItem(w, r, "unlink session work item "+session.RouteTitle, err)
			return
		}
		session.Notifier.SessionWorkItemsChanged(sessionID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}
