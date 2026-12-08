package retro

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RetroSubmitRoti keeps the score a participant gave the completed retro, replacing an earlier one of theirs
func (d *Service) RetroSubmitRoti(ctx context.Context, retroID string, userID string, score int) error {
	if score < thunderdome.RetroRotiMinScore || score > thunderdome.RetroRotiMaxScore {
		return thunderdome.ErrRetroRotiInvalid
	}

	result, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.retro_roti (retro_id, user_id, score)
		SELECT r.id, ru.user_id, $3
		FROM thunderdome.retro r
		JOIN thunderdome.retro_user ru ON ru.retro_id = r.id AND ru.user_id = $2
		WHERE r.id = $1 AND r.phase = 'completed'
		ON CONFLICT (retro_id, user_id) DO UPDATE SET score = EXCLUDED.score, updated_date = NOW();`,
		retroID, userID, score,
	)
	if err != nil {
		return fmt.Errorf("retro submit roti error: %v", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return thunderdome.ErrRetroPhaseLocked
	}

	return nil
}

// GetRetroRoti is how many gave each score, and the score the user gave, 0 when they gave none
func (d *Service) GetRetroRoti(ctx context.Context, retroID string, userID string) (thunderdome.RetroRoti, error) {
	roti := thunderdome.RetroRoti{Counts: make([]int, thunderdome.RetroRotiMaxScore)}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT score, COUNT(*) FROM thunderdome.retro_roti WHERE retro_id = $1 GROUP BY score;`, retroID)
	if err != nil {
		return roti, fmt.Errorf("get retro roti error: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var score, count int
		if err := rows.Scan(&score, &count); err != nil {
			return roti, fmt.Errorf("get retro roti scan error: %v", err)
		}
		roti.Counts[score-1] = count
	}
	if err := rows.Err(); err != nil {
		return roti, fmt.Errorf("get retro roti rows error: %v", err)
	}

	err = d.DB.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT score FROM thunderdome.retro_roti WHERE retro_id = $1 AND user_id::text = $2), 0);`,
		retroID, userID).Scan(&roti.Mine)
	if err != nil {
		return roti, fmt.Errorf("get retro roti own score error: %v", err)
	}

	return roti, nil
}
