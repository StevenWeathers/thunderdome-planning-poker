// Package privatefeedback keeps the private notes people send each other, and their requests for them.
package privatefeedback

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the private feedback database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// colleagues selects, as colleague(id, can_ask), who the user $1 can send feedback to: everyone else they share a
// team, department or organization with that has feedback on, and that they aren't only a viewer of. They can also
// ask those who aren't only viewers of it themselves, and so can answer.
var colleagues = func() string {
	parts := []string{}
	for _, rules := range db.FeatureAudiences(thunderdome.ScopeFeaturePrivateFeedback) {
		admin := func(user string) string { return strings.ReplaceAll(rules.Admin, "{user}", user) }
		otherViewer := strings.ReplaceAll(db.ViewerMember, "m.", "other.")
		parts = append(parts, `SELECT other.user_id AS id,
				NOT (COALESCE(`+otherViewer+`, FALSE) AND NOT `+admin("other.user_id")+`) AS can_ask
			FROM thunderdome.`+rules.Table+` a
			JOIN thunderdome.`+rules.Members+` m ON m.`+rules.Column+` = a.id AND m.user_id = $1
			JOIN thunderdome.`+rules.Members+` other ON other.`+rules.Column+` = a.id AND other.user_id <> $1
			WHERE `+rules.Enabled+` AND NOT (COALESCE(`+db.ViewerMember+`, FALSE) AND NOT `+admin("$1::uuid")+`)`)
	}

	return `(SELECT shared.id, bool_or(shared.can_ask) AS can_ask FROM (` + strings.Join(parts, " UNION ALL ") + `) shared
		JOIN thunderdome.users cu ON cu.id = shared.id
		WHERE cu.type <> 'GUEST' AND cu.disabled IS NOT TRUE
		GROUP BY shared.id) colleague`
}()

const userColumns = `u.id, COALESCE(u.name, ''), COALESCE(u.avatar, ''), COALESCE(u.email, ''), COALESCE(u.picture, '')`

// nullUser is a user that may no longer be there
type nullUser struct {
	id, name, avatar, email, picture sql.NullString
}

func (u *nullUser) fields() []any {
	return []any{&u.id, &u.name, &u.avatar, &u.email, &u.picture}
}

// user is what's given out of them, the email only ever hashed
func (u *nullUser) user() *thunderdome.PrivateFeedbackUser {
	if !u.id.Valid {
		return nil
	}

	return &thunderdome.PrivateFeedbackUser{
		ID: u.id.String, Name: u.name.String, Avatar: u.avatar.String,
		GravatarHash: db.CreateGravatarHash(u.email.String), PictureURL: u.picture.String,
	}
}

// PrivateFeedbackPeople lists who the user can send and ask for feedback
func (s *Service) PrivateFeedbackPeople(ctx context.Context, userID string) ([]*thunderdome.PrivateFeedbackUser, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+userColumns+`, colleague.can_ask FROM `+colleagues+`
		JOIN thunderdome.users u ON u.id = colleague.id
		ORDER BY lower(u.name), u.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("feedback people query error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.PrivateFeedbackUser, 0)
	for rows.Next() {
		person := &nullUser{}
		var canAsk bool
		if err := rows.Scan(append(person.fields(), &canAsk)...); err != nil {
			return nil, fmt.Errorf("feedback people scan error: %w", err)
		}
		listed := person.user()
		listed.CanAsk = canAsk
		people = append(people, listed)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("feedback people rows error: %w", err)
	}

	return people, nil
}

// areColleagues checks that the user can send to each of the others, or with asking, ask each of them
func areColleagues(ctx context.Context, tx *sql.Tx, userID string, others []string, asking bool) error {
	for _, other := range others {
		if uuid.Validate(other) != nil {
			return thunderdome.ErrPrivateFeedbackRecipientInvalid
		}
	}
	var found int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+colleagues+` WHERE colleague.id = ANY($2::text[]::uuid[])
		AND (colleague.can_ask OR NOT $3::boolean)`,
		userID, others, asking,
	).Scan(&found); err != nil {
		return fmt.Errorf("feedback colleagues query error: %w", err)
	}
	if found != len(others) {
		return thunderdome.ErrPrivateFeedbackRecipientInvalid
	}

	return nil
}

// notify tells a user, in the app, of feedback or a request for it
func notify(ctx context.Context, tx *sql.Tx, userID string, notificationType string, referenceID string,
	actorID string,
) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		VALUES ($1, $2, $3, jsonb_build_object('actorId', $4::text))
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL`,
		userID, notificationType, referenceID, actorID,
	); err != nil {
		return fmt.Errorf("notify %s error: %w", notificationType, err)
	}

	return nil
}

