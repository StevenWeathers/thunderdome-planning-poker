package competency

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// addSkills fills in the skills related to the organization's competencies, none while it has profiles off
func addSkills(ctx context.Context, q *sql.DB, orgID string, competencies []*thunderdome.Competency) error {
	byID := make(map[string]*thunderdome.Competency, len(competencies))
	for _, c := range competencies {
		c.Skills = make([]*thunderdome.CompetencySkill, 0)
		byID[c.ID] = c
	}

	rows, err := q.QueryContext(ctx, `SELECT k.competency_id, s.id, s.name, s.category, s.status = 'retired', k.level
		FROM thunderdome.competency_skill k
		JOIN thunderdome.organization_skill s ON s.id = k.skill_id AND s.organization_id = $1
		JOIN thunderdome.organization o ON o.id = s.organization_id AND o.profiles_enabled
		ORDER BY lower(s.name), s.id`, orgID)
	if err != nil {
		return fmt.Errorf("list competency skills error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var competencyID string
		var level int
		s := &thunderdome.CompetencySkill{}
		if err := rows.Scan(&competencyID, &s.ID, &s.Name, &s.Category, &s.Retired, &level); err != nil {
			return fmt.Errorf("scan competency skill error: %w", err)
		}
		s.Level = thunderdome.MemberSkillLevels[level]
		if c := byID[competencyID]; c != nil {
			c.Skills = append(c.Skills, s)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list competency skills error: %w", err)
	}

	return nil
}

// setSkills replaces the skills related to a competency. Those it has may stay whatever became of them, new ones have
// to be listed and in use. With profiles off, what is stored is left alone.
func setSkills(ctx context.Context, tx *sql.Tx, orgID string, competencyID string,
	asked *[]thunderdome.CompetencySkillInput,
) error {
	if asked == nil {
		return nil
	}
	var on bool
	if err := tx.QueryRowContext(ctx, `SELECT profiles_enabled FROM thunderdome.organization WHERE id = $1`,
		orgID).Scan(&on); err != nil {
		return fmt.Errorf("competency skill organization error: %w", err)
	}
	if !on {
		if len(*asked) > 0 {
			return thunderdome.ErrCompetencyInvalid
		}
		return nil
	}

	ids := make([]string, 0, len(*asked))
	levels := make([]int, 0, len(*asked))
	for _, s := range *asked {
		ids = append(ids, s.SkillID)
		levels = append(levels, slices.Index(thunderdome.MemberSkillLevels, s.Level))
	}

	var refused int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM unnest($3::text[]::uuid[]) AS asked(id)
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.competency_skill k
				WHERE k.competency_id = $2 AND k.skill_id = asked.id)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_skill s
				WHERE s.id = asked.id AND s.organization_id = $1 AND `+db.SkillOffered+`)`,
		orgID, competencyID, ids).Scan(&refused); err != nil {
		return fmt.Errorf("check competency skills error: %w", err)
	}
	if refused > 0 {
		return thunderdome.ErrCompetencyInvalid
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.competency_skill
		WHERE competency_id = $1 AND NOT skill_id = ANY($2::text[]::uuid[])`, competencyID, ids); err != nil {
		return fmt.Errorf("remove competency skills error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.competency_skill (competency_id, skill_id, level)
		SELECT $1, a.id, a.level FROM unnest($2::text[]::uuid[], $3::int[]) AS a(id, level)
		ON CONFLICT (competency_id, skill_id) DO UPDATE SET level = EXCLUDED.level`,
		competencyID, ids, levels); err != nil {
		return fmt.Errorf("add competency skills error: %w", err)
	}

	return nil
}
