package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const templateColumns = `id, project_id, name, COALESCE(type_id::text, ''), COALESCE(priority_id::text, ''),
	title_prefix, description, array_to_json(labels), story_points, array_to_json(sub_items), is_form, form_intro,
	array_to_json(form_fields), created_at, updated_at, array_to_json(checklist), custom_fields,
	acceptance_criteria`

func scanTemplate(row interface{ Scan(dest ...any) error }) (*thunderdome.ItemTemplate, error) {
	t := &thunderdome.ItemTemplate{}
	var labels, subItems, formFields, checklist, customFields, acceptance []byte
	if err := row.Scan(&t.ID, &t.ProjectID, &t.Name, &t.TypeID, &t.PriorityID, &t.TitlePrefix, &t.Description,
		&labels, &t.StoryPoints, &subItems, &t.IsForm, &t.FormIntro, &formFields, &t.CreatedAt, &t.UpdatedAt, &checklist, &customFields, &acceptance); err != nil {
		return nil, err
	}
	if err := errors.Join(json.Unmarshal(labels, &t.Labels), json.Unmarshal(subItems, &t.SubItems),
		json.Unmarshal(formFields, &t.FormFields), json.Unmarshal(checklist, &t.Checklist),
		json.Unmarshal(customFields, &t.CustomFields), json.Unmarshal(acceptance, &t.AcceptanceCriteria)); err != nil {
		return nil, fmt.Errorf("decode item template error: %w", err)
	}

	return t, nil
}

func templateWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrItemTemplateExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// checkTemplateLookups confirms the project offers the type and priority a template names
func (s *Service) checkTemplateLookups(ctx context.Context, tx *sql.Tx, projectID string,
	input thunderdome.ItemTemplateInput,
) error {
	if input.TypeID == "" && input.PriorityID == "" {
		return nil
	}
	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return err
	}
	if input.TypeID != "" && findEntry(lookups.Types, input.TypeID) == nil {
		return thunderdome.ErrItemTemplateInvalid
	}
	if input.PriorityID != "" && findEntry(lookups.Priorities, input.PriorityID) == nil {
		return thunderdome.ErrItemTemplateInvalid
	}

	return nil
}

// templateCustomFields checks the values a template presets and the custom fields its form asks for against the
// project's, giving the values as the fields hold them
func (s *Service) templateCustomFields(ctx context.Context, tx *sql.Tx, projectID string,
	input thunderdome.ItemTemplateInput,
) (map[string]any, error) {
	asked := false
	for _, field := range input.FormFields {
		_, custom := thunderdome.ParseCustomFieldRef(field)
		asked = asked || custom
	}
	if !asked && len(input.CustomFields) == 0 {
		return map[string]any{}, nil
	}

	fields, err := s.projectCustomFields(ctx, tx, projectID)
	if err != nil {
		return nil, err
	}
	for _, field := range input.FormFields {
		id, custom := thunderdome.ParseCustomFieldRef(field)
		if custom && !slices.ContainsFunc(fields, func(have *thunderdome.CustomField) bool {
			return have.ID == id && have.AppliesTo(input.TypeID)
		}) {
			return nil, thunderdome.ErrItemTemplateInvalid
		}
	}
	values, err := s.normalizeCustomFields(ctx, tx, projectID, "", input.CustomFields)
	if err != nil {
		if errors.Is(err, thunderdome.ErrCustomFieldValueInvalid) {
			return nil, thunderdome.ErrItemTemplateInvalid
		}

		return nil, err
	}
	// a cleared value is no preset
	for id, value := range values {
		if value == nil {
			delete(values, id)
		}
	}
	if values == nil {
		values = map[string]any{}
	}

	return values, nil
}

