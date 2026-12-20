package ritualapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// teamAgreementItemRequest is one agreement of a team's working agreement
type teamAgreementItemRequest struct {
	// ID is that of an agreement already there, left out for a new one
	ID       string `json:"id" validate:"omitempty,uuid"`
	Title    string `json:"title" validate:"required,max=200"`
	Text     string `json:"text" validate:"max=2000"`
	Category string `json:"category" validate:"omitempty,oneof=meetings communication work quality decisions other"`
} //	@name	http.teamAgreementItemRequest

type teamAgreementRequestBody struct {
	// Version is the one that was changed, 0 for a team's first
	Version int `json:"version" validate:"min=0"`
	// Items are all the agreements, in order. Those left out are removed.
	Items []teamAgreementItemRequest `json:"items" validate:"max=50,dive"`
	// Note says why it was changed
	Note string `json:"note" validate:"max=500"`
} //	@name	http.teamAgreementRequestBody

type teamAgreementAcknowledgeRequestBody struct {
	// Version is the one that was read
	Version int `json:"version" validate:"required,min=1"`
} //	@name	http.teamAgreementAcknowledgeRequestBody

type teamAgreementSettingsRequestBody struct {
	// ReviewMonths is how many months there are between reviews, 0 for none
	ReviewMonths int `json:"reviewMonths" validate:"oneof=0 1 3 6 12"`
	// RetroPrompt is whether the team's retros open with a prompt to review the agreement
	RetroPrompt bool `json:"retroPrompt"`
} //	@name	http.teamAgreementSettingsRequestBody

// teamAgreementFailure writes the response to what went wrong with a team's agreement
func (s *Service) teamAgreementFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrAgreementInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrAgreementConflict):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrAgreementNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrAgreementNotMember):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("team_id", r.PathValue("teamId")),
			zap.Any("session_user_id", r.Context().Value(web.ContextKeyUserID)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// teamAgreementTeam gets and validates the team ID of the path, writing the failure response
func (s *Service) teamAgreementTeam(w http.ResponseWriter, r *http.Request) (string, bool) {
	teamID := r.PathValue("teamId")
	if err := validate.Var(teamID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", false
	}

	return teamID, true
}

// readTeamAgreementBody reads the body of a request into v, writing the failure response
func (s *Service) readTeamAgreementBody(w http.ResponseWriter, r *http.Request, v any) bool {
	raw, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(raw, v)
	}
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}
	if body, ok := v.(*teamAgreementRequestBody); ok {
		body.Note = strings.TrimSpace(body.Note)
		for i := range body.Items {
			body.Items[i].Title = strings.TrimSpace(body.Items[i].Title)
			body.Items[i].Text = strings.TrimSpace(body.Items[i].Text)
		}
	}
	if err := validate.Struct(v); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// respondTeamAgreement gives the agreement as it is after a change
func (s *Service) respondTeamAgreement(w http.ResponseWriter, r *http.Request, action string, teamID string) {
	agreement, err := s.AgreementDataSvc.AgreementGet(r.Context(), teamID)
	if err != nil {
		s.teamAgreementFailure(w, r, action, err)
		return
	}

	web.Success(w, http.StatusOK, agreement, nil)
}

// handleGetTeamAgreement handles getting the working agreement of a team
//
//	@Summary		Get Team Working Agreement
//	@Description	Gets a team's working agreement, who acknowledged it and when it is next reviewed. Its version is 0 when the team has none yet.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.TeamAgreement}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/agreement [get]
func (s *Service) handleGetTeamAgreement() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if teamID, ok := s.teamAgreementTeam(w, r); ok {
			s.respondTeamAgreement(w, r, "handleGetTeamAgreement", teamID)
		}
	}
}