// PrivateFeedbackSend sends a note to a colleague, returning its ID. With a request ID it answers that request, which must
// be the colleague's, of the user.
func (s *Service) PrivateFeedbackSend(ctx context.Context, userID string, recipientID string, message string,
	requestID string,
) (string, error) {
	message = strings.TrimSpace(message)
	if message == "" || utf8.RuneCountInString(message) > thunderdome.PrivateFeedbackMessageMaxLength {
		return "", thunderdome.ErrPrivateFeedbackInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("feedback send begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := areColleagues(ctx, tx, userID, []string{recipientID}, false); err != nil {
		return "", err
	}

	requested, prompt := false, ""
	if requestID != "" {
		if uuid.Validate(requestID) != nil {
			return "", thunderdome.ErrPrivateFeedbackNotFound
		}
		err := tx.QueryRowContext(ctx, `DELETE FROM thunderdome.private_feedback_request
			WHERE id = $1 AND responder_id = $2 AND requester_id = $3 RETURNING message`,
			requestID, userID, recipientID,
		).Scan(&prompt)
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrPrivateFeedbackNotFound
		}
		if err != nil {
			return "", fmt.Errorf("feedback answer request error: %w", err)
		}
		requested = true
	}

	var id string
	if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.private_feedback
		(author_id, recipient_id, message, requested, prompt) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		userID, recipientID, message, requested, prompt,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("feedback send error: %w", err)
	}
	if err := notify(ctx, tx, recipientID, thunderdome.NotificationTypePrivateFeedbackReceived, id, userID); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("feedback send commit error: %w", err)
	}

	return id, nil
}

const feedbackColumns = `f.id, f.message, f.requested, f.prompt, f.read_date IS NOT NULL, f.created_date,
	a.id, a.name, a.avatar, a.email, a.picture, r.id, r.name, r.avatar, r.email, r.picture`

const feedbackJoins = `FROM thunderdome.private_feedback f
	LEFT JOIN thunderdome.users a ON a.id = f.author_id
	JOIN thunderdome.users r ON r.id = f.recipient_id`

func scanFeedback(row interface{ Scan(...any) error }) (*thunderdome.PrivateFeedback, error) {
	entry := &thunderdome.PrivateFeedback{}
	author, recipient := &nullUser{}, &nullUser{}
	fields := []any{&entry.ID, &entry.Message, &entry.Requested, &entry.Prompt, &entry.Read, &entry.CreatedDate}
	if err := row.Scan(slices.Concat(fields, author.fields(), recipient.fields())...); err != nil {
		return nil, err
	}
	entry.Author, entry.Recipient = author.user(), recipient.user()

	return entry, nil
}

// PrivateFeedbackList gives one side of the user's feedback, what they received or sent, newest first. What they have
// received and not opened comes without its message.
func (s *Service) PrivateFeedbackList(ctx context.Context, userID string, box string, limit int, offset int,
) ([]*thunderdome.PrivateFeedback, int, error) {
	column := "f.author_id"
	if box == thunderdome.PrivateFeedbackReceived {
		column = "f.recipient_id"
	} else if box != thunderdome.PrivateFeedbackSent {
		return nil, 0, thunderdome.ErrPrivateFeedbackInvalid
	}

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM thunderdome.private_feedback f WHERE `+column+` = $1`, userID).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("feedback count error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT `+feedbackColumns+` `+feedbackJoins+`
		WHERE `+column+` = $1 ORDER BY f.created_date DESC, f.id LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("feedback list query error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.PrivateFeedback, 0)
	for rows.Next() {
		entry, err := scanFeedback(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("feedback list scan error: %w", err)
		}
		if box == thunderdome.PrivateFeedbackReceived && !entry.Read {
			entry.Message = ""
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("feedback list rows error: %w", err)
	}

	return entries, count, nil
}

// PrivateFeedbackRead opens feedback sent to the user, after which it can't be withdrawn
func (s *Service) PrivateFeedbackRead(ctx context.Context, userID string, feedbackID string) (*thunderdome.PrivateFeedback, error) {
	if uuid.Validate(feedbackID) != nil {
		return nil, thunderdome.ErrPrivateFeedbackNotFound
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.private_feedback SET read_date = COALESCE(read_date, NOW())
		WHERE id = $1 AND recipient_id = $2`, feedbackID, userID)
	if err != nil {
		return nil, fmt.Errorf("feedback read error: %w", err)
	}
	if updated, err := result.RowsAffected(); err != nil || updated == 0 {
		return nil, errors.Join(thunderdome.ErrPrivateFeedbackNotFound, err)
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.notification SET read_date = NOW()
		WHERE user_id = $1 AND type = $2 AND reference_id = $3 AND read_date IS NULL`,
		userID, thunderdome.NotificationTypePrivateFeedbackReceived, feedbackID,
	); err != nil {
		return nil, fmt.Errorf("feedback notification read error: %w", err)
	}

	entry, err := scanFeedback(s.DB.QueryRowContext(ctx,
		`SELECT `+feedbackColumns+` `+feedbackJoins+` WHERE f.id = $1`, feedbackID))
	if err != nil {
		return nil, fmt.Errorf("feedback query error: %w", err)
	}

	return entry, nil
}

// PrivateFeedbackWithdraw takes back feedback the user sent that hasn't been read
func (s *Service) PrivateFeedbackWithdraw(ctx context.Context, userID string, feedbackID string) error {
	if uuid.Validate(feedbackID) != nil {
		return thunderdome.ErrPrivateFeedbackNotFound
	}
	// one statement, so that it can't be read in between
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.private_feedback WHERE id = $1 AND author_id = $2 AND read_date IS NULL`, feedbackID, userID)
	if err != nil {
		return fmt.Errorf("feedback withdraw error: %w", err)
	}
	if deleted, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("feedback withdraw error: %w", err)
	} else if deleted > 0 {
		return nil
	}

	var sent bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.private_feedback WHERE id = $1 AND author_id = $2)`, feedbackID, userID,
	).Scan(&sent); err != nil {
		return fmt.Errorf("feedback withdraw query error: %w", err)
	}
	if sent {
		return thunderdome.ErrPrivateFeedbackAlreadyRead
	}

	return thunderdome.ErrPrivateFeedbackNotFound
}

// PrivateFeedbackRequestCreate asks colleagues for feedback about the user. Asking someone again replaces what was asked.
func (s *Service) PrivateFeedbackRequestCreate(ctx context.Context, userID string, responderIDs []string,
	message string,
) error {
	message = strings.TrimSpace(message)
	responders := slices.Clone(responderIDs)
	slices.Sort(responders)
	responders = slices.Compact(responders)
	if len(responders) == 0 || len(responders) > thunderdome.PrivateFeedbackRequestMaxPeople ||
		utf8.RuneCountInString(message) > thunderdome.PrivateFeedbackPromptMaxLength {
		return thunderdome.ErrPrivateFeedbackInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("feedback request begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := areColleagues(ctx, tx, userID, responders, true); err != nil {
		return err
	}
	for _, responderID := range responders {
		var id string
		var first bool
		if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.private_feedback_request (requester_id, responder_id, message)
			VALUES ($1, $2, $3)
			ON CONFLICT (requester_id, responder_id) DO UPDATE SET message = EXCLUDED.message, created_date = NOW()
			RETURNING id, xmax = 0`, userID, responderID, message,
		).Scan(&id, &first); err != nil {
			return fmt.Errorf("feedback request create error: %w", err)
		}
		// asking again doesn't tell them again, so that it can't be used to pester
		if !first {
			continue
		}
		if err := notify(ctx, tx, responderID, thunderdome.NotificationTypePrivateFeedbackRequested, id, userID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("feedback request commit error: %w", err)
	}

	return nil
}

