package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/riskref"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// initiativeRefs selects initiatives `i` as they are told of on a risk, to be narrowed by joins and conditions
const initiativeRefs = `SELECT i.id, i.title, i.status, COALESCE(i.team_id::text, ''),
		COALESCE(i.department_id::text, ''),
		COALESCE(i.organization_id::text, d.organization_id::text, t.organization_id::text, td.organization_id::text, '')
	FROM thunderdome.initiative i
	LEFT JOIN thunderdome.organization_department d ON d.id = i.department_id
	LEFT JOIN thunderdome.team t ON t.id = i.team_id
	LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id `

func (s *Service) initiativeRefs(ctx context.Context, query string, args ...any,
) ([]*thunderdome.RiskInitiative, error) {
	rows, err := s.DB.QueryContext(ctx, initiativeRefs+query, args...)
	if err != nil {
		return nil, fmt.Errorf("list risk initiatives error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.RiskInitiative, 0)
	for rows.Next() {
		i := &thunderdome.RiskInitiative{}
		if err := rows.Scan(&i.ID, &i.Title, &i.Status, &i.TeamID, &i.DepartmentID, &i.OrganizationID); err != nil {
			return nil, fmt.Errorf("scan risk initiative error: %w", err)
		}
		found = append(found, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk initiatives error: %w", err)
	}

	return found, nil
}

// ListRiskInitiatives gets the initiatives a risk is linked to that the actor can view, and how many more there are
func (s *Service) ListRiskInitiatives(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.RiskInitiatives, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}

	found, err := s.initiativeRefs(ctx,
		`JOIN thunderdome.initiative_risk l ON l.initiative_id = i.id AND l.risk_id = $1
		WHERE `+objective.Readable("i", "$2")+` ORDER BY lower(i.title), i.id`, riskID, viewerParam(actor))
	if err != nil {
		return nil, err
	}
	links := &thunderdome.RiskInitiatives{Items: found, CanLink: r.CanEdit}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.initiative_risk WHERE risk_id = $1`, riskID,
	).Scan(&links.HiddenCount); err != nil {
		return nil, fmt.Errorf("count risk initiatives error: %w", err)
	}
	links.HiddenCount = max(links.HiddenCount-len(found), 0)

	return links, nil
}

// ListRiskInitiativeCandidates searches the initiatives the actor may link to a risk, by title
func (s *Service) ListRiskInitiativeCandidates(ctx context.Context, scope thunderdome.RiskScope,
	actor thunderdome.RiskActor, riskID string, search string) ([]*thunderdome.RiskInitiative, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}
	if !r.CanEdit {
		return nil, thunderdome.ErrRiskForbidden
	}
	search = strings.TrimSpace(strings.ToValidUTF8(search, ""))
	if len([]rune(search)) > thunderdome.InitiativeSearchMaxLength {
		return nil, thunderdome.ErrRiskLinkInvalid
	}

	return s.initiativeRefs(ctx,
		`JOIN thunderdome.risk r ON r.id = $1
		WHERE `+riskref.HeldBy("i")+` AND `+objective.Readable("i", "$2")+`
			AND ($3 = '' OR strpos(lower(i.title), lower($3)) > 0)
			AND NOT EXISTS (SELECT 1 FROM thunderdome.initiative_risk l WHERE l.initiative_id = i.id AND l.risk_id = r.id)
		ORDER BY lower(i.title), i.id LIMIT $4`,
		riskID, viewerParam(actor), search, linkSearchMax)
}

// LinkRiskInitiative links a risk to an initiative whose owner holds it, for those who may edit the risk
func (s *Service) LinkRiskInitiative(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, initiativeID string) error {
	if _, err := uuid.Parse(initiativeID); err != nil {
		return thunderdome.ErrRiskLinkInvalid
	}

	return s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		var found string
		err := tx.QueryRowContext(ctx,
			`SELECT i.id FROM thunderdome.initiative i JOIN thunderdome.risk r ON r.id = $1
			WHERE i.id = $2 AND `+riskref.HeldBy("i")+` AND `+objective.Readable("i", "$3"),
			r.ID, initiativeID, viewerParam(actor)).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrRiskLinkInvalid
		}
		if err != nil {
			return fmt.Errorf("check risk initiative error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.initiative_risk (initiative_id, risk_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, found, r.ID,
		); err != nil {
			return fmt.Errorf("link risk initiative error: %w", err)
		}

		return nil
	})
}

// UnlinkRiskInitiative removes an initiative from a risk
func (s *Service) UnlinkRiskInitiative(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, initiativeID string) error {
	return s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.initiative_risk l USING thunderdome.initiative i
			WHERE l.risk_id = $1 AND l.initiative_id = $2 AND i.id = l.initiative_id AND `+objective.Readable("i", "$3"),
			r.ID, initiativeID, viewerParam(actor),
		); err != nil {
			return fmt.Errorf("unlink risk initiative error: %w", err)
		}

		return nil
	})
}

// countRemovedInitiatives sets how many of the risk's initiative links moving it to each target would remove
func (s *Service) countRemovedInitiatives(ctx context.Context, riskID string, targets []*thunderdome.RiskSource) error {
	for _, target := range targets {
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.initiative_risk l
			JOIN thunderdome.initiative i ON i.id = l.initiative_id CROSS JOIN `+scopeRow+`
			WHERE l.risk_id = $5 AND NOT COALESCE(`+riskref.HeldBy("i")+`, FALSE)`,
			scopeArgs(scopeOf(target.Kind, target.ID), riskID)...,
		).Scan(&target.InitiativesRemoved); err != nil {
			return fmt.Errorf("count removed risk initiatives error: %w", err)
		}
	}

	return nil
}

// removeDisallowedInitiatives unlinks a moved risk from the initiatives whose owner no longer holds it
func removeDisallowedInitiatives(ctx context.Context, tx *sql.Tx, riskID string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.initiative_risk l USING thunderdome.risk r, thunderdome.initiative i
		WHERE l.risk_id = $1 AND r.id = l.risk_id AND i.id = l.initiative_id
			AND NOT COALESCE(`+riskref.HeldBy("i")+`, FALSE)`, riskID,
	); err != nil {
		return fmt.Errorf("remove risk initiatives error: %w", err)
	}

	return nil
}
