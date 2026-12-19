package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationProfileSettings gets how the organization uses profiles, and whether the viewer should fill theirs in
func (d *Service) OrganizationProfileSettings(ctx context.Context, organizationID string, viewerID string) (*thunderdome.OrganizationProfileSettings, error) {
	settings := &thunderdome.OrganizationProfileSettings{}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT o.profiles_enabled, o.profile_review_months,
			o.profiles_enabled AND EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
				JOIN thunderdome.users u ON u.id = ou.user_id
				LEFT JOIN thunderdome.organization_member_profile p
					ON p.organization_id = ou.organization_id AND p.user_id = ou.user_id
				WHERE ou.organization_id = o.id AND ou.user_id = $2 AND u.type <> 'GUEST' AND p.updated_at IS NULL)
		FROM thunderdome.organization o WHERE o.id = $1;`,
		organizationID, viewerID,
	).Scan(&settings.Enabled, &settings.ReviewMonths, &settings.Prompt); err != nil {
		return nil, fmt.Errorf("organization profile settings query error: %w", err)
	}

	return settings, nil
}

// OrganizationProfileSettingsSave changes how profiles are used, what members wrote is kept either way
func (d *Service) OrganizationProfileSettingsSave(ctx context.Context, organizationID string, enabled bool, reviewMonths int) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization
		SET profiles_enabled = $2, profile_review_months = $3, updated_date = NOW() WHERE id = $1;`,
		organizationID, enabled, reviewMonths,
	); err != nil {
		return fmt.Errorf("organization profile settings save query error: %w", err)
	}

	return nil
}

