package ritualapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/checkin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

const defaultCheckinTimezone = "America/New_York"

// checkinTimezone is the requested time zone, or the team's default when the request names none
func (s *Service) checkinTimezone(ctx context.Context, teamID string, requested string) string {
	if requested != "" {
		return requested
	}

	team, err := s.TeamDataSvc.TeamGetByID(ctx, teamID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("checkinTimezone error", zap.Error(err), zap.String("team_id", teamID))
		return defaultCheckinTimezone
	}
	if team.CheckinTimezone != "" {
		return team.CheckinTimezone
	}

	return defaultCheckinTimezone
}

func resolveTeamCheckinDate(date string, timezone string) (string, error) {
	if timezone == "" {
		timezone = defaultCheckinTimezone
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		return "", err
	}

	if date == "" {
		return time.Now().In(location).Format("2006-01-02"), nil
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", err
	}

	return date, nil
}

// addCheckinWorkItems gives each check-in the work items it names as the person asking may see them. Of one in a
// project they can't open only the key is given. Where Projects are off none are given.
func (s *Service) addCheckinWorkItems(ctx context.Context, checkins []*thunderdome.TeamCheckin, sessionUserID string,
) error {
	var ids []string
	for _, c := range checkins {
		if !s.Config.FeatureProject {
			c.WorkItems = make([]*thunderdome.CheckinWorkItem, 0)
			continue
		}
		for _, entry := range c.WorkItems {
			ids = append(ids, entry.ItemID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	found, err := s.WorkItemDataSvc.GetLinkedItems(ctx,
		thunderdome.ItemViewer{UserID: sessionUserID, IsAdmin: userType == thunderdome.AdminUserType}, ids)
	if err != nil {
		return err
	}
	for _, c := range checkins {
		kept := make([]*thunderdome.CheckinWorkItem, 0, len(c.WorkItems))
		for _, entry := range c.WorkItems {
			if item := found[entry.ItemID]; item != nil {
				entry.Item = *item
				kept = append(kept, entry)
			}
		}
		c.WorkItems = kept
	}

	return nil
}

// handleCheckinsGet gets a list of team checkins
//
//	@Summary		Get Team Checkins
//	@Description	Get a list of team checkins
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			date	query	string	false	"the date in YYYY-MM-DD format"
//	@Param			tz		query	string	false	"the timezone name e.g. America/New_York, defaults to the team's check-in time zone"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.TeamCheckin}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins [get]
func (s *Service) handleCheckinsGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		query := r.URL.Query()
		date := query.Get("date")
		tz := s.checkinTimezone(ctx, teamID, query.Get("tz"))

		location, tzErr := time.LoadLocation(tz)
		if tzErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, tzErr.Error()))
			return
		}

		if date == "" {
			date = time.Now().In(location).Format("2006-01-02")
		}

		checkins, err := s.CheckinDataSvc.CheckinList(ctx, teamID, date)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCheckinsGet error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("checkins_date", date), zap.String("checkins_timezone", tz),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if err := s.addCheckinWorkItems(ctx, checkins, sessionUserID); err != nil {
			s.Logger.Ctx(ctx).Error("handleCheckinsGet work items error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, checkins, nil)
	}
}

