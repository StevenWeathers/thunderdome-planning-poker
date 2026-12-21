package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// AlertRefreshInterval is how long an instance can take to see an alert changed on another
const AlertRefreshInterval = time.Minute

// ActiveAlerts holds the switched on alerts served with every page
var ActiveAlerts = &AlertCache{}

type activeAlertSource interface {
	GetActiveAlerts(ctx context.Context) ([]*thunderdome.Alert, error)
}

// AlertCache keeps the switched on alerts in memory, their schedules applied as they are served
type AlertCache struct {
	// held over a read and its store, so an older read can't replace a newer one
	refreshing sync.Mutex
	mu         sync.RWMutex
	alerts     []*thunderdome.Alert
}

// Refresh reads the alerts again, keeping those already held if that fails
func (c *AlertCache) Refresh(ctx context.Context, source activeAlertSource) error {
	c.refreshing.Lock()
	defer c.refreshing.Unlock()

	alerts, err := source.GetActiveAlerts(ctx)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.alerts = alerts

	return nil
}

// Live gives the alerts shown at the given time
func (c *AlertCache) Live(t time.Time) []*thunderdome.Alert {
	c.mu.RLock()
	defer c.mu.RUnlock()

	live := make([]*thunderdome.Alert, 0, len(c.alerts))
	for _, a := range c.alerts {
		if a.LiveAt(t) {
			live = append(live, a)
		}
	}

	return live
}

// Run refreshes the alerts now and then, until the context ends
func (c *AlertCache) Run(ctx context.Context, source activeAlertSource, logger *otelzap.Logger) {
	ticker := time.NewTicker(AlertRefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := c.Refresh(ctx, source); err != nil {
				logger.Ctx(ctx).Error("active alerts refresh error", zap.Error(err))
			}
		}
	}
}

// liveAlertsAfterChange is what a change to the alerts answers with
func (s *Service) liveAlertsAfterChange(ctx context.Context) []*thunderdome.Alert {
	if err := ActiveAlerts.Refresh(ctx, s.AlertDataSvc); err != nil {
		s.Logger.Ctx(ctx).Error("active alerts refresh error", zap.Error(err))
	}

	return ActiveAlerts.Live(time.Now())
}

type alertRequestBody struct {
	Name           string `json:"name" validate:"required"`
	Type           string `json:"type" enums:"ERROR, INFO, NEW, SUCCESS, WARNING" validate:"required,oneof=ERROR INFO NEW SUCCESS WARNING"`
	Content        string `json:"content" validate:"required"`
	Active         bool   `json:"active"`
	AllowDismiss   bool   `json:"allowDismiss"`
	RegisteredOnly bool   `json:"registeredOnly"`
	// optional RFC 3339 times from and until which the alert is shown, the end after the start
	StartsAt *time.Time `json:"startsAt"`
	EndsAt   *time.Time `json:"endsAt"`
} //	@name	http.alertRequestBody

func (b alertRequestBody) alert(id string) thunderdome.Alert {
	return thunderdome.Alert{
		ID: id, Name: b.Name, Type: b.Type, Content: b.Content, Active: b.Active,
		AllowDismiss: b.AllowDismiss, RegisteredOnly: b.RegisteredOnly, StartsAt: b.StartsAt, EndsAt: b.EndsAt,
	}
}

// writeFailureStatus says whether an alert couldn't be saved because of what was asked or of what went wrong
func writeFailureStatus(err error) (int, error) {
	if errors.Is(err, thunderdome.ErrAlertEndNotAfterStart) {
		return http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error())
	}

	return http.StatusInternalServerError, err
}

// handleGetAlerts gets a list of alerts
//
//	@Summary		Get Alerts
//	@Description	get list of alerts (global notices)
//	@Tags			alert
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Alert}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/alerts [get]
func (s *Service) handleGetAlerts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)
		limit, offset := web.LimitOffset(r)
		alerts, count, err := s.AlertDataSvc.AlertsList(ctx, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetAlerts error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, alerts, meta)
	}
}

// handleAlertCreate creates a new alert
//
//	@Summary		Create Alert
//	@Description	Creates an alert (global notice)
//	@Tags			alert
//	@Produce		json
//	@Param			alert	body	alertRequestBody									true	"new alert object"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Alert}	"returns active alerts"
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/alerts [post]
func (s *Service) handleAlertCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		var alert = alertRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &alert)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(alert)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		err := s.AlertDataSvc.AlertsCreate(ctx, alert.alert(""))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAlertCreate error", zap.Error(err),
				zap.String("alert_name", alert.Name), zap.String("alert_type", alert.Type),
				zap.String("session_user_id", sessionUserID))
			status, failure := writeFailureStatus(err)
			web.Failure(w, status, failure)
			return
		}

		web.Success(w, http.StatusOK, s.liveAlertsAfterChange(ctx), nil)
	}
}

// handleAlertUpdate updates an alert
//
//	@Summary		Update Alert
//	@Description	Updates an Alert
//	@Tags			alert
//	@Produce		json
//	@Param			alertId	path	string												true	"the alert ID to update"
//	@Param			alert	body	alertRequestBody									true	"alert object to update"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Alert}	"returns active alerts"
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/alerts/{alertId} [put]
func (s *Service) handleAlertUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		alertID := r.PathValue("alertId")
		idErr := validate.Var(alertID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var alert = alertRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &alert)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(alert)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		err := s.AlertDataSvc.AlertsUpdate(ctx, alert.alert(alertID))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAlertUpdate error", zap.Error(err), zap.String("alert_id", alertID),
				zap.String("session_user_id", sessionUserID))
			status, failure := writeFailureStatus(err)
			web.Failure(w, status, failure)
			return
		}

		web.Success(w, http.StatusOK, s.liveAlertsAfterChange(ctx), nil)
	}
}

// handleAlertDelete handles deleting an alert
//
//	@Summary		Delete Alert
//	@Description	Deletes an Alert
//	@Tags			alert
//	@Produce		json
//	@Param			alertId	path	string												true	"the alert ID to delete"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Alert}	"returns active alerts"
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/alerts/{alertId} [delete]
func (s *Service) handleAlertDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		alertID := r.PathValue("alertId")
		idErr := validate.Var(alertID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.AlertDataSvc.AlertDelete(ctx, alertID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAlertDelete error", zap.Error(err), zap.String("alert_id", alertID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, s.liveAlertsAfterChange(ctx), nil)
	}
}