// OrganizationProfileCompletion counts the members who filled their profile in
func (d *Service) OrganizationProfileCompletion(ctx context.Context, organizationID string) (*thunderdome.OrganizationProfileCompletion, error) {
	c := &thunderdome.OrganizationProfileCompletion{}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*), count(p.updated_at), count(*) FILTER (WHERE p.bio <> ''),
			count(*) FILTER (WHERE p.ask_me_about <> '')
		FROM thunderdome.active_organization_user ou
		JOIN thunderdome.users u ON u.id = ou.user_id AND u.type <> 'GUEST'
		LEFT JOIN thunderdome.organization_member_profile p
			ON p.organization_id = ou.organization_id AND p.user_id = ou.user_id
		WHERE ou.organization_id = $1;`,
		organizationID,
	).Scan(&c.Members, &c.FilledIn, &c.WithBio, &c.WithAskMeAbout); err != nil {
		return nil, fmt.Errorf("organization profile completion query error: %w", err)
	}

	return c, nil
}

// MemberProfileGet gets a member's profile as the viewer may see it, without their reporting lines. Only members of
// the organization who aren't guests, and global admins, may look.
func (d *Service) MemberProfileGet(ctx context.Context, organizationID string, userID string, viewerID string, globalAdmin bool) (*thunderdome.MemberProfile, error) {
	p := &thunderdome.MemberProfile{
		IsSelf: userID == viewerID,
		Roles:  make([]string, 0), Leads: make([]thunderdome.OrganizationTreeLead, 0),
		Reports: make([]thunderdome.MemberProfileReport, 0), AccountSkills: make([]string, 0),
	}
	var bio, askMeAbout, accountAskMeAbout string
	var showBio, showAskMeAbout, showSkills, showCredentials, viewerMember bool
	var accountSkills []byte
	var updatedAt sql.NullTime
	err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(p.bio, ''), COALESCE(p.ask_me_about, ''), COALESCE(to_char(p.start_date, 'YYYY-MM-DD'), ''),
			COALESCE(p.show_bio, TRUE), COALESCE(p.show_ask_me_about, TRUE), p.updated_at,
			COALESCE(a.ask_me_about, ''), COALESCE(p.show_skills, TRUE), COALESCE(to_jsonb(a.skills), '[]'::jsonb),
			EXISTS (SELECT 1 FROM thunderdome.active_organization_user v JOIN thunderdome.users vu ON vu.id = v.user_id
				WHERE v.organization_id = ou.organization_id AND v.user_id = $3 AND vu.type <> 'GUEST'),
			EXISTS (SELECT 1 FROM thunderdome.active_organization_user v
				WHERE v.organization_id = ou.organization_id AND v.user_id = $3 AND v.role = 'ADMIN'),
			COALESCE(p.show_credentials, TRUE)
		FROM thunderdome.organization_user ou
		LEFT JOIN thunderdome.organization_member_profile p
			ON p.organization_id = ou.organization_id AND p.user_id = ou.user_id
		LEFT JOIN thunderdome.user_directory_profile a ON a.user_id = ou.user_id
		WHERE ou.organization_id = $1 AND ou.user_id = $2;`,
		organizationID, userID, viewerID,
	).Scan(&bio, &askMeAbout, &p.StartDate, &showBio, &showAskMeAbout, &updatedAt, &accountAskMeAbout,
		&showSkills, &accountSkills, &viewerMember, &p.IsAdmin, &showCredentials)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !viewerMember && !globalAdmin) {
		return nil, thunderdome.ErrOrganizationMemberNotFound
	} else if err != nil {
		return nil, fmt.Errorf("member profile query error: %w", err)
	}
	p.IsAdmin = p.IsAdmin || globalAdmin

	entries, err := d.DirectoryList(ctx, thunderdome.DirectoryScope{OrganizationID: organizationID},
		thunderdome.DirectoryFilter{IDs: []string{userID}, ViewerID: viewerID, ViewerGlobalAdmin: globalAdmin})
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, thunderdome.ErrOrganizationMemberNotFound
	}
	p.DirectoryEntry = *entries[0]

	// hidden sections are hidden from leads and admins too
	if p.IsSelf || showBio {
		p.Bio = bio
	}
	if p.IsSelf {
		p.AskMeAbout = askMeAbout
		p.ShowBio, p.ShowAskMeAbout = showBio, showAskMeAbout
		p.AccountAskMeAbout = accountAskMeAbout
		p.ShowSkills = showSkills
		p.ShowCredentials = showCredentials
		if err := json.Unmarshal(accountSkills, &p.AccountSkills); err != nil {
			return nil, fmt.Errorf("member profile account skills error: %w", err)
		}
	}
	p.SkillEntries = make([]*thunderdome.MemberSkill, 0)
	if p.IsSelf || showSkills {
		p.SkillEntries, err = d.memberSkills(ctx, organizationID, userID, p.IsSelf || p.IsAdmin)
		if err != nil {
			return nil, err
		}
	}
	p.Credentials, err = d.memberCredentials(ctx, organizationID, userID, p.IsSelf || showCredentials, p.IsAdmin)
	if err != nil {
		return nil, err
	}
	if updatedAt.Valid {
		p.UpdatedAt = &updatedAt.Time
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT r.name FROM thunderdome.organization_user_role ur
		JOIN thunderdome.organization_role r ON r.id = ur.role_id
		JOIN thunderdome.organization o ON o.id = ur.organization_id AND o.structure_enabled
		WHERE ur.organization_id = $1 AND ur.user_id = $2
		ORDER BY ur.is_primary DESC, r.position, lower(r.name);`,
		organizationID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("member profile roles query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("member profile roles scan error: %w", err)
		}
		p.Roles = append(p.Roles, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("member profile roles rows error: %w", err)
	}

	return p, nil
}

// MemberProfileSave replaces what a member writes about themselves
func (d *Service) MemberProfileSave(ctx context.Context, organizationID string, userID string, update thunderdome.MemberProfileUpdate) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_member_profile
				(organization_id, user_id, bio, ask_me_about, show_bio, show_ask_me_about, show_skills, show_credentials,
				updated_at)
			SELECT organization_id, user_id, $3, $4, $5, $6, COALESCE($7, TRUE), COALESCE($8, TRUE), NOW() FROM thunderdome.active_organization_user
			WHERE organization_id = $1 AND user_id = $2
			ON CONFLICT (organization_id, user_id) DO UPDATE SET
				bio = EXCLUDED.bio, ask_me_about = EXCLUDED.ask_me_about, show_bio = EXCLUDED.show_bio,
				show_ask_me_about = EXCLUDED.show_ask_me_about,
				show_skills = COALESCE($7, organization_member_profile.show_skills),
				show_credentials = COALESCE($8, organization_member_profile.show_credentials),
				updated_at = NOW(), reminded_at = NULL;`,
			organizationID, userID, update.Bio, update.AskMeAbout, update.ShowBio, update.ShowAskMeAbout, update.ShowSkills,
			update.ShowCredentials,
		)
		if err != nil {
			return fmt.Errorf("member profile save query error: %w", err)
		}
		written, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("member profile save result error: %w", err)
		}
		if written == 0 {
			return thunderdome.ErrOrganizationMemberNotFound
		}
		if update.ShowSkills != nil && *update.ShowSkills {
			return publishMemberSkills(ctx, tx, organizationID, userID)
		}

		return nil
	})
}

