package ritualapi

import (
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const shoutoutFeedMaxLimit = 100

type shoutoutCreateRequestBody struct {
	AudienceType string   `json:"audienceType" validate:"required,oneof=team department organization" enums:"team,department,organization"`
	AudienceID   string   `json:"audienceId" validate:"required,uuid"`
	RecipientIDs []string `json:"recipientIds" validate:"required,min=1,max=20,dive,uuid"`
	// Message is plain text of up to 500 characters
	Message string `json:"message" validate:"required"`
	// ValueIDs are up to 5 of the company values offered for who it is shared with
	ValueIDs []string `json:"valueIds" validate:"max=5,dive,uuid"`
} //	@name	http.shoutoutCreateRequestBody

type shoutoutHiddenRequestBody struct {
	Hidden *bool `json:"hidden" validate:"required"`
} //	@name	http.shoutoutHiddenRequestBody

type shoutoutReactionRequestBody struct {
	Reaction string `json:"reaction" validate:"required"`
} //	@name	http.shoutoutReactionRequestBody

func (s *Service) registerShoutoutRoutes(router *http.ServeMux, prefix string) {
	handle := func(pattern string, path string, h http.HandlerFunc) {
		router.Handle(pattern+" "+prefix+"/api/shoutouts"+path, s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h)))
	}
	s.registerCompanyValueRoutes(router, prefix)
	handle("GET", "", s.handleShoutoutFeed())
	handle("POST", "", s.handleShoutoutCreate())
	handle("GET", "/audiences", s.handleShoutoutAudiences())
	handle("GET", "/audiences/{audienceType}/{audienceId}/people", s.handleShoutoutPeople())
	handle("DELETE", "/{shoutoutId}", s.handleShoutoutDelete())
	handle("PUT", "/{shoutoutId}/hidden", s.handleShoutoutHidden())
	handle("POST", "/{shoutoutId}/reactions", s.handleShoutoutReactionAdd())
	handle("DELETE", "/{shoutoutId}/reactions/{reactionId}", s.handleShoutoutReactionDelete())
}

func (s *Service) shoutoutFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrShoutoutInvalid), errors.Is(err, thunderdome.ErrShoutoutRecipientInvalid),
		errors.Is(err, thunderdome.ErrCompanyValueInvalid), errors.Is(err, thunderdome.ErrCompanyValueExists),
		errors.Is(err, thunderdome.ErrCompanyValueLimit):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrShoutoutNotFound), errors.Is(err, thunderdome.ErrCompanyValueNotFound),
		errors.Is(err, thunderdome.ErrShoutoutAudienceNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrShoutoutNotAllowed):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// shoutoutBody reads, trims and checks a request body
func (s *Service) shoutoutBody(w http.ResponseWriter, r *http.Request, into any) bool {
	if !web.DecodeBody(w, r, into) {
		return false
	}
	switch body := into.(type) {
	case *shoutoutCreateRequestBody:
		body.Message = strings.TrimSpace(body.Message)
	case *shoutoutReactionRequestBody:
		body.Reaction = strings.TrimSpace(body.Reaction)
	}
	if err := validate.Struct(into); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// shoutoutAudience checks what names a team, department or organization in a request
func (s *Service) shoutoutAudience(w http.ResponseWriter, r *http.Request, audienceType string, audienceID string) bool {
	err := validate.Var(audienceType, "required,oneof=team department organization")
	if err == nil {
		err = validate.Var(audienceID, "required,uuid")
	}
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// handleShoutoutFeed lists shoutouts and check-in kudos, newest first
//
//	@Summary		Get Shoutouts
//	@Description	lists the shoutouts shared with the teams, departments and organizations of the signed in user, and
//	@Description	their teams' check-in kudos, newest first. Name one of them to list only its own, which its admins
//	@Description	may too, though never kudos of a team they are not on. A kudo's message is sanitized HTML, a
//	@Description	shoutout's is plain text.
//	@Tags			shoutout
//	@Produce		json
//	@Param			audienceType	query		string	false	"team, department or organization"
//	@Param			audienceId		query		string	false	"the ID of it"
//	@Param			valueId			query		string	false	"only shoutouts carrying this company value"
//	@Param			aboutMe			query		bool	false	"only those praising the signed in user, leaving out any they hid"
//	@Param			limit			query		int		false	"Max number of results to return, up to 100"
//	@Param			offset			query		int		false	"Starting point to return rows from"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Shoutout,meta=http.pagination}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts [get]
func (s *Service) handleShoutoutFeed() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := web.LimitOffset(r)
		limit = min(limit, shoutoutFeedMaxLimit)
		query := r.URL.Query()
		audienceType, audienceID := query.Get("audienceType"), query.Get("audienceId")
		if (audienceType != "" || audienceID != "") && !s.shoutoutAudience(w, r, audienceType, audienceID) {
			return
		}

		valueID := query.Get("valueId")
		if valueID != "" {
			if err := validate.Var(valueID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		entries, count, err := s.ShoutoutDataSvc.ShoutoutFeed(r.Context(), web.SessionUserID(r),
			audienceType, audienceID, valueID, query.Get("aboutMe") == "true", limit, offset)
		if err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutFeed", err)
			return
		}

		web.Success(w, http.StatusOK, entries, &web.Pagination{Count: count, Limit: limit, Offset: offset})
	}
}

// handleShoutoutAudiences lists who the user can share shoutouts with
//
//	@Summary		Get Shoutout Audiences
//	@Description	lists the organizations, departments and teams the signed in user belongs to that have shoutouts on
//	@Tags			shoutout
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.ShoutoutAudience}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts/audiences [get]
func (s *Service) handleShoutoutAudiences() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audiences, err := s.ShoutoutDataSvc.ShoutoutAudiences(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutAudiences", err)
			return
		}

		web.Success(w, http.StatusOK, audiences, nil)
	}
}

