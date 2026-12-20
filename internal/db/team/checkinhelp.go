package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CheckinHelpOffer says the user can help with the blocker of a team's check-in, which tells its author. Offering again
// changes nothing, and only those who may write to the team can offer, to a check-in of someone else that is blocked.
func (d *CheckinService) CheckinHelpOffer(ctx context.Context, teamID string, checkinID string, userID string) error {
	var authorID string
	var blocked bool
	err := d.DB.QueryRowContext(ctx,
		`SELECT tc.user_id, btrim(regexp_replace(COALESCE(tc.blockers, ''), '<[^>]*>', '', 'g')) <> ''
			OR EXISTS (SELECT 1 FROM thunderdome.team_checkin_work_item w WHERE w.checkin_id = tc.id AND w.field = 'blockers')
		FROM thunderdome.team_checkin tc
		WHERE tc.id = $1 AND tc.team_id = $2`, checkinID, teamID,
	).Scan(&authorID, &blocked)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New(errCheckinNotFound)
	}
	if err != nil {
		return fmt.Errorf("checkin help offer query error: %w", err)
	}
	if authorID == userID || !blocked {
		return thunderdome.ErrCheckinHelpInvalid
	}

	result, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_checkin_help_offer (checkin_id, user_id)
		SELECT $1, $2 WHERE EXISTS (
			SELECT 1 FROM thunderdome.active_team_user tu
			WHERE tu.team_id = $3 AND tu.user_id = $2 AND tu.role <> 'VIEWER')
		ON CONFLICT DO NOTHING`, checkinID, userID, teamID)
	if err != nil {
		return fmt.Errorf("checkin help offer error: %w", err)
	}
	added, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checkin help offer error: %w", err)
	}
	if added == 0 {
		// either already offered, or not someone who may
		var may bool
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.active_team_user tu
				WHERE tu.team_id = $1 AND tu.user_id = $2 AND tu.role <> 'VIEWER')`, teamID, userID,
		).Scan(&may); err != nil {
			return fmt.Errorf("checkin help offer error: %w", err)
		}
		if !may {
			return errors.New("REQUIRES_TEAM_USER")
		}

		return nil
	}

	notice, err := d.commentNotice(ctx, teamID, checkinID)
	if err == nil {
		notice.Type, notice.ActorID = thunderdome.NotificationTypeCheckinHelpOffered, userID
		err = notification.Notify(ctx, d.DB, notice, []string{authorID})
	}
	if err != nil {
		d.Logger.Ctx(ctx).Error("notify of checkin help offer error", zap.Error(err), zap.String("checkin_id", checkinID))
	}

	return nil
}

// CheckinHelpWithdraw takes the user's offer of help back
func (d *CheckinService) CheckinHelpWithdraw(ctx context.Context, teamID string, checkinID string, userID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team_checkin_help_offer o
		USING thunderdome.team_checkin tc
		WHERE o.checkin_id = $1 AND o.user_id = $2 AND tc.id = o.checkin_id AND tc.team_id = $3`,
		checkinID, userID, teamID,
	); err != nil {
		return fmt.Errorf("checkin help withdraw error: %w", err)
	}

	return nil
}

// addCheckinHelpOffers fills in who offered to help with each check-in, the first to offer first
func (d *CheckinService) addCheckinHelpOffers(ctx context.Context, checkins []*thunderdome.TeamCheckin) error {
	if len(checkins) == 0 {
		return nil
	}
	byID := make(map[string]*thunderdome.TeamCheckin, len(checkins))
	ids := make([]string, 0, len(checkins))
	for _, c := range checkins {
		c.HelpOffers = make([]*thunderdome.CheckinHelpOffer, 0)
		byID[c.ID] = c
		ids = append(ids, c.ID)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT o.checkin_id, o.user_id, u.name, o.created_date FROM thunderdome.team_checkin_help_offer o
		JOIN thunderdome.users u ON u.id = o.user_id
		WHERE o.checkin_id = ANY($1::text[]::uuid[]) ORDER BY o.created_date, o.user_id`, ids)
	if err != nil {
		return fmt.Errorf("list checkin help offers error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var checkinID string
		offer := &thunderdome.CheckinHelpOffer{}
		if err := rows.Scan(&checkinID, &offer.UserID, &offer.UserName, &offer.CreatedDate); err != nil {
			return fmt.Errorf("scan checkin help offer error: %w", err)
		}
		if c := byID[checkinID]; c != nil {
			c.HelpOffers = append(c.HelpOffers, offer)
		}
	}

	return rows.Err()
}
