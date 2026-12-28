package adminapi

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// trendDays is how many days are given when no start date is asked for
const trendDays = 30

// handleAppStatsTrends gets the application stats recorded each day
//
//	@Summary		Get Application Stats Trends
//	@Description	Get the counts recorded for each UTC day, oldest first. Counts of the current day are so far.
//	@Description	Days that weren't recorded are missing. Estimated days were filled in from the records that still
//	@Description	existed, only have _new metrics, and have no row where nothing was made.
//	@Tags			admin
//	@Produce		json
//	@Param			from	query	string	false	"first day, YYYY-MM-DD, 29 days before the last day by default"
//	@Param			to		query	string	false	"last day, YYYY-MM-DD, today (UTC) by default"
//	@Param			metrics	query	string	false	"comma separated metrics, all by default: the _total and _new counts of users_registered, users_guest, organizations, teams, projects, games, retros, sprint_reviews, storyboards, work_items, wiki_pages, diagrams and sketchboards, and active_users_1d, active_users_7d and active_users_30d"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.DailyStat}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/stats/trends [get]
func (s *Service) handleAppStatsTrends() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		invalid := func(message string) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, message))
		}
		query := r.URL.Query()

		var err error
		to := time.Now().UTC()
		if v := query.Get("to"); v != "" {
			if to, err = time.Parse(time.DateOnly, v); err != nil {
				invalid("invalid to date")
				return
			}
		}
		from := to.AddDate(0, 0, 1-trendDays)
		if v := query.Get("from"); v != "" {
			if from, err = time.Parse(time.DateOnly, v); err != nil {
				invalid("invalid from date")
				return
			}
		}
		if from.Format(time.DateOnly) > to.Format(time.DateOnly) {
			invalid("from date is after to date")
			return
		}

		metrics := thunderdome.DailyStatMetrics
		if v := query.Get("metrics"); v != "" {
			metrics = strings.Split(v, ",")
			for i := range metrics {
				metrics[i] = strings.TrimSpace(metrics[i])
				if !slices.Contains(thunderdome.DailyStatMetrics, metrics[i]) {
					invalid("unknown metric")
					return
				}
			}
		}

		stats, err := s.AdminDataSvc.ListDailyStats(ctx, from, to, metrics)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAppStatsTrends error", zap.Error(err),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, stats, nil)
	}
}
