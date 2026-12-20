package reviews

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/reviewstarter"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type reviewCycleCreateRequestBody struct {
	thunderdome.ReviewCycleSettings
	// TemplateID is a saved template to copy the questions of, and Starter one that comes with the app. One is given.
	TemplateID string `json:"templateId" validate:"required_without=Starter,excluded_with=Starter,omitempty,uuid"`
	Starter    string `json:"starter"`
	// Locale is the language a starter is taken in
	Locale string `json:"locale"`
} //	@name	http.reviewCycleCreateRequestBody

type reviewPairingsRequestBody struct {
	Pairings []thunderdome.ReviewPairingKey `json:"pairings" validate:"required,min=1,max=200,dive"`
} //	@name	http.reviewPairingsRequestBody

type reviewAcknowledgeRequestBody struct {
	// Response is formatted text kept with the review
	Response string `json:"response"`
} //	@name	http.reviewAcknowledgeRequestBody

type reviewPeersRequestBody struct {
	PeerIDs []string `json:"peerIds" validate:"required,min=1,max=20,dive,uuid"`
} //	@name	http.reviewPeersRequestBody

type reviewReassignRequestBody struct {
	ReviewerID string `json:"reviewerId" validate:"required,uuid"`
} //	@name	http.reviewReassignRequestBody

type reviewSaveRequestBody struct {
	Answers thunderdome.ReviewAnswers `json:"answers" validate:"max=50"`
	// Submit locks the review
	Submit bool `json:"submit"`
	// Revision is that of the review the answers were written on
	Revision int `json:"revision"`
} //	@name	http.reviewSaveRequestBody

type reviewHRReviewersRequestBody struct {
	UserIDs []string `json:"userIds" validate:"required,max=20,dive,uuid"`
} //	@name	http.reviewHRReviewersRequestBody

func (s *Service) reviewCycleFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrReviewChanged):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrReviewCycleInvalid), errors.Is(err, thunderdome.ErrReviewCycleNoOrganization),
		errors.Is(err, thunderdome.ErrReviewCycleOff), errors.Is(err, thunderdome.ErrReviewCyclePairingInvalid),
		errors.Is(err, thunderdome.ErrReviewCycleHRInvalid), errors.Is(err, thunderdome.ErrReviewCycleOwnReview),
		errors.Is(err, thunderdome.ErrReviewSubmitted), errors.Is(err, thunderdome.ErrReviewCycleClosed),
		errors.Is(err, thunderdome.ErrReviewCycleHasReviews), errors.Is(err, thunderdome.ErrReviewAnswersInvalid),
		errors.Is(err, thunderdome.ErrReviewIncomplete), errors.Is(err, thunderdome.ErrReviewCycleHRLate),
		errors.Is(err, thunderdome.ErrReviewPeerUnavailable), errors.Is(err, thunderdome.ErrReviewPeerLimit),
		errors.Is(err, thunderdome.ErrReviewProjectSize), errors.Is(err, thunderdome.ErrReviewNotReleased), errors.Is(err, thunderdome.ErrReviewAcknowledged):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrReviewCycleNotFound), errors.Is(err, thunderdome.ErrReviewTemplateNotFound),
		errors.Is(err, thunderdome.ErrReviewNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
} //	@name	http.reviewHRReviewersRequestBody

// reviewSubscribed tells whether saved templates can be used to start a cycle, which on the hosted service takes a
// subscription
func (s *Service) reviewSubscribed(ctx context.Context, r *http.Request, kind thunderdome.ScopeFeatureKind, id string) (bool, error) {
	if !s.SubscriptionsEnabled || r.Context().Value(web.ContextKeyUserType) == thunderdome.AdminUserType {
		return true, nil
	}
	if kind == thunderdome.ScopeFeatureTeam {
		return s.TeamDataSvc.TeamIsSubscribed(ctx, id)
	}

	return s.OrganizationDataSvc.OrganizationIsSubscribed(ctx, r.PathValue("orgId"))
}