// handleGetTeamAgreementVersions handles getting the history of a team's working agreement
//
//	@Summary		Get Team Working Agreement History
//	@Description	Gets the versions of a team's working agreement, latest first, with who made each and what it changed
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			limit	query	int		false	"Max number of results to return, up to 50"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.AgreementVersion}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/agreement/versions [get]
func (s *Service) handleGetTeamAgreementVersions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		teamID, ok := s.teamAgreementTeam(w, r)
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, thunderdome.AgreementMaxVersionsPage)

		versions, count, err := s.AgreementDataSvc.AgreementVersions(r.Context(), teamID, limit, offset)
		if err != nil {
			s.teamAgreementFailure(w, r, "handleGetTeamAgreementVersions", err)
			return
		}

		web.Success(w, http.StatusOK, versions, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleTeamAgreementSave handles making a new version of a team's working agreement
//
//	@Summary		Save Team Working Agreement
//	@Description	Makes a new version of a team's working agreement, which the members are asked to acknowledge. Any member who isn't a viewer can. Saving what is already there makes no version.
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId		path	string						true	"the team ID"
//	@Param			agreement	body	teamAgreementRequestBody	true	"all of the agreements, and the version they were changed from"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.TeamAgreement}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}	"someone else changed it since"
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/agreement [put]
func (s *Service) handleTeamAgreementSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		teamID, ok := s.teamAgreementTeam(w, r)
		if !ok {
			return
		}
		var body teamAgreementRequestBody
		if !s.readTeamAgreementBody(w, r, &body) {
			return
		}
		in := thunderdome.AgreementInput{
			Version: body.Version, Note: body.Note, Items: make([]*thunderdome.AgreementItem, 0, len(body.Items)),
		}
		for _, item := range body.Items {
			in.Items = append(in.Items, &thunderdome.AgreementItem{
				ID: item.ID, Title: item.Title, Text: item.Text, Category: item.Category,
			})
		}

		agreement, err := s.AgreementDataSvc.AgreementSave(ctx, teamID, ctx.Value(web.ContextKeyUserID).(string), in)
		if err != nil {
			s.teamAgreementFailure(w, r, "handleTeamAgreementSave", err)
			return
		}

		web.Success(w, http.StatusOK, agreement, nil)
	}
}

// handleTeamAgreementAcknowledge handles a member acknowledging their team's working agreement
//
//	@Summary		Acknowledge Team Working Agreement
//	@Description	Keeps that the current user acknowledged the version in force of their team's working agreement
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path	string								true	"the team ID"
//	@Param			version	body	teamAgreementAcknowledgeRequestBody	true	"the version that was read"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.TeamAgreement}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}	"it changed since it was read"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/agreement/acknowledge [post]
func (s *Service) handleTeamAgreementAcknowledge() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		teamID, ok := s.teamAgreementTeam(w, r)
		if !ok {
			return
		}
		var body teamAgreementAcknowledgeRequestBody
		if !s.readTeamAgreementBody(w, r, &body) {
			return
		}
		userID := ctx.Value(web.ContextKeyUserID).(string)
		if err := s.AgreementDataSvc.AgreementAcknowledge(ctx, teamID, userID, body.Version); err != nil {
			s.teamAgreementFailure(w, r, "handleTeamAgreementAcknowledge", err)
			return
		}

		s.respondTeamAgreement(w, r, "handleTeamAgreementAcknowledge", teamID)
	}
}

// handleTeamAgreementReview handles marking a team's working agreement reviewed
//
//	@Summary		Review Team Working Agreement
//	@Description	Keeps that the team reviewed its working agreement today, which sets when the next review is due
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.TeamAgreement}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/agreement/review [post]
func (s *Service) handleTeamAgreementReview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		teamID, ok := s.teamAgreementTeam(w, r)
		if !ok {
			return
		}
		if err := s.AgreementDataSvc.AgreementReview(ctx, teamID, ctx.Value(web.ContextKeyUserID).(string)); err != nil {
			s.teamAgreementFailure(w, r, "handleTeamAgreementReview", err)
			return
		}

		s.respondTeamAgreement(w, r, "handleTeamAgreementReview", teamID)
	}
}

// handleTeamAgreementSettings handles changing the review settings of a team's working agreement
//
//	@Summary		Set Team Working Agreement Settings
//	@Description	Sets how often a team's working agreement is reviewed and whether its retros prompt for it, for team admins
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId		path	string								true	"the team ID"
//	@Param			settings	body	teamAgreementSettingsRequestBody	true	"the settings"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.TeamAgreement}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/agreement/settings [put]
func (s *Service) handleTeamAgreementSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		teamID, ok := s.teamAgreementTeam(w, r)
		if !ok {
			return
		}
		var body teamAgreementSettingsRequestBody
		if !s.readTeamAgreementBody(w, r, &body) {
			return
		}
		if err := s.AgreementDataSvc.AgreementSetSettings(r.Context(), teamID, thunderdome.AgreementSettings{
			ReviewMonths: body.ReviewMonths, RetroPrompt: body.RetroPrompt,
		}); err != nil {
			s.teamAgreementFailure(w, r, "handleTeamAgreementSettings", err)
			return
		}

		s.respondTeamAgreement(w, r, "handleTeamAgreementSettings", teamID)
	}
}
