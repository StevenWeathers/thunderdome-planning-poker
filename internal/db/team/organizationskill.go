package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationSkillCatalog gets the catalog as the viewer may see it: admins see all of it, other members the skills
// in use and their own waiting for approval
func (d *Service) OrganizationSkillCatalog(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) (*thunderdome.OrganizationSkillCatalog, error) {
	c := &thunderdome.OrganizationSkillCatalog{Skills: make([]*thunderdome.OrganizationSkill, 0)}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT o.skills_open_catalog, EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
			WHERE ou.organization_id = o.id AND ou.user_id = $2 AND ou.role = 'ADMIN')
		FROM thunderdome.organization o WHERE o.id = $1;`,
		organizationID, viewerID,
	).Scan(&c.OpenCatalog, &c.IsAdmin); err != nil {
		return nil, fmt.Errorf("organization skill settings query error: %w", err)
	}
	c.IsAdmin = c.IsAdmin || globalAdmin

	rows, err := d.DB.QueryContext(ctx,
		`SELECT s.id, s.name, s.category, s.status,
			CASE WHEN $3 AND s.status = 'pending' THEN COALESCE(u.name, '') ELSE '' END
		FROM thunderdome.organization_skill s
		LEFT JOIN thunderdome.users u ON u.id = s.suggested_by
		WHERE s.organization_id = $1
			AND ($3 OR s.status = 'active' OR (s.status = 'pending' AND s.suggested_by = $2))
			-- what only hidden profiles brought to the catalog is kept from admins too
			AND (NOT s.unlisted OR EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
				WHERE m.skill_id = s.id AND (m.user_id = $2 OR `+memberSkillShown+`)))
		ORDER BY lower(s.category), lower(s.name), s.id;`,
		organizationID, viewerID, c.IsAdmin,
	)
	if err != nil {
		return nil, fmt.Errorf("organization skill list query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		s := &thunderdome.OrganizationSkill{}
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Status, &s.SuggestedByName); err != nil {
			return nil, fmt.Errorf("organization skill list scan error: %w", err)
		}
		c.Skills = append(c.Skills, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization skill list rows error: %w", err)
	}

	return c, nil
}

// OrganizationSkillSettingsSave changes whether members' new skills need approval, those already waiting stay so
func (d *Service) OrganizationSkillSettingsSave(ctx context.Context, organizationID string, openCatalog bool) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization SET skills_open_catalog = $2, updated_date = NOW() WHERE id = $1;`,
		organizationID, openCatalog,
	); err != nil {
		return fmt.Errorf("organization skill settings save query error: %w", err)
	}

	return nil
}

// OrganizationSkillCreate adds a skill to the catalog. An admin's is in use at once, as is a member's while the
// catalog is open, otherwise it waits for approval. The skill's ID and status are filled in.
func (d *Service) OrganizationSkillCreate(ctx context.Context, organizationID string, userID string, globalAdmin bool, skill *thunderdome.OrganizationSkill) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// locks the organization so that skills added at once can't pass the limits
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var open, admin bool
		var total, pending int
		if err := tx.QueryRowContext(ctx,
			`SELECT o.skills_open_catalog,
				EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
					WHERE ou.organization_id = o.id AND ou.user_id = $2 AND ou.role = 'ADMIN'),
				(SELECT count(*) FROM thunderdome.organization_skill s WHERE s.organization_id = o.id),
				(SELECT count(*) FROM thunderdome.organization_skill s
					WHERE s.organization_id = o.id AND s.status = 'pending' AND s.suggested_by = $2)
			FROM thunderdome.organization o WHERE o.id = $1;`,
			organizationID, userID,
		).Scan(&open, &admin, &total, &pending); err != nil {
			return fmt.Errorf("organization skill count query error: %w", err)
		}
		admin = admin || globalAdmin

		skill.Status = thunderdome.OrganizationSkillActive
		if !admin && !open {
			skill.Status = thunderdome.OrganizationSkillPending
		}
		if total >= thunderdome.OrganizationSkillMaxPerOrganization ||
			(skill.Status == thunderdome.OrganizationSkillPending && pending >= thunderdome.OrganizationSkillMaxPendingPerMember) {
			return thunderdome.ErrOrganizationSkillLimit
		}

		var taken, takenID string
		var unlisted bool
		err := tx.QueryRowContext(ctx,
			`SELECT s.id, s.status, s.unlisted AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
				WHERE m.skill_id = s.id AND `+memberSkillShown+`)
			FROM thunderdome.organization_skill s
			WHERE s.organization_id = $1 AND lower(s.name) = lower($2) AND s.status <> 'pending';`,
			organizationID, skill.Name,
		).Scan(&takenID, &taken, &unlisted)
		switch {
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return fmt.Errorf("organization skill name query error: %w", err)
		case taken == thunderdome.OrganizationSkillActive && unlisted:
			// it is new to whoever adds it, so it is added for them as any other would be
			skill.ID = takenID
			if err := matchSkillCategory(ctx, tx, organizationID, &skill.Category); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_skill
				SET unlisted = FALSE, name = $2, category = $3, status = $4, suggested_by = $5, updated_at = NOW()
				WHERE id = $1;`,
				takenID, skill.Name, skill.Category, skill.Status, userID,
			); err != nil {
				return organizationSkillWriteError("organization skill list", err)
			}

			return nil
		case taken == thunderdome.OrganizationSkillRetired && !admin:
			return thunderdome.ErrOrganizationSkillRetired
		default:
			return thunderdome.ErrDuplicateOrganizationSkill
		}

		if err := matchSkillCategory(ctx, tx, organizationID, &skill.Category); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.organization_skill (organization_id, name, category, status, suggested_by)
			VALUES ($1, $2, $3, $4, $5) RETURNING id;`,
			organizationID, skill.Name, skill.Category, skill.Status, userID,
		).Scan(&skill.ID); err != nil {
			return organizationSkillWriteError("organization skill create", err)
		}

		return nil
	})
}

