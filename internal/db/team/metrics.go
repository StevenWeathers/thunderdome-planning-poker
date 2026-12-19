package team

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetOrganizationMetrics retrieves metrics for a specific organization
func (d *OrganizationService) GetOrganizationMetrics(ctx context.Context, organizationID string) (*thunderdome.OrganizationMetrics, error) {
	var metrics thunderdome.OrganizationMetrics

	// each count is taken on its own, so that joining them can't multiply the rows
	err := d.DB.QueryRowContext(ctx, `
		WITH org_department AS (
			SELECT id FROM thunderdome.organization_department WHERE organization_id = $1
		),
		org_team AS (
			SELECT id FROM thunderdome.team
			WHERE organization_id = $1 OR department_id IN (SELECT id FROM org_department)
		)
		SELECT
			o.id,
			o.name,
			(SELECT COUNT(*) FROM org_department),
			(SELECT COUNT(*) FROM org_team),
			(SELECT COUNT(*) FROM thunderdome.organization_user WHERE organization_id = o.id),
			(SELECT COUNT(*) FROM thunderdome.project
				WHERE archived_at IS NULL AND (organization_id = o.id
					OR department_id IN (SELECT id FROM org_department)
					OR team_id IN (SELECT id FROM org_team))),
			poker.total,
			poker.recent,
			retro.total,
			retro.recent,
			storyboard.total,
			storyboard.recent,
			checkin.total,
			checkin.recent,
			(SELECT COUNT(*) FROM thunderdome.estimation_scale WHERE organization_id = o.id),
			(SELECT COUNT(*) FROM thunderdome.retro_template WHERE organization_id = o.id)
		FROM thunderdome.organization o
		CROSS JOIN (
			SELECT COUNT(*) AS total,
				COUNT(*) FILTER (WHERE created_date > NOW() - INTERVAL '30 days') AS recent
			FROM thunderdome.poker WHERE team_id IN (SELECT id FROM org_team)
		) poker
		CROSS JOIN (
			SELECT COUNT(*) AS total,
				COUNT(*) FILTER (WHERE created_date > NOW() - INTERVAL '30 days') AS recent
			FROM thunderdome.retro WHERE team_id IN (SELECT id FROM org_team)
		) retro
		CROSS JOIN (
			SELECT COUNT(*) AS total,
				COUNT(*) FILTER (WHERE created_date > NOW() - INTERVAL '30 days') AS recent
			FROM thunderdome.storyboard WHERE team_id IN (SELECT id FROM org_team)
		) storyboard
		CROSS JOIN (
			SELECT COUNT(*) AS total,
				COUNT(*) FILTER (WHERE checkin_date > NOW() - INTERVAL '30 days') AS recent
			FROM thunderdome.team_checkin WHERE team_id IN (SELECT id FROM org_team)
		) checkin
		WHERE o.id = $1
	`, organizationID).Scan(
		&metrics.OrganizationID,
		&metrics.OrganizationName,
		&metrics.DepartmentCount,
		&metrics.TeamCount,
		&metrics.UserCount,
		&metrics.ProjectCount,
		&metrics.PokerCount,
		&metrics.RecentPokerCount,
		&metrics.RetroCount,
		&metrics.RecentRetroCount,
		&metrics.StoryboardCount,
		&metrics.RecentStoryboardCount,
		&metrics.TeamCheckinCount,
		&metrics.RecentTeamCheckinCount,
		&metrics.EstimationScaleCount,
		&metrics.RetroTemplateCount,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no organization found with ID %s", organizationID)
		}
		return nil, fmt.Errorf("unable to get organization metrics: %v", err)
	}

	return &metrics, nil
}

// GetTeamMetrics retrieves metrics for a specific team
func (d *Service) GetTeamMetrics(ctx context.Context, teamID string) (*thunderdome.TeamMetrics, error) {
	var metrics thunderdome.TeamMetrics

	err := d.DB.QueryRowContext(ctx, `
		WITH team_metrics AS (
			SELECT
				t.id AS team_id,
				t.name AS team_name,
				COALESCE(o.id, '') AS organization_id,
				COALESCE(o.name, '') AS organization_name,
				COALESCE(od.id, '') AS department_id,
				COALESCE(od.name, '') AS department_name,
				COUNT(DISTINCT tu.user_id) AS user_count,
				COUNT(DISTINCT p.id) AS poker_count,
				COUNT(DISTINCT r.id) AS retro_count,
				COUNT(DISTINCT s.id) AS storyboard_count,
				COUNT(DISTINCT tc.id) AS team_checkin_count
			FROM
				thunderdome.team t
			LEFT JOIN thunderdome.organization o ON t.organization_id = o.id
			LEFT JOIN thunderdome.organization_department od ON t.department_id = od.id
			LEFT JOIN thunderdome.team_user tu ON t.id = tu.team_id
			LEFT JOIN thunderdome.poker p ON t.id = p.team_id
			LEFT JOIN thunderdome.retro r ON t.id = r.team_id
			LEFT JOIN thunderdome.storyboard s ON t.id = s.team_id
			LEFT JOIN thunderdome.team_checkin tc ON t.id = tc.team_id
			WHERE t.id = $1
			GROUP BY t.id, t.name, o.id, o.name, od.id, od.name
		)
		SELECT
			tm.team_id,
			tm.team_name,
			tm.organization_id,
			tm.organization_name,
			tm.department_id,
			tm.department_name,
			tm.user_count,
			tm.poker_count,
			tm.retro_count,
			tm.storyboard_count,
			tm.team_checkin_count,
			COUNT(DISTINCT es.id) AS estimation_scale_count,
			COUNT(DISTINCT rt.id) AS retro_template_count
		FROM
			team_metrics tm
		LEFT JOIN thunderdome.estimation_scale es ON tm.team_id = es.team_id
		LEFT JOIN thunderdome.retro_template rt ON tm.team_id = rt.team_id
		GROUP BY
			tm.team_id,
			tm.team_name,
			tm.organization_id,
			tm.organization_name,
			tm.department_id,
			tm.department_name,
			tm.user_count,
			tm.poker_count,
			tm.retro_count,
			tm.storyboard_count,
			tm.team_checkin_count
	`, teamID).Scan(
		&metrics.TeamID,
		&metrics.TeamName,
		&metrics.OrganizationID,
		&metrics.OrganizationName,
		&metrics.DepartmentID,
		&metrics.DepartmentName,
		&metrics.UserCount,
		&metrics.PokerCount,
		&metrics.RetroCount,
		&metrics.StoryboardCount,
		&metrics.TeamCheckinCount,
		&metrics.EstimationScaleCount,
		&metrics.RetroTemplateCount,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no team found with ID %s", teamID)
		}
		return nil, fmt.Errorf("unable to get team metrics: %v", err)
	}

	return &metrics, nil
}
