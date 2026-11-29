package project

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AssociatePoker associates a planning poker game with a project
func (s *Service) AssociatePoker(ctx context.Context, projectID string, pokerID string) error {
	return s.associate(ctx,
		`INSERT INTO thunderdome.project_poker (poker_id, project_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		projectID, pokerID)
}

// ListPokerGames retrieves a list of planning poker games associated with a project
func (s *Service) ListPokerGames(ctx context.Context, projectID string, limit int, offset int) ([]*thunderdome.Poker, error) {
	games := make([]*thunderdome.Poker, 0)

	err := s.listSessions(ctx,
		`SELECT p.id, p.name, p.voting_mode
		FROM thunderdome.project_poker pp
		JOIN thunderdome.poker p ON p.id = pp.poker_id
		WHERE pp.project_id = $1
		ORDER BY p.created_date DESC
		LIMIT $2 OFFSET $3`,
		projectID, limit, offset,
		func(row rowScanner) error {
			game := &thunderdome.Poker{}
			if err := row.Scan(&game.ID, &game.Name, &game.VotingMode); err != nil {
				return err
			}
			games = append(games, game)

			return nil
		})
	if err != nil {
		return nil, err
	}

	return games, nil
}

// RemovePokerGame removes the association of a planning poker game with a project
func (s *Service) RemovePokerGame(ctx context.Context, projectID string, pokerID string) error {
	return s.deleteOne(ctx, fmt.Errorf("no poker game %s for project %s", pokerID, projectID),
		`DELETE FROM thunderdome.project_poker WHERE project_id = $1 AND poker_id = $2`, projectID, pokerID)
}
