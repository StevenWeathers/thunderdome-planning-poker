package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// loadScoring reads the model of a project with the choices of the fields it reads, an empty model when it has none
func loadScoring(ctx context.Context, q querier, projectID string) (*thunderdome.ScoringModel, error) {
	model := &thunderdome.ScoringModel{Inputs: make([]*thunderdome.ScoringInput, 0)}
	err := q.QueryRowContext(ctx,
		`SELECT model FROM thunderdome.project_scoring_model WHERE project_id = $1`, projectID,
	).Scan(&model.Model)
	if errors.Is(err, sql.ErrNoRows) {
		return model, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get project scoring model error: %w", err)
	}

	rows, err := q.QueryContext(ctx,
		`SELECT i.role, i.field_id, i.weight::float8, f.options, f.name
		FROM thunderdome.project_scoring_input i
		JOIN thunderdome.item_custom_field f ON f.id = i.field_id
		WHERE i.project_id = $1 ORDER BY i.position, i.field_id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get project scoring inputs error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		input := &thunderdome.ScoringInput{}
		var options []byte
		if err := rows.Scan(&input.Role, &input.FieldID, &input.Weight, &options, &input.Name); err != nil {
			return nil, fmt.Errorf("scan project scoring input error: %w", err)
		}
		// only a choice a model scores by needs them
		if model.Model == thunderdome.ScoringMoSCoW {
			if err := json.Unmarshal(options, &input.Options); err != nil {
				return nil, fmt.Errorf("read scoring field options error: %w", err)
			}
		}
		model.Inputs = append(model.Inputs, input)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get project scoring inputs error: %w", err)
	}

	return model, nil
}

// GetProjectScoring gets how a project scores its work items, a model without a name when it doesn't
func (s *Service) GetProjectScoring(ctx context.Context, projectID string) (*thunderdome.ScoringModel, error) {
	var found string
	if err := s.DB.QueryRowContext(ctx, `SELECT id FROM thunderdome.project WHERE id = $1`, projectID).Scan(&found); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrProjectNotFound
		}

		return nil, fmt.Errorf("get project error: %w", err)
	}

	return loadScoring(ctx, s.DB, projectID)
}

// scoringFieldKind is the type of field a role is read from
func scoringFieldKind(model string) thunderdome.CustomFieldType {
	if model == thunderdome.ScoringMoSCoW {
		return thunderdome.CustomFieldSelect
	}

	return thunderdome.CustomFieldNumber
}

// SetProjectScoring sets the model a project scores its items with, and scores them again. The fields the model reads
// are those named, and those left out are made in the project, or taken from the fields it has of the same name and
// type, so that changing between models keeps what they share.
func (s *Service) SetProjectScoring(ctx context.Context, projectID string, input thunderdome.ScoringModelInput,
) (*thunderdome.ScoringModel, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	kind := scoringFieldKind(input.Model)

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		fields, err := s.projectCustomFields(ctx, tx, projectID)
		if err != nil {
			return err
		}
		byID := make(map[string]*thunderdome.CustomField, len(fields))
		for _, field := range fields {
			byID[field.ID] = field
		}
		for _, in := range input.Inputs {
			if field, ok := byID[in.FieldID]; !ok || field.Type != kind {
				return thunderdome.ErrScoringInvalid
			}
		}

		// the roles that have no field yet
		for _, role := range thunderdome.ScoringRoles(input.Model) {
			if slices.ContainsFunc(input.Inputs, func(in *thunderdome.ScoringInput) bool { return in.Role == role }) {
				continue
			}
			name := strings.TrimSpace(input.Names[role])
			if name == "" {
				name = role
			}
			field, err := s.scoringField(ctx, tx, projectID, &fields, name, kind, input.Choices)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(input.Inputs, func(in *thunderdome.ScoringInput) bool { return in.FieldID == field.ID }) {
				return thunderdome.ErrScoringInvalid
			}
			input.Inputs = append(input.Inputs, &thunderdome.ScoringInput{Role: role, FieldID: field.ID, Weight: 1})
		}

		return writeScoring(ctx, tx, projectID, input.Model, input.Inputs)
	})
	if err != nil {
		return nil, err
	}

	return loadScoring(ctx, s.DB, projectID)
}

// scoringField finds the field of the name and type among those of the project, ignoring case, or makes it in the
// project
func (s *Service) scoringField(ctx context.Context, tx *sql.Tx, projectID string, fields *[]*thunderdome.CustomField,
	name string, kind thunderdome.CustomFieldType, choices []string,
) (*thunderdome.CustomField, error) {
	for _, field := range *fields {
		if strings.EqualFold(field.Name, name) && field.Type == kind {
			return field, nil
		}
	}

	create := thunderdome.CustomFieldInput{Name: name, Type: kind}
	if kind.HasOptions() {
		create.Options = choices
	}
	if err := create.Normalize(); err != nil {
		return nil, err
	}
	options, err := json.Marshal(create.Options)
	if err != nil {
		return nil, fmt.Errorf("create custom field error: %w", err)
	}
	field, err := s.insertCustomField(ctx, tx, projectFields(projectID), create, options)
	if err != nil {
		return nil, err
	}
	*fields = append(*fields, field)

	return field, nil
}

// writeScoring keeps the model of a project and the fields it reads, and scores the project's items again
func writeScoring(ctx context.Context, tx *sql.Tx, projectID string, model string, inputs []*thunderdome.ScoringInput,
) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_scoring_model (project_id, model) VALUES ($1, $2)
		ON CONFLICT (project_id) DO UPDATE SET model = EXCLUDED.model, updated_at = NOW()`,
		projectID, model,
	); err != nil {
		return fmt.Errorf("set project scoring model error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_scoring_input WHERE project_id = $1`, projectID,
	); err != nil {
		return fmt.Errorf("clear project scoring inputs error: %w", err)
	}
	for position, in := range inputs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_scoring_input (project_id, field_id, role, weight, position)
			VALUES ($1, $2, $3, $4, $5)`,
			projectID, in.FieldID, in.Role, in.Weight, position,
		); err != nil {
			return fmt.Errorf("set project scoring input error: %w", err)
		}
	}

	return rescoreProject(ctx, tx, projectID)
}

// templateScoring is the model of a project as a template keeps it, the fields it reads described by what they are
func templateScoring(model *thunderdome.ScoringModel, fields []*thunderdome.CustomField,
) *thunderdome.TemplateScoring {
	if !model.Complete() {
		return nil
	}

	saved := &thunderdome.TemplateScoring{Model: model.Model, Inputs: make([]thunderdome.TemplateScoringInput, 0)}
	for _, in := range model.Inputs {
		for _, field := range fields {
			if field.ID == in.FieldID {
				saved.Inputs = append(saved.Inputs, thunderdome.TemplateScoringInput{
					Role: in.Role, Name: field.Name, Weight: in.Weight, Options: field.Options,
				})
			}
		}
	}

	return saved
}

// applyTemplateScoring gives the project the model of the template, reading the fields it has of the names the
// template gives, and making those it lacks. It is not a premium feature, so it applies for any project.
func (s *Service) applyTemplateScoring(ctx context.Context, tx *sql.Tx, projectID string,
	content *thunderdome.ProjectTemplateContent,
) error {
	saved := content.Scoring
	if saved == nil {
		return nil
	}
	kind := scoringFieldKind(saved.Model)
	fields, err := s.projectCustomFields(ctx, tx, projectID)
	if err != nil {
		return err
	}

	inputs := make([]*thunderdome.ScoringInput, 0, len(saved.Inputs))
	for _, in := range saved.Inputs {
		field, err := s.scoringField(ctx, tx, projectID, &fields, in.Name, kind, in.Options)
		if err != nil {
			// a field the project can't have leaves it without a model, rather than without the template
			return nil //nolint:nilerr
		}
		inputs = append(inputs, &thunderdome.ScoringInput{Role: in.Role, FieldID: field.ID, Weight: in.Weight})
	}
	check := thunderdome.ScoringModelInput{Model: saved.Model, Inputs: inputs}
	if check.Normalize() != nil {
		return nil
	}

	return writeScoring(ctx, tx, projectID, check.Model, check.Inputs)
}

// DeleteProjectScoring stops a project scoring its items, which clears their scores. The fields it read stay.
func (s *Service) DeleteProjectScoring(ctx context.Context, projectID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_scoring_model WHERE project_id = $1`, projectID,
		); err != nil {
			return fmt.Errorf("delete project scoring model error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET score = NULL WHERE project_id = $1 AND score IS NOT NULL`, projectID,
		); err != nil {
			return fmt.Errorf("clear item scores error: %w", err)
		}

		return nil
	})
}

