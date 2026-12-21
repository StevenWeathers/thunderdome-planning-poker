package team

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// Service represents the team database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// TeamGetByID gets a team by ID
func (d *Service) TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error) {
	var team = &thunderdome.Team{}

	err := d.DB.QueryRowContext(ctx,
		`SELECT
			o.id,
			o.name,
			o.color,
			o.logo_version,
			COALESCE(o.organization_id::TEXT, od.organization_id::TEXT, ''),
			COALESCE(o.department_id::TEXT, ''),
			o.created_date,
			o.updated_date,
			COALESCE(sub_check.is_subscribed, FALSE) AS is_subscribed,
			o.checkin_timezone
		FROM thunderdome.team o
		LEFT JOIN thunderdome.organization_department od ON o.department_id = od.id
		LEFT JOIN LATERAL (
			SELECT COALESCE((
				SELECT TRUE
				FROM (
					SELECT TRUE
					FROM thunderdome.subscription s
					WHERE s.team_id = o.id
						AND s.active = TRUE
						AND s.expires > CURRENT_TIMESTAMP

					UNION ALL

					SELECT TRUE
					FROM thunderdome.subscription s
					WHERE s.organization_id = COALESCE(o.organization_id, od.organization_id)
						AND s.active = TRUE
						AND s.expires > CURRENT_TIMESTAMP
				) AS subscriptions
				LIMIT 1
			), FALSE) AS is_subscribed
		) AS sub_check ON TRUE
		WHERE o.id = $1;`,
		teamID,
	).Scan(
		&team.ID,
		&team.Name,
		&team.Color,
		&team.LogoVersion,
		&team.OrganizationID,
		&team.DepartmentID,
		&team.CreatedDate,
		&team.UpdatedDate,
		&team.Subscribed,
		&team.CheckinTimezone,
	)
	if err != nil {
		return nil, fmt.Errorf("get team query error: %v", err)
	}

	return team, nil
}

