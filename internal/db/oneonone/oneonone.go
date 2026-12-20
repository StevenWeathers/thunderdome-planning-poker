// Package oneonone keeps the 1:1s between two people. Only those two ever read one: being an admin, or further up a
// reporting line, shows nothing.
package oneonone

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the PostgreSQL implementation of the 1:1 data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// on is true while the user has 1:1s in the organization
func on(user string, org string) string {
	return db.MemberHasFeature(thunderdome.ScopeFeatureOneOnOnes, user, org)
}

// writer is true while the user has 1:1s in the organization and is more than a viewer of it
func writer(user string, org string) string {
	return `(` + on(user, org) + ` AND NOT EXISTS (SELECT 1 FROM thunderdome.active_organization_user vw
		WHERE vw.organization_id = ` + org + ` AND vw.user_id = ` + user + ` AND vw.role = 'VIEWER'))`
}

// linked is true while one of the two reports to, or is supported by, the other
func linked(org string, a string, b string) string {
	return `EXISTS (SELECT 1 FROM ` + db.FeedbackLinks + `
		WHERE l.organization_id = ` + org + ` AND l.ended_at IS NULL
			AND ((l.user_id = ` + a + ` AND l.lead_id = ` + b + `) OR (l.user_id = ` + b + ` AND l.lead_id = ` + a + `)))`
}

