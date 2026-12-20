package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectLabelInput reads and validates a managed label from a request
func (s *Service) projectLabelInput(w http.ResponseWriter, r *http.Request) (thunderdome.ProjectLabelInput, bool) {
	var input thunderdome.ProjectLabelInput
	if !web.DecodeBody(w, r, &input) {
		return input, false
	}
	if err := input.Normalize(); err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate project label", err)
		return input, false
	}

	return input, true
}

// handleGetProjectLabels gets the managed labels of a project
//
//	@Summary		Get Project Labels
//	@Description	gets the labels the project offers its work items by name, with their colors and how many items have each
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectLabel}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/labels [get]
func (s *Service) handleGetProjectLabels() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		labels, err := s.WorkItemDataSvc.ListProjectLabels(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list project labels", err)
			return
		}

		web.Success(w, http.StatusOK, labels, nil)
	}
}

// handleProjectLabelCreate adds a managed label to a project
//
//	@Summary		Create Project Label
//	@Description	adds a label to the project, which is gray when no color is given. Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			label		body		thunderdome.ProjectLabelInput	true	"the name and color"
//	@Success		201			{object}	http.standardJsonResponse{data=thunderdome.ProjectLabel}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/labels [post]
func (s *Service) handleProjectLabelCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.projectLabelInput(w, r)
		if !ok {
			return
		}

		label, err := s.WorkItemDataSvc.CreateProjectLabel(r.Context(), ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create project label", err)
			return
		}

		web.Success(w, http.StatusCreated, label, nil)
	}
}

// handleProjectLabelUpdate changes a managed label
//
//	@Summary		Update Project Label
//	@Description	changes the name and color of a project label. Items that have the label are given the new name.
//	@Description	Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			labelId		path		string							true	"the label ID"
//	@Param			label		body		thunderdome.ProjectLabelInput	true	"the name and color"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectLabel}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/labels/{labelId} [put]
func (s *Service) handleProjectLabelUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "labelId")
		if !ok {
			return
		}
		input, ok := s.projectLabelInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		label, err := s.WorkItemDataSvc.UpdateProjectLabel(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update project label", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}

// handleProjectLabelDelete removes a managed label
//
//	@Summary		Delete Project Label
//	@Description	removes a label from the project and from the work items that have it. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			labelId		path		string	true	"the label ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/labels/{labelId} [delete]
func (s *Service) handleProjectLabelDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "labelId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.DeleteProjectLabel(r.Context(), ids[0], ids[1], userID); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete project label", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type projectLabelMergeRequestBody struct {
	// SourceIDs are the labels to merge into the one in the path, at most thunderdome.ProjectLabelsMax
	SourceIDs []string `json:"sourceIds" validate:"required,min=1,max=500,dive,uuid"`
} //	@name	http.projectLabelMergeRequestBody

// handleProjectLabelMerge merges labels into one
//
//	@Summary		Merge Project Labels
//	@Description	gives the work items that have any of the source labels the label in the path, once each, and removes the
//	@Description	source labels. Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			labelId		path		string							true	"the label to keep"
//	@Param			merge		body		projectLabelMergeRequestBody	true	"the labels to merge into it"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectLabel}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/labels/{labelId}/merge [post]
func (s *Service) handleProjectLabelMerge() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "labelId")
		if !ok {
			return
		}
		var body projectLabelMergeRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		label, err := s.WorkItemDataSvc.MergeProjectLabels(r.Context(), ids[0], ids[1], body.SourceIDs, userID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "merge project labels", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}
