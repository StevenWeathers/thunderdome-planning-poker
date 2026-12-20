package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetBoardLimits gets the work in progress limits of a project's board
//
//	@Summary		Get Board Limits
//	@Description	get the most cards each column of the project's board should hold, by column: todo, in_progress and
//	@Description	done, or the ID of a status when the board has a column for each. A column without a limit is left out.
//	@Description	Limits warn on the board, and stop cards moving into a full column only when the board's settings say so.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.BoardLimits}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/board-limits [get]
func (s *Service) handleGetBoardLimits() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, boardID, ok := s.boardIDs(w, r)
		if !ok {
			return
		}

		limits, err := s.WorkItemDataSvc.GetBoardLimits(r.Context(), projectID, boardID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get board limits", err)
			return
		}

		web.Success(w, http.StatusOK, limits, nil)
	}
}

// handleSetBoardLimits replaces the work in progress limits of a project's board
//
//	@Summary		Set Board Limits
//	@Description	replaces the limits of the project's board. Each is a whole number from 1 to 999 for the column todo,
//	@Description	in_progress or done, or for a status the project offers by its ID, and a column left out has no limit.
//	@Description	Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			limits		body		thunderdome.BoardLimits	true	"the limits by column"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.BoardLimits}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/board-limits [put]
func (s *Service) handleSetBoardLimits() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, boardID, ok := s.boardIDs(w, r)
		if !ok {
			return
		}
		limits := thunderdome.BoardLimits{}
		if !web.DecodeBody(w, r, &limits) {
			return
		}
		if err := limits.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set board limits", err)
			return
		}

		if err := s.WorkItemDataSvc.SetBoardLimits(r.Context(), projectID, boardID, limits); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set board limits", err)
			return
		}

		web.Success(w, http.StatusOK, limits, nil)
	}
}

// handleGetBoardSettings gets how a project's board is laid out
//
//	@Summary		Get Board Settings
//	@Description	get how the project's board is laid out: with a column for each category of status or for each status,
//	@Description	how many days done cards stay on it, the backlog statuses it leaves out, and whether cards can't be
//	@Description	moved into a column that is at its limit
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.BoardSettings}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/board-settings [get]
func (s *Service) handleGetBoardSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, boardID, ok := s.boardIDs(w, r)
		if !ok {
			return
		}

		settings, err := s.WorkItemDataSvc.GetBoardSettings(r.Context(), projectID, boardID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get board settings", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleSetBoardSettings sets how a project's board is laid out
//
//	@Summary		Set Board Settings
//	@Description	sets how the project's board is laid out, with the columnMode category or status. Limits of the
//	@Description	columns of the other mode are kept. hideDoneAfterDays, 0 to 365 with 0 for never, is how long done
//	@Description	cards stay on the board. backlogStatusIds are the To do statuses of work not yet committed to, which
//	@Description	the board leaves out; at least one To do status must not be among them. blockFullColumns refuses a
//	@Description	change of status that puts a card in a column at its limit, with BOARD_COLUMN_FULL:limit:board. Each is
//	@Description	left as it is when not given. Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			settings	body		thunderdome.BoardSettings	true	"the settings"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.BoardSettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/board-settings [put]
func (s *Service) handleSetBoardSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, boardID, ok := s.boardIDs(w, r)
		if !ok {
			return
		}
		settings := thunderdome.BoardSettings{}
		if !web.DecodeBody(w, r, &settings) {
			return
		}
		if err := settings.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set board settings", err)
			return
		}

		if err := s.WorkItemDataSvc.SetBoardSettings(r.Context(), projectID, boardID, settings); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set board settings", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}
