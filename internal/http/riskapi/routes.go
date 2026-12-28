package riskapi

import "net/http"

type guard func(http.HandlerFunc) http.HandlerFunc

// RegisterRoutes adds the risk registers of organizations, departments and teams (on each of their paths), and of
// projects when the instance has them. Who may change which risk is decided as each is changed, since the owner of a
// risk may edit it whatever their role.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, projects bool) {
	s.projects = projects
	register := func(path string, pathName string, read guard, write guard, paid guard) {
		router.Handle("GET "+path+"/risks/{riskId}/attachments", read(s.handleAttachments(pathName)))
		router.Handle("GET "+path+"/risks/{riskId}/attachments/{attachmentId}", read(s.handleAttachment(pathName)))
		if s.AttachmentsEnabled {
			// attaching a file needs a subscribed owner, where subscriptions are on
			router.Handle("POST "+path+"/risks/{riskId}/attachments", write(paid(s.handleAttachmentUpload(pathName))))
		}
		router.Handle("DELETE "+path+"/risks/{riskId}/attachments/{attachmentId}",
			write(s.handleAttachmentDelete(pathName)))
		router.Handle("GET "+path+"/risks", read(s.handleList(pathName)))
		router.Handle("POST "+path+"/risks", write(s.handleCreate(pathName)))
		router.Handle("GET "+path+"/risk-owners", read(s.handleOwners(pathName)))
		router.Handle("GET "+path+"/risks/export", read(s.handleExport(pathName)))
		router.Handle("POST "+path+"/risks/import", write(s.handleImport(pathName)))
		router.Handle("GET "+path+"/risk-labels", read(s.handleLabels(pathName)))
		router.Handle("POST "+path+"/risk-labels", write(s.handleLabelCreate(pathName)))
		router.Handle("PUT "+path+"/risk-labels/{labelId}", write(s.handleLabelUpdate(pathName)))
		router.Handle("DELETE "+path+"/risk-labels/{labelId}", write(s.handleLabelDelete(pathName)))
		// viewers can watch, as that changes nothing of the risk
		router.Handle("PUT "+path+"/risks/{riskId}/watch", read(s.handleWatch(pathName, true)))
		router.Handle("DELETE "+path+"/risks/{riskId}/watch", read(s.handleWatch(pathName, false)))
		router.Handle("GET "+path+"/risks/{riskId}/origin", read(s.handleOrigin(pathName)))
		router.Handle("GET "+path+"/risks/{riskId}/history", read(s.handleHistory(pathName)))
		router.Handle("GET "+path+"/risks/{riskId}", read(s.handleGet(pathName)))
		router.Handle("PUT "+path+"/risks/{riskId}", write(s.handleUpdate(pathName)))
		router.Handle("DELETE "+path+"/risks/{riskId}", write(s.handleDelete(pathName)))
		router.Handle("POST "+path+"/risks/{riskId}/close", write(s.handleClose(pathName)))
		router.Handle("POST "+path+"/risks/{riskId}/reopen", write(s.handleReopen(pathName)))
		router.Handle("GET "+path+"/risks/{riskId}/move-targets", read(s.handleMoveTargets(pathName)))
		router.Handle("POST "+path+"/risks/{riskId}/move", write(s.handleMove(pathName)))
		router.Handle("GET "+path+"/risks/{riskId}/comments", read(s.handleComments(pathName)))
		router.Handle("POST "+path+"/risks/{riskId}/comments", write(s.handleCommentCreate(pathName)))
		router.Handle("PUT "+path+"/risks/{riskId}/comments/{commentId}", write(s.handleCommentUpdate(pathName)))
		router.Handle("DELETE "+path+"/risks/{riskId}/comments/{commentId}", write(s.handleCommentDelete(pathName)))
		router.Handle("POST "+path+"/risks/{riskId}/comments/{commentId}/reactions", write(s.handleReactionAdd(pathName)))
		router.Handle("DELETE "+path+"/risks/{riskId}/comments/{commentId}/reactions/{reactionId}",
			write(s.handleReactionDelete(pathName)))
		// without Projects there are no work items to link
		if projects {
			// initiatives are part of Projects
			router.Handle("GET "+path+"/risks/{riskId}/initiatives", read(s.handleInitiatives(pathName)))
			router.Handle("GET "+path+"/risks/{riskId}/initiative-candidates", read(s.handleInitiativeCandidates(pathName)))
			router.Handle("POST "+path+"/risks/{riskId}/initiatives", write(s.handleInitiativeLink(pathName)))
			router.Handle("DELETE "+path+"/risks/{riskId}/initiatives/{initiativeId}",
				write(s.handleInitiativeUnlink(pathName)))
			router.Handle("GET "+path+"/risks/{riskId}/items", read(s.handleItems(pathName)))
			router.Handle("GET "+path+"/risks/{riskId}/item-candidates", read(s.handleItemCandidates(pathName)))
			router.Handle("POST "+path+"/risks/{riskId}/items", write(s.handleItemLink(pathName)))
			router.Handle("DELETE "+path+"/risks/{riskId}/items/{itemId}", write(s.handleItemUnlink(pathName)))
		}
	}

	member := func(check guard) guard {
		return func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(check(h)) }
	}
	router.Handle("GET "+prefix+"/api/risk-registers", s.Guard.UserOnly(s.handleRegisters()))
	organization := member(s.Guard.OrgUserOnly)
	register(prefix+"/api/organizations/{orgId}", "orgId", organization, organization, s.Guard.SubscribedOrgOnly)
	department := member(s.Guard.DepartmentUserOnly)
	register(prefix+"/api/organizations/{orgId}/departments/{departmentId}", "departmentId", department, department, s.Guard.SubscribedOrgOnly)
	team := member(s.Guard.TeamUserOnly)
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		register(prefix+teamPath, "teamId", team, team, s.Guard.SubscribedTeamOnly)
	}
	if projects {
		register(prefix+"/api/projects/{projectId}", "projectId",
			member(s.Guard.ProjectReaderOnly), member(s.Guard.ProjectUserOnly), s.subscribedProjectOnly)
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/risks",
			member(s.Guard.ProjectReaderOnly)(s.handleProjectItemRisks()))
	}
}
