package objective

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/riskref"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *Service) riskFilter(viewer thunderdome.ItemViewer) riskref.Filter {
	return riskref.Filter{Viewer: viewerParam(viewer), ProjectsOff: s.ProjectsOff}
}

// ListInitiativeRisks gets the risks linked to an initiative that the viewer can view
func (s *Service) ListInitiativeRisks(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string,
) ([]*thunderdome.RiskRef, error) {
	if _, err := getInitiative(ctx, s.DB, scope, viewer, initiativeID); err != nil {
		return nil, err
	}
	found, err := riskref.List(ctx, s.DB, "initiative_risk", "initiative_id", []string{initiativeID},
		s.riskFilter(viewer))
	if err != nil {
		return nil, err
	}
	if risks := found[initiativeID]; risks != nil {
		return risks, nil
	}

	return make([]*thunderdome.RiskRef, 0), nil
}

// LinkInitiativeRisk links a risk the owner holds to one of its initiatives, for an admin of the owner
func (s *Service) LinkInitiativeRisk(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, riskID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	if _, err := getInitiative(ctx, s.DB, scope, viewer, initiativeID); err != nil {
		return err
	}
	if _, err := uuid.Parse(riskID); err != nil {
		return thunderdome.ErrRiskLinkInvalid
	}

	return riskref.Link(ctx, s.DB, "initiative_risk", "initiative_id", initiativeID, column, ownerID, riskID, false,
		s.riskFilter(viewer))
}

// UnlinkInitiativeRisk removes a risk from an initiative
func (s *Service) UnlinkInitiativeRisk(ctx context.Context, scope thunderdome.InitiativeScope,
	viewer thunderdome.ItemViewer, initiativeID string, riskID string,
) error {
	if _, err := getInitiative(ctx, s.DB, scope, viewer, initiativeID); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.initiative_risk WHERE initiative_id = $1 AND risk_id = $2`, initiativeID, riskID,
	); err != nil {
		return fmt.Errorf("unlink initiative risk error: %w", err)
	}

	return nil
}