// rescoreProject works out the score of every item of a project again, which a change of the model, or of a field it
// reads, calls for
func rescoreProject(ctx context.Context, tx *sql.Tx, projectID string) error {
	model, err := loadScoring(ctx, tx, projectID)
	if err != nil {
		return err
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT id, custom_fields FROM thunderdome.project_item WHERE project_id = $1`, projectID)
	if err != nil {
		return fmt.Errorf("list item custom fields error: %w", err)
	}
	defer rows.Close()

	type scored struct {
		ID    string   `json:"id"`
		Score *float64 `json:"score"`
	}
	all := make([]scored, 0)
	for rows.Next() {
		var id string
		var stored []byte
		if err := rows.Scan(&id, &stored); err != nil {
			return fmt.Errorf("scan item custom fields error: %w", err)
		}
		values := make(map[string]any)
		if err := json.Unmarshal(stored, &values); err != nil {
			return fmt.Errorf("read item custom fields error: %w", err)
		}
		item := scored{ID: id}
		if score, ok := model.Score(values); ok {
			item.Score = &score
		}
		all = append(all, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list item custom fields error: %w", err)
	}
	if len(all) == 0 {
		return nil
	}

	encoded, err := json.Marshal(all)
	if err != nil {
		return fmt.Errorf("write item scores error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item i SET score = v.score
		FROM jsonb_to_recordset($2::jsonb) AS v(id uuid, score numeric)
		WHERE i.project_id = $1 AND i.id = v.id AND i.score IS DISTINCT FROM v.score`,
		projectID, encoded,
	); err != nil {
		return fmt.Errorf("write item scores error: %w", err)
	}

	return nil
}