// TeamListByUser gets a list of teams the user is on
func (d *Service) TeamListByUser(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserTeam {
	var teams = make([]*thunderdome.UserTeam, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT
    t.id,
    t.name,
    t.color,
    t.logo_version,
    COALESCE(t.organization_id::TEXT,
             (SELECT organization_id::TEXT
              FROM thunderdome.organization_department
              WHERE id = t.department_id),
             '') AS organization_id,
    COALESCE(t.department_id::TEXT, ''),
    t.created_date,
    t.updated_date,
    tu.role,
    sub_check.is_subscribed
FROM thunderdome.active_team_user tu
JOIN thunderdome.team t ON tu.team_id = t.id
LEFT JOIN LATERAL (
    SELECT
    COALESCE(
        (SELECT TRUE
        FROM (
            -- Check for direct team subscription
            SELECT TRUE
            FROM thunderdome.subscription
            WHERE team_id = t.id
                AND active = TRUE
                AND expires > CURRENT_TIMESTAMP
            UNION ALL
            -- Check for organization subscription (either direct or via department)
            SELECT TRUE
            FROM thunderdome.subscription s
            JOIN thunderdome.team t2 ON
                CASE
                WHEN t2.department_id IS NOT NULL THEN
                    s.organization_id = (SELECT organization_id FROM thunderdome.organization_department WHERE id = t2.department_id)
                ELSE
                    s.organization_id = t2.organization_id
                END
            WHERE t2.id = t.id
                AND s.active = TRUE
                AND s.expires > CURRENT_TIMESTAMP
        ) AS subscriptions
        LIMIT 1),
        FALSE
    ) AS is_subscribed
) AS sub_check ON TRUE
WHERE tu.user_id = $1
ORDER BY t.created_date
LIMIT $2
OFFSET $3;`,
		userID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var team thunderdome.UserTeam

			if err := rows.Scan(
				&team.ID,
				&team.Name,
				&team.Color,
				&team.LogoVersion,
				&team.OrganizationID,
				&team.DepartmentID,
				&team.CreatedDate,
				&team.UpdatedDate,
				&team.Role,
				&team.Subscribed,
			); err != nil {
				d.Logger.Ctx(ctx).Error("team_list_by_user query scan error", zap.Error(err))
			} else {
				teams = append(teams, &team)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("team_list_by_user query error", zap.Error(err))
	}

	return teams
}

// TeamListByUserNonOrg gets a list of teams the user is on that are not part of an organization
func (d *Service) TeamListByUserNonOrg(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserTeam {
	var teams = make([]*thunderdome.UserTeam, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT
    t.id,
    t.name,
    t.color,
    t.logo_version,
    t.created_date,
    t.updated_date,
    tu.role,
    sub_check.is_subscribed
FROM thunderdome.active_team_user tu
LEFT JOIN thunderdome.team t ON tu.team_id = t.id
LEFT JOIN LATERAL (
    SELECT
    COALESCE(
        (SELECT TRUE
        FROM (
            -- Check for direct team subscription
            SELECT TRUE
            FROM thunderdome.subscription
            WHERE team_id = t.id
                AND active = TRUE
                AND expires > CURRENT_TIMESTAMP
        ) AS subscriptions
        LIMIT 1),
        FALSE
    ) AS is_subscribed
) AS sub_check ON TRUE
WHERE tu.user_id = $1 AND t.department_id IS NULL AND t.organization_id IS NULL
ORDER BY t.created_date
LIMIT $2
OFFSET $3;`,
		userID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var team thunderdome.UserTeam

			if err := rows.Scan(
				&team.ID,
				&team.Name,
				&team.Color,
				&team.LogoVersion,
				&team.CreatedDate,
				&team.UpdatedDate,
				&team.Role,
				&team.Subscribed,
			); err != nil {
				d.Logger.Ctx(ctx).Error("team_list_by_user_non_org query scan error", zap.Error(err))
			} else {
				teams = append(teams, &team)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("team_list_by_user_non_org query error", zap.Error(err))
	}

	return teams
}

// TeamCreate creates a team with current user as an ADMIN, a blank color is gray
func (d *Service) TeamCreate(ctx context.Context, userID string, teamName string, color string) (*thunderdome.Team, error) {
	t := &thunderdome.Team{}
	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			SELECT id, name, created_date, updated_date FROM thunderdome.team_create($1, $2);`,
			userID,
			teamName,
		).Scan(&t.ID, &t.Name, &t.CreatedDate, &t.UpdatedDate); err != nil {
			return err
		}

		t.Color = thunderdome.EntityColorOrDefault(color)
		_, err := tx.ExecContext(ctx, `UPDATE thunderdome.team SET color = $2 WHERE id = $1;`, t.ID, t.Color)

		return err
	})

	if err != nil {
		return nil, fmt.Errorf("create team query error: %v", err)
	}

	return t, nil
}

// TeamUpdate updates a team, a blank color keeps the one it has
func (d *Service) TeamUpdate(ctx context.Context, teamID string, teamName string, color string) (*thunderdome.Team, error) {
	t := &thunderdome.Team{}
	err := d.DB.QueryRowContext(ctx, `
		UPDATE thunderdome.team
		SET name = $1, color = COALESCE(NULLIF($3, ''), color), updated_date = NOW()
		WHERE id = $2
		RETURNING id, name, color, logo_version, created_date, updated_date;`,
		teamName,
		teamID,
		color,
	).Scan(&t.ID, &t.Name, &t.Color, &t.LogoVersion, &t.CreatedDate, &t.UpdatedDate)

	if err != nil {
		return nil, fmt.Errorf("team update query error: %v", err)
	}

	return t, nil
}

// TeamUpdateCheckinTimezone sets the time zone team check-ins default to, an empty value removes it
func (d *Service) TeamUpdateCheckinTimezone(ctx context.Context, teamID string, timezone string) error {
	_, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.team SET checkin_timezone = $2, updated_date = NOW() WHERE id = $1;`,
		teamID,
		timezone,
	)
	if err != nil {
		return fmt.Errorf("team update checkin timezone query error: %v", err)
	}

	return nil
}

// TeamDelete deletes a team
func (d *Service) TeamDelete(ctx context.Context, teamID string) error {
	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team WHERE id = $1;`,
		teamID,
	)

	if err != nil {
		return fmt.Errorf("team delete query error: %v", err)
	}

	return nil
}

// TeamList gets a page of teams and how many there are in all. Only teams outside of organizations and departments
// are listed unless allScopes is set, and search keeps the teams with it in their name.
func (d *Service) TeamList(ctx context.Context, search string, allScopes bool, limit int, offset int) ([]*thunderdome.AdminTeam, int, error) {
	var teams = make([]*thunderdome.AdminTeam, 0)
	var count int
	const filter = `
		FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department d ON d.id = t.department_id
		LEFT JOIN thunderdome.organization o ON o.id = COALESCE(t.organization_id, d.organization_id)
		WHERE ($1::boolean OR (t.department_id IS NULL AND t.organization_id IS NULL))
			AND ($2::text = '' OR t.name ILIKE '%' || $2 || '%' ESCAPE '\')`
	args := []any{allScopes, db.EscapeLike(search)}

	if err := d.DB.QueryRowContext(ctx, `SELECT COUNT(*)`+filter, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("team list count query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT t.id, t.name, t.color, t.logo_version, t.created_date, t.updated_date,
			COALESCE(o.id::text, ''), COALESCE(d.id::text, ''), COALESCE(o.name, ''), COALESCE(d.name, '')`+
			filter+`
		ORDER BY t.created_date, t.id
		LIMIT $3
		OFFSET $4;`,
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, count, fmt.Errorf("team list query error: %w", err)
	}

	defer rows.Close()
	for rows.Next() {
		var team thunderdome.AdminTeam

		if err := rows.Scan(
			&team.ID,
			&team.Name,
			&team.Color,
			&team.LogoVersion,
			&team.CreatedDate,
			&team.UpdatedDate,
			&team.OrganizationID,
			&team.DepartmentID,
			&team.OrganizationName,
			&team.DepartmentName,
		); err != nil {
			d.Logger.Ctx(ctx).Error("team_list scan error", zap.Error(err))
		} else {
			teams = append(teams, &team)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, count, fmt.Errorf("team list rows error: %w", err)
	}

	return teams, count, nil
}

// TeamIsSubscribed checks if a team is subscribed
func (d *Service) TeamIsSubscribed(ctx context.Context, teamID string) (bool, error) {
	var subscribed bool

	err := d.DB.QueryRowContext(ctx,
		`SELECT
  COALESCE(
      (SELECT TRUE
       FROM (
           -- Check for direct team subscription
           SELECT TRUE
           FROM thunderdome.subscription
           WHERE team_id = $1
             AND active = TRUE
             AND expires > CURRENT_TIMESTAMP
           UNION ALL
           -- Check for organization subscription (either direct or via department)
           SELECT TRUE
           FROM thunderdome.subscription s
           JOIN thunderdome.team t ON
             CASE
               WHEN t.department_id IS NOT NULL THEN
                 s.organization_id = (SELECT organization_id FROM thunderdome.organization_department WHERE id = t.department_id)
               ELSE
                 s.organization_id = t.organization_id
             END
           WHERE t.id = $1
             AND s.active = TRUE
             AND s.expires > CURRENT_TIMESTAMP
       ) AS subscriptions
       LIMIT 1),
      FALSE
  ) AS is_subscribed;`,
		teamID,
	).Scan(
		&subscribed,
	)
	if err != nil {
		return false, fmt.Errorf("error getting team subscription: %v", err)
	}

	return subscribed, nil
}
