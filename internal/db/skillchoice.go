package db

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SkillOffered is whether the organization skill `s` can be newly linked to something: listed and in use
const SkillOffered = `s.status = 'active' AND NOT s.unlisted`

// SkillChoices lists the skills of an organization that can be linked, none while it has profiles off
func SkillChoices(ctx context.Context, q *sql.DB, orgID string) ([]*thunderdome.SkillChoice, error) {
	found := make([]*thunderdome.SkillChoice, 0)
	rows, err := q.QueryContext(ctx, `SELECT s.id, s.name, s.category FROM thunderdome.organization_skill s
		JOIN thunderdome.organization o ON o.id = s.organization_id AND o.profiles_enabled
		WHERE s.organization_id = $1 AND `+SkillOffered+` ORDER BY lower(s.name), s.id`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list skill choices error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		s := &thunderdome.SkillChoice{}
		if err := rows.Scan(&s.ID, &s.Name, &s.Category); err != nil {
			return nil, fmt.Errorf("scan skill choice error: %w", err)
		}
		found = append(found, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list skill choices error: %w", err)
	}

	return found, nil
}
