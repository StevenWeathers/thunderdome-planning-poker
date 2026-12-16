package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const customFieldColumns = `id, name, field_type, options, sort_order, created_at, COALESCE(project_id::text, ''),
	array_to_json(type_ids)`

func scanCustomField(row interface{ Scan(dest ...any) error }) (*thunderdome.CustomField, error) {
	field := &thunderdome.CustomField{}
	var options, typeIDs []byte
	if err := row.Scan(&field.ID, &field.Name, &field.Type, &options, &field.SortOrder, &field.CreatedAt,
		&field.ProjectID, &typeIDs); err != nil {
		return nil, err
	}
	if err := errors.Join(json.Unmarshal(options, &field.Options), json.Unmarshal(typeIDs, &field.TypeIDs)); err != nil {
		return nil, err
	}
	if field.Options == nil {
		field.Options = make([]string, 0)
	}
	if field.TypeIDs == nil {
		field.TypeIDs = make([]string, 0)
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

func projectFields(id string) customFieldOwner {
	return customFieldOwner{column: "project_id", table: "thunderdome.project", id: id}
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

// ListProjectCustomFields lists the custom fields a project defines for itself
func (s *Service) ListProjectCustomFields(ctx context.Context, projectID string) ([]*thunderdome.CustomField, error) {
	return listCustomFields(ctx, s.DB, projectFields(projectID))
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

// CreateProjectCustomField adds a custom field to a project, besides those of its organization or team
func (s *Service) CreateProjectCustomField(ctx context.Context, projectID string, input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	return s.createCustomField(ctx, projectFields(projectID), input)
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

	field, err := s.insertCustomField(ctx, tx, owner, input, options)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit custom field error: %w", err)
	}

	return field, nil
}

// insertCustomField adds a normalized field to its owner within a transaction, the options being the input's as JSON
func (s *Service) insertCustomField(ctx context.Context, tx *sql.Tx, owner customFieldOwner,
	input thunderdome.CustomFieldInput, options []byte,
) (*thunderdome.CustomField, error) {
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
	if err := s.checkFieldScope(ctx, tx, owner, input); err != nil {
		return nil, err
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
		`INSERT INTO thunderdome.item_custom_field (`+owner.column+`, name, field_type, options, sort_order, type_ids)
		VALUES ($1, $2, $3, $4, $5, $6::text[]::uuid[]) RETURNING `+customFieldColumns,
		owner.id, input.Name, input.Type, options, input.SortOrder, input.TypeIDs))
	if err != nil {
		return nil, customFieldWriteError("create custom field", err)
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

// UpdateProjectCustomField changes the name, choices, place and item types of a project's custom field. Its type stays
// as it is.
func (s *Service) UpdateProjectCustomField(ctx context.Context, projectID string, fieldID string,
	input thunderdome.CustomFieldInput,
) (*thunderdome.CustomField, error) {
	return s.updateCustomField(ctx, projectFields(projectID), fieldID, input)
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

	if err := s.checkFieldScope(ctx, s.DB, owner, input); err != nil {
		return nil, err
	}
	field, err := scanCustomField(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.item_custom_field SET name = $3, options = $4, sort_order = $5, type_ids = $6::text[]::uuid[],
			updated_at = NOW()
		WHERE `+owner.column+` = $1 AND id = $2 RETURNING `+customFieldColumns,
		owner.id, fieldID, input.Name, options, input.SortOrder, input.TypeIDs))
	if err != nil {
		return nil, customFieldWriteError("update custom field", err)
	}
	// the order of a choice, and what it holds, are what a score reads
	if err := s.rescoreFieldProjects(ctx, fieldID); err != nil {
		return nil, err
	}

	return field, nil
}

// DeleteOrganizationCustomField removes a custom field. The values items hold for it are left unread.
func (s *Service) DeleteOrganizationCustomField(ctx context.Context, organizationID string, fieldID string) error {
	return s.deleteCustomField(ctx, organizationFields(organizationID), fieldID)
}

// DeleteProjectCustomField removes a project's custom field. The values items hold for it are left unread.
func (s *Service) DeleteProjectCustomField(ctx context.Context, projectID string, fieldID string) error {
	return s.deleteCustomField(ctx, projectFields(projectID), fieldID)
}

// DeleteTeamCustomField removes a team's custom field. The values items hold for it are left unread.
func (s *Service) DeleteTeamCustomField(ctx context.Context, teamID string, fieldID string) error {
	return s.deleteCustomField(ctx, teamFields(teamID), fieldID)
}

func (s *Service) deleteCustomField(ctx context.Context, owner customFieldOwner, fieldID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.item_custom_field WHERE `+owner.column+` = $1 AND id = $2`, owner.id, fieldID)
	if scoringFieldInUse(err) {
		return thunderdome.ErrScoringFieldInUse
	}
	if err != nil {
		return fmt.Errorf("delete custom field error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrCustomFieldNotFound
	}

	return nil
}

// GetProjectCustomFields lists the custom fields a project's items have: those of the organization it belongs to, or
// of its team when that is not in one, and its own. Where the instance requires a subscription, a project that has
// none has no fields, and the values its items hold are kept.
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

	return scopeCustomFields(ctx, q, c)
}

// SetItemCustomFields changes the values of an item's custom fields, by field ID, and returns all it holds. A nil
// value clears a field, and fields left out are kept.
func (s *Service) SetItemCustomFields(ctx context.Context, projectID string, itemID string, userID string,
	values map[string]any,
) (map[string]any, error) {
	var result map[string]any
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		var typeID string
		if err := tx.QueryRowContext(ctx,
			`SELECT type_id::text FROM thunderdome.project_item WHERE id = $1`, itemID,
		).Scan(&typeID); err != nil {
			return fmt.Errorf("get item type error: %w", err)
		}
		normal, err := s.normalizeCustomFields(ctx, tx, projectID, typeID, values)
		if err != nil {
			return err
		}

		result, err = writeCustomFields(ctx, tx, itemID, userID, normal)

		return err
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// normalizeCustomFields checks values against the custom fields the project has, giving them as the fields hold them.
// With the type of the item they are for, a field that isn't one items of the type have is refused.
func (s *Service) normalizeCustomFields(ctx context.Context, tx *sql.Tx, projectID string, typeID string,
	values map[string]any,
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
		if field == nil || (typeID != "" && !field.AppliesTo(typeID)) {
			return nil, thunderdome.ErrCustomFieldValueInvalid
		}
		normal, err := field.NormalizeValue(value)
		if err != nil {
			return nil, err
		}
		if person, ok := normal.(string); ok && field.Type == thunderdome.CustomFieldPerson {
			users, err := assignableUsers(ctx, tx, projectID, []string{person})
			if err != nil {
				return nil, err
			}
			if len(users) == 0 {
				return nil, thunderdome.ErrCustomFieldValueInvalid
			}
		}
		normalized[id] = normal
	}

	return normalized, nil
}

// writeCustomFields puts normalized values over those an item holds, a nil one clearing its field, and returns all
// the item holds. What changed is recorded in the item's history.
func writeCustomFields(ctx context.Context, tx *sql.Tx, itemID string, userID string, values map[string]any,
) (map[string]any, error) {
	before, held, err := storeCustomFields(ctx, tx, itemID, values)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	if err := recordCustomFieldChanges(ctx, tx, itemID, userID, before, held, ids); err != nil {
		return nil, err
	}

	return held, nil
}

// storeCustomFields is writeCustomFields without the history, giving the values the item held before as well
func storeCustomFields(ctx context.Context, tx *sql.Tx, itemID string, values map[string]any,
) (map[string]any, map[string]any, error) {
	var stored []byte
	if err := tx.QueryRowContext(ctx,
		`SELECT custom_fields FROM thunderdome.project_item WHERE id = $1 FOR UPDATE`, itemID,
	).Scan(&stored); err != nil {
		return nil, nil, fmt.Errorf("get item custom fields error: %w", err)
	}
	held := make(map[string]any)
	if err := json.Unmarshal(stored, &held); err != nil {
		return nil, nil, fmt.Errorf("read item custom fields error: %w", err)
	}
	before := maps.Clone(held)

	for id, normal := range values {
		if normal == nil {
			delete(held, id)
		} else {
			held[id] = normal
		}
	}

	out, err := json.Marshal(held)
	if err != nil {
		return nil, nil, fmt.Errorf("write item custom fields error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET custom_fields = $2, updated_at = NOW() WHERE id = $1`, itemID, out,
	); err != nil {
		return nil, nil, fmt.Errorf("set item custom fields error: %w", err)
	}
	if err := rescoreItem(ctx, tx, itemID, held); err != nil {
		return nil, nil, err
	}

	return before, held, nil
}

// customFieldHistoryValue is how history and webhooks tell a field's value, empty when it holds none. A number is
// written as it is, without an exponent, and a checkbox is "true" when on.
func customFieldHistoryValue(value any) []thunderdome.ItemHistoryValue {
	var text string
	switch v := value.(type) {
	case nil:
		return nil
	case string:
		text = v
	case float64:
		text = strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		text = strconv.FormatBool(v)
	case personValue:
		return []thunderdome.ItemHistoryValue{{ID: v.ID, Name: v.Name}}
	case []string:
		return historyList(v)
	case []any:
		list := make([]string, 0, len(v))
		for _, item := range v {
			list = append(list, fmt.Sprint(item))
		}

		return historyList(list)
	default:
		text = fmt.Sprint(v)
	}
	if text == "" {
		return nil
	}

	return []thunderdome.ItemHistoryValue{{Name: text}}
}

// historyList tells the choices of a multiple choice field, one value for each
func historyList(list []string) []thunderdome.ItemHistoryValue {
	values := make([]thunderdome.ItemHistoryValue, 0, len(list))
	for _, text := range list {
		values = append(values, thunderdome.ItemHistoryValue{Name: text})
	}

	return values
}

// personValue is a user a person field holds, with the name they had when it was told
type personValue struct {
	ID   string
	Name string
}

// resolvePeople gives values with the users held by person fields as personValue, by the types of the fields
func resolvePeople(ctx context.Context, q querier, types map[string]thunderdome.CustomFieldType,
	values map[string]any,
) (map[string]any, error) {
	ids := make([]string, 0)
	for id, value := range values {
		if user, ok := value.(string); ok && types[id] == thunderdome.CustomFieldPerson {
			ids = append(ids, user)
		}
	}
	if len(ids) == 0 {
		return values, nil
	}

	names := make(map[string]string, len(ids))
	rows, err := q.QueryContext(ctx,
		`SELECT id::text, name FROM thunderdome.users WHERE id = ANY($1::text[]::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("get custom field people error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, fmt.Errorf("scan custom field person error: %w", err)
		}
		names[id] = name
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get custom field people error: %w", err)
	}

	resolved := maps.Clone(values)
	for id, value := range values {
		if user, ok := value.(string); ok && types[id] == thunderdome.CustomFieldPerson {
			name := names[user]
			if name == "" {
				name = user
			}
			resolved[id] = personValue{ID: user, Name: name}
		}
	}

	return resolved, nil
}

// recordCustomFieldChanges records the custom fields whose values differ between held and now, as a change of an item
// to the history and the webhooks, named by thunderdome.CustomFieldRef
func recordCustomFieldChanges(ctx context.Context, tx *sql.Tx, itemID string, userID string, held map[string]any,
	now map[string]any, ids []string,
) error {
	slices.Sort(ids)
	names := make(map[string]string, len(ids))
	types := make(map[string]thunderdome.CustomFieldType, len(ids))
	rows, err := tx.QueryContext(ctx,
		`SELECT id::text, name, field_type FROM thunderdome.item_custom_field WHERE id = ANY($1::text[]::uuid[])`, ids)
	if err != nil {
		return fmt.Errorf("get custom field names error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		var fieldType thunderdome.CustomFieldType
		if err := rows.Scan(&id, &name, &fieldType); err != nil {
			return fmt.Errorf("scan custom field name error: %w", err)
		}
		names[id], types[id] = name, fieldType
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("get custom field names error: %w", err)
	}
	rows.Close()

	held, err = resolvePeople(ctx, tx, types, held)
	if err != nil {
		return err
	}
	now, err = resolvePeople(ctx, tx, types, now)
	if err != nil {
		return err
	}

	var changes []webhookChange
	for _, id := range ids {
		from, to := customFieldHistoryValue(held[id]), customFieldHistoryValue(now[id])
		if sameValues(from, to) {
			continue
		}
		ref := thunderdome.CustomFieldRef(id)
		if err := addHistory(ctx, tx, itemID, userID, ref, from, to); err != nil {
			return err
		}
		changes = append(changes, webhookChange{Field: ref, Name: names[id], From: orEmpty(from), To: orEmpty(to)})
	}

	return queueItemChangeWebhook(ctx, tx, itemID, userID, changes)
}

// checkFieldScope confirms that the item types a field is limited to are offered to those who have it, and that a
// field of a project doesn't take the name of one it already has from its organization or team.
func (s *Service) checkFieldScope(ctx context.Context, q querier, owner customFieldOwner,
	input thunderdome.CustomFieldInput,
) error {
	var c chain
	var err error
	switch owner.column {
	case "project_id":
		c, err = projectChain(ctx, q, owner.id)
	case "organization_id":
		c = chain{organizationID: owner.id, level: levelOrganization}
	default:
		c = chain{teamID: owner.id, level: levelTeam}
	}
	if err != nil {
		return err
	}

	for _, id := range input.TypeIDs {
		var found bool
		if err := q.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.item_type l WHERE l.id = $5 AND `+available()+`)`, c.args(id)...,
		).Scan(&found); err != nil {
			return fmt.Errorf("check custom field item type error: %w", err)
		}
		if !found {
			return thunderdome.ErrCustomFieldInvalid
		}
	}

	if owner.column != "project_id" {
		return nil
	}
	inherited, err := scopeCustomFields(ctx, q, c.withoutProject())
	if err != nil {
		return err
	}
	for _, have := range inherited {
		if strings.EqualFold(have.Name, input.Name) {
			return thunderdome.ErrCustomFieldExists
		}
	}

	return nil
}