// rescoreItem works out the score of an item from the values of its custom fields it holds
func rescoreItem(ctx context.Context, tx *sql.Tx, itemID string, held map[string]any) error {
	var projectID string
	if err := tx.QueryRowContext(ctx,
		`SELECT project_id::text FROM thunderdome.project_item WHERE id = $1`, itemID,
	).Scan(&projectID); err != nil {
		return fmt.Errorf("get item project error: %w", err)
	}
	model, err := loadScoring(ctx, tx, projectID)
	if err != nil {
		return err
	}

	var score *float64
	if value, ok := model.Score(held); ok {
		score = &value
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET score = $2::numeric WHERE id = $1 AND score IS DISTINCT FROM $2::numeric`,
		itemID, score,
	); err != nil {
		return fmt.Errorf("set item score error: %w", err)
	}

	return nil
}

// rescoreFieldProjects works out the scores again for the projects whose model reads a field, after its choices
// changed
func (s *Service) rescoreFieldProjects(ctx context.Context, fieldID string) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT project_id::text FROM thunderdome.project_scoring_input WHERE field_id = $1`, fieldID)
	if err != nil {
		return fmt.Errorf("list scoring projects error: %w", err)
	}
	defer rows.Close()

	projectIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan scoring project error: %w", err)
		}
		projectIDs = append(projectIDs, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list scoring projects error: %w", err)
	}
	_ = rows.Close()

	for _, projectID := range projectIDs {
		err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error { return rescoreProject(ctx, tx, projectID) })
		// a project that is archived keeps the scores it had
		if err != nil && !errors.Is(err, thunderdome.ErrProjectArchived) {
			return err
		}
	}

	return nil
}

// scoringFieldInUse says whether an error is that of deleting a field a scoring model reads
func scoringFieldInUse(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23503" && strings.Contains(pgErr.ConstraintName, "project_scoring_input")
}

// RankItemsByScore puts the backlog in the order of its scores, the highest first. Items without a score follow, in
// the order they had. Only the places the backlog's items held are used, so the rest of the project stays where it was.
// It returns how many items there are in the backlog.
func (s *Service) RankItemsByScore(ctx context.Context, projectID string) (int, error) {
	var count int
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		model, err := loadScoring(ctx, tx, projectID)
		if err != nil {
			return err
		}
		if !model.Complete() {
			return thunderdome.ErrScoringInvalid
		}

		// the backlog is what is unfinished and in no sprint that is running, as the list of it is
		rows, err := tx.QueryContext(ctx,
			`SELECT i.id, i.rank FROM thunderdome.project_item i
			WHERE i.project_id = $1 AND i.archived_at IS NULL AND `+unfinished+` AND NOT EXISTS (
				SELECT 1 FROM thunderdome.project_sprint sp WHERE sp.id = i.sprint_id AND sp.completed_at IS NULL)
			ORDER BY i.score DESC NULLS LAST, i.rank, i.id`, projectID)
		if err != nil {
			return fmt.Errorf("list backlog items error: %w", err)
		}
		defer rows.Close()

		ids := make([]string, 0)
		places := make([]string, 0)
		for rows.Next() {
			var id, rank string
			if err := rows.Scan(&id, &rank); err != nil {
				return fmt.Errorf("scan backlog item error: %w", err)
			}
			ids, places = append(ids, id), append(places, rank)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("list backlog items error: %w", err)
		}
		_ = rows.Close()
		slices.Sort(places)
		count = len(ids)
		if count == 0 {
			return nil
		}

		// ranks are unique, so the items give theirs up before taking the new ones. ~ sorts after every rank.
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET rank = '~' || id::text WHERE id = ANY($1::text[]::uuid[])`, ids,
		); err != nil {
			return fmt.Errorf("release item ranks error: %w", err)
		}
		assigned, err := json.Marshal(func() []map[string]string {
			out := make([]map[string]string, len(ids))
			for i, id := range ids {
				out[i] = map[string]string{"id": id, "rank": places[i]}
			}

			return out
		}())
		if err != nil {
			return fmt.Errorf("rank backlog items error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item i SET rank = v.rank
			FROM jsonb_to_recordset($1::jsonb) AS v(id uuid, rank text) WHERE i.id = v.id`, assigned,
		); err != nil {
			return fmt.Errorf("rank backlog items error: %w", err)
		}

		return nil
	})

	return count, err
}
