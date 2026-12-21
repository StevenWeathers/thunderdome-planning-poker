package db

import (
	"context"
	"database/sql"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// StaleActivitySQL is true when the last_active column is old enough to be written again. The queries that sign a
// request in select it, so that only the request that finds it true pays for a write. Writing at most hourly is
// precise enough for activity reports and costs little.
func StaleActivitySQL(column string) string {
	return "COALESCE(" + column + " < NOW() - interval '1 hour', FALSE)"
}

// RecordUserActivity sets when the user was last active. The condition is repeated in the update so that requests
// arriving together, on any instance, write once. A failure is only logged, as it must not refuse the request, and
// updated_date is left for changes to the user.
func RecordUserActivity(ctx context.Context, conn *sql.DB, logger *otelzap.Logger, userID string) {
	if _, err := conn.ExecContext(ctx,
		`UPDATE thunderdome.users SET last_active = NOW() WHERE id = $1 AND `+StaleActivitySQL("last_active"),
		userID,
	); err != nil {
		logger.Ctx(ctx).Error("record user activity error", zap.Error(err), zap.String("session_user_id", userID))
	}
}
