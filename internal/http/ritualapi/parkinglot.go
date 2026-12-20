package ritualapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/checkin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// addParkingLotWorkItems gives each item the work item it is linked to as the person asking may see it. Of one in a
// project they can't open only the key is given. Where Projects are off none are given.
func (s *Service) addParkingLotWorkItems(ctx context.Context, items []*thunderdome.ParkingLotItem, sessionUserID string) error {
	if !s.Config.FeatureProject {
		return nil
	}
	var ids []string
	for _, item := range items {
		if item.WorkItemID != nil {
			ids = append(ids, *item.WorkItemID)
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
	for _, item := range items {
		if item.WorkItemID != nil {
			item.WorkItem = found[*item.WorkItemID]
		}
	}

	return nil
}

// parkingLotFailure writes the response when a change was refused for what it said or who made it, or matched nothing,
// reporting whether it did
func (s *Service) parkingLotFailure(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case errors.Is(err, thunderdome.ErrParkingLotItemInvalid) || err.Error() == "REQUIRES_TEAM_USER":
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrParkingLotItemNotAllowed):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
	case errors.Is(err, thunderdome.ErrParkingLotItemNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		return false
	}

	return true
}

// parkingLotPathIDs gets and validates the team and item IDs of the path, writing the failure response
func (s *Service) parkingLotPathIDs(w http.ResponseWriter, r *http.Request, withItem bool) (string, string, bool) {
	teamID := r.PathValue("teamId")
	if err := validate.Var(teamID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", "", false
	}
	if !withItem {
		return teamID, "", true
	}
	itemID := r.PathValue("itemId")
	if err := validate.Var(itemID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", "", false
	}

	return teamID, itemID, true
}

// parkingLotItemRequestBody is what a person says of a parking lot item
type parkingLotItemRequestBody struct {
	ItemID string `json:"itemId" swaggerignore:"true"`
	Title  string `json:"title" validate:"required,max=200"`
	// Description is rich text, which is sanitized
	Description string `json:"description" validate:"max=20000"`
	// OwnerID is the team member it is assigned to, left out for no one
	OwnerID  string `json:"ownerId" validate:"omitempty,uuid"`
	Severity string `json:"severity" validate:"omitempty,oneof=low medium high critical"`
	// CheckinID is the check-in it was raised from, only used when parking
	CheckinID string `json:"checkinId" validate:"omitempty,uuid"`
	// WorkItemID is the work item it is linked to, empty for none and left out to keep the one it has. Only used
	// where Projects are on.
	WorkItemID *string `json:"workItemId" validate:"-"`
} //	@name	http.parkingLotItemRequestBody

// readParkingLotItemBody reads, trims and validates the body of a request, writing the failure response
func (s *Service) readParkingLotItemBody(w http.ResponseWriter, r *http.Request) (parkingLotItemRequestBody, bool) {
	var body parkingLotItemRequestBody
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}
	if err = json.Unmarshal(raw, &body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}
	body.Title = strings.TrimSpace(body.Title)
	if !s.Config.FeatureProject {
		body.WorkItemID = nil
	}
	if body.WorkItemID != nil && *body.WorkItemID != "" {
		if err = validate.Var(*body.WorkItemID, "uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return body, false
		}
	}
	if err = validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}

	return body, true
}

// parkingLotResult gives the item of an event's result, as the person may see it
func (s *Service) parkingLotResult(ctx context.Context, result any, sessionUserID string) (*thunderdome.ParkingLotItem, error) {
	item, ok := result.(*thunderdome.ParkingLotItem)
	if !ok || item == nil {
		return nil, errors.New("parking lot event result is not an item")
	}
	if err := s.addParkingLotWorkItems(ctx, []*thunderdome.ParkingLotItem{item}, sessionUserID); err != nil {
		return nil, err
	}

	return item, nil
}

// handleParkingLotList handles getting a team's parking lot items
//
//	@Summary		Get Team Parking Lot
//	@Description	Gets the open items of a team's parking lot, most severe then oldest first, or with status=history its resolved and dropped items, latest first
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			status	query	string	false	"open (default) or history"
//	@Param			limit	query	int		false	"the most items to give, up to 100, which is 20 if not given"
//	@Param			offset	query	int		false	"how many items to skip"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.ParkingLotItem,meta=http.pagination}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/parking-lot [get]
func (s *Service) handleParkingLotList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID, _, ok := s.parkingLotPathIDs(w, r, false)
		if !ok {
			return
		}

		history := false
		switch r.URL.Query().Get("status") {
		case "", thunderdome.ParkingLotStatusOpen:
		case "history":
			history = true
		default:
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_PARKING_LOT_STATUS"))
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, thunderdome.ParkingLotHistoryMaxPage)
		if !history {
			// the open items are all given, as the page is the whole of the parking lot
			limit, offset = thunderdome.ParkingLotHistoryMaxPage, 0
		}

		items, total, err := s.CheckinDataSvc.ParkingLotList(ctx, teamID, history, limit, offset)
		if err == nil {
			err = s.addParkingLotWorkItems(ctx, items, sessionUserID)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleParkingLotList error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, items, &web.Pagination{Count: total, Limit: limit, Offset: offset})
	}
}

