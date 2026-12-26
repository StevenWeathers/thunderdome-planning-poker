package sketchboardapi

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type sketchboardPublishRequestBody struct {
	Note string `json:"note"`
	// Revision is that of the board as it was looked at, which is what gets published
	Revision int `json:"revision"`
} //	@name	http.sketchboardPublishRequestBody

type sketchboardPublishResponse struct {
	Version int `json:"version"`
} //	@name	http.sketchboardPublishResponse

// registerHistory adds a board's history and published versions
func (s *Service) registerHistory(router *http.ServeMux, path string, pathName string, read guard, write guard) {
	board := path + "/{sketchboardId}"
	router.Handle("GET "+board+"/history", read(s.handleHistory(pathName)))
	router.Handle("GET "+board+"/history/{entryId}", read(s.handleHistoryEntry(pathName)))
	router.Handle("POST "+board+"/history/{entryId}/restore", write(s.handleRestoreHistory(pathName)))
	router.Handle("GET "+board+"/versions", read(s.handleVersions(pathName)))
	router.Handle("POST "+board+"/versions", write(s.handlePublish(pathName)))
	router.Handle("GET "+board+"/versions/{version}", read(s.handleVersion(pathName)))
	router.Handle("POST "+board+"/versions/{version}/restore", write(s.handleRestoreVersion(pathName)))
}

// boardVersion reads the board and the version number from the path
func (s *Service) boardVersion(w http.ResponseWriter, r *http.Request, pathName string) (
	owner thunderdome.SketchboardScope, id string, version int, ok bool,
) {
	owner, id, ok = scopeAndID(w, r, pathName)
	if !ok {
		return
	}
	number, err := strconv.ParseInt(r.PathValue("version"), 10, 32)
	if err != nil || number < 1 {
		s.failure(w, r, "get sketchboard version", thunderdome.ErrSketchboardVersionNotFound)
		return owner, id, 0, false
	}

	return owner, id, int(number), true
}

// restored tells those with the board open what going back changed
func (s *Service) restored(w http.ResponseWriter, id string, restored *thunderdome.SketchboardRestored) {
	if s.Live != nil {
		if len(restored.Change.Upsert)+len(restored.Change.Remove) > 0 {
			s.Live.Changed(id, restored.Revision, restored.Change)
		}
		if restored.Background != nil {
			s.Live.Recolored(id, restored.Revision, *restored.Background, "")
		}
	}
	web.Success(w, http.StatusOK, sketchboardSaveResponse{Revision: restored.Revision}, nil)
}

// handleHistory gets who changed a board
//
//	@Summary		Get Sketchboard History
//	@Description	get who changed a sketchboard and when, newest first, without what was drawn
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardHistoryEntry}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/history [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/history [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/history [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/history [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/history [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/history [get]
func (s *Service) handleHistory(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		found, err := s.SketchboardDataSvc.ListSketchboardHistory(r.Context(), owner, id)
		if err != nil {
			s.failure(w, r, "list sketchboard history", err)
			return
		}
		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleHistoryEntry gets a board as an entry left it
//
//	@Summary		Get Sketchboard History Entry
//	@Description	get an entry of a sketchboard's history with the board as it left it
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			entryId			path		string	true	"the entry ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.SketchboardHistoryEntry}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/history/{entryId} [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/history/{entryId} [get]
func (s *Service) handleHistoryEntry(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "entryId")
		if !ok {
			return
		}
		entry, err := s.SketchboardDataSvc.GetSketchboardHistoryEntry(r.Context(), owner, id, ids[0])
		if err != nil {
			s.failure(w, r, "get sketchboard history", err)
			return
		}
		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleRestoreHistory goes back to an entry
//
//	@Summary		Restore Sketchboard History
//	@Description	makes a sketchboard what it was after an entry of its history, which is itself an entry
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			entryId			path		string	true	"the entry ID"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardSaveResponse}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/history/{entryId}/restore [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/history/{entryId}/restore [post]
func (s *Service) handleRestoreHistory(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "entryId")
		if !ok {
			return
		}
		restored, err := s.SketchboardDataSvc.RestoreSketchboardHistory(r.Context(), owner, id, userID(r), ids[0])
		if err != nil {
			s.failure(w, r, "restore sketchboard", err)
			return
		}
		s.restored(w, id, restored)
	}
}

// handleVersions gets a board's published versions
//
//	@Summary		Get Sketchboard Versions
//	@Description	get a sketchboard's published versions, newest first, without what they draw
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardVersion}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions [get]
func (s *Service) handleVersions(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		found, err := s.SketchboardDataSvc.ListSketchboardVersions(r.Context(), owner, id)
		if err != nil {
			s.failure(w, r, "list sketchboard versions", err)
			return
		}
		web.Success(w, http.StatusOK, found, nil)
	}
}

// handlePublish publishes a version
//
//	@Summary		Publish Sketchboard Version
//	@Description	keeps the saved sketchboard as a version that never changes
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			version			body		sketchboardPublishRequestBody	true	"what to publish"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardPublishResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions [post]
func (s *Service) handlePublish(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardPublishRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		note := strings.TrimSpace(strings.ToValidUTF8(body.Note, ""))
		if utf8.RuneCountInString(note) > thunderdome.SketchboardNoteMaxLength {
			s.failure(w, r, "validate sketchboard version", thunderdome.ErrSketchboardInvalid)
			return
		}
		version, err := s.SketchboardDataSvc.PublishSketchboard(r.Context(), owner, id, userID(r), note, body.Revision)
		if err != nil {
			s.failure(w, r, "publish sketchboard", err)
			return
		}
		web.Success(w, http.StatusOK, sketchboardPublishResponse{Version: version}, nil)
	}
}

// handleVersion gets a published version
//
//	@Summary		Get Sketchboard Version
//	@Description	get a published version with what it draws
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			version			path		int		true	"the version"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.SketchboardVersion}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version} [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version} [get]
func (s *Service) handleVersion(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		found, err := s.SketchboardDataSvc.GetSketchboardVersion(r.Context(), owner, id, version)
		if err != nil {
			s.failure(w, r, "get sketchboard version", err)
			return
		}
		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleRestoreVersion goes back to a published version
//
//	@Summary		Restore Sketchboard Version
//	@Description	makes a sketchboard what a published version has
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			version			path		int		true	"the version"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardSaveResponse}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version}/restore [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version}/restore [post]
func (s *Service) handleRestoreVersion(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		restored, err := s.SketchboardDataSvc.RestoreSketchboardVersion(r.Context(), owner, id, userID(r), version)
		if err != nil {
			s.failure(w, r, "restore sketchboard", err)
			return
		}
		s.restored(w, id, restored)
	}
}