// handleShoutoutPeople lists who the user can praise in an audience
//
//	@Summary		Get Shoutout People
//	@Description	lists who can be praised in a team, department or organization the signed in user belongs to
//	@Tags			shoutout
//	@Produce		json
//	@Param			audienceType	path		string	true	"team, department or organization"
//	@Param			audienceId		path		string	true	"the ID of it"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.ShoutoutUser}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		403				object		http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts/audiences/{audienceType}/{audienceId}/people [get]
func (s *Service) handleShoutoutPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audienceType, audienceID := r.PathValue("audienceType"), r.PathValue("audienceId")
		if !s.shoutoutAudience(w, r, audienceType, audienceID) {
			return
		}

		people, err := s.ShoutoutDataSvc.ShoutoutPeople(r.Context(), web.SessionUserID(r), audienceType, audienceID)
		if err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutPeople", err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}

// handleShoutoutCreate gives a shoutout
//
//	@Summary		Create Shoutout
//	@Description	praises one or more others of a team, department or organization the signed in user belongs to
//	@Tags			shoutout
//	@Accept			json
//	@Produce		json
//	@Param			shoutout	body		shoutoutCreateRequestBody	true	"the shoutout"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		403			object		http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts [post]
func (s *Service) handleShoutoutCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := shoutoutCreateRequestBody{}
		if !s.shoutoutBody(w, r, &body) {
			return
		}

		id, err := s.ShoutoutDataSvc.ShoutoutCreate(r.Context(), web.SessionUserID(r),
			body.AudienceType, body.AudienceID, body.RecipientIDs, body.Message, body.ValueIDs)
		if err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutCreate", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handleShoutoutDelete deletes a shoutout
//
//	@Summary		Delete Shoutout
//	@Description	deletes a shoutout, for its author or an admin of who it is shared with
//	@Tags			shoutout
//	@Produce		json
//	@Param			shoutoutId	path		string	true	"the shoutout ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts/{shoutoutId} [delete]
func (s *Service) handleShoutoutDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "shoutoutId")
		if !ok {
			return
		}

		if err := s.ShoutoutDataSvc.ShoutoutDelete(r.Context(), web.SessionUserID(r), ids[0]); err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutDelete", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleShoutoutHidden hides or shows the user's part in a shoutout
//
//	@Summary		Hide Shoutout
//	@Description	hides or shows again the signed in user's name on a shoutout praising them. Once everyone praised
//	@Description	has hidden it, only they and its author see it.
//	@Tags			shoutout
//	@Accept			json
//	@Produce		json
//	@Param			shoutoutId	path		string						true	"the shoutout ID"
//	@Param			hidden		body		shoutoutHiddenRequestBody	true	"whether it is hidden"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts/{shoutoutId}/hidden [put]
func (s *Service) handleShoutoutHidden() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "shoutoutId")
		if !ok {
			return
		}
		body := shoutoutHiddenRequestBody{}
		if !s.shoutoutBody(w, r, &body) {
			return
		}

		if err := s.ShoutoutDataSvc.ShoutoutSetHidden(r.Context(), web.SessionUserID(r), ids[0], *body.Hidden); err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutHidden", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleShoutoutReactionAdd reacts to a shoutout
//
//	@Summary		Add Shoutout Reaction
//	@Description	adds the signed in user's emoji reaction to a shoutout they can see
//	@Tags			shoutout
//	@Accept			json
//	@Produce		json
//	@Param			shoutoutId	path		string						true	"the shoutout ID"
//	@Param			reaction	body		shoutoutReactionRequestBody	true	"the reaction"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		403			object		http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts/{shoutoutId}/reactions [post]
func (s *Service) handleShoutoutReactionAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "shoutoutId")
		if !ok {
			return
		}
		body := shoutoutReactionRequestBody{}
		if !s.shoutoutBody(w, r, &body) {
			return
		}

		if err := s.ShoutoutDataSvc.ShoutoutReact(r.Context(), web.SessionUserID(r), ids[0], body.Reaction); err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutReactionAdd", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleShoutoutReactionDelete removes a reaction from a shoutout
//
//	@Summary		Delete Shoutout Reaction
//	@Description	removes the signed in user's own reaction from a shoutout
//	@Tags			shoutout
//	@Produce		json
//	@Param			shoutoutId	path		string	true	"the shoutout ID"
//	@Param			reactionId	path		string	true	"the reaction ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		403			object		http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/shoutouts/{shoutoutId}/reactions/{reactionId} [delete]
func (s *Service) handleShoutoutReactionDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "shoutoutId", "reactionId")
		if !ok {
			return
		}

		if err := s.ShoutoutDataSvc.ShoutoutUnreact(r.Context(), web.SessionUserID(r), ids[0], ids[1]); err != nil {
			s.shoutoutFailure(w, r, "handleShoutoutReactionDelete", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
