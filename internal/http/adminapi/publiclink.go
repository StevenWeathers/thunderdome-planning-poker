package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// publicLinkTypes limits a kind of content to those that can have a public link
const publicLinkTypes = "oneof=" + thunderdome.PublicLinkWikiPage + " " + thunderdome.PublicLinkStoryboard + " " +
	thunderdome.PublicLinkRoadmap + " " + thunderdome.PublicLinkDiagram + " " + thunderdome.PublicLinkSketchboard + " " + thunderdome.PublicLinkFeedbackPortal

type publicLinkLockRequestBody struct {
	Reason string `json:"reason" validate:"required,max=500" maxLength:"500"`
} //	@name	http.publicLinkLockRequestBody

// handleListPublicLinks lists what has a public link or is locked
//
//	@Summary		List Public Links
//	@Description	lists the wiki pages, storyboards, roadmaps and diagrams that have a public link and the feedback portals that
//	@Description	are on, and those of each whose sharing is locked, the locked first. The public page of one with a token is
//	@Description	the app's /shared/wiki/{token}, /shared/storyboards/{token}, /shared/roadmaps/{token}, /shared/diagrams/{token}, /shared/sketchboards/{token} or, for
//	@Description	a feedback portal, whose token is its address, /feedback/{token}.
//	@Tags			admin
//	@Produce		json
//	@Param			type	query		string	false	"the kind of content"	Enums(wiki_page, storyboard, roadmap, diagram, sketchboard, feedback_portal)
//	@Param			locked	query		bool	false	"only what is locked, or only what isn't"
//	@Param			search	query		string	false	"part of the name"
//	@Param			limit	query		int		false	"Max number of results to return"
//	@Param			offset	query		int		false	"Starting point to return rows from"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.PublicLink}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/public-links [get]
func (s *Service) handleListPublicLinks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		query := r.URL.Query()
		filter := thunderdome.PublicLinkFilter{
			Type:   query.Get("type"),
			Search: strings.TrimSpace(strings.ToValidUTF8(query.Get("search"), "")),
		}
		if filter.Type != "" {
			if err := validate.Var(filter.Type, publicLinkTypes); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_TYPE"))
				return
			}
		}
		if value := query.Get("locked"); value != "" {
			locked, err := strconv.ParseBool(value)
			if err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_LOCKED"))
				return
			}
			filter.Locked = &locked
		}
		limit, offset := web.LimitOffset(r)

		items, count, err := s.PublicLinkDataSvc.ListPublicLinks(ctx, filter, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleListPublicLinks error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		for _, item := range items {
			if item.Portal != nil && s.Config.FeedbackRequireLogin {
				item.Portal.RequireLogin = true
			}
		}

		// the tokens are secrets
		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, items, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// publicLinkTarget gets what the path names to lock or unlock, writing the failure response when it names nothing
func publicLinkTarget(w http.ResponseWriter, r *http.Request) (linkType string, id string, ok bool) {
	linkType, id = r.PathValue("linkType"), r.PathValue("linkId")
	if err := validate.Var(linkType, "required,"+publicLinkTypes); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_TYPE"))
		return "", "", false
	}
	if err := validate.Var(id, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", "", false
	}

	return linkType, id, true
}

func (s *Service) publicLinkFailure(w http.ResponseWriter, r *http.Request, action string, id string, err error) {
	if errors.Is(err, thunderdome.ErrPublicLinkNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrPublicLinkNotFound.Error()))
		return
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("public_link_id", id))
	web.Failure(w, http.StatusInternalServerError, err)
}

// handlePublicLinkLock locks public sharing of a wiki page, storyboard, roadmap, diagram or feedback portal
//
//	@Summary		Lock Public Link
//	@Description	locks public sharing of a wiki page, storyboard, roadmap, diagram or feedback portal. It isn't served to the
//	@Description	public, and no link can be made or the portal turned on, until it is unlocked. Those who manage it are told
//	@Description	the reason, in the app and by email.
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			linkType	path		string						true	"the kind of content"	Enums(wiki_page, storyboard, roadmap, diagram, sketchboard, feedback_portal)
//	@Param			linkId		path		string						true	"the wiki page, storyboard, roadmap or diagram ID, or the project ID of a feedback portal"
//	@Param			lock		body		publicLinkLockRequestBody	true	"why it is locked"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/public-links/{linkType}/{linkId}/lock [put]
func (s *Service) handlePublicLinkLock() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		adminID, _ := ctx.Value(web.ContextKeyUserID).(string)
		linkType, id, ok := publicLinkTarget(w, r)
		if !ok {
			return
		}
		var body publicLinkLockRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.Reason = strings.TrimSpace(strings.ToValidUTF8(body.Reason, ""))
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_REASON"))
			return
		}

		if err := s.PublicLinkDataSvc.LockPublicLink(ctx, linkType, id, adminID, body.Reason); err != nil {
			s.publicLinkFailure(w, r, "lock public link", id, err)
			return
		}
		s.Logger.Ctx(ctx).Info("public sharing locked", zap.String("public_link_type", linkType),
			zap.String("public_link_id", id), zap.String("session_user_id", adminID))
		s.notifyPublicLinkLocked(ctx, linkType, id, adminID, body.Reason)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handlePublicLinkUnlock lets a wiki page, storyboard, roadmap, diagram or feedback portal be shared again
//
//	@Summary		Unlock Public Link
//	@Description	lifts the lock on public sharing. A link the content still has works again; one that was removed isn't
//	@Description	restored.
//	@Tags			admin
//	@Produce		json
//	@Param			linkType	path		string	true	"the kind of content"	Enums(wiki_page, storyboard, roadmap, diagram, sketchboard, feedback_portal)
//	@Param			linkId		path		string	true	"the wiki page, storyboard, roadmap or diagram ID, or the project ID of a feedback portal"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/public-links/{linkType}/{linkId}/lock [delete]
func (s *Service) handlePublicLinkUnlock() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		linkType, id, ok := publicLinkTarget(w, r)
		if !ok {
			return
		}
		if err := s.PublicLinkDataSvc.UnlockPublicLink(ctx, linkType, id); err != nil {
			s.publicLinkFailure(w, r, "unlock public link", id, err)
			return
		}
		adminID, _ := ctx.Value(web.ContextKeyUserID).(string)
		s.Logger.Ctx(ctx).Info("public sharing unlocked", zap.String("public_link_type", linkType),
			zap.String("public_link_id", id), zap.String("session_user_id", adminID))

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// notifyPublicLinkLocked tells those who manage what was locked, in the app and, in the background, by email. A
// failure is only logged, as it is locked either way.
func (s *Service) notifyPublicLinkLocked(ctx context.Context, linkType string, id string, adminID string,
	reason string,
) {
	notice, err := s.NotificationDataSvc.NotifyPublicLinkLocked(ctx, linkType, id, adminID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("notifyPublicLinkLocked error", zap.Error(err), zap.String("public_link_id", id))
		return
	}

	go func(ctx context.Context) {
		for _, user := range notice.Recipients {
			if user.Email == "" {
				continue
			}
			if err := s.Email.SendPublicLinkLocked(user.Name, user.Email, linkType, notice.Name, reason); err != nil {
				s.Logger.Ctx(ctx).Error("notifyPublicLinkLocked email error", zap.Error(err),
					zap.String("public_link_id", id), zap.String("entity_user_id", user.ID))
			}
		}
	}(context.WithoutCancel(ctx))
}
