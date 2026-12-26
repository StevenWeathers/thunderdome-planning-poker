package sketchboardapi

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Owners says what a sketchboard's owner gets and who may draw for one
type Owners interface {
	// Paid is whether the owner gets the paid features, orgID being that of the organization it is in
	Paid(ctx context.Context, scope thunderdome.SketchboardScope, orgID string) (bool, error)
	// Mentionable are the people a comment on one of the owner's boards can mention
	Mentionable(ctx context.Context, scope thunderdome.SketchboardScope) ([]*thunderdome.WikiMentionable, error)
	CanDraw(ctx context.Context, userID string, userType string, target thunderdome.SketchboardTarget) bool
}

type sketchboardFavorite struct {
	Favorite bool `json:"favorite"`
} //	@name	http.sketchboardFavorite

type sketchboardLabelRequestBody struct {
	Name  string `json:"name"`
	Color string `json:"color"`
} //	@name	http.sketchboardLabelRequestBody

type sketchboardLabelsRequestBody struct {
	LabelIDs []string `json:"labelIds" validate:"max=20,dive,uuid"`
} //	@name	http.sketchboardLabelsRequestBody

type sketchboardTemplateRequestBody struct {
	Name string `json:"name"`
	// SketchboardID is the board the template is saved from, left out to rename one
	SketchboardID string `json:"sketchboardId" validate:"omitempty,uuid"`
} //	@name	http.sketchboardTemplateRequestBody

type sketchboardTemplatesResponse struct {
	Templates []*thunderdome.SketchboardTemplate `json:"templates"`
	// CanSave is whether the viewer may save and rename templates here, and CanDelete whether they may remove them
	CanSave   bool `json:"canSave"`
	CanDelete bool `json:"canDelete"`
} //	@name	http.sketchboardTemplatesResponse

type sketchboardTransferRequestBody struct {
	// Kind is project, team, department or organization
	Kind string `json:"kind" validate:"required,oneof=project team department organization"`
	ID   string `json:"id" validate:"required,uuid"`
	// Name is the copy's, left out to keep the original's
	Name string `json:"name"`
} //	@name	http.sketchboardTransferRequestBody

type sketchboardTransferResponse struct {
	ID string `json:"id"`
} //	@name	http.sketchboardTransferResponse

// registerOrganizing adds what sketchboards are kept in order with. ownerPath is the owner's, boards under it.
func (s *Service) registerOrganizing(router *http.ServeMux, ownerPath string, pathName string, read guard, write guard) {
	boards := ownerPath + "/sketchboards/{sketchboardId}"
	router.Handle("GET "+boards+"/favorite", read(s.handleGetFavorite(pathName)))
	router.Handle("PUT "+boards+"/favorite", read(s.handleFavorite(pathName)))
	router.Handle("DELETE "+boards+"/favorite", read(s.handleUnfavorite(pathName)))
	router.Handle("PUT "+boards+"/labels", write(s.handleBoardLabels(pathName)))
	labels := ownerPath + "/sketchboard-labels"
	router.Handle("GET "+labels, read(s.handleLabels(pathName)))
	router.Handle("POST "+labels, write(s.handleSaveLabel(pathName)))
	router.Handle("PUT "+labels+"/{labelId}", write(s.handleSaveLabel(pathName)))
	router.Handle("DELETE "+labels+"/{labelId}", write(s.handleDeleteLabel(pathName)))
	templates := ownerPath + "/sketchboard-templates"
	router.Handle("GET "+templates, read(s.handleTemplates(pathName)))
	router.Handle("POST "+templates, write(s.handleSaveTemplate(pathName)))
	router.Handle("PUT "+templates+"/{templateId}", write(s.handleSaveTemplate(pathName)))
	router.Handle("DELETE "+templates+"/{templateId}", write(s.handleDeleteTemplate(pathName)))
	if s.Owners != nil {
		router.Handle("GET "+ownerPath+"/sketchboard-targets", write(s.handleTargets(pathName)))
		router.Handle("POST "+boards+"/clone", write(s.handleClone(pathName)))
		router.Handle("POST "+boards+"/move", write(s.handleMove(pathName)))
	}
}

// ids reads the owner and another ID from the path
func ids(w http.ResponseWriter, r *http.Request, pathName string, name string) (thunderdome.SketchboardScope, string, bool) {
	owner, ok := scope(w, r, pathName)
	if !ok {
		return owner, "", false
	}
	found, ok := web.PathIDs(w, r, name)
	if !ok {
		return owner, "", false
	}

	return owner, found[0], true
}

