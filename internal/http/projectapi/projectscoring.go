package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type scoringRankResponseBody struct {
	// Ranked is how many items of the backlog were put in order
	Ranked int `json:"ranked"`
} //	@name	http.scoringRankResponseBody

// handleGetProjectScoring gets how a project scores its work items
//
//	@Summary		Get Project Scoring Model
//	@Description	get the model a project scores its work items with, RICE, ICE, WSJF, MoSCoW or a custom model of
//	@Description	weighted number fields, and the custom fields it reads. The model is empty when there is none.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ScoringModel}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/scoring [get]
func (s *Service) handleGetProjectScoring() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		model, err := s.WorkItemDataSvc.GetProjectScoring(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get project scoring", err)
			return
		}

		web.Success(w, http.StatusOK, model, nil)
	}
}

// handleProjectScoringSet sets how a project scores its work items
//
//	@Summary		Set Project Scoring Model
//	@Description	sets the model a project scores its work items with, which scores them again. The fields the model
//	@Description	reads are named by role; a role left out is read from a field of the project of the same name, which is
//	@Description	made when there is none. Items have no score until all the inputs of the model are set.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			scoring		body		thunderdome.ScoringModelInput	true	"the model"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ScoringModel}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/scoring [put]
func (s *Service) handleProjectScoringSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var input thunderdome.ScoringModelInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set project scoring", err)
			return
		}

		model, err := s.WorkItemDataSvc.SetProjectScoring(r.Context(), ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set project scoring", err)
			return
		}

		web.Success(w, http.StatusOK, model, nil)
	}
}

// handleProjectScoringDelete stops a project scoring its work items
//
//	@Summary		Remove Project Scoring Model
//	@Description	stops the project scoring its work items, which clears their scores. The fields the model read stay.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/scoring [delete]
func (s *Service) handleProjectScoringDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteProjectScoring(r.Context(), ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete project scoring", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectScoringRank puts the backlog in the order of the items' scores
//
//	@Summary		Rank Backlog By Score
//	@Description	puts the backlog, the unfinished items that are in no running sprint, in the order of their scores,
//	@Description	the highest first. Items without a score follow in the order they had, and the rest of the project
//	@Description	stays where it was.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=scoringRankResponseBody}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/scoring/rank [post]
func (s *Service) handleProjectScoringRank() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		ranked, err := s.WorkItemDataSvc.RankItemsByScore(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "rank items by score", err)
			return
		}

		web.Success(w, http.StatusOK, scoringRankResponseBody{Ranked: ranked}, nil)
	}
}
