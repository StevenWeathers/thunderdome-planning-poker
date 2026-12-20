package projectapi

import (
	"encoding/json"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type boardRequestBody struct {
	Name string `json:"name" validate:"required"`
	// TeamID is a team of the project the board is for, empty for none
	TeamID string `json:"teamId" validate:"omitempty,uuid"`
	// Filters narrow what the board shows, a JSON object of BoardFilterNames and the values to filter by
	Filters json.RawMessage `json:"filters" swaggertype:"object"`
} //	@name	http.boardRequestBody

// boardIDs reads the project and the board of the request. The board is the default one when the address names none.
func (s *Service) boardIDs(w http.ResponseWriter, r *http.Request) (projectID string, boardID string, ok bool) {
	names := []string{"projectId"}
	if r.PathValue("boardId") != "" {
		names = append(names, "boardId")
	}
	ids, ok := web.PathIDs(w, r, names...)
	if !ok {
		return "", "", false
	}
	if len(ids) > 1 {
		boardID = ids[1]
	}

	return ids[0], boardID, true
}

// boardInput reads and validates the board in the request body
func (s *Service) boardInput(w http.ResponseWriter, r *http.Request) (thunderdome.BoardInput, bool) {
	var input thunderdome.BoardInput
	var body boardRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.BoardInput{Name: body.Name, TeamID: body.TeamID, Filters: body.Filters}
	if err := input.Normalize(); err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate board", err)
		return input, false
	}

	return input, true
}

// handleGetProjectBoards gets a project's boards
//
//	@Summary		Get Project Boards
//	@Description	get a project's boards, the default one first. Each has its own column mode, work in progress
//	@Description	limits, backlog statuses and how long done cards show, and is for the whole project or one of its
//	@Description	teams, whose running sprint it shows.
//	@Tags			board
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Board}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/boards [get]
func (s *Service) handleGetProjectBoards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		boards, err := s.WorkItemDataSvc.ListBoards(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list boards", err)
			return
		}

		web.Success(w, http.StatusOK, boards, nil)
	}
}

// handleGetProjectBoard gets one of a project's boards
//
//	@Summary		Get Project Board
//	@Description	get a board with its settings
//	@Tags			board
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			boardId		path		string	true	"the board ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Board}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/boards/{boardId} [get]
func (s *Service) handleGetProjectBoard() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "boardId")
		if !ok {
			return
		}

		board, err := s.WorkItemDataSvc.GetBoard(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get board", err)
			return
		}

		web.Success(w, http.StatusOK, board, nil)
	}
}

// handleProjectBoardCreate creates a board
//
//	@Summary		Create Project Board
//	@Description	creates a board with the default settings, for the whole project or one of its teams. Project admins
//	@Description	only.
//	@Tags			board
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			board		body		boardRequestBody	true	"the board"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Board}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/boards [post]
func (s *Service) handleProjectBoardCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.boardInput(w, r)
		if !ok {
			return
		}

		board, err := s.WorkItemDataSvc.CreateBoard(r.Context(), ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create board", err)
			return
		}

		web.Success(w, http.StatusOK, board, nil)
	}
}

// handleProjectBoardUpdate updates a board
//
//	@Summary		Update Project Board
//	@Description	replaces the name, team and filters of a board. Project admins only.
//	@Tags			board
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			boardId		path		string				true	"the board ID"
//	@Param			board		body		boardRequestBody	true	"the board"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Board}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/boards/{boardId} [put]
func (s *Service) handleProjectBoardUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "boardId")
		if !ok {
			return
		}
		input, ok := s.boardInput(w, r)
		if !ok {
			return
		}

		board, err := s.WorkItemDataSvc.UpdateBoard(r.Context(), ids[0], ids[1], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update board", err)
			return
		}

		web.Success(w, http.StatusOK, board, nil)
	}
}

// handleProjectBoardDefault makes a board the default
//
//	@Summary		Set Default Project Board
//	@Description	makes a board the one the project opens, and the one the board-settings and board-limits endpoints
//	@Description	read and write. Project admins only.
//	@Tags			board
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			boardId		path		string	true	"the board ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/boards/{boardId}/default [post]
func (s *Service) handleProjectBoardDefault() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "boardId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.SetDefaultBoard(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set default board", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectBoardDelete deletes a board
//
//	@Summary		Delete Project Board
//	@Description	deletes a board and its limits. The default board can't be deleted, make another the default first.
//	@Description	Project admins only.
//	@Tags			board
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			boardId		path		string	true	"the board ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/boards/{boardId} [delete]
func (s *Service) handleProjectBoardDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "boardId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteBoard(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete board", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