// handleParkingLotSummary handles getting how many items are open in a team's parking lot
//
//	@Summary		Get Team Parking Lot Summary
//	@Description	Gets the number of open items in a team's parking lot and the highest of their severities
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.ParkingLotSummary}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/parking-lot/summary [get]
func (s *Service) handleParkingLotSummary() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		teamID, _, ok := s.parkingLotPathIDs(w, r, false)
		if !ok {
			return
		}

		summary, err := s.CheckinDataSvc.ParkingLotSummary(ctx, teamID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleParkingLotSummary error", zap.Error(err), zap.String("team_id", teamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, summary, nil)
	}
}

// handleParkingLotCreate handles parking an item in a team's parking lot
//
//	@Summary		Create Team Parking Lot Item
//	@Description	Parks an item in a team's parking lot, reported by the current user
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string						true	"the team ID"
//	@Param			item	body	parkingLotItemRequestBody	true	"the item"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.ParkingLotItem}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/parking-lot [post]
func (s *Service) handleParkingLotCreate(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID, _, ok := s.parkingLotPathIDs(w, r, false)
		if !ok {
			return
		}
		body, ok := s.readParkingLotItemBody(w, r)
		if !ok {
			return
		}

		event, err := json.Marshal(body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		result, err := tc.APIEvent(ctx, teamID, sessionUserID, "parking_lot_create", string(event))
		if err == nil {
			result, err = s.parkingLotResult(ctx, result, sessionUserID)
		}
		if err != nil {
			if s.parkingLotFailure(w, r, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleParkingLotCreate error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleParkingLotUpdate handles changing an item of a team's parking lot
//
//	@Summary		Update Team Parking Lot Item
//	@Description	Changes an item of a team's parking lot, for its reporter, its owner or a team admin. The owner is notified when it is assigned to them.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string						true	"the team ID"
//	@Param			itemId	path	string						true	"the item ID"
//	@Param			item	body	parkingLotItemRequestBody	true	"the item"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.ParkingLotItem}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/parking-lot/{itemId} [put]
func (s *Service) handleParkingLotUpdate(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID, itemID, ok := s.parkingLotPathIDs(w, r, true)
		if !ok {
			return
		}
		body, ok := s.readParkingLotItemBody(w, r)
		if !ok {
			return
		}
		body.ItemID = itemID

		event, err := json.Marshal(body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		result, err := tc.APIEvent(ctx, teamID, sessionUserID, "parking_lot_update", string(event))
		if err == nil {
			result, err = s.parkingLotResult(ctx, result, sessionUserID)
		}
		if err != nil {
			if s.parkingLotFailure(w, r, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleParkingLotUpdate error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("item_id", itemID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// parkingLotStatusRequestBody is what a person says of resolving or dropping an item
type parkingLotStatusRequestBody struct {
	ItemID     string `json:"itemId" swaggerignore:"true"`
	Status     string `json:"status" validate:"required,oneof=open resolved dropped"`
	Resolution string `json:"resolution" validate:"max=2000"`
} //	@name	http.parkingLotStatusRequestBody

// handleParkingLotStatus handles resolving or dropping an item of a team's parking lot, or opening it again
//
//	@Summary		Update Team Parking Lot Item Status
//	@Description	Resolves or drops an item of a team's parking lot with a note, or opens it again, for its reporter, its owner or a team admin. Who did it and when are kept.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string						true	"the team ID"
//	@Param			itemId	path	string						true	"the item ID"
//	@Param			status	body	parkingLotStatusRequestBody	true	"the status"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.ParkingLotItem}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/parking-lot/{itemId}/status [put]
func (s *Service) handleParkingLotStatus(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID, itemID, ok := s.parkingLotPathIDs(w, r, true)
		if !ok {
			return
		}

		var body parkingLotStatusRequestBody
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err = json.Unmarshal(raw, &body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.Resolution = strings.TrimSpace(body.Resolution)
		if err = validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		body.ItemID = itemID

		event, err := json.Marshal(body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		result, err := tc.APIEvent(ctx, teamID, sessionUserID, "parking_lot_status", string(event))
		if err == nil {
			result, err = s.parkingLotResult(ctx, result, sessionUserID)
		}
		if err != nil {
			if s.parkingLotFailure(w, r, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleParkingLotStatus error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("item_id", itemID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleParkingLotDelete handles deleting an item of a team's parking lot
//
//	@Summary		Delete Team Parking Lot Item
//	@Description	Deletes an item of a team's parking lot, for team admins
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			itemId	path	string	true	"the item ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/parking-lot/{itemId} [delete]
func (s *Service) handleParkingLotDelete(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID, itemID, ok := s.parkingLotPathIDs(w, r, true)
		if !ok {
			return
		}

		event, err := json.Marshal(struct {
			ItemID string `json:"itemId"`
		}{ItemID: itemID})
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if _, err = tc.APIEvent(ctx, teamID, sessionUserID, "parking_lot_delete", string(event)); err != nil {
			if s.parkingLotFailure(w, r, err) {
				return
			}
			s.Logger.Ctx(ctx).Error("handleParkingLotDelete error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("item_id", itemID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