// unlinked is true of the 1:1 o when a reporting link between the two has ended since they agreed to it
func unlinked(o string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link ul
		WHERE ul.organization_id = ` + o + `.organization_id AND ul.ended_at > ` + o + `.agreed_at
			AND ((ul.user_id = ` + o + `.first_user_id AND ul.lead_id = ` + o + `.second_user_id)
				OR (ul.user_id = ` + o + `.second_user_id AND ul.lead_id = ` + o + `.first_user_id)))`
}

// writable is true of the 1:1 o while it takes changes
func writable(o string) string {
	return `(` + o + `.status = 'active'
		AND (` + linked(o+".organization_id", o+".first_user_id", o+".second_user_id") + `
			OR (` + o + `.basis = 'agreed' AND NOT ` + unlinked(o) + `))
		AND ` + writer(o+".first_user_id", o+".organization_id") + `
		AND ` + writer(o+".second_user_id", o+".organization_id") + `)`
}

// mine is true of the 1:1 o that the user, $1, can read
func mine(o string) string {
	return `(` + o + `.first_user_id = $1::uuid OR ` + o + `.second_user_id = $1::uuid) AND ` +
		on("$1::uuid", o+".organization_id")
}

// Organizations lists the organizations the user has 1:1s in
func (s *Service) Organizations(ctx context.Context, userID string) ([]*thunderdome.OneOnOneOrganization, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id, COALESCE(o.name, ''), m.role <> 'VIEWER'
		FROM thunderdome.organization o
		JOIN thunderdome.active_organization_user m ON m.organization_id = o.id AND m.user_id = $1
		WHERE `+on("$1::uuid", "o.id")+` ORDER BY lower(o.name), o.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list one on one organizations error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.OneOnOneOrganization, 0)
	for rows.Next() {
		o := &thunderdome.OneOnOneOrganization{}
		if err := rows.Scan(&o.ID, &o.Name, &o.CanWrite); err != nil {
			return nil, fmt.Errorf("scan one on one organization error: %w", err)
		}
		found = append(found, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list one on one organizations error: %w", err)
	}

	return found, nil
}

// People lists who the user can start a 1:1 with in the organization
func (s *Service) People(ctx context.Context, userID string, orgID string) ([]*thunderdome.OneOnOnePerson, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id, COALESCE(u.name, ''), `+linked("$2::uuid", "$1::uuid", "u.id")+`
		FROM thunderdome.active_organization_user m JOIN thunderdome.users u ON u.id = m.user_id
		WHERE m.organization_id = $2::uuid AND m.user_id <> $1::uuid AND u.disabled IS NOT TRUE
			AND `+writer("m.user_id", "$2::uuid")+` AND `+writer("$1::uuid", "$2::uuid")+`
			AND NOT EXISTS (SELECT 1 FROM thunderdome.one_on_one e WHERE e.organization_id = $2::uuid
				AND ((e.first_user_id = $1::uuid AND e.second_user_id = u.id)
					OR (e.first_user_id = u.id AND e.second_user_id = $1::uuid))
				-- one that is running, or a request that still needs an answer
				AND (`+writable("e")+` OR (e.status = 'requested' AND NOT `+linked("$2::uuid", "$1::uuid", "u.id")+`)))
		ORDER BY 3 DESC, lower(u.name), u.id`, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("list one on one people error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.OneOnOnePerson, 0)
	for rows.Next() {
		p := &thunderdome.OneOnOnePerson{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Linked); err != nil {
			return nil, fmt.Errorf("scan one on one person error: %w", err)
		}
		found = append(found, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list one on one people error: %w", err)
	}

	return found, nil
}

func (s *Service) list(ctx context.Context, q queryer, where string, args ...any) ([]*thunderdome.OneOnOne, error) {
	rows, err := q.QueryContext(ctx, `SELECT e.id, e.organization_id, COALESCE(org.name, ''),
			COALESCE(u.id::text, ''), COALESCE(u.name, ''), e.frequency, e.status = 'requested',
			COALESCE(e.requested_by = $1::uuid, FALSE), `+writable("e")+`,
			COALESCE((SELECT to_char(mt.meeting_date, 'YYYY-MM-DD') FROM thunderdome.one_on_one_meeting mt
				WHERE mt.one_on_one_id = e.id AND mt.closed_at IS NULL), ''),
			COALESCE((SELECT to_char(max(mt.meeting_date), 'YYYY-MM-DD') FROM thunderdome.one_on_one_meeting mt
				WHERE mt.one_on_one_id = e.id AND mt.closed_at IS NOT NULL), ''),
			(SELECT count(*) FROM thunderdome.one_on_one_item i
				JOIN thunderdome.one_on_one_meeting mt ON mt.id = i.meeting_id
				WHERE mt.one_on_one_id = e.id AND mt.closed_at IS NULL AND i.kind = 'topic' AND NOT i.done),
			-- actions left when the last meeting was held stay open where none has followed
			(SELECT count(*) FROM thunderdome.one_on_one_item i
				WHERE i.kind = 'action' AND NOT i.done AND i.meeting_id = (SELECT mt.id
					FROM thunderdome.one_on_one_meeting mt WHERE mt.one_on_one_id = e.id
					ORDER BY mt.closed_at DESC NULLS FIRST, mt.id LIMIT 1))
		FROM thunderdome.one_on_one e
		JOIN thunderdome.organization org ON org.id = e.organization_id
		LEFT JOIN thunderdome.users u
			ON u.id = CASE WHEN e.first_user_id = $1::uuid THEN e.second_user_id ELSE e.first_user_id END
		WHERE `+mine("e")+where+` ORDER BY lower(u.name), e.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list one on ones error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.OneOnOne, 0)
	for rows.Next() {
		o := &thunderdome.OneOnOne{}
		if err := rows.Scan(&o.ID, &o.OrganizationID, &o.OrganizationName, &o.OtherID, &o.OtherName, &o.Frequency,
			&o.Requested, &o.RequestedByMe, &o.CanWrite, &o.NextDate,
			&o.LastDate, &o.OpenTopics, &o.OpenActions); err != nil {
			return nil, fmt.Errorf("scan one on one error: %w", err)
		}
		found = append(found, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list one on ones error: %w", err)
	}

	return found, nil
}

// List gets the user's 1:1s
func (s *Service) List(ctx context.Context, userID string) ([]*thunderdome.OneOnOne, error) {
	return s.list(ctx, s.DB, "", userID)
}

func (s *Service) one(ctx context.Context, q queryer, userID string, id string) (*thunderdome.OneOnOne, error) {
	if uuid.Validate(id) != nil {
		return nil, thunderdome.ErrOneOnOneNotFound
	}
	found, err := s.list(ctx, q, ` AND e.id = $2`, userID, id)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, thunderdome.ErrOneOnOneNotFound
	}

	return found[0], nil
}

// Create starts a 1:1 with someone, returning its ID. Those linked by who reports to whom start at once, others once
// the other agrees. One whose link has ended is taken up again, keeping its past.
func (s *Service) Create(ctx context.Context, userID string, orgID string, otherID string, frequency string,
	date string,
) (string, error) {
	if !thunderdome.ValidOneOnOneFrequency(frequency) || userID == otherID {
		return "", thunderdome.ErrOneOnOneInvalid
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return "", thunderdome.ErrOneOnOneInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("create one on one begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var allowed, isLinked bool
	if err := tx.QueryRowContext(ctx, `SELECT `+writer("$1::uuid", "$3::uuid")+` AND `+writer("$2::uuid", "$3::uuid")+
		`, `+linked("$3::uuid", "$1::uuid", "$2::uuid"), userID, otherID, orgID).Scan(&allowed, &isLinked); err != nil {
		return "", fmt.Errorf("check one on one people error: %w", err)
	}
	if !allowed {
		return "", thunderdome.ErrOneOnOneUnavailable
	}
	basis, status, requestedBy := "reporting", "active", ""
	if !isLinked {
		basis, status, requestedBy = "agreed", "requested", userID
	}

	var id string
	var open bool
	err = tx.QueryRowContext(ctx, `SELECT e.id, `+writable("e")+` OR (e.status = 'requested' AND NOT $4::boolean)
		FROM thunderdome.one_on_one e WHERE e.organization_id = $3 AND ((e.first_user_id = $1 AND e.second_user_id = $2)
			OR (e.first_user_id = $2 AND e.second_user_id = $1)) FOR UPDATE OF e`, userID, otherID, orgID, isLinked).Scan(&id, &open)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		err = tx.QueryRowContext(ctx, `INSERT INTO thunderdome.one_on_one (organization_id, first_user_id,
				second_user_id, requested_by, basis, status, frequency)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING id`,
			orgID, userID, otherID, requestedBy, basis, status, frequency).Scan(&id)
		// the other started one at the same moment
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrOneOnOneExists
		}
	case err == nil && open:
		return "", thunderdome.ErrOneOnOneExists
	case err == nil:
		_, err = tx.ExecContext(ctx, `UPDATE thunderdome.one_on_one SET basis = $2, status = $3,
			requested_by = NULLIF($4, '')::uuid, frequency = $5, agreed_at = NOW() WHERE id = $1`, id, basis, status, requestedBy, frequency)
	}
	if err != nil {
		return "", fmt.Errorf("create one on one error: %w", err)
	}
	// a meeting left open keeps its date until the other has agreed
	err = addMeeting(ctx, tx, id, date)
	if errors.Is(err, thunderdome.ErrOneOnOneExists) {
		err = nil
		if status == "active" {
			_, err = tx.ExecContext(ctx, `UPDATE thunderdome.one_on_one_meeting SET meeting_date = $2
				WHERE one_on_one_id = $1 AND closed_at IS NULL`, id, date)
		}
	}
	if err != nil {
		return "", fmt.Errorf("create one on one meeting error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("create one on one commit error: %w", err)
	}

	return id, nil
}

// Accept agrees to a 1:1 the other asked for
func (s *Service) Accept(ctx context.Context, userID string, id string) error {
	o, err := s.one(ctx, s.DB, userID, id)
	if err != nil {
		return err
	}
	if !o.Requested || o.RequestedByMe {
		return thunderdome.ErrOneOnOneNotFound
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.one_on_one e SET status = 'active', requested_by = NULL,
			agreed_at = NOW()
		WHERE e.id = $1 AND e.status = 'requested' AND `+writer("e.first_user_id", "e.organization_id")+`
			AND `+writer("e.second_user_id", "e.organization_id"), id)
	if err != nil {
		return fmt.Errorf("accept one on one error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrOneOnOneUnavailable, err)
	}

	return nil
}

// Refuse declines or takes back a request. One with a past keeps it, to read.
func (s *Service) Refuse(ctx context.Context, userID string, id string) error {
	o, err := s.one(ctx, s.DB, userID, id)
	if err != nil {
		return err
	}
	if !o.Requested {
		return thunderdome.ErrOneOnOneNotFound
	}
	// with nothing held or written there is nothing to keep
	if _, err := s.DB.ExecContext(ctx, `WITH gone AS (
			DELETE FROM thunderdome.one_on_one e WHERE e.id = $1 AND e.status = 'requested'
				AND NOT EXISTS (SELECT 1 FROM thunderdome.one_on_one_meeting mt WHERE mt.one_on_one_id = e.id
					AND (mt.closed_at IS NOT NULL
						OR EXISTS (SELECT 1 FROM thunderdome.one_on_one_item i WHERE i.meeting_id = mt.id)
						OR EXISTS (SELECT 1 FROM thunderdome.one_on_one_note n WHERE n.meeting_id = mt.id)))
			RETURNING e.id
		)
		UPDATE thunderdome.one_on_one SET status = 'active', basis = 'reporting', requested_by = NULL, frequency = ''
		WHERE id = $1 AND status = 'requested' AND id NOT IN (SELECT id FROM gone)`, id); err != nil {
		return fmt.Errorf("refuse one on one error: %w", err)
	}

	return nil
}

// change runs a change to a 1:1 that takes changes, holding it against others
func (s *Service) change(ctx context.Context, userID string, id string, do func(tx *sql.Tx) error) error {
	if uuid.Validate(id) != nil {
		return thunderdome.ErrOneOnOneNotFound
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("change one on one begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var takes bool
	err = tx.QueryRowContext(ctx, `SELECT `+writable("e")+` FROM thunderdome.one_on_one e
		WHERE e.id = $2 AND `+mine("e")+` FOR UPDATE OF e`, userID, id).Scan(&takes)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrOneOnOneNotFound
	}
	if err != nil {
		return fmt.Errorf("lock one on one error: %w", err)
	}
	if !takes {
		return thunderdome.ErrOneOnOneReadOnly
	}
	if err := do(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("change one on one commit error: %w", err)
	}

	return nil
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return fmt.Errorf("change one on one error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrOneOnOneNotFound, err)
	}

	return nil
}

// SetFrequency changes how often a 1:1 recurs
func (s *Service) SetFrequency(ctx context.Context, userID string, id string, frequency string) error {
	if !thunderdome.ValidOneOnOneFrequency(frequency) {
		return thunderdome.ErrOneOnOneInvalid
	}

	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		return changed(tx.ExecContext(ctx, `UPDATE thunderdome.one_on_one SET frequency = $2 WHERE id = $1`,
			id, frequency))
	})
}

// addMeeting opens a meeting, carrying over the actions left unfinished at the last
func addMeeting(ctx context.Context, tx *sql.Tx, id string, date string) error {
	var meetingID string
	err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.one_on_one_meeting (one_on_one_id, meeting_date)
		VALUES ($1, $2) ON CONFLICT (one_on_one_id) WHERE closed_at IS NULL DO NOTHING RETURNING id`, id, date,
	).Scan(&meetingID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrOneOnOneExists
	}
	if err != nil {
		return fmt.Errorf("add one on one meeting error: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.one_on_one_item
			(meeting_id, kind, content, author_id, assignee_id, ref_type, ref_id)
		SELECT $2, kind, content, author_id, assignee_id, ref_type, ref_id FROM thunderdome.one_on_one_item
		WHERE kind = 'action' AND NOT done AND meeting_id = (SELECT m.id FROM thunderdome.one_on_one_meeting m
			WHERE m.one_on_one_id = $1 AND m.closed_at IS NOT NULL ORDER BY m.closed_at DESC, m.id LIMIT 1)
		ORDER BY position`, id, meetingID); err != nil {
		return fmt.Errorf("carry over actions error: %w", err)
	}

	return nil
}