// MemberProfileCopyAccount fills a member's profile from their account, shown or hidden as there
func (d *Service) MemberProfileCopyAccount(ctx context.Context, organizationID string, userID string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := copyAccountSkills(ctx, tx, organizationID, userID); err != nil {
			return err
		}
		// an account with nothing to copy changes nothing, and nothing written here is replaced
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.organization_member_profile
				(organization_id, user_id, ask_me_about, show_ask_me_about, updated_at)
			SELECT ou.organization_id, ou.user_id, a.ask_me_about, a.show_ask_me_about, NOW()
			FROM thunderdome.active_organization_user ou
			JOIN thunderdome.user_directory_profile a ON a.user_id = ou.user_id AND a.ask_me_about <> ''
			WHERE ou.organization_id = $1 AND ou.user_id = $2
			ON CONFLICT (organization_id, user_id) DO UPDATE SET
				ask_me_about = EXCLUDED.ask_me_about, show_ask_me_about = EXCLUDED.show_ask_me_about,
				updated_at = NOW(), reminded_at = NULL
			WHERE organization_member_profile.ask_me_about = '';`,
			organizationID, userID,
		); err != nil {
			return fmt.Errorf("member profile copy query error: %w", err)
		}

		return nil
	})
}

// MemberProfileStartDateSet records when a member joined, an empty date clears it
func (d *Service) MemberProfileStartDateSet(ctx context.Context, organizationID string, userID string, date string) error {
	return d.memberProfileWrite(ctx, "start date",
		`INSERT INTO thunderdome.organization_member_profile (organization_id, user_id, start_date)
		SELECT organization_id, user_id, NULLIF($3, '')::date FROM thunderdome.organization_user
		WHERE organization_id = $1 AND user_id = $2
		ON CONFLICT (organization_id, user_id) DO UPDATE SET start_date = EXCLUDED.start_date;`,
		organizationID, userID, date,
	)
}

// memberProfileWrite runs a statement that writes a member's profile, which writes nothing for someone not a member
func (d *Service) memberProfileWrite(ctx context.Context, action string, query string, args ...any) error {
	result, err := d.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("member profile %s query error: %w", action, err)
	}
	written, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("member profile %s result error: %w", action, err)
	}
	if written == 0 {
		return thunderdome.ErrOrganizationMemberNotFound
	}

	return nil
}

// MemberProfileSectionRemove clears a section of a member's profile and tells them, when there was something in it
func (d *Service) MemberProfileSectionRemove(ctx context.Context, organizationID string, actorID string, userID string, section string) error {
	column := "bio"
	if section == thunderdome.MemberProfileSectionAskMeAbout {
		column = "ask_me_about"
	}

	// the column is one of the two above, never what was asked for
	if _, err := d.DB.ExecContext(ctx,
		`WITH removed AS (
			UPDATE thunderdome.organization_member_profile SET `+column+` = ''
			WHERE organization_id = $1 AND user_id = $2 AND `+column+` <> ''
			RETURNING organization_id, user_id
		)
		INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT r.user_id, $4::text, o.id, jsonb_build_object('name', o.name, 'userId', r.user_id)
		FROM removed r JOIN thunderdome.organization o ON o.id = r.organization_id
		WHERE r.user_id IS DISTINCT FROM NULLIF($3::text, '')::uuid
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL;`,
		organizationID, userID, actorID, thunderdome.NotificationTypeOrgProfileRemoved,
	); err != nil {
		return fmt.Errorf("member profile section remove query error: %w", err)
	}

	return nil
}

// MemberProfileNotifyReviews reminds members whose profile has gone unchanged for as long as their organization
// allows, once for each such stretch, and gives how many
func (d *Service) MemberProfileNotifyReviews(ctx context.Context) (int, error) {
	result, err := d.DB.ExecContext(ctx,
		`WITH due AS (
			UPDATE thunderdome.organization_member_profile p SET reminded_at = NOW()
			FROM thunderdome.organization o, thunderdome.users u
			WHERE o.id = p.organization_id AND u.id = p.user_id AND u.type <> 'GUEST'
				AND o.profiles_enabled AND o.profile_review_months > 0
				AND GREATEST(p.updated_at, p.reminded_at) < NOW() - make_interval(months => o.profile_review_months)
				AND p.updated_at IS NOT NULL
			RETURNING p.user_id, o.id AS organization_id, o.name
		)
		INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT user_id, $1::text, organization_id, jsonb_build_object('name', name, 'userId', user_id) FROM due
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL;`,
		thunderdome.NotificationTypeOrgProfileReview,
	)
	if err != nil {
		return 0, fmt.Errorf("member profile review notify query error: %w", err)
	}
	told, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("member profile review notify result error: %w", err)
	}

	return int(told), nil
}

// DirectoryProfileContext says where a user's account directory profile is still used
func (d *Service) DirectoryProfileContext(ctx context.Context, userID string) (*thunderdome.DirectoryProfileContext, error) {
	c := &thunderdome.DirectoryProfileContext{Organizations: make([]thunderdome.DirectoryTeam, 0)}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.active_team_user tu JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1 AND t.organization_id IS NULL AND t.department_id IS NULL);`,
		userID,
	).Scan(&c.HasOutsideOrgTeam); err != nil {
		return nil, fmt.Errorf("directory profile teams query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT o.id, o.name FROM thunderdome.active_organization_user ou
		JOIN thunderdome.organization o ON o.id = ou.organization_id
		WHERE ou.user_id = $1 AND o.profiles_enabled ORDER BY lower(o.name), o.id;`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("directory profile organizations query error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var o thunderdome.DirectoryTeam
		if err := rows.Scan(&o.ID, &o.Name); err != nil {
			return nil, fmt.Errorf("directory profile organizations scan error: %w", err)
		}
		c.Organizations = append(c.Organizations, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("directory profile organizations rows error: %w", err)
	}

	return c, nil
}
