package oneonone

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

// titleLength is how much of a message names it on an agenda
var titleLength = fmt.Sprint(thunderdome.OneOnOneTitleLength)

// refSelect selects the ID and title of what of the kind both users, named by SQL expressions, can read, one of them
// having a part in it where theirs is set. A WHERE clause is open for more conditions.
func refSelect(kind string, a string, b string, theirs bool) string {
	part := func(condition string) string {
		if theirs {
			return condition + ` AND `
		}

		return ""
	}
	switch kind {
	case thunderdome.OneOnOneRefGrowth:
		readable := func(user string) string { return db.GrowthReadable("x.organization_id", "x.user_id", user) }

		return `SELECT x.id, x.title FROM thunderdome.growth_action x
			WHERE ` + part(`x.user_id IN (`+a+`, `+b+`)`) + readable(a) + ` AND ` + readable(b)
	case thunderdome.OneOnOneRefGoal:
		return `SELECT x.id, x.title FROM thunderdome.goal x
			WHERE ` + part(`x.user_id IN (`+a+`, `+b+`)`) + db.GoalReadable("x", a) + ` AND ` + db.GoalReadable("x", b)
	case thunderdome.OneOnOneRefShoutout:
		audiences := make([]string, 0)
		for _, rules := range db.FeatureAudiences(thunderdome.ScopeFeatureShoutouts) {
			member := func(user string) string {
				return `EXISTS (SELECT 1 FROM thunderdome.` + rules.Members + ` sm WHERE sm.` + rules.Column +
					` = a.id AND sm.user_id = ` + user + `)`
			}
			audiences = append(audiences, `EXISTS (SELECT 1 FROM thunderdome.`+rules.Table+` a WHERE a.id = x.`+
				rules.Column+` AND `+rules.Enabled+` AND `+member(a)+` AND `+member(b)+`)`)
		}

		return `SELECT x.id, left(x.message, ` + titleLength + `) FROM thunderdome.shoutout x
			WHERE ` + part(`(x.author_id IN (`+a+`, `+b+`) OR EXISTS (SELECT 1 FROM thunderdome.shoutout_recipient r
			WHERE r.shoutout_id = x.id AND r.user_id IN (`+a+`, `+b+`)))`) + `EXISTS (SELECT 1 FROM thunderdome.shoutout_recipient r WHERE r.shoutout_id = x.id
					AND r.hidden_date IS NULL)
				AND (` + strings.Join(audiences, " OR ") + `)`
	default:
		// only what each has written or already opened, so that bringing it shows nobody anything new
		reads := func(user string) string {
			return `(x.author_id = ` + user + `
				OR (x.recipient_id = ` + user + ` AND x.read_date IS NOT NULL AND ` + db.AboutFeedbackCurrent("x", user) + `)
				OR (` + db.SharedFeedbackCurrent("x", user) + ` AND EXISTS (SELECT 1 FROM thunderdome.private_feedback_share fs
					WHERE fs.feedback_id = x.id AND fs.user_id = ` + user + ` AND fs.read_date IS NOT NULL)))`
		}

		return `SELECT x.id, left(x.message, ` + titleLength + `) FROM thunderdome.private_feedback x
			WHERE ` + reads(a) + ` AND ` + reads(b)
	}
}

// talkingPoints lists what of the kind can be put on the 1:1's agenda, only the one with the ID when it is given
func talkingPoints(ctx context.Context, q queryer, userID string, id string, kind string, refID string,
) ([]*thunderdome.OneOnOneTalkingPoint, error) {
	found := make([]*thunderdome.OneOnOneTalkingPoint, 0)
	var other sql.NullString
	err := q.QueryRowContext(ctx, `SELECT CASE WHEN first_user_id = $1 THEN second_user_id ELSE first_user_id END
		FROM thunderdome.one_on_one WHERE id = $2 AND (first_user_id = $1 OR second_user_id = $1)`, userID, id,
	).Scan(&other)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !other.Valid) {
		return found, nil
	}
	if err != nil {
		return nil, fmt.Errorf("talking point people error: %w", err)
	}

	query := refSelect(kind, "$1::uuid", "$2::uuid", true)
	args := []any{userID, other.String}
	if refID != "" {
		if uuid.Validate(refID) != nil {
			return found, nil
		}
		query += ` AND x.id = $3`
		args = append(args, refID)
	}
	rows, err := q.QueryContext(ctx, query+` ORDER BY 2, 1 LIMIT `+fmt.Sprint(thunderdome.OneOnOneTalkingPointsLimit), args...)
	if err != nil {
		return nil, fmt.Errorf("list talking points error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		point := &thunderdome.OneOnOneTalkingPoint{Type: kind}
		if err := rows.Scan(&point.ID, &point.Title); err != nil {
			return nil, fmt.Errorf("scan talking point error: %w", err)
		}
		found = append(found, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list talking points error: %w", err)
	}

	return found, nil
}

// TalkingPoints lists what can be brought to a 1:1 of the user's: goals, growth actions, shoutouts and feedback both can read
func (s *Service) TalkingPoints(ctx context.Context, userID string, id string,
) ([]*thunderdome.OneOnOneTalkingPoint, error) {
	o, err := s.one(ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}
	found := make([]*thunderdome.OneOnOneTalkingPoint, 0)
	if !o.CanWrite {
		return found, nil
	}
	for _, kind := range []string{
		thunderdome.OneOnOneRefGoal, thunderdome.OneOnOneRefGrowth, thunderdome.OneOnOneRefShoutout,
		thunderdome.OneOnOneRefFeedback,
	} {
		points, err := talkingPoints(ctx, s.DB, userID, id, kind, "")
		if err != nil {
			return nil, err
		}
		found = append(found, points...)
	}

	return found, nil
}