// handleCheckinLastByUser gets the last checkin by user
//
//	@Summary		Get Users last checkin for team
//	@Description	Get Users last checkin for team
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			userId	path	string	false	"the user id to get last checkin for"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.TeamCheckin}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/users/{userId}/last [get]
func (s *Service) handleCheckinLastByUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		userID := r.PathValue("userId")
		uidErr := validate.Var(userID, "required,uuid")
		if uidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, uidErr.Error()))
			return
		}
		query := r.URL.Query()
		date := query.Get("date")
		tz := s.checkinTimezone(ctx, teamID, query.Get("tz"))

		location, tzErr := time.LoadLocation(tz)
		if tzErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, tzErr.Error()))
			return
		}

		if date == "" {
			date = time.Now().In(location).Format("2006-01-02")
		}

		checkin, err := s.CheckinDataSvc.CheckinLastByUser(ctx, teamID, userID, date)
		if err != nil && err.Error() != "NO_LAST_CHECKIN" {
			s.Logger.Ctx(ctx).Error("handleCheckinLastByUser error", zap.Error(err),
				zap.String("team_id", teamID),
				zap.String("user_id", userID),
				zap.String("checkins_date", date),
				zap.String("checkins_timezone", tz),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		} else if err != nil && err.Error() == "NO_LAST_CHECKIN" {
			s.Logger.Ctx(ctx).Warn("handleCheckinLastByUser NO_LAST_CHECKIN",
				zap.String("team_id", teamID),
				zap.String("user_id", userID),
				zap.String("checkins_date", date),
				zap.String("checkins_timezone", tz),
				zap.String("session_user_id", sessionUserID))
			web.Success(w, http.StatusNoContent, nil, nil)
			return
		}

		if err := s.addCheckinWorkItems(ctx, []*thunderdome.TeamCheckin{checkin}, sessionUserID); err != nil {
			s.Logger.Ctx(ctx).Error("handleCheckinLastByUser work items error", zap.Error(err),
				zap.String("team_id", teamID),
				zap.String("user_id", userID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, checkin, nil)
	}
}

type checkinCreateRequestBody struct {
	CheckinDate string `json:"checkinDate"`
	TimeZone    string `json:"timeZone"`
	Yesterday   string `json:"yesterday"`
	Today       string `json:"today"`
	Blockers    string `json:"blockers"`
	Discuss     string `json:"discuss"`
	GoalsMet    bool   `json:"goalsMet"`
	// WorkItems are the work items named under yesterday, today and blockers, up to 10 each. They are only used where
	// Projects are on.
	WorkItems *thunderdome.CheckinWorkItemRefs `json:"workItems"`
} //	@name	http.checkinCreateRequestBody

// checkinWorkItems confirms the work items a check-in names, leaving them out where Projects are off. It writes the
// failure response.
func (s *Service) checkinWorkItems(w http.ResponseWriter, r *http.Request, refs *thunderdome.CheckinWorkItemRefs,
) (*thunderdome.CheckinWorkItemRefs, bool) {
	if refs == nil || !s.Config.FeatureProject {
		return nil, true
	}
	if _, err := refs.ByField(); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return nil, false
	}

	return refs, true
}

