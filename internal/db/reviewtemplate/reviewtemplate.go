// Package reviewtemplate keeps the review templates of organizations, departments and teams.
package reviewtemplate

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the review template database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// owner is how templates of a kind of scope are found, $1 being its ID. Only these are ever put in a statement.
type owner struct {
	// column names it as the owner of a template
	column string
	// above is true of templates owned by what it is within
	above string
}

var owners = map[thunderdome.ScopeFeatureKind]owner{
	thunderdome.ScopeFeatureOrganization: {column: "organization_id", above: "FALSE"},
	thunderdome.ScopeFeatureDepartment: {column: "department_id", above: `t.organization_id IN
		(SELECT organization_id FROM thunderdome.organization_department WHERE id = $1)`},
	thunderdome.ScopeFeatureTeam: {column: "team_id", above: `(t.department_id IN
			(SELECT department_id FROM thunderdome.team WHERE id = $1)
		OR t.organization_id IN (
			SELECT organization_id FROM thunderdome.team WHERE id = $1
			UNION SELECT od.organization_id FROM thunderdome.organization_department od
				JOIN thunderdome.team tm ON tm.department_id = od.id WHERE tm.id = $1))`},
}

func ownerOf(kind thunderdome.ScopeFeatureKind) (owner, error) {
	o, ok := owners[kind]
	if !ok {
		return o, fmt.Errorf("no review templates are owned by %q", kind)
	}

	return o, nil
}

// ReviewTemplates lists the templates of an organization, department or team, and those of what it is within, by name
func (s *Service) ReviewTemplates(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
) ([]*thunderdome.ReviewTemplate, error) {
	o, err := ownerOf(kind)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx, fmt.Sprintf(`SELECT t.id,
			CASE WHEN t.organization_id IS NOT NULL THEN 'organization'
				WHEN t.department_id IS NOT NULL THEN 'department' ELSE 'team' END,
			COALESCE(t.%[1]s = $1, FALSE), t.version, t.created_date, t.updated_date, v.content
		FROM thunderdome.review_template t
		JOIN thunderdome.review_template_version v ON v.template_id = t.id AND v.version = t.version
		WHERE t.deleted_date IS NULL AND (t.%[1]s = $1 OR %[2]s)
		ORDER BY lower(v.content->>'name'), t.created_date, t.id`, o.column, o.above), id)
	if err != nil {
		return nil, fmt.Errorf("list review templates error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.ReviewTemplate, 0)
	for rows.Next() {
		template := &thunderdome.ReviewTemplate{}
		var content []byte
		if err := rows.Scan(&template.ID, &template.Scope, &template.Own, &template.Version,
			&template.CreatedDate, &template.UpdatedDate, &content); err != nil {
			return nil, fmt.Errorf("list review templates scan error: %w", err)
		}
		if err := json.Unmarshal(content, &template.ReviewTemplateContent); err != nil {
			return nil, fmt.Errorf("list review templates content error: %w", err)
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list review templates rows error: %w", err)
	}

	return templates, nil
}

func addVersion(ctx context.Context, tx *sql.Tx, templateID string, version int, userID string,
	content thunderdome.ReviewTemplateContent,
) error {
	encoded, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("review template content error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.review_template_version
		(template_id, version, content, created_by) VALUES ($1, $2, $3, $4)`,
		templateID, version, string(encoded), userID); err != nil {
		return fmt.Errorf("review template version error: %w", err)
	}

	return nil
}

// ReviewTemplateCreate adds a template to an organization, department or team. The content must be normalized.
func (s *Service) ReviewTemplateCreate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	userID string, content thunderdome.ReviewTemplateContent,
) (string, error) {
	o, err := ownerOf(kind)
	if err != nil {
		return "", err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("create review template begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var templateID string
	if err := tx.QueryRowContext(ctx,
		fmt.Sprintf(`INSERT INTO thunderdome.review_template (%s) VALUES ($1) RETURNING id`, o.column), id,
	).Scan(&templateID); err != nil {
		return "", fmt.Errorf("create review template error: %w", err)
	}
	if err := addVersion(ctx, tx, templateID, 1, userID, content); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("create review template commit error: %w", err)
	}

	return templateID, nil
}

// ReviewTemplateUpdate saves a new version of a template of the organization, department or team itself. The content
// must be normalized.
func (s *Service) ReviewTemplateUpdate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	templateID string, userID string, content thunderdome.ReviewTemplateContent,
) error {
	o, err := ownerOf(kind)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("update review template begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var version int
	err = tx.QueryRowContext(ctx, fmt.Sprintf(`UPDATE thunderdome.review_template
		SET version = version + 1, updated_date = NOW()
		WHERE %s = $1 AND id = $2 AND deleted_date IS NULL RETURNING version`, o.column), id, templateID,
	).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrReviewTemplateNotFound
	}
	if err != nil {
		return fmt.Errorf("update review template error: %w", err)
	}
	if err := addVersion(ctx, tx, templateID, version, userID, content); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("update review template commit error: %w", err)
	}

	return nil
}

// ReviewTemplateDelete removes a template of the organization, department or team itself. Its versions are kept.
func (s *Service) ReviewTemplateDelete(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	templateID string,
) error {
	o, err := ownerOf(kind)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx, fmt.Sprintf(`UPDATE thunderdome.review_template SET deleted_date = NOW()
		WHERE %s = $1 AND id = $2 AND deleted_date IS NULL`, o.column), id, templateID)
	if err != nil {
		return fmt.Errorf("delete review template error: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete review template result error: %w", err)
	}
	if deleted == 0 {
		return thunderdome.ErrReviewTemplateNotFound
	}

	return nil
}
