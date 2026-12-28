package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// labelAvailable is the condition that a risk with the scope columns of `r` may have the label `l`: its own project,
// team, department or organization defines it, or one above that
func labelAvailable() string {
	project := func(column string) string {
		return `(SELECT p.` + column + ` FROM thunderdome.project p WHERE p.id = r.project_id)`
	}
	team := `COALESCE(r.team_id, ` + project("team_id") + `)`
	department := `COALESCE(r.department_id, ` + project("department_id") + `,
		(SELECT t.department_id FROM thunderdome.team t WHERE t.id = ` + team + `))`
	organization := `COALESCE(r.organization_id, ` + project("organization_id") + `,
		(SELECT t.organization_id FROM thunderdome.team t WHERE t.id = ` + team + `),
		(SELECT d.organization_id FROM thunderdome.organization_department d WHERE d.id = ` + department + `))`

	return `(l.project_id = r.project_id OR l.team_id = ` + team + ` OR l.department_id = ` + department + `
		OR l.organization_id = ` + organization + `)`
}

const labelKind = `CASE WHEN l.project_id IS NOT NULL THEN 'project' WHEN l.team_id IS NOT NULL THEN 'team'
	WHEN l.department_id IS NOT NULL THEN 'department' ELSE 'organization' END`

// ListRiskLabels gets the labels a register of the scope offers
func (s *Service) ListRiskLabels(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
) (*thunderdome.RiskLabelList, error) {
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if actor, err = s.standing(ctx, scope, actor); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.id, l.name, l.color, `+labelKind+`, COALESCE(l.`+column+` = $5::uuid, FALSE)
		FROM thunderdome.risk_label l CROSS JOIN `+scopeRow+`
		WHERE `+labelAvailable()+` ORDER BY lower(l.name), l.id`, scopeArgs(scope, scopeID)...)
	if err != nil {
		return nil, fmt.Errorf("list risk labels error: %w", err)
	}
	defer rows.Close()

	list := &thunderdome.RiskLabelList{
		Labels: make([]*thunderdome.RiskLabel, 0), CanManage: actor.Writer && actor.Admin,
	}
	for rows.Next() {
		l := &thunderdome.RiskLabel{}
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &l.Kind, &l.Own); err != nil {
			return nil, fmt.Errorf("scan risk label error: %w", err)
		}
		list.Labels = append(list.Labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk labels error: %w", err)
	}

	return list, nil
}

// manageLabels is the column and ID of a scope whose own labels the actor may change
func (s *Service) manageLabels(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
) (string, string, error) {
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return "", "", err
	}
	if actor, err = s.standing(ctx, scope, actor); err != nil {
		return "", "", err
	}
	if !actor.Writer || !actor.Admin {
		return "", "", thunderdome.ErrRiskForbidden
	}

	return column, scopeID, nil
}

// CreateRiskLabel defines a label in the scope, for its admins
func (s *Service) CreateRiskLabel(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	input thunderdome.RiskLabelInput) (*thunderdome.RiskLabel, error) {
	column, scopeID, err := s.manageLabels(ctx, scope, actor)
	if err != nil {
		return nil, err
	}
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	label := &thunderdome.RiskLabel{Name: input.Name, Color: input.Color, Own: true}
	label.Kind, _ = kindOf(scope)
	// the count and the insert are one statement, so that two at once can't go past the limit
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.risk_label (`+column+`, name, color)
		SELECT $1, $2, $3 WHERE (SELECT COUNT(*) FROM thunderdome.risk_label WHERE `+column+` = $1) < $4
		RETURNING id`, scopeID, input.Name, input.Color, thunderdome.RiskLabelsMax,
	).Scan(&label.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRiskLabelLimitReached
	}
	if isUniqueViolation(err) {
		return nil, thunderdome.ErrRiskLabelExists
	}
	if err != nil {
		return nil, fmt.Errorf("create risk label error: %w", err)
	}

	return label, nil
}

