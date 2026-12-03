package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetBoardLimits gets the work in progress limits of a project's board
//
//	@Summary		Get Board Limits
//	@Description	get the most cards each column of the project's board should hold, by column: todo, in_progress and
//	@Description	done. A column without a limit is left out. Limits warn on the board and never stop a card moving.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.BoardLimits}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/board-limits [get]
func (s *Service) handleGetBoardLimits() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		limits, err := s.WorkItemDataSvc.GetBoardLimits(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "get board limits", err)
			return
		}

		s.Success(w, r, http.StatusOK, limits, nil)
	}
}

// handleSetBoardLimits replaces the work in progress limits of a project's board
//
//	@Summary		Set Board Limits
//	@Description	replaces the limits of the project's board. Each is a whole number from 1 to 999 for the column todo,
//	@Description	in_progress or done, and a column left out has no limit. Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			limits		body		thunderdome.BoardLimits	true	"the limits by column"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.BoardLimits}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/board-limits [put]
func (s *Service) handleSetBoardLimits() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		limits := thunderdome.BoardLimits{}
		if !s.decodeBody(w, r, &limits) {
			return
		}
		if err := limits.Normalize(); err != nil {
			s.workItemFailure(w, r, "set board limits", err)
			return
		}

		if err := s.WorkItemDataSvc.SetBoardLimits(r.Context(), ids[0], limits); err != nil {
			s.workItemFailure(w, r, "set board limits", err)
			return
		}

		s.Success(w, r, http.StatusOK, limits, nil)
	}
}
