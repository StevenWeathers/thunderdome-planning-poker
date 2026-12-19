package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// memberSkillShown is whether the holder m of a skill shows their skills
const memberSkillShown = `NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_profile hp
	WHERE hp.organization_id = m.organization_id AND hp.user_id = m.user_id AND NOT hp.show_skills)`

// memberSkills gets the skills on a member's profile, those waiting for approval only when asked for
func (d *Service) memberSkills(ctx context.Context, organizationID string, userID string, withPending bool) ([]*thunderdome.MemberSkill, error) {
	skills := make([]*thunderdome.MemberSkill, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT s.id, s.name, s.category, m.learning, m.level, m.mentor, s.status
		FROM thunderdome.organization_member_skill m
		JOIN thunderdome.organization_skill s ON s.id = m.skill_id
		WHERE m.organization_id = $1 AND m.user_id = $2 AND ($3 OR s.status <> 'pending')
		ORDER BY m.learning, m.level DESC, lower(s.name), s.id;`,
		organizationID, userID, withPending,
	)
	if err != nil {
		return nil, fmt.Errorf("member skill list query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		s := &thunderdome.MemberSkill{}
		var level int
		var status string
		if err := rows.Scan(&s.SkillID, &s.Name, &s.Category, &s.Learning, &level, &s.Mentor, &status); err != nil {
			return nil, fmt.Errorf("member skill list scan error: %w", err)
		}
		s.Level = thunderdome.MemberSkillLevels[level]
		s.Pending = status == thunderdome.OrganizationSkillPending
		s.Retired = status == thunderdome.OrganizationSkillRetired
		skills = append(skills, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("member skill list rows error: %w", err)
	}

	return skills, nil
}

// memberSkillContext is what decides how a member may add skills
type memberSkillContext struct {
	open, admin, shown bool
}

// lockMemberSkills locks the organization and gets how a member stands in it, someone not a member is not found
func lockMemberSkills(ctx context.Context, tx *sql.Tx, organizationID string, userID string) (memberSkillContext, error) {
	var c memberSkillContext
	if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
		return c, err
	}
	err := tx.QueryRowContext(ctx,
		`SELECT o.skills_open_catalog, ou.role = 'ADMIN', COALESCE(p.show_skills, TRUE)
		FROM thunderdome.active_organization_user ou
		JOIN thunderdome.organization o ON o.id = ou.organization_id
		LEFT JOIN thunderdome.organization_member_profile p
			ON p.organization_id = ou.organization_id AND p.user_id = ou.user_id
		WHERE ou.organization_id = $1 AND ou.user_id = $2;`,
		organizationID, userID,
	).Scan(&c.open, &c.admin, &c.shown)
	if errors.Is(err, sql.ErrNoRows) {
		return c, thunderdome.ErrOrganizationMemberNotFound
	} else if err != nil {
		return c, fmt.Errorf("member skill context query error: %w", err)
	}

	return c, nil
}

// resolveMemberSkill finds the skill a member names, adding it to the catalog when it isn't there. Retired skills
// take no new use, unless the member already has it.
func resolveMemberSkill(ctx context.Context, tx *sql.Tx, organizationID string, userID string, c memberSkillContext, name string) (string, error) {
	var id, status string
	// the one in use comes before the member's own suggestion of the same name
	err := tx.QueryRowContext(ctx,
		`SELECT id, status FROM thunderdome.organization_skill
		WHERE organization_id = $1 AND lower(name) = lower($2) AND (status <> 'pending' OR suggested_by = $3)
		ORDER BY status = 'pending' LIMIT 1;`,
		organizationID, name, userID,
	).Scan(&id, &status)
	switch {
	case err == nil:
		if status == thunderdome.OrganizationSkillRetired {
			var held bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_member_skill
				WHERE organization_id = $1 AND user_id = $2 AND skill_id = $3);`,
				organizationID, userID, id,
			).Scan(&held); err != nil {
				return "", fmt.Errorf("member skill held query error: %w", err)
			}
			if !held {
				return "", thunderdome.ErrOrganizationSkillRetired
			}
		}
		// a name another's hidden profile added needs the approval it would have if it were new
		if status == thunderdome.OrganizationSkillActive && c.shown && !c.open && !c.admin {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.organization_skill s SET status = 'pending', unlisted = FALSE, suggested_by = $2
				WHERE s.id = $1 AND s.unlisted AND s.suggested_by IS NOT NULL
					AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
						WHERE m.skill_id = s.id AND `+memberSkillShown+`);`,
				id, userID,
			); err != nil {
				return "", organizationSkillWriteError("member skill approval", err)
			}
		}
		return id, nil
	case !errors.Is(err, sql.ErrNoRows):
		return "", fmt.Errorf("member skill name query error: %w", err)
	}

	var total, pending int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*), count(*) FILTER (WHERE status = 'pending' AND suggested_by = $2)
		FROM thunderdome.organization_skill WHERE organization_id = $1;`,
		organizationID, userID,
	).Scan(&total, &pending); err != nil {
		return "", fmt.Errorf("member skill count query error: %w", err)
	}
	status = thunderdome.OrganizationSkillActive
	// a hidden one stays unlisted and is put up for approval only if the member comes to show it
	if c.shown && !c.open && !c.admin {
		status = thunderdome.OrganizationSkillPending
	}
	if total >= thunderdome.OrganizationSkillMaxPerOrganization ||
		(status == thunderdome.OrganizationSkillPending && pending >= thunderdome.OrganizationSkillMaxPendingPerMember) {
		return "", thunderdome.ErrOrganizationSkillLimit
	}

	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.organization_skill (organization_id, name, status, suggested_by, unlisted)
		VALUES ($1, $2, $3, $4, $5) RETURNING id;`,
		organizationID, name, status, userID, !c.shown,
	).Scan(&id); err != nil {
		return "", organizationSkillWriteError("member skill catalog add", err)
	}

	return id, nil
}

// writeMemberSkill adds a skill to a profile or changes it, within the limit
func writeMemberSkill(ctx context.Context, tx *sql.Tx, organizationID string, userID string, skillID string, learning bool, level int, mentor bool) error {
	var count int
	var held bool
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*), COALESCE(bool_or(skill_id = $3), FALSE) FROM thunderdome.organization_member_skill
		WHERE organization_id = $1 AND user_id = $2;`,
		organizationID, userID, skillID,
	).Scan(&count, &held); err != nil {
		return fmt.Errorf("member skill count query error: %w", err)
	}
	if !held && count >= thunderdome.MemberSkillMaxPerMember {
		return thunderdome.ErrMemberSkillLimit
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_member_skill
			(organization_id, user_id, skill_id, learning, level, mentor)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (organization_id, user_id, skill_id) DO UPDATE SET
			learning = EXCLUDED.learning, level = EXCLUDED.level, mentor = EXCLUDED.mentor;`,
		organizationID, userID, skillID, learning, level, mentor,
	); err != nil {
		return fmt.Errorf("member skill write query error: %w", err)
	}

	return nil
}

// touchMemberProfile marks a member's profile as updated
func touchMemberProfile(ctx context.Context, tx *sql.Tx, organizationID string, userID string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (organization_id, user_id) DO UPDATE SET updated_at = NOW(), reminded_at = NULL;`,
		organizationID, userID,
	); err != nil {
		return fmt.Errorf("member profile touch query error: %w", err)
	}

	return nil
}