// UpdateRiskLabel renames or recolors one of the scope's own labels, on every risk that has it
func (s *Service) UpdateRiskLabel(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	labelID string, input thunderdome.RiskLabelInput) (*thunderdome.RiskLabel, error) {
	column, scopeID, err := s.manageLabels(ctx, scope, actor)
	if err != nil {
		return nil, err
	}
	if err := input.Normalize(); err != nil {
		return nil, err
	}

	label := &thunderdome.RiskLabel{ID: labelID, Name: input.Name, Color: input.Color, Own: true}
	label.Kind, _ = kindOf(scope)
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.risk_label SET name = $3, color = $4 WHERE `+column+` = $1 AND id = $2`,
		scopeID, labelID, input.Name, input.Color)
	if isUniqueViolation(err) {
		return nil, thunderdome.ErrRiskLabelExists
	}
	if err != nil {
		return nil, fmt.Errorf("update risk label error: %w", err)
	}

	return label, requireLabel(result)
}

// DeleteRiskLabel removes one of the scope's own labels, from every risk that has it
func (s *Service) DeleteRiskLabel(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	labelID string) error {
	column, scopeID, err := s.manageLabels(ctx, scope, actor)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.risk_label WHERE `+column+` = $1 AND id = $2`, scopeID, labelID)
	if err != nil {
		return fmt.Errorf("delete risk label error: %w", err)
	}

	return requireLabel(result)
}

func requireLabel(result sql.Result) error {
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrRiskLabelNotFound, err)
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// setLabels gives a risk of the scope exactly the labels, each of which its register must offer
func setLabels(ctx context.Context, tx *sql.Tx, scope thunderdome.RiskScope, riskID string, labelIDs []string) error {
	for _, id := range labelIDs {
		if _, err := uuid.Parse(id); err != nil {
			return thunderdome.ErrRiskLabelInvalid
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.risk_label_link WHERE risk_id = $1`, riskID); err != nil {
		return fmt.Errorf("clear risk labels error: %w", err)
	}
	if len(labelIDs) == 0 {
		return nil
	}
	result, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.risk_label_link (risk_id, label_id)
		SELECT $5, l.id FROM thunderdome.risk_label l CROSS JOIN `+scopeRow+`
		WHERE l.id = ANY($6::text[]::uuid[]) AND `+labelAvailable(), scopeArgs(scope, riskID, labelIDs)...)
	if err != nil {
		return fmt.Errorf("set risk labels error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count != int64(len(labelIDs)) {
		return errors.Join(thunderdome.ErrRiskLabelInvalid, err)
	}

	return nil
}

// addLabels gives each risk the labels it has that its register offers, by name
func (s *Service) addLabels(ctx context.Context, risks ...*thunderdome.Risk) error {
	byID := make(map[string]*thunderdome.Risk, len(risks))
	ids := make([]string, 0, len(risks))
	for _, r := range risks {
		r.Labels = make([]*thunderdome.RiskLabel, 0)
		byID[r.ID] = r
		ids = append(ids, r.ID)
	}
	if len(ids) == 0 {
		return nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT r.id, l.id, l.name, l.color, `+labelKind+` FROM thunderdome.risk_label_link k
		JOIN thunderdome.risk r ON r.id = k.risk_id
		JOIN thunderdome.risk_label l ON l.id = k.label_id
		WHERE r.id = ANY($1::text[]::uuid[]) AND `+labelAvailable()+` ORDER BY lower(l.name), l.id`, ids)
	if err != nil {
		return fmt.Errorf("list labels of risks error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var riskID string
		l := &thunderdome.RiskLabel{}
		if err := rows.Scan(&riskID, &l.ID, &l.Name, &l.Color, &l.Kind); err != nil {
			return fmt.Errorf("scan label of risk error: %w", err)
		}
		byID[riskID].Labels = append(byID[riskID].Labels, l)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list labels of risks error: %w", err)
	}

	return nil
}

// countRemovedLabels sets how many of the risk's labels moving it to each target would remove
func (s *Service) countRemovedLabels(ctx context.Context, riskID string, targets []*thunderdome.RiskSource) error {
	for _, target := range targets {
		scope := scopeOf(target.Kind, target.ID)
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.risk_label_link k
			JOIN thunderdome.risk_label l ON l.id = k.label_id CROSS JOIN `+scopeRow+`
			WHERE k.risk_id = $5 AND NOT COALESCE(`+labelAvailable()+`, FALSE)`, scopeArgs(scope, riskID)...,
		).Scan(&target.LabelsRemoved); err != nil {
			return fmt.Errorf("count removed risk labels error: %w", err)
		}
	}

	return nil
}

// removeDisallowedLabels takes off a moved risk the labels where it now is doesn't offer
func removeDisallowedLabels(ctx context.Context, tx *sql.Tx, riskID string) error {
	if _, err := tx.ExecContext(ctx, strings.TrimSpace(
		`DELETE FROM thunderdome.risk_label_link k USING thunderdome.risk r, thunderdome.risk_label l
		WHERE k.risk_id = $1 AND r.id = k.risk_id AND l.id = k.label_id
			AND NOT COALESCE(`+labelAvailable()+`, FALSE)`), riskID,
	); err != nil {
		return fmt.Errorf("remove risk labels error: %w", err)
	}

	return nil
}
