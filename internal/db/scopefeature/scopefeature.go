// Package scopefeature keeps which features organizations, departments and teams have hidden.
package scopefeature

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the hidden feature database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// the table and column naming what hides features. Only these are ever put in a statement.
var owners = map[thunderdome.ScopeFeatureKind]struct{ table, column, parents string }{
	thunderdome.ScopeFeatureOrganization: {"organization_hidden_feature", "organization_id", ""},
	thunderdome.ScopeFeatureDepartment: {"department_hidden_feature", "department_id",
		`SELECT organization_id FROM thunderdome.organization_department WHERE id = $1`},
	thunderdome.ScopeFeatureTeam: {"team_hidden_feature", "team_id",
		`SELECT organization_id FROM thunderdome.team WHERE id = $1 AND organization_id IS NOT NULL
		UNION SELECT od.organization_id FROM thunderdome.organization_department od
			JOIN thunderdome.team t ON t.department_id = od.id WHERE t.id = $1`},
}

func (s *Service) list(ctx context.Context, query string, id string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	features := make([]string, 0)
	for rows.Next() {
		var feature string
		if err := rows.Scan(&feature); err != nil {
			return nil, err
		}
		features = append(features, feature)
	}

	return features, rows.Err()
}

// GetScopeFeatures lists the features hidden by an organization, department or team itself, and those it inherits
// hidden from the organization and department above it
func (s *Service) GetScopeFeatures(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
) (thunderdome.ScopeFeatureSettings, error) {
	settings := thunderdome.ScopeFeatureSettings{Hidden: make([]string, 0), Inherited: make([]string, 0)}
	owner, ok := owners[kind]
	if !ok {
		return settings, fmt.Errorf("no features are hidden by %q", kind)
	}

	hidden, err := s.list(ctx, fmt.Sprintf(
		`SELECT feature FROM thunderdome.%s WHERE %s = $1 ORDER BY feature`, owner.table, owner.column), id)
	if err != nil {
		return settings, fmt.Errorf("get hidden features error: %w", err)
	}
	settings.Hidden = hidden

	var inherited []string
	switch kind {
	case thunderdome.ScopeFeatureTeam:
		// a department's own list as well as its organization's
		inherited, err = s.list(ctx, `SELECT feature FROM thunderdome.department_hidden_feature h
			JOIN thunderdome.team t ON t.department_id = h.department_id WHERE t.id = $1`, id)
		if err != nil {
			return settings, fmt.Errorf("get inherited hidden features error: %w", err)
		}
	}
	if owner.parents != "" {
		fromOrgs, err := s.list(ctx, `SELECT feature FROM thunderdome.organization_hidden_feature
			WHERE organization_id IN (`+owner.parents+`)`, id)
		if err != nil {
			return settings, fmt.Errorf("get inherited hidden features error: %w", err)
		}
		inherited = append(inherited, fromOrgs...)
	}

	for _, feature := range thunderdome.ScopeFeatures {
		if slices.Contains(inherited, feature) {
			settings.Inherited = append(settings.Inherited, feature)
		}
	}

	return settings, nil
}

// SetScopeFeatures replaces which features an organization, department or team hides itself
func (s *Service) SetScopeFeatures(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string,
	hidden []string,
) error {
	owner, ok := owners[kind]
	if !ok {
		return fmt.Errorf("no features are hidden by %q", kind)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set hidden features begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM thunderdome.%s WHERE %s = $1`, owner.table, owner.column), id); err != nil {
		return fmt.Errorf("set hidden features clear error: %w", err)
	}
	for _, feature := range hidden {
		if _, err := tx.ExecContext(ctx,
			fmt.Sprintf(`INSERT INTO thunderdome.%s (%s, feature) VALUES ($1, $2) ON CONFLICT DO NOTHING`, owner.table, owner.column),
			id, feature); err != nil {
			return fmt.Errorf("set hidden features error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set hidden features commit error: %w", err)
	}

	return nil
}
