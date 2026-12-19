package retro

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetRetroMentionable gets the people who can be mentioned in the comments of a retro: everyone who has joined it,
// whether they are there now or not, and the members of its team when it has one
func (d *Service) GetRetroMentionable(ctx context.Context, retroID string) ([]*thunderdome.RetroMentionable, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u
		WHERE u.type <> 'GUEST' AND u.disabled IS NOT TRUE AND (
			EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = $1 AND ru.user_id = u.id)
			OR EXISTS (SELECT 1 FROM thunderdome.retro r WHERE r.id = $1 AND r.owner_id = u.id)
			OR EXISTS (
				SELECT 1 FROM thunderdome.retro r
				JOIN thunderdome.active_team_user tu ON tu.team_id = r.team_id
				WHERE r.id = $1 AND tu.user_id = u.id))
		AND NOT EXISTS (SELECT 1 FROM thunderdome.retro dr WHERE dr.id = $1 AND `+db.SessionDisabled("retro", "dr", "u.id")+`)
		ORDER BY u.name, u.id LIMIT 500;`,
		retroID,
	)
	if err != nil {
		return nil, fmt.Errorf("get retro mentionable query error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.RetroMentionable, 0)
	for rows.Next() {
		person := &thunderdome.RetroMentionable{}
		if err := rows.Scan(&person.ID, &person.Name); err != nil {
			return nil, fmt.Errorf("scan retro mentionable error: %w", err)
		}
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get retro mentionable rows error: %w", err)
	}

	return people, nil
}