// publishMemberSkills runs when a member shows their skills. Where the catalog needs approval, what only their hidden
// profile brought to it is put up for approval, so that hiding can't be used to get around it.
func publishMemberSkills(ctx context.Context, tx *sql.Tx, organizationID string, userID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.organization_skill s SET status = 'pending', unlisted = FALSE, suggested_by = $2
		FROM thunderdome.organization o, thunderdome.active_organization_user ou
		WHERE o.id = s.organization_id AND ou.organization_id = o.id AND ou.user_id = $2
			AND s.organization_id = $1 AND NOT o.skills_open_catalog AND ou.role <> 'ADMIN'
			AND s.unlisted AND s.status = 'active' AND s.suggested_by = $2
			AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
				WHERE m.skill_id = s.id AND m.user_id <> $2 AND `+memberSkillShown+`);`,
		organizationID, userID,
	); err != nil {
		return fmt.Errorf("member skill publish query error: %w", err)
	}

	return nil
}

// MemberSkillSet adds a skill to a member's profile by name, or changes the one they have by that name
func (d *Service) MemberSkillSet(ctx context.Context, organizationID string, userID string, update thunderdome.MemberSkillUpdate) error {
	level, ok := update.LevelNumber()
	if !ok {
		return thunderdome.ErrOrganizationSkillInvalid
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		c, err := lockMemberSkills(ctx, tx, organizationID, userID)
		if err != nil {
			return err
		}
		skillID, err := resolveMemberSkill(ctx, tx, organizationID, userID, c, update.Name)
		if err != nil {
			return err
		}
		if err := writeMemberSkill(ctx, tx, organizationID, userID, skillID, update.Learning, level, update.Mentor); err != nil {
			return err
		}

		return touchMemberProfile(ctx, tx, organizationID, userID)
	})
}

// MemberSkillRemove takes a skill off a profile. Members take off their own, admins anyone's that they can see, and
// the person is told.
func (d *Service) MemberSkillRemove(ctx context.Context, organizationID string, actorID string, userID string, skillID string, globalAdmin bool) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		self := actorID == userID
		if !self && !globalAdmin {
			var admin bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM thunderdome.active_organization_user
				WHERE organization_id = $1 AND user_id = $2 AND role = 'ADMIN');`,
				organizationID, actorID,
			).Scan(&admin); err != nil {
				return fmt.Errorf("member skill admin query error: %w", err)
			}
			if !admin {
				return thunderdome.ErrOrganizationMemberNotFound
			}
		}

		result, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.organization_member_skill m
			WHERE m.organization_id = $1 AND m.user_id = $2 AND m.skill_id = $3 AND ($4 OR `+memberSkillShown+`);`,
			organizationID, userID, skillID, self,
		)
		if err := skillWritten(result, err); err != nil {
			return err
		}
		if self {
			return touchMemberProfile(ctx, tx, organizationID, userID)
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
			SELECT $2::uuid, $3::text, o.id, jsonb_build_object('name', o.name, 'userId', $2::text)
			FROM thunderdome.organization o WHERE o.id = $1
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL;`,
			organizationID, userID, thunderdome.NotificationTypeOrgProfileRemoved,
		); err != nil {
			return fmt.Errorf("member skill removal notice query error: %w", err)
		}

		return nil
	})
}