// handleCheckinCreate handles creating a team user checkin
//
//	@Summary		Create Team Checkin
//	@Description	Creates a team user checkin
//	@Param			teamId	path	string						true	"the team ID"
//	@Param			checkin	body	checkinCreateRequestBody	true	"new check in object"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins [post]
func (s *Service) handleCheckinCreate(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var c = checkinCreateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(c)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		if c.CheckinDate != "" {
			if _, err := time.Parse("2006-01-02", c.CheckinDate); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		var workItemsOK bool
		if c.WorkItems, workItemsOK = s.checkinWorkItems(w, r, c.WorkItems); !workItemsOK {
			return
		}

		c.TimeZone = s.checkinTimezone(ctx, teamID, c.TimeZone)

		if _, err := time.LoadLocation(c.TimeZone); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if c.CheckinDate == "" {
			location, _ := time.LoadLocation(c.TimeZone)
			c.CheckinDate = time.Now().In(location).Format("2006-01-02")
		}

		normalizedBody, marshalErr := json.Marshal(c)
		if marshalErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, marshalErr.Error()))
			return
		}
		body = normalizedBody

		_, err := tc.APIEvent(ctx, teamID, sessionUserID, "checkin_create", string(body))
		if err != nil {
			if err.Error() == "REQUIRES_TEAM_USER" {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			if err.Error() == "CHECKIN_ALREADY_EXISTS" || errors.Is(err, thunderdome.ErrCheckinWorkItemInvalid) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinCreate error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type checkinUpdateRequestBody struct {
	CheckinID string `json:"checkinId" swaggerignore:"true"`
	Yesterday string `json:"yesterday"`
	Today     string `json:"today"`
	Blockers  string `json:"blockers"`
	Discuss   string `json:"discuss"`
	GoalsMet  bool   `json:"goalsMet"`
	// WorkItems replace the work items named under yesterday, today and blockers, up to 10 each, and are left out to
	// keep them. Only used where Projects are on.
	WorkItems *thunderdome.CheckinWorkItemRefs `json:"workItems"`
} //	@name	http.checkinUpdateRequestBody

// handleCheckinUpdate handles updating a team user checkin
//
//	@Summary		Update Team Checkin
//	@Description	Updates a team user checkin
//	@Param			teamId		path	string						true	"the team ID"
//	@Param			checkinId	path	string						true	"the checkin ID"
//	@Param			checkin		body	checkinUpdateRequestBody	true	"updated check in object"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId} [put]
func (s *Service) handleCheckinUpdate(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		checkinID := r.PathValue("checkinId")
		idErr = validate.Var(checkinID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var c = checkinUpdateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		var workItemsOK bool
		if c.WorkItems, workItemsOK = s.checkinWorkItems(w, r, c.WorkItems); !workItemsOK {
			return
		}

		c.CheckinID = checkinID
		cu, jsonErr := json.Marshal(c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, err := tc.APIEvent(ctx, teamID, sessionUserID, "checkin_update", string(cu))
		if err != nil {
			if errors.Is(err, thunderdome.ErrCheckinWorkItemInvalid) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			if failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinUpdate error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID), zap.String("checkin_id", checkinID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCheckinDelete handles deleting a team user checkin
//
//	@Summary		Delete Team Checkin
//	@Description	Deletes a team user checkin
//	@Param			teamId		path	string	true	"the team ID"
//	@Param			checkinId	path	string	true	"the checkin ID"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId} [delete]
func (s *Service) handleCheckinDelete(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		checkinID := r.PathValue("checkinId")
		idErr = validate.Var(checkinID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		type checkinDeleteRequest struct {
			CheckinId string `json:"checkinId"`
		}
		var c = checkinDeleteRequest{
			CheckinId: checkinID,
		}
		cu, jsonErr := json.Marshal(c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, err := tc.APIEvent(ctx, teamID, sessionUserID, "checkin_delete", string(cu))
		if err != nil {
			if failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinDelete error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID), zap.String("checkin_id", checkinID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type checkinCommentRequestBody struct {
	CheckinID string `json:"checkinId" swaggerignore:"true"`
	CommentID string `json:"commentId" swaggerignore:"true"`
	Comment   string `json:"comment" validate:"required"`
	// ParentID is the comment this replies to, left out for one that starts a thread
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
} //	@name	http.checkinCommentRequestBody

type checkinCommentReactionRequestBody struct {
	Reaction string `json:"reaction" validate:"required,max=32"`
} //	@name	http.checkinCommentReactionRequestBody

// commentFailure writes the response when a comment was refused for what it said or where it was put, reporting
// whether it did
func (s *Service) commentFailure(w http.ResponseWriter, r *http.Request, err error) bool {
	if errors.Is(err, thunderdome.ErrCheckinCommentInvalid) || errors.Is(err, thunderdome.ErrCheckinCommentParentInvalid) ||
		err.Error() == "REQUIRES_TEAM_USER" {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))

		return true
	}

	return false
}

// handleCheckinComment handles creating a team user checkin comment
//
//	@Summary		Create Team Checkin Comment
//	@Description	Creates a team user checkin comment
//	@Param			teamId		path	string						true	"the team ID"
//	@Param			checkinId	path	string						true	"the checkin ID"
//	@Param			comment		body	checkinCommentRequestBody	true	"comment object"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/comments [post]
func (s *Service) handleCheckinComment(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		checkinID := r.PathValue("checkinId")
		idErr = validate.Var(checkinID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var c = checkinCommentRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(c)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		c.CheckinID = checkinID
		cu, jsonErr := json.Marshal(c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, err := tc.APIEvent(ctx, teamID, sessionUserID, "comment_create", string(cu))
		if err != nil {
			if s.commentFailure(w, r, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinComment error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("checkin_id", checkinID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCheckinCommentEdit handles editing a team user checkin comment
//
//	@Summary		Edit Team Checkin Comment
//	@Description	Edits a team user checkin comment
//	@Param			teamId		path	string						true	"the team ID"
//	@Param			checkinId	path	string						true	"the checkin ID"
//	@Param			commentId	path	string						true	"the comment ID"
//	@Param			comment		body	checkinCommentRequestBody	true	"comment object"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/comments/{commentId} [put]
func (s *Service) handleCheckinCommentEdit(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		commentID := r.PathValue("commentId")
		idErr = validate.Var(commentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var c = checkinCommentRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(c)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		c.CommentID = commentID
		cu, jsonErr := json.Marshal(c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, err := tc.APIEvent(ctx, teamID, sessionUserID, "comment_update", string(cu))
		if err != nil {
			if s.commentFailure(w, r, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinCommentEdit error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("comment_id", commentID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCheckinCommentDelete handles deleting a team user checkin comment
//
//	@Summary		Delete Team Checkin Comment
//	@Description	Deletes a team user checkin comment
//	@Param			teamId		path	string	true	"the team ID"
//	@Param			checkinId	path	string	true	"the checkin ID"
//	@Param			commentId	path	string	true	"the comment ID"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/comments/{commentId} [delete]
func (s *Service) handleCheckinCommentDelete(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		idErr := validate.Var(teamID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		commentID := r.PathValue("commentId")
		idErr = validate.Var(commentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		c := checkinCommentRequestBody{
			CommentID: commentID,
		}
		cu, jsonErr := json.Marshal(c)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, err := tc.APIEvent(ctx, teamID, userID, "comment_delete", string(cu))
		if err != nil {
			if failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinCommentDelete error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", userID), zap.String("comment_id", commentID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// helpFailure writes the response when an offer of help was refused, reporting whether it did
func (s *Service) helpFailure(w http.ResponseWriter, err error) bool {
	if errors.Is(err, thunderdome.ErrCheckinHelpInvalid) || err.Error() == "REQUIRES_TEAM_USER" {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))

		return true
	}

	return false
}

// handleCheckinHelpOffer handles the user offering to help with the blockers of a team checkin
//
//	@Summary		Offer Help on Team Checkin Blocker
//	@Description	Offers the user's help with the blockers of a team checkin, which tells its author. Offering again changes nothing.
//	@Param			teamId		path	string	true	"the team ID"
//	@Param			checkinId	path	string	true	"the checkin ID"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		400	object	http.standardJsonResponse{}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		404	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/help [post]
func (s *Service) handleCheckinHelpOffer(tc *checkin.Service) http.HandlerFunc {
	return s.checkinHelp(tc, "help_offer", "handleCheckinHelpOffer")
}

// handleCheckinHelpWithdraw handles the user taking their offer of help back
//
//	@Summary		Withdraw Help on Team Checkin Blocker
//	@Description	Takes the user's offer of help with the blockers of a team checkin back
//	@Param			teamId		path	string	true	"the team ID"
//	@Param			checkinId	path	string	true	"the checkin ID"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		400	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/help/me [delete]
func (s *Service) handleCheckinHelpWithdraw(tc *checkin.Service) http.HandlerFunc {
	return s.checkinHelp(tc, "help_withdraw", "handleCheckinHelpWithdraw")
}

func (s *Service) checkinHelp(tc *checkin.Service, event string, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		checkinID := r.PathValue("checkinId")
		if idErr := validate.Var(teamID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		if idErr := validate.Var(checkinID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		value, jsonErr := json.Marshal(map[string]string{"checkinId": checkinID})
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		if _, err := tc.APIEvent(ctx, teamID, userID, event, string(value)); err != nil {
			if s.helpFailure(w, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error(name+" error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", userID), zap.String("checkin_id", checkinID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCheckinCommentReactionAdd handles adding the user's reaction to a team checkin comment
//
//	@Summary		Add Team Checkin Comment Reaction
//	@Description	Adds the user's emoji reaction to a team checkin comment, ignoring one they already made
//	@Param			teamId		path	string								true	"the team ID"
//	@Param			checkinId	path	string								true	"the checkin ID"
//	@Param			commentId	path	string								true	"the comment ID"
//	@Param			reaction	body	checkinCommentReactionRequestBody	true	"reaction object"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		400	object	http.standardJsonResponse{}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		404	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions [post]
func (s *Service) handleCheckinCommentReactionAdd(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		commentID := r.PathValue("commentId")
		if idErr := validate.Var(teamID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		if idErr := validate.Var(commentID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var c checkinCommentReactionRequestBody
		if jsonErr := json.NewDecoder(r.Body).Decode(&c); jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}
		c.Reaction = strings.TrimSpace(c.Reaction)
		if inputErr := validate.Struct(c); inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		event, jsonErr := json.Marshal(map[string]string{"commentId": commentID, "reaction": c.Reaction})
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		if _, err := tc.APIEvent(ctx, teamID, userID, "comment_reaction_add", string(event)); err != nil {
			if s.commentFailure(w, r, err) || failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinCommentReactionAdd error", zap.Error(err),
				zap.String("team_id", teamID), zap.String("session_user_id", userID),
				zap.String("comment_id", commentID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCheckinCommentReactionDelete handles removing the user's own reaction from a team checkin comment
//
//	@Summary		Delete Team Checkin Comment Reaction
//	@Description	Removes the user's own emoji reaction from a team checkin comment
//	@Param			teamId		path	string	true	"the team ID"
//	@Param			checkinId	path	string	true	"the checkin ID"
//	@Param			commentId	path	string	true	"the comment ID"
//	@Param			reactionId	path	string	true	"the reaction ID"
//	@Tags			team
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		404	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleCheckinCommentReactionDelete(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		reactionID := r.PathValue("reactionId")
		if idErr := validate.Var(teamID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		if idErr := validate.Var(reactionID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		event, jsonErr := json.Marshal(map[string]string{"reactionId": reactionID})
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		if _, err := tc.APIEvent(ctx, teamID, userID, "comment_reaction_delete", string(event)); err != nil {
			if failure.Ownership(w, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleCheckinCommentReactionDelete error", zap.Error(err),
				zap.String("team_id", teamID), zap.String("session_user_id", userID),
				zap.String("reaction_id", reactionID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type teamKudoRequestBody struct {
	KudoID       string `json:"kudoId" swaggerignore:"true"`
	TargetUserID string `json:"targetUserId" validate:"required,uuid"`
	KudosDate    string `json:"kudosDate"`
	TimeZone     string `json:"timeZone"`
	Comment      string `json:"comment" validate:"required"`
} //	@name	http.teamKudoRequestBody

// handleTeamKudosGet gets a list of team kudos.
func (s *Service) handleTeamKudosGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		query := r.URL.Query()
		date, err := resolveTeamCheckinDate(query.Get("date"), s.checkinTimezone(ctx, teamID, query.Get("tz")))
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		kudos, err := s.CheckinDataSvc.KudoList(ctx, teamID, date)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleTeamKudosGet error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("kudos_date", date), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, kudos, nil)
	}
}

// handleTeamKudoGet gets a single team kudo.
func (s *Service) handleTeamKudoGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		kudoID := r.PathValue("kudoId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Var(kudoID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		kudo, err := s.CheckinDataSvc.KudoGet(ctx, teamID, kudoID)
		if err != nil {
			if err.Error() == "NO_TEAM_KUDO" {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleTeamKudoGet error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("kudo_id", kudoID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, kudo, nil)
	}
}

// handleTeamKudoCreate handles creating a team kudo.
func (s *Service) handleTeamKudoCreate(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		var kudo teamKudoRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		if err := json.Unmarshal(body, &kudo); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(kudo); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		resolvedDate, err := resolveTeamCheckinDate(kudo.KudosDate, s.checkinTimezone(ctx, teamID, kudo.TimeZone))
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		kudo.KudosDate = resolvedDate

		normalizedBody, err := json.Marshal(kudo)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		result, err := tc.APIEvent(ctx, teamID, sessionUserID, "kudo_create", string(normalizedBody))
		if err != nil {
			if err.Error() == "REQUIRES_TEAM_USER" || err.Error() == "KUDO_ALREADY_EXISTS" {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleTeamKudoCreate error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("target_user_id", kudo.TargetUserID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleTeamKudoUpdate handles updating a team kudo.
func (s *Service) handleTeamKudoUpdate(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		kudoID := r.PathValue("kudoId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Var(kudoID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		var kudo teamKudoRequestBody
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		if err := json.Unmarshal(body, &kudo); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(kudo); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		resolvedDate, err := resolveTeamCheckinDate(kudo.KudosDate, s.checkinTimezone(ctx, teamID, kudo.TimeZone))
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		kudo.KudoID = kudoID
		kudo.KudosDate = resolvedDate

		normalizedBody, err := json.Marshal(kudo)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		result, err := tc.APIEvent(ctx, teamID, sessionUserID, "kudo_update", string(normalizedBody))
		if err != nil {
			if failure.Ownership(w, err) {
				return
			}
			if err.Error() == "NO_TEAM_KUDO" {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			if err.Error() == "REQUIRES_TEAM_USER" || err.Error() == "KUDO_ALREADY_EXISTS" {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleTeamKudoUpdate error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("kudo_id", kudoID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleTeamKudoDelete handles deleting a team kudo.
func (s *Service) handleTeamKudoDelete(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		kudoID := r.PathValue("kudoId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Var(kudoID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		body, err := json.Marshal(struct {
			KudoID string `json:"kudoId"`
		}{KudoID: kudoID})
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		_, err = tc.APIEvent(ctx, teamID, userID, "kudo_delete", string(body))
		if err != nil {
			if failure.Ownership(w, err) {
				return
			}
			if err.Error() == "NO_TEAM_KUDO" {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleTeamKudoDelete error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", userID), zap.String("kudo_id", kudoID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
