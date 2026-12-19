package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// offeredSkill is whether the skill `s` can be newly given to an item
const offeredSkill = `s.status = 'active' AND NOT s.unlisted`

// skillOrganization is the organization whose skills the project's items can need, empty when it has none or the
// organization has profiles off
func skillOrganization(ctx context.Context, q querier, projectID string) (string, error) {
	c, err := projectChain(ctx, q, projectID)
	if err != nil || c.organizationID == "" {
		return "", err
	}
	var on bool
	if err := q.QueryRowContext(ctx,
		`SELECT profiles_enabled FROM thunderdome.organization WHERE id = $1`, c.organizationID,
	).Scan(&on); err != nil {
		return "", fmt.Errorf("get item skill organization error: %w", err)
	}
	if !on {
		return "", nil
	}

	return c.organizationID, nil
}

// itemSkills reads skills as `s`, by name
func itemSkills(ctx context.Context, q querier, from string, args ...any) ([]*thunderdome.ItemSkill, error) {
	skills := make([]*thunderdome.ItemSkill, 0)
	rows, err := q.QueryContext(ctx,
		`SELECT s.id, s.name, s.category, s.status = 'retired' FROM `+from+` ORDER BY lower(s.name), s.id`, args...,
	)
	if err != nil {
		return nil, fmt.Errorf("list item skills error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		s := &thunderdome.ItemSkill{}
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Retired); err != nil {
			return nil, fmt.Errorf("scan item skill error: %w", err)
		}
		skills = append(skills, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item skills error: %w", err)
	}

	return skills, nil
}

// storedItemSkills are the skills an item needs from the organization
func storedItemSkills(ctx context.Context, q querier, organizationID string, itemID string,
) ([]*thunderdome.ItemSkill, error) {
	return itemSkills(ctx, q,
		`thunderdome.project_item_skill k
		JOIN thunderdome.organization_skill s ON s.id = k.skill_id
		WHERE s.organization_id = $1 AND k.item_id = $2`,
		organizationID, itemID,
	)
}

// addItemSkills fills in the skills the item needs, none while they are hidden for its project
func (s *Service) addItemSkills(ctx context.Context, item *thunderdome.Item) error {
	organizationID, err := skillOrganization(ctx, s.DB, item.ProjectID)
	if err != nil {
		return err
	}
	if organizationID == "" {
		item.Skills = make([]*thunderdome.ItemSkill, 0)
		return nil
	}
	item.Skills, err = storedItemSkills(ctx, s.DB, organizationID, item.ID)

	return err
}

// GetProjectItemSkillCatalog gets the skills the project's items can be given: those listed and in use
func (s *Service) GetProjectItemSkillCatalog(ctx context.Context, projectID string,
) (*thunderdome.ItemSkillCatalog, error) {
	catalog := &thunderdome.ItemSkillCatalog{Skills: make([]*thunderdome.ItemSkill, 0)}
	organizationID, err := skillOrganization(ctx, s.DB, projectID)
	if err != nil || organizationID == "" {
		return catalog, err
	}
	catalog.Enabled = true
	catalog.Skills, err = itemSkills(ctx, s.DB,
		`thunderdome.organization_skill s WHERE s.organization_id = $1 AND `+offeredSkill,
		organizationID,
	)

	return catalog, err
}

// setItemSkills replaces the skills an item needs. Those it has may stay whatever became of them, new ones have to be
// listed and in use. While skills are hidden for the project, what is stored is left alone.
func setItemSkills(ctx context.Context, tx *sql.Tx, projectID string, itemID string, asked *[]string) error {
	if asked == nil {
		return nil
	}
	skillIDs := *asked
	organizationID, err := skillOrganization(ctx, tx, projectID)
	if err != nil {
		return err
	}
	if organizationID == "" {
		if len(skillIDs) > 0 {
			return thunderdome.ErrItemSkillInvalid
		}
		return nil
	}
	if skillIDs == nil {
		skillIDs = []string{}
	}

	var refused int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM unnest($3::text[]::uuid[]) AS asked(id)
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.project_item_skill k WHERE k.item_id = $2 AND k.skill_id = asked.id)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_skill s
				WHERE s.id = asked.id AND s.organization_id = $1 AND `+offeredSkill+`)`,
		organizationID, itemID, skillIDs,
	).Scan(&refused); err != nil {
		return fmt.Errorf("check item skills error: %w", err)
	}
	if refused > 0 {
		return thunderdome.ErrItemSkillInvalid
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_skill WHERE item_id = $1 AND NOT skill_id = ANY($2::text[]::uuid[])`,
		itemID, skillIDs,
	); err != nil {
		return fmt.Errorf("remove item skills error: %w", err)
	}
	// an item can hold another organization's skill only if its project changed hands, which drops it here
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_skill (item_id, skill_id)
		SELECT $1, s.id FROM thunderdome.organization_skill s
		WHERE s.organization_id = $2 AND s.id = ANY($3::text[]::uuid[])
		ON CONFLICT DO NOTHING`,
		itemID, organizationID, skillIDs,
	); err != nil {
		return fmt.Errorf("add item skills error: %w", err)
	}

	return nil
}

// dropForeignSkills takes off the items any skill that isn't of the project's organization, all of them when it has none
func dropForeignSkills(ctx context.Context, tx *sql.Tx, organizationID string, itemIDs []string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_skill k USING thunderdome.organization_skill s
		WHERE s.id = k.skill_id AND k.item_id = ANY($1::text[]::uuid[])
			AND s.organization_id IS DISTINCT FROM NULLIF($2, '')::uuid`,
		itemIDs, organizationID,
	); err != nil {
		return fmt.Errorf("drop moved item skills error: %w", err)
	}

	return nil
}