// paid reports whether the request may use the paid features of its owner, as global admins always may
func (s *Service) paid(r *http.Request, owner thunderdome.SketchboardScope) (bool, error) {
	if userType(r) == thunderdome.AdminUserType || s.Owners == nil {
		return true, nil
	}

	return s.Owners.Paid(r.Context(), owner, r.PathValue("orgId"))
}

func userType(r *http.Request) string {
	found, _ := r.Context().Value(web.ContextKeyUserType).(string)

	return found
}

// copyImages puts copies of the pictures elements show where another owner's are kept, and gives the ID each has there.
// Those of one owner are already where they need to be.
func (s *Service) copyImages(ctx context.Context, from thunderdome.SketchboardScope, to thunderdome.SketchboardScope,
	orgID string, userID string, elements []*thunderdome.SketchElement,
) (map[string]string, error) {
	copies := make(map[string]string)
	if from == to || s.Images == nil {
		return copies, nil
	}
	for _, element := range elements {
		if element.Image == "" || copies[element.Image] != "" {
			continue
		}
		image, err := s.Images.Get(ctx, from, element.Image)
		if errors.Is(err, thunderdome.ErrImageNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if copies[element.Image], err = s.Images.Add(ctx, to, orgID, userID, *image); err != nil {
			return nil, err
		}
	}

	return copies, nil
}

// copied is the content with its pictures named by their copies
func copied(content thunderdome.SketchboardContent, copies map[string]string) thunderdome.SketchboardContent {
	for _, element := range content.Elements {
		if to, ok := copies[element.Image]; ok {
			element.Image = to
		}
	}

	return content
}

// handleGetFavorite gets whether the person marked a board
//
//	@Summary		Get Sketchboard Favorite
//	@Description	get whether a sketchboard is a favorite of the person asking
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardFavorite}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/favorite [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/favorite [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/favorite [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/favorite [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/favorite [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/favorite [get]
func (s *Service) handleGetFavorite(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		favorite, err := s.SketchboardDataSvc.IsSketchboardFavorite(r.Context(), owner, id, userID(r))
		if err != nil {
			s.failure(w, r, "get sketchboard favorite", err)
			return
		}
		web.Success(w, http.StatusOK, sketchboardFavorite{Favorite: favorite}, nil)
	}
}

// handleFavorite marks a board as a favorite
//
//	@Summary		Add Sketchboard Favorite
//	@Description	marks a sketchboard as a favorite of the person asking
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/favorite [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/favorite [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/favorite [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/favorite [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/favorite [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/favorite [put]
func (s *Service) handleFavorite(pathName string) http.HandlerFunc {
	return s.setFavorite(pathName, true)
}

// handleUnfavorite takes the mark back
//
//	@Summary		Remove Sketchboard Favorite
//	@Description	takes back the mark of a sketchboard as a favorite of the person asking
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/favorite [delete]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/favorite [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/favorite [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/favorite [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/favorite [delete]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/favorite [delete]
func (s *Service) handleUnfavorite(pathName string) http.HandlerFunc {
	return s.setFavorite(pathName, false)
}

// setFavorite marks a board as a favorite of the person asking, or takes the mark back
func (s *Service) setFavorite(pathName string, favorite bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.SetSketchboardFavorite(r.Context(), owner, id, userID(r), favorite); err != nil {
			s.failure(w, r, "set sketchboard favorite", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleBoardLabels sets a sketchboard's labels
//
//	@Summary		Set Sketchboard Labels
//	@Description	replaces the labels a sketchboard carries with ones its owner, or an owner above it, has
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			labels			body		sketchboardLabelsRequestBody	true	"the labels"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/labels [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/labels [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/labels [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/labels [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/labels [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/labels [put]
func (s *Service) handleBoardLabels(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardLabelsRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.SetSketchboardLabels(r.Context(), owner, id, body.LabelIDs); err != nil {
			s.failure(w, r, "set sketchboard labels", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleLabels gets the labels sketchboards can carry
//
//	@Summary		Get Sketchboard Labels
//	@Description	get the labels of an owner's sketchboards, its own and those of the owners above it
//	@Tags			sketchboard
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardLabel}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-labels [get]
//	@Router			/teams/{teamId}/sketchboard-labels [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-labels [get]
//	@Router			/organizations/{orgId}/sketchboard-labels [get]
func (s *Service) handleLabels(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		labels, err := s.SketchboardDataSvc.ListSketchboardLabels(r.Context(), owner)
		if err != nil {
			s.failure(w, r, "list sketchboard labels", err)
			return
		}
		web.Success(w, http.StatusOK, labels, nil)
	}
}

// handleSaveLabel adds or changes a label
//
//	@Summary		Create or Update Sketchboard Label
//	@Description	adds a label to an owner's sketchboards, or renames and recolors one. The colors are those of project
//	@Description	labels, gray when none is given.
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			label	body		sketchboardLabelRequestBody	true	"the name and color"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.SketchboardLabel}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-labels [post]
//	@Router			/teams/{teamId}/sketchboard-labels [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-labels [post]
//	@Router			/organizations/{orgId}/sketchboard-labels [post]
//	@Router			/projects/{projectId}/sketchboard-labels/{labelId} [put]
//	@Router			/teams/{teamId}/sketchboard-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/sketchboard-labels/{labelId} [put]
func (s *Service) handleSaveLabel(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardLabelRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		name, color, err := thunderdome.NormalizeSketchboardLabel(body.Name, body.Color)
		if err != nil {
			s.failure(w, r, "validate sketchboard label", err)
			return
		}
		label := &thunderdome.SketchboardLabel{ID: r.PathValue("labelId"), Name: name, Color: color}
		if label.ID == "" {
			label, err = s.SketchboardDataSvc.CreateSketchboardLabel(r.Context(), owner, name, color)
		} else if _, ok := web.PathIDs(w, r, "labelId"); !ok {
			return
		} else {
			err = s.SketchboardDataSvc.UpdateSketchboardLabel(r.Context(), owner, label.ID, name, color)
		}
		if err != nil {
			s.failure(w, r, "save sketchboard label", err)
			return
		}
		web.Success(w, http.StatusOK, label, nil)
	}
}

// handleDeleteLabel removes a label
//
//	@Summary		Delete Sketchboard Label
//	@Description	removes one of the owner's own labels, from the sketchboards that carry it too
//	@Tags			sketchboard
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-labels/{labelId} [delete]
//	@Router			/teams/{teamId}/sketchboard-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/sketchboard-labels/{labelId} [delete]
func (s *Service) handleDeleteLabel(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := ids(w, r, pathName, "labelId")
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.DeleteSketchboardLabel(r.Context(), owner, id); err != nil {
			s.failure(w, r, "delete sketchboard label", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleTemplates gets the templates sketchboards can start from
//
//	@Summary		Get Sketchboard Templates
//	@Description	get the saved templates of an owner and of the owners above it
//	@Tags			sketchboard
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=sketchboardTemplatesResponse}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-templates [get]
//	@Router			/teams/{teamId}/sketchboard-templates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-templates [get]
//	@Router			/organizations/{orgId}/sketchboard-templates [get]
func (s *Service) handleTemplates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		templates, err := s.SketchboardDataSvc.ListSketchboardTemplates(r.Context(), owner)
		if err != nil {
			s.failure(w, r, "list sketchboard templates", err)
			return
		}
		admin := ownerAdmin(r, pathName)
		canSave := admin
		if admin {
			if canSave, err = s.paid(r, owner); err != nil {
				s.failure(w, r, "check subscription", err)
				return
			}
		}
		web.Success(w, http.StatusOK, sketchboardTemplatesResponse{
			Templates: templates, CanSave: canSave, CanDelete: admin,
		}, nil)
	}
}

// templateAdmin refuses anyone but an admin of the owner
func templateAdmin(w http.ResponseWriter, r *http.Request, pathName string) bool {
	if !ownerAdmin(r, pathName) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_ADMIN"))
		return false
	}

	return true
}

// handleSaveTemplate saves a sketchboard as a template, or renames one
//
//	@Summary		Create or Rename Sketchboard Template
//	@Description	saves what is on a sketchboard as a template of its owner, or renames a template. Owner admins only,
//	@Description	and the owner must be subscribed where the instance requires it.
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			template	body		sketchboardTemplateRequestBody	true	"the name, and the board it is from"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SketchboardTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-templates [post]
//	@Router			/teams/{teamId}/sketchboard-templates [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-templates [post]
//	@Router			/organizations/{orgId}/sketchboard-templates [post]
//	@Router			/projects/{projectId}/sketchboard-templates/{templateId} [put]
//	@Router			/teams/{teamId}/sketchboard-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/sketchboard-templates/{templateId} [put]
func (s *Service) handleSaveTemplate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok || !templateAdmin(w, r, pathName) {
			return
		}
		paid, err := s.paid(r, owner)
		if err != nil {
			s.failure(w, r, "check subscription", err)
			return
		}
		if !paid {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_SUBSCRIBED_USER"))
			return
		}
		var body sketchboardTemplateRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		name := strings.Join(strings.Fields(strings.ToValidUTF8(body.Name, "")), " ")
		templateID := r.PathValue("templateId")
		if name == "" || utf8.RuneCountInString(name) > thunderdome.SketchboardNameMaxLength ||
			(templateID == "" && body.SketchboardID == "") {
			s.failure(w, r, "validate sketchboard template", thunderdome.ErrSketchboardInvalid)
			return
		}
		template := &thunderdome.SketchboardTemplate{ID: templateID, Name: name}
		if templateID == "" {
			template, err = s.SketchboardDataSvc.CreateSketchboardTemplate(r.Context(), owner, userID(r), name,
				body.SketchboardID)
		} else if _, ok := web.PathIDs(w, r, "templateId"); !ok {
			return
		} else {
			err = s.SketchboardDataSvc.RenameSketchboardTemplate(r.Context(), owner, templateID, name)
		}
		if err != nil {
			s.failure(w, r, "save sketchboard template", err)
			return
		}
		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleDeleteTemplate removes a template
//
//	@Summary		Delete Sketchboard Template
//	@Description	removes one of the owner's own templates, leaving the boards made from it. Owner admins only.
//	@Tags			sketchboard
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-templates/{templateId} [delete]
//	@Router			/teams/{teamId}/sketchboard-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/sketchboard-templates/{templateId} [delete]
func (s *Service) handleDeleteTemplate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := ids(w, r, pathName, "templateId")
		if !ok || !templateAdmin(w, r, pathName) {
			return
		}
		if err := s.SketchboardDataSvc.DeleteSketchboardTemplate(r.Context(), owner, id); err != nil {
			s.failure(w, r, "delete sketchboard template", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// targets are the owners the person asking may draw for
func (s *Service) targets(r *http.Request) ([]*thunderdome.SketchboardTarget, error) {
	found, err := s.SketchboardDataSvc.SketchboardTargets(r.Context(), userID(r))
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(found, func(t *thunderdome.SketchboardTarget) bool {
		return !s.Owners.CanDraw(r.Context(), userID(r), userType(r), *t)
	}), nil
}

// handleTargets gets where sketchboards can be cloned or moved to
//
//	@Summary		Get Sketchboard Targets
//	@Description	get the projects, teams, departments and organizations the person can draw for, which sketchboards can
//	@Description	be cloned and moved to
//	@Tags			sketchboard
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardTarget}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboard-targets [get]
//	@Router			/teams/{teamId}/sketchboard-targets [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboard-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboard-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboard-targets [get]
//	@Router			/organizations/{orgId}/sketchboard-targets [get]
func (s *Service) handleTargets(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := scope(w, r, pathName); !ok {
			return
		}
		targets, err := s.targets(r)
		if err != nil {
			s.failure(w, r, "list sketchboard targets", err)
			return
		}
		web.Success(w, http.StatusOK, targets, nil)
	}
}

// transfer reads where a board is to go, and checks the person may draw there
func (s *Service) transfer(w http.ResponseWriter, r *http.Request, pathName string) (
	source thunderdome.SketchboardScope, board *thunderdome.Sketchboard, target *thunderdome.SketchboardTarget,
	name string, ok bool,
) {
	source, id, ok := scopeAndID(w, r, pathName)
	if !ok {
		return
	}
	var body sketchboardTransferRequestBody
	if ok = web.DecodeValid(w, r, &body); !ok {
		return
	}
	ok = false
	targets, err := s.targets(r)
	if err != nil {
		s.failure(w, r, "list sketchboard targets", err)
		return
	}
	for _, found := range targets {
		if found.Kind == body.Kind && found.ID == body.ID {
			target = found
		}
	}
	if target == nil {
		s.failure(w, r, "transfer sketchboard", thunderdome.ErrSketchboardTargetInvalid)
		return
	}
	board, err = s.SketchboardDataSvc.GetSketchboard(r.Context(), source, id, 0)
	if err != nil {
		s.failure(w, r, "get sketchboard", err)
		return
	}

	return source, board, target, body.Name, true
}

// handleClone copies a sketchboard
//
//	@Summary		Clone Sketchboard
//	@Description	makes a copy of a sketchboard for an owner the person can draw for, which may be its own. Its pictures
//	@Description	are copied along, and the copy isn't made when there is no room for them.
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			transfer		body		sketchboardTransferRequestBody	true	"where the copy goes"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardTransferResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/clone [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/clone [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/clone [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/clone [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/clone [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/clone [post]
func (s *Service) handleClone(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source, board, target, name, ok := s.transfer(w, r, pathName)
		if !ok {
			return
		}
		input := thunderdome.SketchboardInput{Name: name, Description: board.Description}
		if strings.TrimSpace(name) == "" {
			input.Name = board.Name
		}
		if err := input.Normalize(); err != nil {
			s.failure(w, r, "validate sketchboard", err)
			return
		}
		ctx := r.Context()
		copies, err := s.copyImages(ctx, source, target.Scope(), target.OrganizationID, userID(r), board.Elements)
		if err != nil {
			s.imageFailure(w, r, "clone sketchboard pictures", err)
			return
		}
		made, err := s.SketchboardDataSvc.CreateSketchboard(ctx, target.Scope(), userID(r), input,
			copied(thunderdome.SketchboardContent{Background: board.Background, Elements: board.Elements}, copies))
		if err != nil {
			s.failure(w, r, "clone sketchboard", err)
			return
		}
		// those the copy's owner can see go along
		if err := s.cloneLabels(ctx, source, board.ID, userID(r), target.Scope(), made.ID); err != nil {
			s.failure(w, r, "clone sketchboard labels", err)
			return
		}
		web.Success(w, http.StatusOK, sketchboardTransferResponse{ID: made.ID}, nil)
	}
}

func (s *Service) cloneLabels(ctx context.Context, source thunderdome.SketchboardScope, sourceID string, userID string,
	target thunderdome.SketchboardScope, targetID string,
) error {
	boards, err := s.SketchboardDataSvc.ListSketchboards(ctx, source, userID, "")
	if err != nil {
		return err
	}
	for _, board := range boards {
		if board.ID == sourceID && len(board.Labels) > 0 {
			return s.SketchboardDataSvc.SetSketchboardLabels(ctx, target, targetID, board.Labels)
		}
	}

	return nil
}

// handleMove gives a sketchboard to another owner
//
//	@Summary		Move Sketchboard
//	@Description	moves a sketchboard to an owner the person can draw for, for whoever made it and the admins of what owns
//	@Description	it. Its pictures are copied along, and it isn't moved when there is no room for them.
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			transfer		body		sketchboardTransferRequestBody	true	"where it goes"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardTransferResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/move [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/move [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/move [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/move [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/move [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/move [post]
func (s *Service) handleMove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source, board, target, _, ok := s.transfer(w, r, pathName)
		if !ok {
			return
		}
		if !ownerAdmin(r, pathName) && board.CreatedBy != userID(r) {
			s.failure(w, r, "move sketchboard", thunderdome.ErrSketchboardDeleteForbidden)
			return
		}
		if target.Scope() == source {
			s.failure(w, r, "move sketchboard", thunderdome.ErrSketchboardTargetInvalid)
			return
		}
		ctx := r.Context()
		// the pictures of its history and versions go along too
		shown, err := s.SketchboardDataSvc.SketchboardImages(ctx, board.ID)
		if err != nil {
			s.failure(w, r, "list sketchboard pictures", err)
			return
		}
		elements := make([]*thunderdome.SketchElement, len(shown))
		for i, image := range shown {
			elements[i] = &thunderdome.SketchElement{Image: image}
		}
		copies, err := s.copyImages(ctx, source, target.Scope(), target.OrganizationID, userID(r), elements)
		if err != nil {
			s.imageFailure(w, r, "move sketchboard pictures", err)
			return
		}
		// only those that were copied, so the rest stay named as they are
		maps.DeleteFunc(copies, func(_ string, to string) bool { return to == "" })
		if err := s.SketchboardDataSvc.MoveSketchboard(ctx, source, board.ID, target.Scope(), userID(r), copies); err != nil {
			s.failure(w, r, "move sketchboard", err)
			return
		}
		if s.Live != nil {
			// it is no longer where those with it open are looking
			s.Live.Deleted(board.ID)
		}
		web.Success(w, http.StatusOK, sketchboardTransferResponse{ID: board.ID}, nil)
	}
}
