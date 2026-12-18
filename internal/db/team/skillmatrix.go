package team

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// skillMatrixSQL adds to directoryEntriesSQL the matrix of a scope: shared holds what members who show their skills
// say about them, and columns the skills the filter leaves, counted over the whole scope. Hidden sections never enter
// it, for anyone.
//
// Arguments are those of directoryEntriesSQL, then $4 the category or NULL, $5 the focus and $6 how many learners
// make a skill much wanted.
const skillMatrixSQL = directoryEntriesSQL + `, shared AS (
	SELECT e.id AS user_id, s.id AS skill_id, s.name::text AS name, s.category::text AS category,
		ms.learning, ms.level, ms.mentor
	FROM entries e
	JOIN thunderdome.users u ON u.id = e.id AND u.type <> 'GUEST'
	JOIN thunderdome.organization_member_skill ms
		ON ms.organization_id = e.organization_id AND ms.user_id = e.id
	JOIN thunderdome.organization_skill s ON s.id = ms.skill_id AND s.status <> 'pending'
	WHERE e.skills_shown
), columns AS (
	SELECT skill_id, name, category,
		count(*) FILTER (WHERE NOT learning) AS holders, count(*) FILTER (WHERE learning) AS learners
	FROM shared
	WHERE $4::text IS NULL OR lower(category) = lower($4)
	GROUP BY skill_id, name, category
	HAVING CASE $5::text
		WHEN 'single' THEN count(*) FILTER (WHERE NOT learning) = 1
		WHEN 'wanted' THEN count(*) FILTER (WHERE learning) >= $6::int
		ELSE TRUE
	END
)`

// DirectorySkillMatrix gets a page of the people of a scope against the skills they share. A page of no limit holds
// everything.
func (d *Service) DirectorySkillMatrix(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.SkillMatrixFilter) (*thunderdome.SkillMatrix, error) {
	matrix := &thunderdome.SkillMatrix{ManyLearners: thunderdome.SkillMatrixManyLearners}
	var skills, people, categories []byte

	// one statement, so that a page agrees with its counts
	err := d.DB.QueryRowContext(ctx,
		skillMatrixSQL+`, skill_page AS (
			SELECT * FROM columns ORDER BY lower(category), lower(name), skill_id LIMIT NULLIF($7::int, 0) OFFSET $8::int
		), listed AS (
			SELECT DISTINCT e.id, e.name, e.email
			FROM shared sh
			JOIN columns c ON c.skill_id = sh.skill_id
			JOIN entries e ON e.id = sh.user_id
		), people_page AS (
			SELECT * FROM listed ORDER BY lower(name), id LIMIT NULLIF($9::int, 0) OFFSET $10::int
		)
		SELECT
			(SELECT COALESCE(jsonb_agg(jsonb_build_object('id', skill_id, 'name', name, 'category', category,
				'holders', holders, 'learners', learners) ORDER BY lower(category), lower(name), skill_id), '[]'::jsonb)
				FROM skill_page),
			(SELECT COALESCE(jsonb_agg(jsonb_build_object('id', p.id, 'name', p.name, 'email', p.email, 'cells', (
					SELECT COALESCE(jsonb_agg(jsonb_build_object('skillId', sh.skill_id, 'learning', sh.learning,
						'level', sh.level, 'mentor', sh.mentor)), '[]'::jsonb)
					FROM shared sh JOIN skill_page k ON k.skill_id = sh.skill_id
					WHERE sh.user_id = p.id)) ORDER BY lower(p.name), p.id), '[]'::jsonb)
				FROM people_page p),
			(SELECT COALESCE(jsonb_agg(category ORDER BY lower(category)), '[]'::jsonb)
				FROM (SELECT min(category) AS category FROM shared GROUP BY lower(category)) c),
			(SELECT count(*) FROM columns),
			(SELECT count(*) FROM listed);`,
		scope.OrganizationID, scope.DepartmentID, scope.TeamID,
		filter.Category, filter.Focus, thunderdome.SkillMatrixManyLearners,
		filter.SkillLimit, filter.SkillOffset, filter.PeopleLimit, filter.PeopleOffset,
	).Scan(&skills, &people, &categories, &matrix.SkillTotal, &matrix.PeopleTotal)
	if err != nil {
		return nil, fmt.Errorf("skill matrix query error: %w", err)
	}

	var rows []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
		Cells []struct {
			SkillID  string `json:"skillId"`
			Learning bool   `json:"learning"`
			Level    int    `json:"level"`
			Mentor   bool   `json:"mentor"`
		} `json:"cells"`
	}
	if err := json.Unmarshal(skills, &matrix.Skills); err != nil {
		return nil, fmt.Errorf("skill matrix skills error: %w", err)
	}
	if err := json.Unmarshal(people, &rows); err != nil {
		return nil, fmt.Errorf("skill matrix people error: %w", err)
	}
	if err := json.Unmarshal(categories, &matrix.Categories); err != nil {
		return nil, fmt.Errorf("skill matrix categories error: %w", err)
	}
	matrix.People = make([]*thunderdome.SkillMatrixPerson, 0, len(rows))
	for _, row := range rows {
		person := &thunderdome.SkillMatrixPerson{
			ID: row.ID, Name: row.Name, Email: row.Email, Cells: make([]thunderdome.SkillMatrixCell, 0, len(row.Cells)),
		}
		for _, c := range row.Cells {
			person.Cells = append(person.Cells, thunderdome.SkillMatrixCell{
				SkillID: c.SkillID, Learning: c.Learning, Level: thunderdome.MemberSkillLevels[c.Level], Mentor: c.Mentor,
			})
		}
		matrix.People = append(matrix.People, person)
	}

	return matrix, nil
}
