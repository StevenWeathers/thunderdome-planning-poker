package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const customFieldColumns = `id, name, field_type, options, sort_order, created_at`

func scanCustomField(row interface{ Scan(dest ...any) error }) (*thunderdome.CustomField, error) {
	field := &thunderdome.CustomField{}
	var options []byte
	if err := row.Scan(&field.ID, &field.Name, &field.Type, &options, &field.SortOrder, &field.CreatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(options, &field.Options); err != nil {
		return nil, err
	}
	if field.Options == nil {
		field.Options = make([]string, 0)
	}

	return field, nil
}

// customFieldOwner is what defines custom fields: an organization, or a team that is not in one
type customFieldOwner struct {
	// column of the field table, and the table of the owner itself
	column, table string
	id            string
}

func organizationFields(id string) customFieldOwner {
	return customFieldOwner{column: "organization_id", table: "thunderdome.organization", id: id}
}

func teamFields(id string) customFieldOwner {
	return customFieldOwner{column: "team_id", table: "thunderdome.team", id: id}
}

func listCustomFields(ctx context.Context, q querier, owner customFieldOwner) ([]*thunderdome.CustomField, error) {
	fields := make([]*thunderdome.CustomField, 0)
	if owner.id == "" {
		return fields, nil
	}

	rows, err := q.QueryContext(ctx,
		`SELECT `+customFieldColumns+` FROM thunderdome.item_custom_field WHERE `+owner.column+` = $1
		ORDER BY sort_order, LOWER(name), id`, owner.id)
	if err != nil {
		return nil, fmt.Errorf("list custom fields error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		field, err := scanCustomField(rows)
		if err != nil {
			return nil, fmt.Errorf("scan custom field error: %w", err)
		}
		fields = append(fields, field)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list custom fields error: %w", err)
	}

	return fields, nil
}

// ListOrganizationCustomFields lists the custom fields an organization defines
func (s *Service) ListOrganizationCustomFields(ctx context.Context, organizationID string,
) ([]*thunderdome.CustomField, error) {
	return listCustomFields(ctx, s.DB, organizationFields(organizationID))
}

// ListTeamCustomFields lists the custom fields a team that is not in an organization defines
func (s *Service) ListTeamCustomFields(ctx context.Context, teamID string) ([]*thunderdome.CustomField, error) {
	return listCustomFields(ctx, s.DB, teamFields(teamID))
}

func customFieldWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrCustomFieldNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrCustomFieldExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// CreateOrganizationCustomField adds a custom field to an organization
func (s *Service) CreateOrganizationCustomField(ctx context.Context, organizationID string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	return s.createCustomField(ctx, organizationFields(organizationID), input)
}

// CreateTeamCustomField adds a custom field to a team that is not in an organization, whose projects have no
// fields otherwise. Teams of an organization use the organization's.
func (s *Service) CreateTeamCustomField(ctx context.Context, teamID string, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	return s.createCustomField(ctx, teamFields(teamID), input)
}

func (s *Service) createCustomField(ctx context.Context, owner customFieldOwner, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	options, err := json.Marshal(input.Options)
	if err != nil {
		return nil, fmt.Errorf("create custom field error: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin custom field error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// held while counting, so that two at once can't pass the limit
	var id string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM `+owner.table+` WHERE id = $1 FOR UPDATE`, owner.id,
	).Scan(&id); err != nil {
		return nil, customFieldWriteError("lock custom field owner", err)
	}
	if owner.column == "team_id" {
		// a team of an organization uses the organization's fields, so that there is one set to look at
		var inOrganization bool
		if err := tx.QueryRowContext(ctx,
			`SELECT t.organization_id IS NOT NULL OR t.department_id IS NOT NULL FROM thunderdome.team t WHERE t.id = $1`,
			owner.id,
		).Scan(&inOrganization); err != nil {
			return nil, customFieldWriteError("get team", err)
		}
		if inOrganization {
			return nil, thunderdome.ErrCustomFieldTeamInOrganization
		}
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.item_custom_field WHERE `+owner.column+` = $1`, owner.id,
	).Scan(&count); err != nil {
		return nil, fmt.Errorf("count custom fields error: %w", err)
	}
	if count >= thunderdome.CustomFieldsMaxPerOwner {
		return nil, thunderdome.ErrCustomFieldLimitReached
	}

	field, err := scanCustomField(tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.item_custom_field (`+owner.column+`, name, field_type, options, sort_order)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+customFieldColumns,
		owner.id, input.Name, input.Type, options, input.SortOrder))
	if err != nil {
		return nil, customFieldWriteError("create custom field", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit custom field error: %w", err)
	}

	return field, nil
}

// UpdateOrganizationCustomField changes the name, choices and place of an organization's custom field. Its type
// stays as it is.
func (s *Service) UpdateOrganizationCustomField(ctx context.Context, organizationID string, fieldID string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	return s.updateCustomField(ctx, organizationFields(organizationID), fieldID, input)
}

// UpdateTeamCustomField changes the name, choices and place of a team's custom field. Its type stays as it is.
func (s *Service) UpdateTeamCustomField(ctx context.Context, teamID string, fieldID string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	return s.updateCustomField(ctx, teamFields(teamID), fieldID, input)
}

func (s *Service) updateCustomField(ctx context.Context, owner customFieldOwner, fieldID string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	var kept thunderdome.CustomFieldType
	if err := s.DB.QueryRowContext(ctx,
		`SELECT field_type FROM thunderdome.item_custom_field WHERE `+owner.column+` = $1 AND id = $2`,
		owner.id, fieldID,
	).Scan(&kept); err != nil {
		return nil, customFieldWriteError("get custom field", err)
	}
	input.Type = kept
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	options, err := json.Marshal(input.Options)
	if err != nil {
		return nil, fmt.Errorf("update custom field error: %w", err)
	}

	field, err := scanCustomField(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.item_custom_field SET name = $3, options = $4, sort_order = $5, updated_at = NOW()
		WHERE `+owner.column+` = $1 AND id = $2 RETURNING `+customFieldColumns,
		owner.id, fieldID, input.Name, options, input.SortOrder))
	if err != nil {
		return nil, customFieldWriteError("update custom field", err)
	}

	return field, nil
}

// DeleteOrganizationCustomField removes a custom field. The values items hold for it are left unread.
func (s *Service) DeleteOrganizationCustomField(ctx context.Context, organizationID string, fieldID string) error {
	return s.deleteCustomField(ctx, organizationFields(organizationID), fieldID)
}

// DeleteTeamCustomField removes a team's custom field. The values items hold for it are left unread.
func (s *Service) DeleteTeamCustomField(ctx context.Context, teamID string, fieldID string) error {
	return s.deleteCustomField(ctx, teamFields(teamID), fieldID)
}

func (s *Service) deleteCustomField(ctx context.Context, owner customFieldOwner, fieldID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.item_custom_field WHERE `+owner.column+` = $1 AND id = $2`, owner.id, fieldID)
	if err != nil {
		return fmt.Errorf("delete custom field error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrCustomFieldNotFound
	}

	return nil
}

// GetProjectCustomFields lists the custom fields a project's items have: those of the organization it belongs to,
// or of its team when that is not in one. Where the instance requires a subscription, a project that has none has no fields, and the values its items hold
// are kept.
func (s *Service) GetProjectCustomFields(ctx context.Context, projectID string) ([]*thunderdome.CustomField, error) {
	return s.projectCustomFields(ctx, s.DB, projectID)
}

func (s *Service) projectCustomFields(ctx context.Context, q querier, projectID string,
) ([]*thunderdome.CustomField, error) {
	c, err := projectChain(ctx, q, projectID)
	if err != nil {
		return nil, err
	}

	if s.SubscriptionsEnabled {
		var subscribed bool
		if err := q.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = $1 AND `+project.Subscribed()+`)`,
			projectID,
		).Scan(&subscribed); err != nil {
			return nil, fmt.Errorf("get project subscription error: %w", err)
		}
		if !subscribed {
			return make([]*thunderdome.CustomField, 0), nil
		}
	}

	if c.organizationID != "" {
		return listCustomFields(ctx, q, organizationFields(c.organizationID))
	}

	return listCustomFields(ctx, q, teamFields(c.teamID))
}

// SetItemCustomFields changes the values of an item's custom fields, by field ID, and returns all it holds. A nil
// value clears a field, and fields left out are kept.
func (s *Service) SetItemCustomFields(ctx context.Context, projectID string, itemID string,
	values map[string]any,
) (map[string]any, error) {
	var result map[string]any
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		normal, err := s.normalizeCustomFields(ctx, tx, projectID, values)
		if err != nil {
			return err
		}

		result, err = writeCustomFields(ctx, tx, itemID, normal)

		return err
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// normalizeCustomFields checks values against the custom fields the project has, giving them as the fields hold them
func (s *Service) normalizeCustomFields(ctx context.Context, tx *sql.Tx, projectID string, values map[string]any,
) (map[string]any, error) {
	if len(values) == 0 {
		return nil, nil
	}
	fields, err := s.projectCustomFields(ctx, tx, projectID)
	if err != nil {
		return nil, err
	}

	normalized := make(map[string]any, len(values))
	for id, value := range values {
		var field *thunderdome.CustomField
		for _, candidate := range fields {
			if candidate.ID == id {
				field = candidate
			}
		}
		if field == nil {
			return nil, thunderdome.ErrCustomFieldValueInvalid
		}
		normal, err := field.NormalizeValue(value)
		if err != nil {
			return nil, err
		}
		normalized[id] = normal
	}

	return normalized, nil
}

// writeCustomFields puts normalized values over those an item holds, a nil one clearing its field, and returns all
// the item holds
func writeCustomFields(ctx context.Context, tx *sql.Tx, itemID string, values map[string]any,
) (map[string]any, error) {
	var stored []byte
	if err := tx.QueryRowContext(ctx,
		`SELECT custom_fields FROM thunderdome.project_item WHERE id = $1 FOR UPDATE`, itemID,
	).Scan(&stored); err != nil {
		return nil, fmt.Errorf("get item custom fields error: %w", err)
	}
	held := make(map[string]any)
	if err := json.Unmarshal(stored, &held); err != nil {
		return nil, fmt.Errorf("read item custom fields error: %w", err)
	}

	for id, normal := range values {
		if normal == nil {
			delete(held, id)
		} else {
			held[id] = normal
		}
	}

	out, err := json.Marshal(held)
	if err != nil {
		return nil, fmt.Errorf("write item custom fields error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET custom_fields = $2, updated_at = NOW() WHERE id = $1`, itemID, out,
	); err != nil {
		return nil, fmt.Errorf("set item custom fields error: %w", err)
	}

	return held, nil
}
