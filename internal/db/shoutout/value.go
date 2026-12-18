package shoutout

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// valueAudiences are the rules of where company values are on, by audience type
var valueAudiences = map[string]db.AudienceRules{}

func init() {
	for _, rules := range db.FeatureAudiences(thunderdome.ScopeFeatureCompanyValues) {
		valueAudiences[rules.Type] = rules
	}
}

// valueOrganization is the organization of the audience a, whose values its shoutouts carry
var valueOrganization = map[string]string{
	thunderdome.ShoutoutOrganization: `a.id`,
	thunderdome.ShoutoutDepartment:   `a.organization_id`,
	thunderdome.ShoutoutTeam: `COALESCE(a.organization_id,
		(SELECT od.organization_id FROM thunderdome.organization_department od WHERE od.id = a.department_id))`,
}

// valuesShown is true of the shoutout s while neither who it is shared with nor anyone above has values turned off
func valuesShown(s string) string {
	parts := make([]string, 0, len(audienceTypes))
	for _, audienceType := range audienceTypes {
		rules := valueAudiences[audienceType]
		parts = append(parts, `EXISTS (SELECT 1 FROM thunderdome.`+rules.Table+` a WHERE a.id = `+s+`.`+rules.Column+
			` AND `+rules.Enabled+`)`)
	}

	return `(` + strings.Join(parts, " OR ") + `)`
}

// addAudienceValues sets the values each audience offers, reading those of a kind together
func (s *Service) addAudienceValues(ctx context.Context, audiences []*thunderdome.ShoutoutAudience) error {
	found := make(map[string]*thunderdome.ShoutoutAudience, len(audiences))
	ids := map[string][]string{}
	for _, audience := range audiences {
		found[audience.ID] = audience
		ids[audience.Type] = append(ids[audience.Type], audience.ID)
	}

	for _, audienceType := range audienceTypes {
		if len(ids[audienceType]) == 0 {
			continue
		}
		if err := s.addValuesOf(ctx, audienceType, ids[audienceType], found); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) addValuesOf(ctx context.Context, audienceType string, ids []string,
	audiences map[string]*thunderdome.ShoutoutAudience,
) error {
	rules := valueAudiences[audienceType]
	rows, err := s.DB.QueryContext(ctx, `SELECT a.id, v.id, v.name FROM thunderdome.`+rules.Table+` a
		JOIN thunderdome.company_value v ON v.organization_id = `+valueOrganization[audienceType]+`
		WHERE a.id = ANY($1::text[]::uuid[]) AND v.removed_date IS NULL AND `+rules.Enabled+`
		ORDER BY lower(v.name), v.id`, ids)
	if err != nil {
		return fmt.Errorf("audience company values query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var audienceID string
		value := &thunderdome.CompanyValue{}
		if err := rows.Scan(&audienceID, &value.ID, &value.Name); err != nil {
			return fmt.Errorf("audience company values scan error: %w", err)
		}
		audiences[audienceID].Values = append(audiences[audienceID].Values, value)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("audience company values rows error: %w", err)
	}

	return nil
}

// audienceValues lists the values a shoutout of the audience can carry, none where they are turned off or it is
// outside any organization
func (s *Service) audienceValues(ctx context.Context, audienceType string, audienceID string,
) ([]*thunderdome.CompanyValue, error) {
	rules := valueAudiences[audienceType]

	return s.listValues(ctx, `SELECT v.id, v.name FROM thunderdome.`+rules.Table+` a
		JOIN thunderdome.company_value v ON v.organization_id = `+valueOrganization[audienceType]+`
		WHERE a.id = $1 AND v.removed_date IS NULL AND `+rules.Enabled+`
		ORDER BY lower(v.name), v.id`, audienceID)
}

func (s *Service) listValues(ctx context.Context, query string, args ...any) ([]*thunderdome.CompanyValue, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list company values error: %w", err)
	}
	defer rows.Close()

	values := make([]*thunderdome.CompanyValue, 0)
	for rows.Next() {
		value := &thunderdome.CompanyValue{}
		if err := rows.Scan(&value.ID, &value.Name); err != nil {
			return nil, fmt.Errorf("list company values scan error: %w", err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list company values rows error: %w", err)
	}

	return values, nil
}

// CompanyValues lists what the organization values, by name
func (s *Service) CompanyValues(ctx context.Context, orgID string) ([]*thunderdome.CompanyValue, error) {
	return s.listValues(ctx, `SELECT id, name FROM thunderdome.company_value
		WHERE organization_id = $1 AND removed_date IS NULL ORDER BY lower(name), id`, orgID)
}

func valueName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > thunderdome.CompanyValueNameMaxLength {
		return "", thunderdome.ErrCompanyValueInvalid
	}

	return name, nil
}

func valueWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrCompanyValueExists
	}

	return fmt.Errorf("%s company value error: %w", action, err)
}