// PrivateFeedbackRequests lists the requests waiting on the user, and those of theirs waiting on others
func (s *Service) PrivateFeedbackRequests(ctx context.Context, userID string) (*thunderdome.PrivateFeedbackRequests, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT fr.id, fr.message, fr.created_date,
			a.id, a.name, a.avatar, a.email, a.picture, r.id, r.name, r.avatar, r.email, r.picture,
			fr.responder_id = $1 AND EXISTS (SELECT 1 FROM `+colleagues+` WHERE colleague.id = fr.requester_id)
		FROM thunderdome.private_feedback_request fr
		JOIN thunderdome.users a ON a.id = fr.requester_id
		JOIN thunderdome.users r ON r.id = fr.responder_id
		WHERE fr.requester_id = $1 OR fr.responder_id = $1
		ORDER BY fr.created_date DESC, fr.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("feedback requests query error: %w", err)
	}
	defer rows.Close()

	result := &thunderdome.PrivateFeedbackRequests{
		Incoming: make([]*thunderdome.PrivateFeedbackRequest, 0), Outgoing: make([]*thunderdome.PrivateFeedbackRequest, 0),
	}
	for rows.Next() {
		request := &thunderdome.PrivateFeedbackRequest{}
		requester, responder := &nullUser{}, &nullUser{}
		fields := []any{&request.ID, &request.Message, &request.CreatedDate}
		if err := rows.Scan(slices.Concat(fields, requester.fields(), responder.fields(), []any{&request.CanAnswer})...); err != nil {
			return nil, fmt.Errorf("feedback requests scan error: %w", err)
		}
		request.Requester, request.Responder = requester.user(), responder.user()
		if request.Responder.ID == userID {
			result.Incoming = append(result.Incoming, request)
		} else {
			result.Outgoing = append(result.Outgoing, request)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("feedback requests rows error: %w", err)
	}

	return result, nil
}

// PrivateFeedbackRequestRemove cancels a request the user made, or declines one made of them
func (s *Service) PrivateFeedbackRequestRemove(ctx context.Context, userID string, requestID string) error {
	if uuid.Validate(requestID) != nil {
		return thunderdome.ErrPrivateFeedbackNotFound
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.private_feedback_request WHERE id = $1 AND (requester_id = $2 OR responder_id = $2)`,
		requestID, userID)
	if err != nil {
		return fmt.Errorf("feedback request remove error: %w", err)
	}
	if deleted, err := result.RowsAffected(); err != nil || deleted == 0 {
		return errors.Join(thunderdome.ErrPrivateFeedbackNotFound, err)
	}

	return nil
}