// AddMeeting plans the next meeting, where none is open
func (s *Service) AddMeeting(ctx context.Context, userID string, id string, date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return thunderdome.ErrOneOnOneInvalid
	}

	return s.change(ctx, userID, id, func(tx *sql.Tx) error { return addMeeting(ctx, tx, id, date) })
}

// SetMeetingDate moves the open meeting
func (s *Service) SetMeetingDate(ctx context.Context, userID string, id string, meetingID string, date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return thunderdome.ErrOneOnOneInvalid
	}

	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		return changed(tx.ExecContext(ctx, `UPDATE thunderdome.one_on_one_meeting SET meeting_date = $3
			WHERE one_on_one_id = $1 AND id = $2 AND closed_at IS NULL`, id, meetingID, date))
	})
}

// CloseMeeting marks a meeting held, and plans the next of one that recurs
func (s *Service) CloseMeeting(ctx context.Context, userID string, id string, meetingID string) error {
	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		var held time.Time
		var frequency string
		err := tx.QueryRowContext(ctx, `UPDATE thunderdome.one_on_one_meeting m SET closed_at = NOW()
			FROM thunderdome.one_on_one e
			WHERE m.one_on_one_id = $1 AND m.id = $2 AND m.closed_at IS NULL AND e.id = m.one_on_one_id
			RETURNING m.meeting_date, e.frequency`, id, meetingID).Scan(&held, &frequency)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrOneOnOneNotFound
		}
		if err != nil {
			return fmt.Errorf("close one on one meeting error: %w", err)
		}
		if frequency == "" {
			return nil
		}
		today := time.Now().UTC().Truncate(24 * time.Hour)

		return addMeeting(ctx, tx, id, thunderdome.NextOneOnOneDate(held, frequency, today).Format(time.DateOnly))
	})
}

