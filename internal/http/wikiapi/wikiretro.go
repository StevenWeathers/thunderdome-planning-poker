package wikiapi

import (
	"html"
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type publishRetroWikiPageBody struct {
	Title string `json:"title" validate:"required,max=255"`
	// ActionItemsLabel is what the action items are headed with, in the language the person reads
	ActionItemsLabel string `json:"actionItemsLabel" validate:"required,max=100"`
	// AttachmentsLabel is what the links to the retro's attachments are headed with
	AttachmentsLabel string `json:"attachmentsLabel" validate:"max=100"`
} //	@name	http.publishRetroWikiPageBody

// handlePublishRetroWikiPage adds the results of a completed retro to its team's wiki
//
//	@Summary		Publish Retro to Team Wiki
//	@Description	for facilitators who can edit the team's wiki, makes a page there of a completed retro's feedback and
//	@Description	action items, with links to the attachments the facilitator can open. The page is made from the retro, not from what is sent, and doesn't say who wrote a card.
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path		string						true	"the retro ID"
//	@Param			page	body		publishRetroWikiPageBody	true	"what the page is titled"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.WikiItemPage}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/wiki-page [post]
func (s *Service) handlePublishRetroWikiPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body publishRetroWikiPageBody
		if _, ok := web.PathIDs(w, r, "retroId"); !ok || !connection.ReadBody(w, r, &body) {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		admin := userType == thunderdome.AdminUserType

		retro, err := s.RetroDataSvc.RetroGetByID(r.PathValue("retroId"), userID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_NOT_FOUND"))
			return
		}
		if !admin && !slices.Contains(retro.Facilitators, userID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
		if retro.Phase != "completed" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "RETRO_NOT_COMPLETED"))
			return
		}
		if retro.TeamID == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "RETRO_WITHOUT_TEAM"))
			return
		}

		// facilitating a retro doesn't give the right to write in the team's wiki, which is checked as its routes do
		if !admin {
			roles, err := s.TeamDataSvc.TeamUserRolesByUserID(ctx, userID, retro.TeamID)
			isAdmin := func(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }
			if err != nil || roles.IsViewer() || (roles.AssociationLevel != "TEAM" &&
				!isAdmin(roles.DepartmentRole) && !isAdmin(roles.OrganizationRole)) {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
				return
			}
		}

		links, err := s.retroAttachmentsHTML(r, retro.ID, body.AttachmentsLabel)
		if err != nil {
			s.wikiFailure(w, r, "get retro wiki page attachments", err)
			return
		}
		input := thunderdome.WikiPageInput{
			Title:    body.Title,
			BodyHTML: retroWikiHTML(retroPageSections(retro, body.ActionItemsLabel)) + links,
		}
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate retro wiki page", err)
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: retro.TeamID})
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		pageID, err := s.WikiDataSvc.CreatePage(ctx, wikiID, userID, nil, input)
		if err != nil {
			s.wikiFailure(w, r, "create retro wiki page", err)
			return
		}
		page, err := s.WikiDataSvc.PageLocation(ctx, pageID)
		if err != nil {
			s.wikiFailure(w, r, "locate retro wiki page", err)
			return
		}

		s.Logger.Ctx(ctx).Info("retro published to team wiki", zap.String("retro_id", retro.ID),
			zap.String("session_user_id", userID), zap.String("wiki_page_id", pageID))
		web.Success(w, http.StatusOK, page, nil)
	}
}

// retroAttachmentsHTML renders links to the retro's attachments, leaving out those the publisher can't open
func (s *Service) retroAttachmentsHTML(r *http.Request, retroID string, label string) (string, error) {
	if s.Attachments == nil {
		return "", nil
	}
	list, err := s.Attachments.List(r.Context(),
		thunderdome.AttachmentSession{Type: thunderdome.SessionTypeRetro, ID: retroID},
		thunderdome.AttachmentViewer{UserID: web.ViewerID(r), Kinds: s.AttachmentKinds})
	if err != nil {
		return "", err
	}

	var links strings.Builder
	for _, attachment := range list.Attachments {
		// a page that only links to the retro isn't attached to it
		if attachment.ID == "" {
			continue
		}
		links.WriteString(`<li><a href="` + html.EscapeString(s.Config.PathPrefix+attachment.Path) + `">` +
			html.EscapeString(attachment.Title) + `</a></li>`)
	}
	if links.Len() == 0 {
		return "", nil
	}
	if label == "" {
		label = "Attachments"
	}

	return "<h2>" + html.EscapeString(label) + "</h2><ul>" + links.String() + "</ul>", nil
}

// retroWikiHTML renders a retro's results as a page's body. What people wrote is only ever text.
func retroWikiHTML(sections []thunderdome.PageSection) string {
	text := func(value string) string {
		return strings.ReplaceAll(html.EscapeString(strings.ReplaceAll(value, "\r\n", "\n")), "\n", "<br>")
	}

	var body strings.Builder
	for _, section := range sections {
		body.WriteString("<h2>" + text(section.Heading) + "</h2>")
		if len(section.Items) == 0 {
			continue
		}
		body.WriteString("<ul>")
		for _, item := range section.Items {
			body.WriteString("<li>")
			if item.Done != nil {
				if *item.Done {
					body.WriteString("☑ ")
				} else {
					body.WriteString("☐ ")
				}
			}
			body.WriteString(text(item.Text))
			for _, tag := range item.Tags {
				body.WriteString(" [" + text(tag) + "]")
			}
			if len(item.Assignees) > 0 {
				body.WriteString(" (" + text(strings.Join(item.Assignees, ", ")) + ")")
			}
			body.WriteString("</li>")
		}
		body.WriteString("</ul>")
	}

	return body.String()
}
