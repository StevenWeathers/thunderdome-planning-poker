// Package competency stores what organizations expect of the people in their roles
package competency

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// Service stores competencies and the level each role expects of them
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// readable is true while the user is in the organization with competencies turned on for them. Its admins keep
// managing them when only a department or team of theirs turned them off.
func readable(user string, org string) string {
	return `(` + db.MemberHasFeature(thunderdome.ScopeFeatureCompetencies, user, org) + `
		OR (EXISTS (SELECT 1 FROM thunderdome.active_organization_user ca
				WHERE ca.organization_id = ` + org + ` AND ca.user_id = ` + user + ` AND ca.role = 'ADMIN')
			AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_hidden_feature ch
				WHERE ch.organization_id = ` + org + ` AND ch.feature = '` + thunderdome.ScopeFeatureCompetencies + `')))`
}

// Organizations lists the organizations whose competencies the user can read
func (s *Service) Organizations(ctx context.Context, userID string) ([]*thunderdome.CompetencyOrganization, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id, COALESCE(o.name, '') FROM thunderdome.organization o
		WHERE `+readable("$1::uuid", "o.id")+` ORDER BY lower(o.name), o.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list competency organizations error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.CompetencyOrganization, 0)
	for rows.Next() {
		o := &thunderdome.CompetencyOrganization{}
		if err := rows.Scan(&o.ID, &o.Name); err != nil {
			return nil, fmt.Errorf("scan competency organization error: %w", err)
		}
		found = append(found, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list competency organizations error: %w", err)
	}

	return found, nil
}

// Library gets an organization's competencies and what its roles expect. Roles are left out while the organization has
// its structure switched off.
func (s *Service) Library(ctx context.Context, userID string, orgID string) (*thunderdome.CompetencyLibrary, error) {
	library := &thunderdome.CompetencyLibrary{
		Competencies: make([]*thunderdome.Competency, 0),
		Roles:        make([]*thunderdome.CompetencyRole, 0),
		Skills:       make([]*thunderdome.SkillChoice, 0),
	}

	err := s.DB.QueryRowContext(ctx, `SELECT m.role = 'ADMIN' FROM thunderdome.active_organization_user m
		WHERE m.organization_id = $2::uuid AND m.user_id = $1::uuid AND `+readable("$1::uuid", "$2::uuid"),
		userID, orgID).Scan(&library.CanManage)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrCompetencyNotFound
	} else if err != nil {
		return nil, fmt.Errorf("competency library access error: %w", err)
	}

	if library.Competencies, err = List(ctx, s.DB, orgID); err != nil {
		return nil, err
	}
	if library.Roles, err = Roles(ctx, s.DB, userID, orgID); err != nil {
		return nil, err
	}
	if library.CanManage {
		if library.Skills, err = db.SkillChoices(ctx, s.DB, orgID); err != nil {
			return nil, err
		}
	}
	for _, r := range library.Roles {
		r.CanManage = r.CanManage || library.CanManage
	}

	return library, nil
}

// List gets an organization's competencies, for a reader already allowed them
func List(ctx context.Context, q *sql.DB, orgID string) ([]*thunderdome.Competency, error) {
	found := make([]*thunderdome.Competency, 0)
	rows, err := q.QueryContext(ctx, `SELECT id, name, description, levels FROM thunderdome.competency
		WHERE organization_id = $1 ORDER BY lower(name), id`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list competencies error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c := &thunderdome.Competency{}
		var levels []byte
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &levels); err != nil {
			return nil, fmt.Errorf("scan competency error: %w", err)
		}
		if err := json.Unmarshal(levels, &c.Levels); err != nil {
			return nil, fmt.Errorf("read competency levels error: %w", err)
		}
		found = append(found, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list competencies error: %w", err)
	}
	_ = rows.Close()
	if err := addSkills(ctx, q, orgID, found); err != nil {
		return nil, err
	}

	return found, nil
}