// openMeeting confirms the meeting is the 1:1's and still open
func openMeeting(ctx context.Context, tx *sql.Tx, id string, meetingID string) error {
	var open bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.one_on_one_meeting
		WHERE one_on_one_id = $1 AND id::text = $2 AND closed_at IS NULL)`, id, meetingID).Scan(&open); err != nil {
		return fmt.Errorf("check one on one meeting error: %w", err)
	}
	if !open {
		return thunderdome.ErrOneOnOneNotFound
	}

	return nil
}

// assignee confirms an action is given to one of the two, or nobody
func assignee(ctx context.Context, tx *sql.Tx, id string, input thunderdome.OneOnOneItemInput) error {
	if input.AssigneeID == "" {
		return nil
	}
	var one bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.one_on_one
		WHERE id = $1 AND (first_user_id::text = $2 OR second_user_id::text = $2))`, id, input.AssigneeID,
	).Scan(&one); err != nil {
		return fmt.Errorf("check one on one assignee error: %w", err)
	}
	if !one || input.Kind != thunderdome.OneOnOneAction {
		return thunderdome.ErrOneOnOneInvalid
	}

	return nil
}

// AddItem puts a topic or action on the open meeting. The input must be normalized. What is brought to talk about must
// be something both can read.
func (s *Service) AddItem(ctx context.Context, userID string, id string, meetingID string,
	input thunderdome.OneOnOneItemInput,
) error {
	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		if err := openMeeting(ctx, tx, id, meetingID); err != nil {
			return err
		}
		if err := assignee(ctx, tx, id, input); err != nil {
			return err
		}
		if input.RefType != "" {
			points, err := talkingPoints(ctx, tx, userID, id, input.RefType, input.RefID)
			if err != nil {
				return err
			}
			if len(points) == 0 {
				return thunderdome.ErrOneOnOneInvalid
			}
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM thunderdome.one_on_one_item WHERE meeting_id = $1`,
			meetingID).Scan(&count); err != nil {
			return fmt.Errorf("count one on one items error: %w", err)
		}
		if count >= thunderdome.OneOnOneMaxItems {
			return thunderdome.ErrOneOnOneFull
		}

		return changed(tx.ExecContext(ctx, `INSERT INTO thunderdome.one_on_one_item
				(meeting_id, kind, content, author_id, assignee_id, ref_type, ref_id)
			VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6, NULLIF($7, '')::uuid)`,
			meetingID, input.Kind, input.Content, userID, input.AssigneeID, input.RefType, input.RefID))
	})
}

// SetItemDone ticks or unticks an item of the open meeting, which either of the two may
func (s *Service) SetItemDone(ctx context.Context, userID string, id string, meetingID string, itemID string,
	done bool,
) error {
	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		if err := openMeeting(ctx, tx, id, meetingID); err != nil {
			return err
		}

		return changed(tx.ExecContext(ctx, `UPDATE thunderdome.one_on_one_item SET done = $3
			WHERE meeting_id = $1 AND id::text = $2`, meetingID, itemID, done))
	})
}

// DeleteItem removes an item of the open meeting that the user added
func (s *Service) DeleteItem(ctx context.Context, userID string, id string, meetingID string, itemID string) error {
	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		if err := openMeeting(ctx, tx, id, meetingID); err != nil {
			return err
		}

		return changed(tx.ExecContext(ctx, `DELETE FROM thunderdome.one_on_one_item
			WHERE meeting_id = $1 AND id::text = $2 AND author_id = $3`, meetingID, itemID, userID))
	})
}

// SaveNote keeps the user's private note of a meeting, open or held. An empty one is removed.
func (s *Service) SaveNote(ctx context.Context, userID string, id string, meetingID string, content string) error {
	content = strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(content, "\x00", ""), ""))
	if utf8.RuneCountInString(content) > thunderdome.OneOnOneNoteMaxLength {
		return thunderdome.ErrOneOnOneInvalid
	}

	return s.change(ctx, userID, id, func(tx *sql.Tx) error {
		var found bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.one_on_one_meeting
			WHERE one_on_one_id = $1 AND id::text = $2)`, id, meetingID).Scan(&found); err != nil {
			return fmt.Errorf("check one on one meeting error: %w", err)
		}
		if !found {
			return thunderdome.ErrOneOnOneNotFound
		}
		query := `INSERT INTO thunderdome.one_on_one_note (meeting_id, user_id, content) VALUES ($1, $2, $3)
			ON CONFLICT (meeting_id, user_id) DO UPDATE SET content = $3, updated_at = NOW()`
		args := []any{meetingID, userID, content}
		if content == "" {
			query = `DELETE FROM thunderdome.one_on_one_note WHERE meeting_id = $1 AND user_id = $2`
			args = args[:2]
		}
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return fmt.Errorf("save one on one note error: %w", err)
		}

		return nil
	})
}