// CompanyValueCreate adds a value to the organization's list. Adding one it removed brings that one back, with the
// shoutouts that carry it.
func (s *Service) CompanyValueCreate(ctx context.Context, orgID string, name string,
) (*thunderdome.CompanyValue, error) {
	name, err := valueName(name)
	if err != nil {
		return nil, err
	}
	values, err := s.CompanyValues(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if len(values) >= thunderdome.CompanyValueMaximum {
		return nil, thunderdome.ErrCompanyValueLimit
	}

	value := &thunderdome.CompanyValue{Name: name}
	// the one last removed under this name comes back, unless another has since taken the name
	err = s.DB.QueryRowContext(ctx, `UPDATE thunderdome.company_value SET removed_date = NULL, name = $2
		WHERE id = (SELECT r.id FROM thunderdome.company_value r
				WHERE r.organization_id = $1 AND lower(r.name) = lower($2) AND r.removed_date IS NOT NULL
					AND NOT EXISTS (SELECT 1 FROM thunderdome.company_value l WHERE l.organization_id = $1
						AND lower(l.name) = lower($2) AND l.removed_date IS NULL)
				ORDER BY r.removed_date DESC LIMIT 1)
		RETURNING id`, orgID, name).Scan(&value.ID)
	if errors.Is(err, sql.ErrNoRows) {
		err = s.DB.QueryRowContext(ctx, `INSERT INTO thunderdome.company_value (organization_id, name)
			VALUES ($1, $2) RETURNING id`, orgID, name).Scan(&value.ID)
	}
	if err != nil {
		return nil, valueWriteError("create", err)
	}

	return value, nil
}

func (s *Service) changeValue(ctx context.Context, action string, query string, args ...any) error {
	result, err := s.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return valueWriteError(action, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s company value rows error: %w", action, err)
	}
	if changed == 0 {
		return thunderdome.ErrCompanyValueNotFound
	}

	return nil
}

// CompanyValueUpdate renames a value, on the shoutouts that carry it too
func (s *Service) CompanyValueUpdate(ctx context.Context, orgID string, valueID string, name string) error {
	name, err := valueName(name)
	if err != nil {
		return err
	}

	return s.changeValue(ctx, "update", `UPDATE thunderdome.company_value SET name = $3
		WHERE organization_id = $1 AND id = $2 AND removed_date IS NULL`, orgID, valueID, name)
}

// CompanyValueDelete takes a value off the organization's list, keeping it on the shoutouts that carry it
func (s *Service) CompanyValueDelete(ctx context.Context, orgID string, valueID string) error {
	return s.changeValue(ctx, "delete", `UPDATE thunderdome.company_value SET removed_date = CURRENT_TIMESTAMP
		WHERE organization_id = $1 AND id = $2 AND removed_date IS NULL`, orgID, valueID)
}

// carried checks that a shoutout of the audience can carry all the values, returning them without repeats
func (s *Service) carried(ctx context.Context, audienceType string, audienceID string, valueIDs []string,
) ([]string, error) {
	ids := make([]string, 0, len(valueIDs))
	for _, id := range valueIDs {
		if uuid.Validate(id) != nil {
			return nil, thunderdome.ErrCompanyValueInvalid
		}
		ids = append(ids, strings.ToLower(id))
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) == 0 {
		return ids, nil
	}
	if len(ids) > thunderdome.ShoutoutMaxValues {
		return nil, thunderdome.ErrCompanyValueInvalid
	}
	offered, err := s.audienceValues(ctx, audienceType, audienceID)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if !slices.ContainsFunc(offered, func(v *thunderdome.CompanyValue) bool { return v.ID == id }) {
			return nil, thunderdome.ErrCompanyValueInvalid
		}
	}

	return ids, nil
}

// addValues adds the company values each shoutout carries, where they are on
func (s *Service) addValues(ctx context.Context, entries []*thunderdome.Shoutout) error {
	found, ids := byID(entries)

	rows, err := s.DB.QueryContext(ctx, `SELECT sv.shoutout_id, v.id, v.name FROM thunderdome.shoutout_value sv
		JOIN thunderdome.company_value v ON v.id = sv.value_id
		JOIN thunderdome.shoutout s ON s.id = sv.shoutout_id
		WHERE s.id = ANY($1::text[]::uuid[]) AND `+valuesShown("s")+`
		ORDER BY lower(v.name), v.id`, ids)
	if err != nil {
		return fmt.Errorf("shoutout values query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var entryID string
		value := &thunderdome.CompanyValue{}
		if err := rows.Scan(&entryID, &value.ID, &value.Name); err != nil {
			return fmt.Errorf("shoutout values scan error: %w", err)
		}
		found[entryID].Values = append(found[entryID].Values, value)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("shoutout values rows error: %w", err)
	}

	return nil
}