// matchSkillCategory gives a category the casing it already has, so one category can't be listed twice
func matchSkillCategory(ctx context.Context, tx *sql.Tx, organizationID string, category *string) error {
	err := tx.QueryRowContext(ctx,
		`SELECT category FROM thunderdome.organization_skill
		WHERE organization_id = $1 AND status <> 'pending' AND lower(category) = lower($2) LIMIT 1;`,
		organizationID, *category,
	).Scan(category)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("organization skill category query error: %w", err)
	}

	return nil
}

// OrganizationSkillUpdate renames a skill or moves it to another category
func (d *Service) OrganizationSkillUpdate(ctx context.Context, organizationID string, skillID string, name string, category string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		if err := matchSkillCategory(ctx, tx, organizationID, &category); err != nil {
			return err
		}

		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_skill SET name = $3, category = $4, updated_at = NOW()
			WHERE organization_id = $1 AND id = $2;`,
			organizationID, skillID, name, category,
		)

		return skillWritten(result, err)
	})
}

// OrganizationSkillCategoryRename renames a category on every skill in it, naming an existing one joins the two
func (d *Service) OrganizationSkillCategoryRename(ctx context.Context, organizationID string, from string, to string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		// a change of casing alone is a rename, not a match with itself
		if !strings.EqualFold(from, to) {
			if err := matchSkillCategory(ctx, tx, organizationID, &to); err != nil {
				return err
			}
		}

		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_skill SET category = $3, updated_at = NOW()
			WHERE organization_id = $1 AND lower(category) = lower($2);`,
			organizationID, from, to,
		)

		return skillWritten(result, err)
	})
}

// OrganizationSkillStatusSet moves a skill from one status to another, one in another status is not found
func (d *Service) OrganizationSkillStatusSet(ctx context.Context, organizationID string, skillID string, from string, to string) error {
	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_skill SET status = $4, updated_at = NOW()
		WHERE organization_id = $1 AND id = $2 AND status = $3;`,
		organizationID, skillID, from, to,
	)

	return skillWritten(result, err)
}

// OrganizationSkillMerge folds a skill into one in use, which takes its place
func (d *Service) OrganizationSkillMerge(ctx context.Context, organizationID string, skillID string, intoID string) error {
	if skillID == intoID {
		return thunderdome.ErrOrganizationSkillInvalid
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		var usable bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_skill
			WHERE organization_id = $1 AND id = $2 AND status = 'active');`,
			organizationID, intoID,
		).Scan(&usable); err != nil {
			return fmt.Errorf("organization skill merge query error: %w", err)
		}
		if !usable {
			return thunderdome.ErrOrganizationSkillInvalid
		}

		// someone with both keeps one, with the higher level, mentoring from either, and having it over learning it
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_member_skill AS kept
				(organization_id, user_id, skill_id, learning, level, mentor)
			SELECT organization_id, user_id, $3, learning, level, mentor FROM thunderdome.organization_member_skill
			WHERE organization_id = $1 AND skill_id = $2
			ON CONFLICT (organization_id, user_id, skill_id) DO UPDATE SET
				learning = kept.learning AND EXCLUDED.learning,
				level = GREATEST(kept.level, EXCLUDED.level),
				mentor = kept.mentor OR EXCLUDED.mentor;`,
			organizationID, skillID, intoID,
		); err != nil {
			return fmt.Errorf("organization skill merge move query error: %w", err)
		}

		// work items that need the one going away need the one taking its place
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_skill (item_id, skill_id)
			SELECT k.item_id, $3::uuid FROM thunderdome.project_item_skill k
			JOIN thunderdome.organization_skill s ON s.id = k.skill_id AND s.organization_id = $1
			WHERE k.skill_id = $2
			ON CONFLICT DO NOTHING;`,
			organizationID, skillID, intoID,
		); err != nil {
			return fmt.Errorf("organization skill merge items query error: %w", err)
		}

		// competencies and growth plans follow too, a competency with both expecting the higher level
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.competency_skill AS kept (competency_id, skill_id, level)
			SELECT k.competency_id, $3::uuid, k.level FROM thunderdome.competency_skill k
			JOIN thunderdome.organization_skill s ON s.id = k.skill_id AND s.organization_id = $1
			WHERE k.skill_id = $2
			ON CONFLICT (competency_id, skill_id) DO UPDATE SET level = GREATEST(kept.level, EXCLUDED.level);`,
			organizationID, skillID, intoID,
		); err != nil {
			return fmt.Errorf("organization skill merge competencies query error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.growth_action SET skill_id = $3 WHERE organization_id = $1 AND skill_id = $2;`,
			organizationID, skillID, intoID,
		); err != nil {
			return fmt.Errorf("organization skill merge growth query error: %w", err)
		}

		// records related to the one going away relate to the one taking its place
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_member_credential_skill (member_credential_id, skill_id)
			SELECT cs.member_credential_id, $3::uuid FROM thunderdome.organization_member_credential_skill cs
			JOIN thunderdome.organization_skill s ON s.id = cs.skill_id AND s.organization_id = $1
			WHERE cs.skill_id = $2
			ON CONFLICT DO NOTHING;`,
			organizationID, skillID, intoID,
		); err != nil {
			return fmt.Errorf("organization skill merge records query error: %w", err)
		}

		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.organization_skill WHERE organization_id = $1 AND id = $2;`,
			organizationID, skillID,
		)

		return skillWritten(result, err)
	})
}