// Get reads one of the user's 1:1s with its latest meetings, their items and the user's own notes
func (s *Service) Get(ctx context.Context, userID string, id string) (*thunderdome.OneOnOneDetail, error) {
	o, err := s.one(ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}
	detail := &thunderdome.OneOnOneDetail{OneOnOne: *o, Meetings: make([]*thunderdome.OneOnOneMeeting, 0)}

	rows, err := s.DB.QueryContext(ctx, `SELECT m.id, to_char(m.meeting_date, 'YYYY-MM-DD'), m.closed_at IS NOT NULL,
			COALESCE(n.content, '')
		FROM thunderdome.one_on_one_meeting m
		LEFT JOIN thunderdome.one_on_one_note n ON n.meeting_id = m.id AND n.user_id = $2
		WHERE m.one_on_one_id = $1 ORDER BY m.closed_at DESC NULLS FIRST, m.id LIMIT $3`,
		id, userID, thunderdome.OneOnOneMeetingsLimit)
	if err != nil {
		return nil, fmt.Errorf("list one on one meetings error: %w", err)
	}
	defer rows.Close()

	byID := make(map[string]*thunderdome.OneOnOneMeeting)
	ids := make([]string, 0)
	for rows.Next() {
		m := &thunderdome.OneOnOneMeeting{Items: make([]*thunderdome.OneOnOneItem, 0)}
		if err := rows.Scan(&m.ID, &m.Date, &m.Closed, &m.Note); err != nil {
			return nil, fmt.Errorf("scan one on one meeting error: %w", err)
		}
		detail.Meetings = append(detail.Meetings, m)
		byID[m.ID] = m
		ids = append(ids, m.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list one on one meetings error: %w", err)
	}

	items, err := s.DB.QueryContext(ctx, `SELECT meeting_id, id, kind, content, COALESCE(author_id::text, ''),
			COALESCE(assignee_id::text, ''), done, ref_type, COALESCE(ref_id::text, '')
		FROM thunderdome.one_on_one_item WHERE meeting_id = ANY($1::text[]::uuid[]) ORDER BY position`, ids)
	if err != nil {
		return nil, fmt.Errorf("list one on one items error: %w", err)
	}
	defer items.Close()

	type ref struct{ kind, id string }
	refs := make(map[ref][]*thunderdome.OneOnOneItem)
	for items.Next() {
		var meetingID, refID string
		item := &thunderdome.OneOnOneItem{}
		if err := items.Scan(&meetingID, &item.ID, &item.Kind, &item.Content, &item.AuthorID, &item.AssigneeID,
			&item.Done, &item.RefType, &refID); err != nil {
			return nil, fmt.Errorf("scan one on one item error: %w", err)
		}
		byID[meetingID].Items = append(byID[meetingID].Items, item)
		if item.RefType != "" {
			refs[ref{item.RefType, refID}] = append(refs[ref{item.RefType, refID}], item)
		}
	}
	if err := items.Err(); err != nil {
		return nil, fmt.Errorf("list one on one items error: %w", err)
	}

	// each is named only to a reader who can still open it
	for r, named := range refs {
		var title string
		err := s.DB.QueryRowContext(ctx, refSelect(r.kind, "$1::uuid", "$1::uuid", false)+` AND x.id = $2`, userID, r.id).Scan(new(string), &title)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("name talking point error: %w", err)
		}
		for _, item := range named {
			item.RefTitle = title
		}
	}

	return detail, nil
}
