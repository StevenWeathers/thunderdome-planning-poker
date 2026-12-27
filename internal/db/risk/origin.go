package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sessionOpen is the condition that the user $2 may open the session `s` of a kind, as entering it decides: it has no
// join code, or they own, facilitate or joined it. Being on its team doesn't get past a join code, nor does anything
// for one disabled where it belongs.
func sessionOpen(kind string) string {
	return strings.ReplaceAll(`(EXISTS (SELECT 1 FROM thunderdome.users au WHERE au.id = $2 AND au.type = 'ADMIN')
		OR COALESCE(s.join_code, '') = ''
		OR ((COALESCE(s.owner_id = $2, FALSE)
				OR EXISTS (SELECT 1 FROM thunderdome.{kind}_user j WHERE j.{kind}_id = s.id AND j.user_id = $2)
				OR EXISTS (SELECT 1 FROM thunderdome.{kind}_facilitator f WHERE f.{kind}_id = s.id AND f.user_id = $2))
			AND NOT `+db.SessionDisabled("{kind}", "s", "$2")+`))`, "{kind}", kind)
}

// createOrigin finds the session and item a new risk is raised from, giving the risk columns that keep them. The person
// must be able to open the session, so that no one ties a risk to what they can't see.
func (s *Service) createOrigin(ctx context.Context, userID string, origin *thunderdome.RiskOriginInput,
) (retroID string, storyboardID string, itemID string, err error) {
	if origin == nil {
		return "", "", "", nil
	}
	// the query is built from these, never from what was sent
	var kind, item string
	switch origin.Type {
	case thunderdome.RiskOriginRetro:
		kind, item = thunderdome.RiskOriginRetro, "thunderdome.retro_item"
		retroID = origin.SessionID
	case thunderdome.RiskOriginStoryboard:
		kind, item = thunderdome.RiskOriginStoryboard, "thunderdome.storyboard_story"
		storyboardID = origin.SessionID
	default:
		return "", "", "", thunderdome.ErrRiskOriginInvalid
	}
	for _, id := range []string{origin.SessionID, origin.ItemID} {
		if _, err := uuid.Parse(id); err != nil {
			return "", "", "", thunderdome.ErrRiskOriginInvalid
		}
	}

	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.`+kind+` s
			JOIN `+item+` i ON i.`+kind+`_id = s.id
			WHERE s.id = $1 AND i.id = $3 AND `+sessionOpen(kind)+`)`,
		origin.SessionID, userID, origin.ItemID,
	).Scan(&found); err != nil {
		return "", "", "", fmt.Errorf("check risk origin error: %w", err)
	}
	if !found {
		return "", "", "", thunderdome.ErrRiskOriginInvalid
	}

	return retroID, storyboardID, origin.ItemID, nil
}

// GetRiskOrigin gets the retro or storyboard a risk was raised in, nil when there is none or the actor can't open it
func (s *Service) GetRiskOrigin(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.RiskOrigin, error) {
	if _, err := s.GetRisk(ctx, scope, actor, riskID); err != nil {
		return nil, err
	}

	for _, kind := range []string{thunderdome.RiskOriginRetro, thunderdome.RiskOriginStoryboard} {
		var sessionID, name, itemID string
		err := s.DB.QueryRowContext(ctx,
			`SELECT s.id, s.name, COALESCE(r.origin_item_id::text, '') FROM thunderdome.risk r
			JOIN thunderdome.`+kind+` s ON s.id = r.origin_`+kind+`_id
			WHERE r.id = $1 AND `+sessionOpen(kind), riskID, actor.UserID,
		).Scan(&sessionID, &name, &itemID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("get risk origin error: %w", err)
		}
		origin := &thunderdome.RiskOrigin{Type: kind, Name: name, Path: "/" + kind + "/" + sessionID}
		// a storyboard opens on the story, a retro has nothing to open an item by
		if kind == thunderdome.RiskOriginStoryboard && itemID != "" {
			origin.Path += "?story=" + itemID
		}

		return origin, nil
	}

	return nil, nil
}