// ListItemTemplates gets the templates of a project, by name
func (s *Service) ListItemTemplates(ctx context.Context, projectID string) ([]*thunderdome.ItemTemplate, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+templateColumns+` FROM thunderdome.project_item_template WHERE project_id = $1
		ORDER BY lower(name), id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list item templates error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.ItemTemplate, 0)
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item template error: %w", err)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item templates error: %w", err)
	}

	return templates, nil
}

// CreateItemTemplate adds a template to a project. The input must be normalized.
func (s *Service) CreateItemTemplate(ctx context.Context, projectID string, input thunderdome.ItemTemplateInput,
) (*thunderdome.ItemTemplate, error) {
	var template *thunderdome.ItemTemplate
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := s.checkTemplateLookups(ctx, tx, projectID, input); err != nil {
			return err
		}
		customFields, err := s.templateCustomFields(ctx, tx, projectID, input)
		if err != nil {
			return err
		}
		acceptance, err := encodeAcceptanceCriteria(input.AcceptanceCriteria)
		if err != nil {
			return err
		}
		// the project lock keeps simultaneous saves from passing the limit together
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_template WHERE project_id = $1`, projectID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count item templates error: %w", err)
		}
		if count >= thunderdome.ItemTemplateMaxPerProject {
			return thunderdome.ErrItemTemplateLimitReached
		}

		template, err = scanTemplate(tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_item_template (project_id, name, type_id, priority_id, title_prefix,
				description, labels, story_points, sub_items, is_form, form_intro, form_fields, checklist, custom_fields,
				acceptance_criteria)
			VALUES ($1, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid, $5, $6, $7::text[], $8, $9::text[], $10, $11,
				COALESCE($12::text[], '{}'), COALESCE($13::text[], '{}'), $14::jsonb, $15::jsonb)
			RETURNING `+templateColumns,
			projectID, input.Name, input.TypeID, input.PriorityID, input.TitlePrefix, s.sanitize(input.Description),
			input.Labels, input.StoryPoints, input.SubItems, input.IsForm, input.FormIntro, input.FormFields,
			input.Checklist, customFields, acceptance))
		if err != nil {
			return templateWriteError("create item template", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return template, nil
}

// UpdateItemTemplate replaces the values of a template. The input must be normalized.
func (s *Service) UpdateItemTemplate(ctx context.Context, projectID string, templateID string,
	input thunderdome.ItemTemplateInput,
) (*thunderdome.ItemTemplate, error) {
	var template *thunderdome.ItemTemplate
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := s.checkTemplateLookups(ctx, tx, projectID, input); err != nil {
			return err
		}

		customFields, err := s.templateCustomFields(ctx, tx, projectID, input)
		if err != nil {
			return err
		}
		acceptance, err := encodeAcceptanceCriteria(input.AcceptanceCriteria)
		if err != nil {
			return err
		}
		template, err = scanTemplate(tx.QueryRowContext(ctx,
			`UPDATE thunderdome.project_item_template SET name = $3, type_id = NULLIF($4, '')::uuid,
				priority_id = NULLIF($5, '')::uuid, title_prefix = $6, description = $7, labels = $8::text[],
				story_points = $9, sub_items = $10::text[], is_form = $11, form_intro = $12, form_fields = COALESCE($13::text[], '{}'),
				checklist = COALESCE($14::text[], '{}'), custom_fields = $15::jsonb,
				acceptance_criteria = $16::jsonb, updated_at = CURRENT_TIMESTAMP
			WHERE project_id = $1 AND id = $2 RETURNING `+templateColumns,
			projectID, templateID, input.Name, input.TypeID, input.PriorityID, input.TitlePrefix,
			s.sanitize(input.Description), input.Labels, input.StoryPoints, input.SubItems, input.IsForm, input.FormIntro,
			input.FormFields, input.Checklist, customFields, acceptance))
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrItemTemplateNotFound
		}
		if err != nil {
			return templateWriteError("update item template", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return template, nil
}

// DeleteItemTemplate removes a template, items already made from it stay as they are
func (s *Service) DeleteItemTemplate(ctx context.Context, projectID string, templateID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_template WHERE project_id = $1 AND id = $2`, projectID, templateID)
	if err != nil {
		return fmt.Errorf("delete item template error: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return thunderdome.ErrItemTemplateNotFound
	}

	return nil
}