// forgetSkillHistory removes the skills from the items' history, which would name another organization's catalog
func forgetSkillHistory(ctx context.Context, tx *sql.Tx, itemIDs []string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_history WHERE field = 'skills' AND item_id = ANY($1::text[]::uuid[])`,
		itemIDs,
	); err != nil {
		return fmt.Errorf("forget item skill history error: %w", err)
	}

	return nil
}

// copyItemSkills gives an item the skills of another of the project that can still be added
func copyItemSkills(ctx context.Context, tx *sql.Tx, projectID string, sourceID string, itemID string) error {
	organizationID, err := skillOrganization(ctx, tx, projectID)
	if err != nil || organizationID == "" {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_skill (item_id, skill_id)
		SELECT $2, k.skill_id FROM thunderdome.project_item_skill k
		JOIN thunderdome.organization_skill s ON s.id = k.skill_id AND s.organization_id = $3 AND `+offeredSkill+`
		WHERE k.item_id = $1`,
		sourceID, itemID, organizationID,
	); err != nil {
		return fmt.Errorf("copy item skills error: %w", err)
	}

	return nil
}

// assignableUserIDs are those whose skills count towards the project's work
func assignableUserIDs(ctx context.Context, q querier, projectID string) ([]string, error) {
	users, err := assignableUsers(ctx, q, projectID, nil)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(users))
	for i, user := range users {
		ids[i] = user.ID
	}

	return ids, nil
}

// GetItemSkillHolders gets what the people who can be, or are, assigned to an item share about the skills it needs.
// Only members of the organization see profiles, so anyone else gets none.
func (s *Service) GetItemSkillHolders(ctx context.Context, projectID string, itemID string, viewerID string,
	globalAdmin bool,
) ([]*thunderdome.ItemSkillHolder, error) {
	holders := make([]*thunderdome.ItemSkillHolder, 0)

	var id string
	err := s.DB.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`, projectID, itemID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item for skill holders error: %w", err)
	}
	organizationID, err := skillOrganization(ctx, s.DB, projectID)
	if err != nil || organizationID == "" {
		return holders, err
	}

	userIDs, err := assignableUserIDs(ctx, s.DB, projectID)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT m.user_id, m.skill_id, m.learning, m.level
		FROM thunderdome.project_item_skill k
		JOIN thunderdome.organization_member_skill m ON m.organization_id = $1 AND m.skill_id = k.skill_id
		JOIN thunderdome.active_organization_user ou ON ou.organization_id = m.organization_id AND ou.user_id = m.user_id
		JOIN thunderdome.users u ON u.id = m.user_id AND u.type <> 'GUEST'
		WHERE k.item_id = $2 AND `+db.MemberSkillShown+`
			AND (m.user_id = ANY($3::text[]::uuid[]) OR EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a
				WHERE a.item_id = k.item_id AND a.user_id = m.user_id))
			AND ($5 OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user v
				WHERE v.organization_id = $1 AND v.user_id = $4))
		ORDER BY m.user_id, m.skill_id`,
		organizationID, itemID, userIDs, viewerID, globalAdmin,
	)
	if err != nil {
		return nil, fmt.Errorf("list item skill holders error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		h := &thunderdome.ItemSkillHolder{}
		var level int
		if err := rows.Scan(&h.UserID, &h.SkillID, &h.Learning, &level); err != nil {
			return nil, fmt.Errorf("scan item skill holder error: %w", err)
		}
		h.Level = thunderdome.MemberSkillLevels[level]
		holders = append(holders, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item skill holders error: %w", err)
	}

	return holders, nil
}
