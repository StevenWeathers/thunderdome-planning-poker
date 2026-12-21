package adminapi

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// the most test emails an admin can send in the window
	testEmailLimit       = 5
	testEmailLimitWindow = 10 * time.Minute
	// testEmailTimeout is how long the mail server is waited on, longer than other requests are given
	testEmailTimeout = 30 * time.Second
	// pingTimeout is how long the database has to answer to be taken as reachable
	pingTimeout = 3 * time.Second
)

type testEmailResponse struct {
	// Email is the address the test email was sent to
	Email string `json:"email"`
}

// handleGetSystemStatus gets how this instance is doing
//
//	@Summary		Get System Status
//	@Description	get the version, database, websocket bus, file storage and SMTP of this instance, and the latest run
//	@Description	of each background job from whichever instance ran it last
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.SystemStatus}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/system [get]
func (s *Service) handleGetSystemStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger := s.Logger.Ctx(ctx)
		status := &thunderdome.SystemStatus{
			Version:        s.Config.Version,
			WebsocketBus:   s.Config.WebsocketBus,
			StorageBackend: s.Config.StorageBackend,
			SMTPEnabled:    s.Config.SMTPEnabled,
		}

		pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
		defer cancel()
		if err := s.Database.Ping(pingCtx); err != nil {
			logger.Error("handleGetSystemStatus ping error", zap.Error(err))
		} else {
			status.DatabaseReachable = true
		}

		version, err := s.Database.MigrateVersion(ctx)
		if err != nil {
			logger.Error("handleGetSystemStatus migration version error", zap.Error(err))
		} else {
			status.MigrationVersion = version
		}

		// the jobs are listed even when their runs can't be read
		status.Jobs, err = s.Jobs.Status(ctx)
		if err != nil {
			logger.Error("handleGetSystemStatus job status error", zap.Error(err))
		}
		status.JobRunsRead = err == nil

		web.Success(w, http.StatusOK, status, nil)
	}
}

// handleSendTestEmail emails the signed in admin, to show whether email works
//
//	@Summary		Send Test Email
//	@Description	send a test email to the signed in admin's own address. A failure answers with what the mail server
//	@Description	said.
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=testEmailResponse}
//	@Failure		400	object	http.standardJsonResponse{}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		429	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Failure		502	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/system/test-email [post]
func (s *Service) handleSendTestEmail() http.HandlerFunc {
	limiter := ratelimit.New(testEmailLimit, testEmailLimitWindow)

	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		if !s.Config.SMTPEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "SMTP_DISABLED"))
			return
		}
		if !limiter.Allow(sessionUserID, time.Now()) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleSendTestEmail error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if user.Email == "" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "NO_EMAIL_ADDRESS"))
			return
		}

		// best effort, as not every writer can have its deadline moved
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(testEmailTimeout))
		if err := s.Email.SendTest(user.Name, user.Email); err != nil {
			s.Logger.Ctx(ctx).Warn("handleSendTestEmail send error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			// the admin runs the mail server, so is told what it said
			web.Failure(w, http.StatusBadGateway, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		web.Success(w, http.StatusOK, testEmailResponse{Email: user.Email}, nil)
	}
}