// Roles gets what an organization's roles expect, none while it has its structure switched off. Mine marks the roles of
// the holder, and CanManage those of departments they administer.
func Roles(ctx context.Context, q *sql.DB, holderID string, orgID string) ([]*thunderdome.CompetencyRole, error) {
	found := make([]*thunderdome.CompetencyRole, 0)
	rows, err := q.QueryContext(ctx, `SELECT r.id, r.name, COALESCE(r.department_id::text, ''), COALESCE(d.name, ''),
			EXISTS (SELECT 1 FROM thunderdome.organization_user_role ur WHERE ur.role_id = r.id AND ur.user_id = $2::uuid),
			EXISTS (SELECT 1 FROM thunderdome.active_department_user du
				WHERE du.department_id = r.department_id AND du.user_id = $2::uuid AND du.role = 'ADMIN'),
			COALESCE((SELECT jsonb_agg(jsonb_build_object('competencyId', e.competency_id, 'level', e.level))
				FROM thunderdome.organization_role_competency e WHERE e.role_id = r.id), '[]')
		FROM thunderdome.organization_role r
		JOIN thunderdome.organization o ON o.id = r.organization_id AND o.structure_enabled
		LEFT JOIN thunderdome.organization_department d ON d.id = r.department_id
		WHERE r.organization_id = $1::uuid
		ORDER BY r.department_id IS NOT NULL, lower(d.name), r.position, lower(r.name)`, orgID, holderID)
	if err != nil {
		return nil, fmt.Errorf("list competency roles error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		r := &thunderdome.CompetencyRole{}
		var expected []byte
		if err := rows.Scan(&r.ID, &r.Name, &r.DepartmentID, &r.DepartmentName, &r.Mine, &r.CanManage,
			&expected); err != nil {
			return nil, fmt.Errorf("scan competency role error: %w", err)
		}
		if err := json.Unmarshal(expected, &r.Expected); err != nil {
			return nil, fmt.Errorf("read competency expectations error: %w", err)
		}
		found = append(found, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list competency roles error: %w", err)
	}

	return found, nil
}

// change runs a change to an organization's competencies, one at a time for each organization
func (s *Service) change(ctx context.Context, actorID string, orgID string, fn func(tx *sql.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("competency change begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var found bool
	err = tx.QueryRowContext(ctx, `SELECT TRUE FROM thunderdome.organization o
		WHERE o.id = $2::uuid AND `+readable("$1::uuid", "o.id")+` FOR NO KEY UPDATE`, actorID, orgID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCompetencyNotFound
	} else if err != nil {
		return fmt.Errorf("competency change access error: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("competency change commit error: %w", err)
	}

	return nil
}

// Save adds a competency, or changes it when given its ID. A level a role expects can't be removed.
func (s *Service) Save(ctx context.Context, actorID string, orgID string, competencyID string,
	input thunderdome.CompetencyInput,
) error {
	levels, err := json.Marshal(input.Levels)
	if err != nil {
		return fmt.Errorf("write competency levels error: %w", err)
	}

	return s.change(ctx, actorID, orgID, func(tx *sql.Tx) error {
		if competencyID == "" {
			var count int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM thunderdome.competency WHERE organization_id = $1`,
				orgID).Scan(&count); err != nil {
				return fmt.Errorf("count competencies error: %w", err)
			}
			if count >= thunderdome.CompetencyMaxPerOrganization {
				return thunderdome.ErrCompetencyLimit
			}
			var id string
			if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.competency (organization_id, name, description, levels)
				VALUES ($1, $2, $3, $4) RETURNING id`, orgID, input.Name, input.Description, string(levels),
			).Scan(&id); err != nil {
				return writeError("create competency", err)
			}

			return setSkills(ctx, tx, orgID, id, input.Skills)
		}

		var inUse bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.organization_role_competency e
			JOIN thunderdome.competency c ON c.id = e.competency_id
			WHERE c.organization_id = $1 AND c.id = $2 AND e.level > $3)`,
			orgID, competencyID, len(input.Levels)).Scan(&inUse); err != nil {
			return fmt.Errorf("competency level use error: %w", err)
		}
		if inUse {
			return thunderdome.ErrCompetencyLevelInUse
		}
		result, err := tx.ExecContext(ctx, `UPDATE thunderdome.competency SET name = $3, description = $4, levels = $5,
			updated_at = NOW() WHERE organization_id = $1 AND id = $2`,
			orgID, competencyID, input.Name, input.Description, string(levels))
		if err != nil {
			return writeError("update competency", err)
		}
		if err := affected(result); err != nil {
			return err
		}

		return setSkills(ctx, tx, orgID, competencyID, input.Skills)
	})
}

// Delete removes a competency, and with it what roles expected of it
func (s *Service) Delete(ctx context.Context, actorID string, orgID string, competencyID string) error {
	return s.change(ctx, actorID, orgID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.competency WHERE organization_id = $1 AND id = $2`,
			orgID, competencyID)
		if err != nil {
			return fmt.Errorf("delete competency error: %w", err)
		}

		return affected(result)
	})
}

// SetExpected replaces what a role expects. A department, when given, reaches only its own roles.
func (s *Service) SetExpected(ctx context.Context, actorID string, orgID string, departmentID string, roleID string,
	expected []thunderdome.CompetencyExpectation,
) error {
	ids := make([]string, 0, len(expected))
	levels := make([]int, 0, len(expected))
	for _, e := range expected {
		ids = append(ids, e.CompetencyID)
		levels = append(levels, e.Level)
	}

	return s.change(ctx, actorID, orgID, func(tx *sql.Tx) error {
		var found bool
		err := tx.QueryRowContext(ctx, `SELECT TRUE FROM thunderdome.organization_role r
			JOIN thunderdome.organization o ON o.id = r.organization_id AND o.structure_enabled
			WHERE r.organization_id = $1::uuid AND r.id = $2::uuid
				AND ($3::text = '' OR r.department_id = NULLIF($3::text, '')::uuid) FOR UPDATE OF r`,
			orgID, roleID, departmentID).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrCompetencyNotFound
		} else if err != nil {
			return fmt.Errorf("competency role error: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.organization_role_competency WHERE role_id = $1`,
			roleID); err != nil {
			return fmt.Errorf("clear competency expectations error: %w", err)
		}
		// only the organization's competencies, at levels they have
		result, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.organization_role_competency
				(role_id, competency_id, level)
			SELECT $1, c.id, e.level FROM unnest($3::text[]::uuid[], $4::int[]) AS e(id, level)
			JOIN thunderdome.competency c ON c.id = e.id AND c.organization_id = $2
			WHERE e.level BETWEEN 1 AND jsonb_array_length(c.levels)
			ON CONFLICT DO NOTHING`, roleID, orgID, ids, levels)
		if err != nil {
			return fmt.Errorf("set competency expectations error: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || int(count) != len(expected) {
			return errors.Join(thunderdome.ErrCompetencyInvalid, err)
		}

		return nil
	})
}

func affected(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("competency result error: %w", err)
	}
	if count == 0 {
		return thunderdome.ErrCompetencyNotFound
	}

	return nil
}

func writeError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrCompetencyExists
	}
	if err != nil {
		return fmt.Errorf("%s error: %w", action, err)
	}

	return nil
}