// handleGetReviewStarters lists the templates that come with the app
//
//	@Summary		Get Review Starters
//	@Description	lists the review templates that come with the app, free to use, in the language asked for
//	@Tags			review-cycles
//	@Produce		json
//	@Param			locale	query		string	false	"the language, English by default"
//	@Success		200		{object}	http.standardJsonResponse{data=[]reviewstarter.Starter}
//	@Security		ApiKeyAuth
//	@Router			/review-starters [get]
func (s *Service) handleGetReviewStarters() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		web.Success(w, http.StatusOK, reviewstarter.All(r.URL.Query().Get("locale")), nil)
	}
}

// handleGetReviewCycles lists the review cycles an organization, department or team manages
//
//	@Summary		Get Review Cycles
//	@Description	lists the organization's review cycles, those of its departments and teams included. The same is
//	@Description	done at a department's path for its own cycles, and at a team's paths for the team's. A team outside
//	@Description	an organization can't run cycles. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.ReviewCycle}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles [get]
func (s *Service) handleGetReviewCycles(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind])
		if !ok {
			return
		}

		cycles, err := s.ReviewCycleDataSvc.ReviewCycles(r.Context(), kind, ids[0], web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetReviewCycles", err)
			return
		}

		web.Success(w, http.StatusOK, cycles, nil)
	}
}

// reviewCycleContent finds the questions a new cycle copies, writing the failure response when it can't have them
func (s *Service) reviewCycleContent(w http.ResponseWriter, r *http.Request, kind thunderdome.ScopeFeatureKind,
	id string, body reviewCycleCreateRequestBody,
) (content thunderdome.ReviewTemplateContent, version int, ok bool) {
	if body.TemplateID == "" {
		content, ok = reviewstarter.Content(body.Starter, body.Locale, body.ReviewTypes())
		// gives its questions their IDs
		if ok {
			ok = content.Normalize() == nil
		}
		if !ok {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrReviewCycleInvalid.Error()))
		}

		return content, 0, ok
	}

	ctx := r.Context()
	subscribed, err := s.reviewSubscribed(ctx, r, kind, id)
	if err != nil {
		s.reviewCycleFailure(w, r, "reviewCycleContent", err)
		return content, 0, false
	}
	if !subscribed {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "SUBSCRIPTION_REQUIRED"))
		return content, 0, false
	}
	// only those its admins can see
	templates, err := s.ReviewTemplateDataSvc.ReviewTemplates(ctx, kind, id)
	if err != nil {
		s.reviewCycleFailure(w, r, "reviewCycleContent", err)
		return content, 0, false
	}
	for _, template := range templates {
		if template.ID == body.TemplateID {
			return template.ReviewTemplateContent, template.Version, true
		}
	}
	s.reviewCycleFailure(w, r, "reviewCycleContent", thunderdome.ErrReviewTemplateNotFound)

	return content, 0, false
}

// asksEveryType tells whether the questions are meant for, and ask something in, each kind of review the cycle runs
func asksEveryType(content thunderdome.ReviewTemplateContent, types []string) bool {
	for _, kind := range types {
		asks := slices.ContainsFunc(content.Questions, func(q *thunderdome.ReviewQuestion) bool {
			return slices.Contains(q.ReviewTypes, kind)
		})
		if !asks || !slices.Contains(content.ReviewTypes, kind) {
			return false
		}
	}

	return true
}