// createTemplateChecklist gives an item just made the checklist entries of a template, none of them checked
func createTemplateChecklist(ctx context.Context, tx *sql.Tx, projectID string, itemID string, templateID string,
) error {
	if templateID == "" {
		return nil
	}

	var entries []byte
	err := tx.QueryRowContext(ctx,
		`SELECT array_to_json(checklist) FROM thunderdome.project_item_template WHERE project_id = $1 AND id = $2`,
		projectID, templateID,
	).Scan(&entries)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemTemplateNotFound
	}
	if err != nil {
		return fmt.Errorf("get item template error: %w", err)
	}
	var texts []string
	if err := json.Unmarshal(entries, &texts); err != nil {
		return fmt.Errorf("decode item template error: %w", err)
	}
	if len(texts) == 0 {
		return nil
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position)
		SELECT $1, $2, t.text, t.position - 1 + COALESCE((SELECT MAX(e.position) + 1
			FROM thunderdome.project_item_checklist_entry e WHERE e.item_id = $2), 0) FROM unnest($3::text[]) WITH ORDINALITY AS t(text, position)`,
		projectID, itemID, texts,
	); err != nil {
		return fmt.Errorf("add template checklist error: %w", err)
	}

	return syncChecklistCounts(ctx, tx, itemID)
}

// createTemplateSubItems adds the sub-items of a template under an item just made, each of the first type offered one
// level below the item. A template made from an item that is of the lowest level adds none.
func (s *Service) createTemplateSubItems(ctx context.Context, tx *sql.Tx, projectID string, userID string,
	itemID string, templateID string,
) error {
	if templateID == "" {
		return nil
	}

	var subItems []byte
	err := tx.QueryRowContext(ctx,
		`SELECT array_to_json(sub_items) FROM thunderdome.project_item_template WHERE project_id = $1 AND id = $2`,
		projectID, templateID,
	).Scan(&subItems)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemTemplateNotFound
	}
	if err != nil {
		return fmt.Errorf("get item template error: %w", err)
	}
	var titles []string
	if err := json.Unmarshal(subItems, &titles); err != nil {
		return fmt.Errorf("decode item template error: %w", err)
	}
	if len(titles) == 0 {
		return nil
	}

	var level int
	if err := tx.QueryRowContext(ctx,
		`SELECT t.hierarchy_level FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.id = $1`, itemID,
	).Scan(&level); err != nil {
		return fmt.Errorf("get item level error: %w", err)
	}
	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return err
	}
	var typeID string
	for _, entry := range lookups.Types {
		if !entry.Hidden && entry.HierarchyLevel == level+1 {
			typeID = entry.ID
			break
		}
	}
	if typeID == "" {
		return nil
	}

	for _, title := range titles {
		if _, err := s.createItem(ctx, tx, projectID, userID,
			thunderdome.ItemInput{Title: title, TypeID: typeID, ParentID: itemID}); err != nil {
			return err
		}
	}

	return nil
}

// withTemplateCustomFields gives a new item the custom field values of its template, for the fields it was not given
// values for. A value its field no longer takes, or a field the project no longer has, is let go, so that a template
// stays usable when its fields change.
func (s *Service) withTemplateCustomFields(ctx context.Context, tx *sql.Tx, projectID string,
	input thunderdome.ItemInput,
) (thunderdome.ItemInput, error) {
	if input.TemplateID == "" {
		return input, nil
	}

	var stored []byte
	err := tx.QueryRowContext(ctx,
		`SELECT custom_fields FROM thunderdome.project_item_template WHERE project_id = $1 AND id = $2`,
		projectID, input.TemplateID,
	).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return input, thunderdome.ErrItemTemplateNotFound
	}
	if err != nil {
		return input, fmt.Errorf("get item template error: %w", err)
	}
	var presets map[string]any
	if err := json.Unmarshal(stored, &presets); err != nil {
		return input, fmt.Errorf("decode item template error: %w", err)
	}
	if len(presets) == 0 {
		return input, nil
	}

	fields, err := s.projectCustomFields(ctx, tx, projectID)
	if err != nil {
		return input, err
	}
	values := make(map[string]any, len(input.CustomFields)+len(presets))
	for id, value := range input.CustomFields {
		values[id] = value
	}
	for _, field := range fields {
		preset, ok := presets[field.ID]
		if _, given := values[field.ID]; !ok || given || !field.AppliesTo(input.TypeID) {
			continue
		}
		if value, err := field.NormalizeValue(preset); err == nil && value != nil {
			values[field.ID] = value
		}
	}
	input.CustomFields = values

	return input, nil
}