// copyAccountSkills adds the account's skills to a member's profile. Account skills that are hidden hide the whole
// section, so that copying can't show them.
func copyAccountSkills(ctx context.Context, tx *sql.Tx, organizationID string, userID string) error {
	c, err := lockMemberSkills(ctx, tx, organizationID, userID)
	if err != nil {
		return err
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT s.name, a.show_skills,
			EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
				WHERE m.organization_id = $1 AND m.user_id = a.user_id)
		FROM thunderdome.user_directory_profile a, unnest(a.skills) AS s(name)
		WHERE a.user_id = $2 AND s.name <> '';`,
		organizationID, userID,
	)
	if err != nil {
		return fmt.Errorf("member skill copy query error: %w", err)
	}
	defer rows.Close()
	var names []string
	var accountShows, hadSkills bool
	for rows.Next() {
		var name string
		if err := rows.Scan(&name, &accountShows, &hadSkills); err != nil {
			return fmt.Errorf("member skill copy scan error: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("member skill copy rows error: %w", err)
	}
	if len(names) == 0 {
		return nil
	}

	show := accountShows && (!hadSkills || c.shown)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, show_skills, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (organization_id, user_id) DO UPDATE SET
			show_skills = EXCLUDED.show_skills, updated_at = NOW(), reminded_at = NULL;`,
		organizationID, userID, show,
	); err != nil {
		return fmt.Errorf("member skill copy profile query error: %w", err)
	}
	c.shown = show

	for _, name := range names {
		skillID, err := resolveMemberSkill(ctx, tx, organizationID, userID, c, name)
		if errors.Is(err, thunderdome.ErrOrganizationSkillRetired) || errors.Is(err, thunderdome.ErrOrganizationSkillLimit) {
			continue
		} else if err != nil {
			return err
		}
		// what is already on the profile keeps its level
		_, err = tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id)
			SELECT $1::uuid, $2::uuid, $3::uuid
			WHERE (SELECT count(*) FROM thunderdome.organization_member_skill
				WHERE organization_id = $1::uuid AND user_id = $2::uuid) < $4
			ON CONFLICT DO NOTHING;`,
			organizationID, userID, skillID, thunderdome.MemberSkillMaxPerMember,
		)
		if err != nil {
			return fmt.Errorf("member skill copy add query error: %w", err)
		}
	}

	return nil
}

// OrganizationSkillGet gets a skill that has its own page: one in the catalog that isn't waiting for approval
func (d *Service) OrganizationSkillGet(ctx context.Context, organizationID string, skillID string) (*thunderdome.OrganizationSkill, error) {
	s := &thunderdome.OrganizationSkill{}
	err := d.DB.QueryRowContext(ctx,
		`SELECT s.id, s.name, s.category, s.status FROM thunderdome.organization_skill s
		WHERE s.organization_id = $1 AND s.id = $2 AND s.status <> 'pending'
			AND (NOT s.unlisted OR EXISTS (SELECT 1 FROM thunderdome.organization_member_skill m
				WHERE m.skill_id = s.id AND `+memberSkillShown+`));`,
		organizationID, skillID,
	).Scan(&s.ID, &s.Name, &s.Category, &s.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOrganizationSkillNotFound
	} else if err != nil {
		return nil, fmt.Errorf("organization skill get query error: %w", err)
	}

	return s, nil
}

// OrganizationSkillPeople lists a page of those who show they have a skill, or want to learn it, and how many there
// are
func (d *Service) OrganizationSkillPeople(ctx context.Context, organizationID string, skillID string, learning bool, limit int, offset int) ([]*thunderdome.SkillPerson, int, error) {
	people := make([]*thunderdome.SkillPerson, 0)
	total := 0
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, u.avatar, COALESCE(u.picture, ''), COALESCE(u.email, ''), m.level, m.mentor, count(*) OVER ()
		FROM thunderdome.organization_member_skill m
		JOIN thunderdome.organization_skill s ON s.id = m.skill_id
		JOIN thunderdome.users u ON u.id = m.user_id AND u.type <> 'GUEST'
		WHERE m.organization_id = $1 AND m.skill_id = $2 AND m.learning = $3 AND s.status <> 'pending'
			AND `+memberSkillShown+`
		ORDER BY m.level DESC, m.mentor DESC, lower(u.name), u.id
		LIMIT $4 OFFSET $5;`,
		organizationID, skillID, learning, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("organization skill people query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		p := &thunderdome.SkillPerson{}
		var email string
		var level int
		if err := rows.Scan(&p.ID, &p.Name, &p.Avatar, &p.PictureURL, &email, &level, &p.Mentor, &total); err != nil {
			return nil, 0, fmt.Errorf("organization skill people scan error: %w", err)
		}
		p.GravatarHash = db.CreateGravatarHash(email)
		p.Level = thunderdome.MemberSkillLevels[level]
		people = append(people, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("organization skill people rows error: %w", err)
	}

	return people, total, nil
}