// handleCreateReviewCycle sets up a review cycle
//
//	@Summary		Create Review Cycle
//	@Description	sets up a review cycle for the organization, or at their paths a department or team, with who
//	@Description	reviews whom taken from the reporting lines. The questions are copied from a saved template, which on
//	@Description	the hosted service takes a subscription, or from a starter, which is free. Admins only.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string							true	"the organization ID"
//	@Param			cycle	body		reviewCycleCreateRequestBody	true	"the cycle"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles [post]
func (s *Service) handleCreateReviewCycle(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind])
		if !ok {
			return
		}
		body := reviewCycleCreateRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		err := validate.Struct(body)
		if err == nil {
			err = body.Normalize()
		}
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		content, version, ok := s.reviewCycleContent(w, r, kind, ids[0], body)
		if !ok {
			return
		}
		if !asksEveryType(content, body.ReviewTypes()) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrReviewCycleInvalid.Error()))
			return
		}

		id, err := s.ReviewCycleDataSvc.ReviewCycleCreate(r.Context(), kind, ids[0], web.SessionUserID(r),
			body.ReviewCycleSettings, content, body.TemplateID, version)
		if err != nil {
			s.reviewCycleFailure(w, r, "handleCreateReviewCycle", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handleGetReviewCycle gets a review cycle with who reviews whom
//
//	@Summary		Get Review Cycle
//	@Description	gets a review cycle with who reviews whom, and what else the reporting lines would allow. It holds
//	@Description	nothing anyone has written. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ReviewCycleDetail}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId} [get]
func (s *Service) handleGetReviewCycle(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId")
		if !ok {
			return
		}

		cycle, err := s.ReviewCycleDataSvc.ReviewCycle(r.Context(), kind, ids[0], ids[1], web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetReviewCycle", err)
			return
		}

		web.Success(w, http.StatusOK, cycle, nil)
	}
}

// handleDeleteReviewCycle deletes a review cycle
//
//	@Summary		Delete Review Cycle
//	@Description	deletes a review cycle and who was to review whom in it. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId} [delete]
//	@Router			/projects/{projectId}/reviews/{cycleId} [delete]
func (s *Service) handleDeleteReviewCycle(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewCycleDelete(r.Context(), kind, ids[0], ids[1]); err != nil {
			s.reviewCycleFailure(w, r, "handleDeleteReviewCycle", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAddReviewPairings adds who reviews whom to a cycle
//
//	@Summary		Add Review Pairings
//	@Description	adds pairings the reporting lines allow to a cycle, all or none of them. Upward reviews are added
//	@Description	only where at least 3 would review the person. Admins only.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			orgId		path		string						true	"the organization ID"
//	@Param			cycleId		path		string						true	"the cycle ID"
//	@Param			pairings	body		reviewPairingsRequestBody	true	"the pairings"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/pairings [post]
func (s *Service) handleAddReviewPairings(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId")
		if !ok {
			return
		}
		body := reviewPairingsRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		err := s.ReviewCycleDataSvc.ReviewCycleAddPairings(r.Context(), kind, ids[0], ids[1], web.SessionUserID(r), body.Pairings)
		if err != nil {
			s.reviewCycleFailure(w, r, "handleAddReviewPairings", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleRemoveReviewPairing removes who reviews whom from a cycle
//
//	@Summary		Remove Review Pairing
//	@Description	removes a pairing from a cycle. When fewer than 3 upward reviews of someone would be left, all of
//	@Description	theirs are removed. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			cycleId		path		string	true	"the cycle ID"
//	@Param			pairingId	path		string	true	"the pairing ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/pairings/{pairingId} [delete]
//	@Router			/projects/{projectId}/reviews/{cycleId}/pairings/{pairingId} [delete]
func (s *Service) handleRemoveReviewPairing(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId", "pairingId")
		if !ok {
			return
		}

		err := s.ReviewCycleDataSvc.ReviewCycleRemovePairing(r.Context(), kind, ids[0], ids[1], web.SessionUserID(r), ids[2])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleRemoveReviewPairing", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleSetReviewHRReviewers names a cycle's HR reviewers
//
//	@Summary		Set Review HR Reviewers
//	@Description	replaces the HR reviewers of any cycle of the organization with the members named, who may include
//	@Description	oneself. Organization admins only.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			orgId		path		string							true	"the organization ID"
//	@Param			cycleId		path		string							true	"the cycle ID"
//	@Param			reviewers	body		reviewHRReviewersRequestBody	true	"the HR reviewers"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/hr-reviewers [put]
func (s *Service) handleSetReviewHRReviewers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "cycleId")
		if !ok {
			return
		}
		body := reviewHRReviewersRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewCycleSetHRReviewers(r.Context(), ids[0], ids[1], body.UserIDs); err != nil {
			s.reviewCycleFailure(w, r, "handleSetReviewHRReviewers", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetMyReviewCycles lists the review cycles one takes part in
//
//	@Summary		Get My Review Cycles
//	@Description	lists the review cycles one writes or is reviewed in, with the reviews one writes, when they are due
//	@Description	and the HR reviewers who can read them
//	@Tags			review-cycles
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.ReviewParticipation}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-cycles [get]
func (s *Service) handleGetMyReviewCycles() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cycles, err := s.ReviewCycleDataSvc.ReviewParticipations(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetMyReviewCycles", err)
			return
		}

		web.Success(w, http.StatusOK, cycles, nil)
	}
}

// handleGetMyReview gets a review to write
//
//	@Summary		Get My Review
//	@Description	gets the questions and one's own answers of a review one writes. Nobody else can get them.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			pairingId	path		string	true	"the review's pairing ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ReviewForm}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-reviews/{pairingId} [get]
func (s *Service) handleGetMyReview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "pairingId")
		if !ok {
			return
		}

		form, err := s.ReviewCycleDataSvc.Review(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetMyReview", err)
			return
		}

		web.Success(w, http.StatusOK, form, nil)
	}
}

// handleSaveMyReview keeps a draft or submits a review
//
//	@Summary		Save My Review
//	@Description	keeps a draft of a review one writes, or submits it, which locks it. Text answers allow formatting
//	@Description	only. Late reviews are accepted until the cycle is closed.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			pairingId	path		string					true	"the review's pairing ID"
//	@Param			review		body		reviewSaveRequestBody	true	"the answers"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-reviews/{pairingId} [put]
func (s *Service) handleSaveMyReview() http.HandlerFunc {
	policy := sanitize.FormattingPolicy()

	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "pairingId")
		if !ok {
			return
		}
		body := reviewSaveRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		form, err := s.ReviewCycleDataSvc.Review(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleSaveMyReview", err)
			return
		}
		answers, err := form.NormalizeAnswers(body.Answers, body.Submit, policy.Sanitize)
		var revision int
		if err == nil {
			revision, err = s.ReviewCycleDataSvc.ReviewSave(r.Context(), web.SessionUserID(r), ids[0], answers, body.Submit,
				body.Revision)
		}
		if err != nil {
			s.reviewCycleFailure(w, r, "handleSaveMyReview", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]int{"revision": revision}, nil)
	}
}

// handleSetReviewCycleClosed closes a cycle, or opens it again
//
//	@Summary		Close Review Cycle
//	@Description	closes a cycle to further drafts and submissions. DELETE opens it again. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/closed [put]
//	@Router			/projects/{projectId}/reviews/{cycleId}/closed [put]
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/closed [delete]
//	@Router			/projects/{projectId}/reviews/{cycleId}/closed [delete]
func (s *Service) handleSetReviewCycleClosed(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId")
		if !ok {
			return
		}

		err := s.ReviewCycleDataSvc.ReviewCycleSetClosed(r.Context(), kind, ids[0], ids[1], r.Method == http.MethodPut)
		if err != nil {
			s.reviewCycleFailure(w, r, "handleSetReviewCycleClosed", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleReassignReview gives a review to another lead
//
//	@Summary		Reassign Review
//	@Description	gives an unsubmitted reporting line review to another lead the reporting lines allow, who starts it
//	@Description	afresh. Admins only.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			orgId		path		string						true	"the organization ID"
//	@Param			cycleId		path		string						true	"the cycle ID"
//	@Param			pairingId	path		string						true	"the pairing ID"
//	@Param			reviewer	body		reviewReassignRequestBody	true	"the new reviewer"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/pairings/{pairingId}/reviewer [put]
func (s *Service) handleReassignReview(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId", "pairingId")
		if !ok {
			return
		}
		body := reviewReassignRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.ReviewerID = strings.TrimSpace(body.ReviewerID)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		err := s.ReviewCycleDataSvc.ReviewCycleReassign(r.Context(), kind, ids[0], ids[1], web.SessionUserID(r), ids[2],
			body.ReviewerID)
		if err != nil {
			s.reviewCycleFailure(w, r, "handleReassignReview", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetReviewPeers get review peers
//
//	@Summary		Get Review Peers
//	@Description	gets one's own named peers in a cycle and who one could name, and the peers awaiting one's approval
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ReviewPeers}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-cycles/{cycleId}/peers [get]
func (s *Service) handleGetReviewPeers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId")
		if !ok {
			return
		}

		view, err := s.ReviewCycleDataSvc.ReviewPeers(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetReviewPeers", err)
			return
		}

		web.Success(w, http.StatusOK, view, nil)
	}
}

// handleNameReviewPeer name review peer
//
//	@Summary		Name Review Peer
//	@Description	names a peer to review oneself, to be approved by one's reporting lead, and approved at once where there is none
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Param			peerId	path		string	true	"the peer's user ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-cycles/{cycleId}/peers/{peerId} [put]
func (s *Service) handleNameReviewPeer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId", "peerId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewPeerName(r.Context(), web.SessionUserID(r), ids[0], ids[1]); err != nil {
			s.reviewCycleFailure(w, r, "handleNameReviewPeer", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleWithdrawReviewPeer withdraw review peer
//
//	@Summary		Withdraw Review Peer
//	@Description	takes back a peer one named that is yet to be approved
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Param			peerId	path		string	true	"the peer's user ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-cycles/{cycleId}/peers/{peerId} [delete]
func (s *Service) handleWithdrawReviewPeer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId", "peerId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewPeerWithdraw(r.Context(), web.SessionUserID(r), ids[0], web.SessionUserID(r), ids[1]); err != nil {
			s.reviewCycleFailure(w, r, "handleWithdrawReviewPeer", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleApproveReviewPeers approve review peers
//
//	@Summary		Approve Review Peers
//	@Description	approves peers named by someone whose reporting lead one is, all or none
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId		path		string					true	"the cycle ID"
//	@Param			subjectId	path		string					true	"the user ID of who named the peer"
//	@Param			peers		body		reviewPeersRequestBody	true	"the peers"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-cycles/{cycleId}/approvals/{subjectId} [post]
func (s *Service) handleApproveReviewPeers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId", "subjectId")
		if !ok {
			return
		}
		body := reviewPeersRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewPeersApprove(r.Context(), web.SessionUserID(r), ids[0], ids[1], body.PeerIDs); err != nil {
			s.reviewCycleFailure(w, r, "handleApproveReviewPeers", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDeclineReviewPeer decline review peer
//
//	@Summary		Decline Review Peer
//	@Description	turns down a peer named by someone whose reporting lead one is
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId		path		string	true	"the cycle ID"
//	@Param			subjectId	path		string	true	"the user ID of who named the peer"
//	@Param			peerId		path		string	true	"the peer's user ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-cycles/{cycleId}/approvals/{subjectId}/{peerId} [delete]
func (s *Service) handleDeclineReviewPeer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId", "subjectId", "peerId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewPeerWithdraw(r.Context(), web.SessionUserID(r), ids[0], ids[1], ids[2]); err != nil {
			s.reviewCycleFailure(w, r, "handleDeclineReviewPeer", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetMyReviewResults get my review results
//
//	@Summary		Get My Review Results
//	@Description	lists, by cycle, whose review results one can open: one's own once shared, and those one reads or has yet to share
//	@Tags			review-cycles
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.ReviewResultCycle}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-results [get]
func (s *Service) handleGetMyReviewResults() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		found, err := s.ReviewCycleDataSvc.ReviewResultsList(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetMyReviewResults", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleExportMyReviews export my reviews
//
//	@Summary		Export My Reviews
//	@Description	gets everything one can read about oneself, to keep a copy of, while still a member of what ran the cycles
//	@Tags			review-cycles
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.ReviewExport}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-results/export [get]
func (s *Service) handleExportMyReviews() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		found, err := s.ReviewCycleDataSvc.ReviewExport(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.reviewCycleFailure(w, r, "handleExportMyReviews", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetReviewRatings get review ratings
//
//	@Summary		Get Review Rating Spread
//	@Description	gets how a cycle's ratings spread by question and kind of review. Its HR reviewers only: their own reviews are left out, groups of fewer than 3 people are withheld, and the reading is logged.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ReviewRatings}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-results/{cycleId}/ratings [get]
func (s *Service) handleGetReviewRatings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId")
		if !ok {
			return
		}

		found, err := s.ReviewCycleDataSvc.ReviewRatings(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetReviewRatings", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetReviewResults get review results
//
//	@Summary		Get Review Results
//	@Description	gets what was written about someone in a cycle, as far as one may see it. Being an admin or cycle owner shows nothing. Peers are put together without names for all but their direct reporting lead and HR reviewers, upward reviews for everyone, from 3 responses up. An HR reviewer's reading is logged.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId		path		string	true	"the cycle ID"
//	@Param			subjectId	path		string	true	"the user ID of who the results are about"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ReviewResults}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-results/{cycleId}/{subjectId} [get]
func (s *Service) handleGetReviewResults() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId", "subjectId")
		if !ok {
			return
		}

		found, err := s.ReviewCycleDataSvc.ReviewResults(r.Context(), web.SessionUserID(r), ids[0], ids[1])
		if err != nil {
			s.reviewCycleFailure(w, r, "handleGetReviewResults", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleShareReviewResults share review results
//
//	@Summary		Share Review Results
//	@Description	gives someone their results, once the cycle owner has released them. Their reporting lead only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			cycleId		path		string	true	"the cycle ID"
//	@Param			subjectId	path		string	true	"the user ID of who the results are about"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-results/{cycleId}/{subjectId}/share [post]
func (s *Service) handleShareReviewResults() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId", "subjectId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewShare(r.Context(), web.SessionUserID(r), ids[0], ids[1]); err != nil {
			s.reviewCycleFailure(w, r, "handleShareReviewResults", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAcknowledgeReviewResults acknowledge review results
//
//	@Summary		Acknowledge Review Results
//	@Description	says that one has read one's own shared results, which isn't agreeing with them, with an optional response kept with the review. Only once.
//	@Tags			review-cycles
//	@Accept			json
//	@Produce		json
//	@Param			cycleId		path		string							true	"the cycle ID"
//	@Param			response	body		reviewAcknowledgeRequestBody	true	"the response"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/my-review-results/{cycleId}/acknowledge [post]
func (s *Service) handleAcknowledgeReviewResults() http.HandlerFunc {
	policy := sanitize.FormattingPolicy()

	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "cycleId")
		if !ok {
			return
		}
		body := reviewAcknowledgeRequestBody{}
		if !web.DecodeBody(w, r, &body) {
			return
		}
		response := policy.Sanitize(body.Response)
		if utf8.RuneCountInString(response) > thunderdome.ReviewAnswerTextMax {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrReviewAnswersInvalid.Error()))
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewAcknowledge(r.Context(), web.SessionUserID(r), ids[0], response); err != nil {
			s.reviewCycleFailure(w, r, "handleAcknowledgeReviewResults", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleReleaseReviewCycle release review cycle
//
//	@Summary		Release Review Cycle
//	@Description	opens a cycle for reporting leads to share results, keeping the anonymous answers as they stand. Those with no lead get theirs at once. It cannot be undone. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			cycleId	path		string	true	"the cycle ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/release [post]
//	@Router			/projects/{projectId}/reviews/{cycleId}/release [post]
func (s *Service) handleReleaseReviewCycle(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewCycleRelease(r.Context(), kind, ids[0], ids[1]); err != nil {
			s.reviewCycleFailure(w, r, "handleReleaseReviewCycle", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleReopenReview reopen review
//
//	@Summary		Reopen Review
//	@Description	unlocks a submitted review for its author to change, in an open cycle. It answers the same whether or not it was submitted. What was released without names doesn't change. Admins only.
//	@Tags			review-cycles
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			cycleId		path		string	true	"the cycle ID"
//	@Param			pairingId	path		string	true	"the pairing ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-cycles/{cycleId}/pairings/{pairingId}/reopened [put]
//	@Router			/projects/{projectId}/reviews/{cycleId}/pairings/{pairingId}/reopened [put]
func (s *Service) handleReopenReview(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "cycleId", "pairingId")
		if !ok {
			return
		}

		if err := s.ReviewCycleDataSvc.ReviewCycleReopen(r.Context(), kind, ids[0], ids[1], web.SessionUserID(r), ids[2]); err != nil {
			s.reviewCycleFailure(w, r, "handleReopenReview", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// registerReviewCycleRoutes serves review cycles to the admins of what runs them. They are free, save that starting
// one from a saved template takes a subscription.
func (s *Service) registerReviewCycleRoutes(router *http.ServeMux, prefix string) {
	if s.ProjectsEnabled {
		s.registerProjectReviewRoutes(router, prefix)
	}
	router.Handle("GET "+prefix+"/api/review-starters", s.Guard.UserOnly(s.handleGetReviewStarters()))
	router.Handle("GET "+prefix+"/api/my-review-cycles",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleGetMyReviewCycles())))
	router.Handle("GET "+prefix+"/api/my-reviews/{pairingId}",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleGetMyReview())))
	router.Handle("PUT "+prefix+"/api/my-reviews/{pairingId}",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleSaveMyReview())))

	router.Handle("GET "+prefix+"/api/my-review-cycles/{cycleId}/peers",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleGetReviewPeers())))
	router.Handle("PUT "+prefix+"/api/my-review-cycles/{cycleId}/peers/{peerId}",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleNameReviewPeer())))
	router.Handle("DELETE "+prefix+"/api/my-review-cycles/{cycleId}/peers/{peerId}",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleWithdrawReviewPeer())))
	router.Handle("POST "+prefix+"/api/my-review-cycles/{cycleId}/approvals/{subjectId}",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleApproveReviewPeers())))
	router.Handle("DELETE "+prefix+"/api/my-review-cycles/{cycleId}/approvals/{subjectId}/{peerId}",
		s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.handleDeclineReviewPeer())))

	for route, h := range map[string]http.HandlerFunc{
		"GET /api/my-review-results":                              s.handleGetMyReviewResults(),
		"GET /api/my-review-results/export":                       s.handleExportMyReviews(),
		"GET /api/my-review-results/{cycleId}/ratings":            s.handleGetReviewRatings(),
		"GET /api/my-review-results/{cycleId}/{subjectId}":        s.handleGetReviewResults(),
		"POST /api/my-review-results/{cycleId}/{subjectId}/share": s.handleShareReviewResults(),
		"POST /api/my-review-results/{cycleId}/acknowledge":       s.handleAcknowledgeReviewResults(),
	} {
		method, path, _ := strings.Cut(route, " ")
		router.Handle(method+" "+prefix+path, s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h)))
	}

	type wrap = func(http.HandlerFunc) http.HandlerFunc
	register := func(path string, kind thunderdome.ScopeFeatureKind, admin wrap) {
		path = prefix + path + "/review-cycles"
		handle := func(method string, sub string, h http.HandlerFunc) {
			router.Handle(method+" "+path+sub, s.Guard.UserOnly(admin(h)))
		}
		handle("GET", "", s.handleGetReviewCycles(kind))
		handle("POST", "", s.handleCreateReviewCycle(kind))
		handle("GET", "/{cycleId}", s.handleGetReviewCycle(kind))
		handle("DELETE", "/{cycleId}", s.handleDeleteReviewCycle(kind))
		handle("POST", "/{cycleId}/pairings", s.handleAddReviewPairings(kind))
		handle("DELETE", "/{cycleId}/pairings/{pairingId}", s.handleRemoveReviewPairing(kind))
		handle("PUT", "/{cycleId}/pairings/{pairingId}/reviewer", s.handleReassignReview(kind))
		handle("POST", "/{cycleId}/release", s.handleReleaseReviewCycle(kind))
		handle("PUT", "/{cycleId}/pairings/{pairingId}/reopened", s.handleReopenReview(kind))
		handle("PUT", "/{cycleId}/closed", s.handleSetReviewCycleClosed(kind))
		handle("DELETE", "/{cycleId}/closed", s.handleSetReviewCycleClosed(kind))
	}

	register("/api/organizations/{orgId}", thunderdome.ScopeFeatureOrganization, s.Guard.OrgAdminOnly)
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/review-cycles/{cycleId}/hr-reviewers",
		s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleSetReviewHRReviewers())))
	register("/api/organizations/{orgId}/departments/{departmentId}", thunderdome.ScopeFeatureDepartment,
		s.Guard.DepartmentAdminOnly)
	teamAdmin := func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)) }
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		register(teamPath, thunderdome.ScopeFeatureTeam, teamAdmin)
	}
}
