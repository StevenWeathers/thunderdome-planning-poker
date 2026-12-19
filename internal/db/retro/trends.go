package retro

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetTeamRetroTrends aggregates the latest completed retros of a team, oldest first. It only reads.
func (d *Service) GetTeamRetroTrends(ctx context.Context, teamID string, limit int) (thunderdome.RetroTrends, error) {
	trends := thunderdome.RetroTrends{
		Retros: make([]*thunderdome.RetroTrendPoint, 0),
		Tags:   make([]*thunderdome.RetroTrendTag, 0),
	}
	if limit < 1 || limit > thunderdome.RetroTrendsMaxLimit {
		limit = thunderdome.RetroTrendsDefaultLimit
	}

	if err := d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.active_team_user WHERE team_id = $1;`, teamID,
	).Scan(&trends.TeamMembers); err != nil {
		return trends, fmt.Errorf("get team retro trends members error: %v", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT id, name, created_date,
			(SELECT COUNT(*) FROM thunderdome.retro_user ru WHERE ru.retro_id = r.id AND NOT ru.spectator),
			(SELECT COUNT(*) FROM (
				SELECT user_id FROM thunderdome.retro_item WHERE retro_id = r.id
				UNION SELECT user_id FROM thunderdome.retro_group_vote WHERE retro_id = r.id
				UNION SELECT user_id FROM thunderdome.retro_roti WHERE retro_id = r.id
			) c WHERE user_id IS NOT NULL),
			(SELECT COUNT(*) FROM thunderdome.retro_action WHERE retro_id = r.id),
			(SELECT COUNT(*) FROM thunderdome.retro_action WHERE retro_id = r.id AND completed),
			COALESCE((SELECT AVG(score) FROM thunderdome.retro_roti WHERE retro_id = r.id), 0),
			(SELECT COUNT(*) FROM thunderdome.retro_roti WHERE retro_id = r.id)
		FROM (
			SELECT id, name, created_date FROM thunderdome.retro
			WHERE team_id = $1 AND phase = 'completed'
			ORDER BY created_date DESC LIMIT $2
		) r
		ORDER BY created_date ASC;`, teamID, limit)
	if err != nil {
		return trends, fmt.Errorf("get team retro trends query error: %v", err)
	}
	defer rows.Close()

	byID := make(map[string]*thunderdome.RetroTrendPoint)
	for rows.Next() {
		p := &thunderdome.RetroTrendPoint{ItemsByColumn: make(map[string]int)}
		if err := rows.Scan(&p.RetroID, &p.Name, &p.Date, &p.Joined, &p.Participants, &p.ActionsTotal,
			&p.ActionsDone, &p.RotiAverage, &p.RotiCount); err != nil {
			return trends, fmt.Errorf("get team retro trends scan error: %v", err)
		}
		trends.Retros = append(trends.Retros, p)
		byID[p.RetroID] = p
	}
	if err := rows.Err(); err != nil {
		return trends, fmt.Errorf("get team retro trends rows error: %v", err)
	}
	if len(trends.Retros) == 0 {
		return trends, nil
	}

	colRows, err := d.DB.QueryContext(ctx,
		`SELECT retro_id, type, COUNT(*) FROM thunderdome.retro_item
		WHERE retro_id IN (SELECT id FROM thunderdome.retro WHERE team_id = $1 AND phase = 'completed' ORDER BY created_date DESC LIMIT $2) GROUP BY retro_id, type;`, teamID, limit)
	if err != nil {
		return trends, fmt.Errorf("get team retro trends columns error: %v", err)
	}
	defer colRows.Close()
	for colRows.Next() {
		var id, itemType string
		var count int
		if err := colRows.Scan(&id, &itemType, &count); err != nil {
			return trends, fmt.Errorf("get team retro trends columns scan error: %v", err)
		}
		byID[id].ItemsByColumn[itemType] = count
	}
	if err := colRows.Err(); err != nil {
		return trends, fmt.Errorf("get team retro trends columns rows error: %v", err)
	}

	tagRows, err := d.DB.QueryContext(ctx,
		`SELECT tag, COUNT(DISTINCT retro_id), COUNT(*)
		FROM thunderdome.retro_item, UNNEST(tags) AS tag
		WHERE retro_id IN (SELECT id FROM thunderdome.retro WHERE team_id = $1 AND phase = 'completed' ORDER BY created_date DESC LIMIT $2)
		GROUP BY tag
		HAVING COUNT(DISTINCT retro_id) >= $3
		ORDER BY COUNT(DISTINCT retro_id) DESC, COUNT(*) DESC, tag ASC
		LIMIT $4;`, teamID, limit, thunderdome.RetroTrendsMinTagRetros, thunderdome.RetroTrendsTopTags)
	if err != nil {
		return trends, fmt.Errorf("get team retro trends tags error: %v", err)
	}
	defer tagRows.Close()
	for tagRows.Next() {
		t := &thunderdome.RetroTrendTag{}
		if err := tagRows.Scan(&t.Tag, &t.Retros, &t.Items); err != nil {
			return trends, fmt.Errorf("get team retro trends tags scan error: %v", err)
		}
		trends.Tags = append(trends.Tags, t)
	}
	if err := tagRows.Err(); err != nil {
		return trends, fmt.Errorf("get team retro trends tags rows error: %v", err)
	}

	return trends, nil
}
