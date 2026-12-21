package alert

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// Service represents the alert database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

const alertColumns = "id, name, type, content, active, allow_dismiss, registered_only, starts_at, ends_at, created_date, updated_date"

func scanAlerts(rows *sql.Rows) ([]*thunderdome.Alert, error) {
	defer rows.Close()
	alerts := make([]*thunderdome.Alert, 0)

	for rows.Next() {
		var a thunderdome.Alert

		if err := rows.Scan(
			&a.ID,
			&a.Name,
			&a.Type,
			&a.Content,
			&a.Active,
			&a.AllowDismiss,
			&a.RegisteredOnly,
			&a.StartsAt,
			&a.EndsAt,
			&a.CreatedDate,
			&a.UpdatedDate,
		); err != nil {
			return nil, fmt.Errorf("alert row scan error: %w", err)
		}
		alerts = append(alerts, &a)
	}

	return alerts, rows.Err()
}

// GetActiveAlerts gets the global alerts that are switched on, whatever their schedule
func (d *Service) GetActiveAlerts(ctx context.Context) ([]*thunderdome.Alert, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT `+alertColumns+` FROM thunderdome.alert WHERE active IS TRUE;`,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting active alerts: %w", err)
	}

	return scanAlerts(rows)
}

// AlertsList gets a list of global alerts
func (d *Service) AlertsList(ctx context.Context, limit int, offset int) ([]*thunderdome.Alert, int, error) {
	var alertCount int

	if err := d.DB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM thunderdome.alert;",
	).Scan(&alertCount); err != nil {
		return nil, 0, fmt.Errorf("error counting alerts: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT `+alertColumns+`
		FROM thunderdome.alert
		LIMIT $1
		OFFSET $2;
		`,
		limit,
		offset,
	)
	if err != nil {
		return nil, alertCount, fmt.Errorf("error listing alerts: %w", err)
	}

	alerts, err := scanAlerts(rows)

	return alerts, alertCount, err
}

// AlertsCreate creates a global alert
func (d *Service) AlertsCreate(ctx context.Context, a thunderdome.Alert) error {
	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.alert (name, type, content, active, allow_dismiss, registered_only, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8);
		`,
		a.Name,
		a.Type,
		a.Content,
		a.Active,
		a.AllowDismiss,
		a.RegisteredOnly,
		a.StartsAt,
		a.EndsAt,
	); err != nil {
		return writeError("creating new alert", err)
	}

	return nil
}

// AlertsUpdate updates a global alert
func (d *Service) AlertsUpdate(ctx context.Context, a thunderdome.Alert) error {
	if _, err := d.DB.ExecContext(ctx,
		`
		UPDATE thunderdome.alert
		SET name = $2, type = $3, content = $4, active = $5, allow_dismiss = $6, registered_only = $7,
			starts_at = $8, ends_at = $9
		WHERE id = $1;
		`,
		a.ID,
		a.Name,
		a.Type,
		a.Content,
		a.Active,
		a.AllowDismiss,
		a.RegisteredOnly,
		a.StartsAt,
		a.EndsAt,
	); err != nil {
		return writeError("updating alert", err)
	}

	return nil
}

func writeError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "alert_ends_after_start" {
		return thunderdome.ErrAlertEndNotAfterStart
	}

	return fmt.Errorf("error %s: %w", action, err)
}

// AlertDelete deletes a global alert
func (d *Service) AlertDelete(ctx context.Context, alertID string) error {
	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.alert WHERE id = $1;`,
		alertID,
	)

	if err != nil {
		return fmt.Errorf("error deleting alert: %w", err)
	}

	return nil
}
