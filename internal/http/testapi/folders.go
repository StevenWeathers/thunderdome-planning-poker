package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTestFolders lists a project's test folders
//
//	@Summary		Get Test Folders
//	@Description	get the folders of the project's test cases
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TestFolder}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-folders [get]
func (s *Service) handleGetTestFolders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		folders, err := s.Data.ListTestFolders(r.Context(), ids[0])
		if err != nil {
			s.failed(w, r, "list test folders", err)
			return
		}

		web.Success(w, http.StatusOK, folders, nil)
	}
}

// handleTestFolderCreate adds a test folder
//
//	@Summary		Create Test Folder
//	@Description	adds a folder for test cases. Folders nest up to 5 levels.
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			folder		body		thunderdome.TestFolderInput	true	"the folder"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestFolder}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-folders [post]
func (s *Service) handleTestFolderCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input := thunderdome.TestFolderInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		folder, err := s.Data.CreateTestFolder(r.Context(), ids[0], input)
		if err != nil {
			s.failed(w, r, "create test folder", err)
			return
		}

		web.Success(w, http.StatusOK, folder, nil)
	}
}

// handleTestFolderUpdate renames or moves a test folder
//
//	@Summary		Update Test Folder
//	@Description	renames a folder, or moves it and what is in it
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			folderId	path		string						true	"the folder ID"
//	@Param			folder		body		thunderdome.TestFolderInput	true	"the folder"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestFolder}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-folders/{folderId} [put]
func (s *Service) handleTestFolderUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "folderId")
		if !ok {
			return
		}
		input := thunderdome.TestFolderInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		folder, err := s.Data.UpdateTestFolder(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failed(w, r, "update test folder", err)
			return
		}

		web.Success(w, http.StatusOK, folder, nil)
	}
}

// handleTestFolderDelete removes a test folder
//
//	@Summary		Delete Test Folder
//	@Description	removes a folder, moving its cases and folders up to where it was
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			folderId	path		string	true	"the folder ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-folders/{folderId} [delete]
func (s *Service) handleTestFolderDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "folderId")
		if !ok {
			return
		}
		if err := s.Data.DeleteTestFolder(r.Context(), ids[0], ids[1]); err != nil {
			s.failed(w, r, "delete test folder", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
