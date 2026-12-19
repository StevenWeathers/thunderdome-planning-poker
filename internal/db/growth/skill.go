package growth

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// addMentors fills in who offers to mentor the skill each action points at: active members who share their skills,
// other than the person whose plan it is
func (s *Service) addMentors(ctx context.Context, orgID string, userID string, actions []*thunderdome.GrowthAction,
) error {
	ids := make([]string, 0, len(actions))
	for _, a := range actions {
		a.Mentors = make([]*thunderdome.SkillMentor, 0)
		if a.SkillID != "" {
			ids = append(ids, a.SkillID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT m.skill_id, u.id, u.name
		FROM thunderdome.organization_member_skill m
		JOIN thunderdome.active_organization_user ou
			ON ou.organization_id = m.organization_id AND ou.user_id = m.user_id
		JOIN thunderdome.users u ON u.id = m.user_id AND u.type <> 'GUEST'
		WHERE m.organization_id = $1 AND m.skill_id = ANY($2::text[]::uuid[]) AND m.mentor AND m.user_id <> $3
			AND `+db.MemberSkillShown+`
		ORDER BY lower(u.name), u.id`, orgID, ids, userID)
	if err != nil {
		return fmt.Errorf("list growth mentors error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var skillID string
		m := &thunderdome.SkillMentor{}
		if err := rows.Scan(&skillID, &m.ID, &m.Name); err != nil {
			return fmt.Errorf("scan growth mentor error: %w", err)
		}
		for _, a := range actions {
			if a.SkillID == skillID {
				a.Mentors = append(a.Mentors, m)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list growth mentors error: %w", err)
	}

	return nil
}