// OrganizationSkillReject removes a pending skill and tells whoever suggested it
func (d *Service) OrganizationSkillReject(ctx context.Context, organizationID string, actorID string, skillID string) error {
	var rejected int
	if err := d.DB.QueryRowContext(ctx,
		`WITH rejected AS (
			DELETE FROM thunderdome.organization_skill
			WHERE organization_id = $1 AND id = $2 AND status = 'pending'
			RETURNING id, organization_id, name, suggested_by
		), told AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data)
			SELECT r.suggested_by, $4::text, o.id, r.id, jsonb_build_object('name', o.name, 'skill', r.name)
			FROM rejected r JOIN thunderdome.organization o ON o.id = r.organization_id
			WHERE r.suggested_by IS NOT NULL AND r.suggested_by IS DISTINCT FROM NULLIF($3::text, '')::uuid
			ON CONFLICT (user_id, type, reference_id, target_id) DO NOTHING
		)
		SELECT count(*) FROM rejected;`,
		organizationID, skillID, actorID, thunderdome.NotificationTypeOrgSkillRejected,
	).Scan(&rejected); err != nil {
		return fmt.Errorf("organization skill reject query error: %w", err)
	}
	if rejected == 0 {
		return thunderdome.ErrOrganizationSkillNotFound
	}

	return nil
}

// OrganizationSkillStarterAdd adds the starter catalog, leaving out names already there
func (d *Service) OrganizationSkillStarterAdd(ctx context.Context, organizationID string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}
		for _, skill := range thunderdome.StarterOrganizationSkills {
			category := skill.Category
			if err := matchSkillCategory(ctx, tx, organizationID, &category); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.organization_skill (organization_id, name, category)
				SELECT $1::uuid, $2::varchar, $3::varchar
				WHERE (SELECT count(*) FROM thunderdome.organization_skill WHERE organization_id = $1::uuid) < $4
				ON CONFLICT DO NOTHING;`,
				organizationID, skill.Name, category, thunderdome.OrganizationSkillMaxPerOrganization,
			); err != nil {
				return fmt.Errorf("organization skill starter query error: %w", err)
			}
			// one only a hidden profile had is in the catalog now that an admin adds it
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_skill SET unlisted = FALSE, updated_at = NOW()
				WHERE organization_id = $1 AND lower(name) = lower($2) AND unlisted;`,
				organizationID, skill.Name,
			); err != nil {
				return fmt.Errorf("organization skill starter list query error: %w", err)
			}
		}

		return nil
	})
}

// skillWritten reports a statement that changed nothing as a skill that isn't there
func skillWritten(result sql.Result, err error) error {
	if err != nil {
		return organizationSkillWriteError("organization skill write", err)
	}
	written, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("organization skill write result error: %w", err)
	}
	if written == 0 {
		return thunderdome.ErrOrganizationSkillNotFound
	}

	return nil
}

func organizationSkillWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrDuplicateOrganizationSkill
	}

	return fmt.Errorf("%s query error: %w", action, err)
}
