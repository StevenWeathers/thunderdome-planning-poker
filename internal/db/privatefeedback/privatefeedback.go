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

	leads, err := s.leads(ctx, userID)
	if err != nil {
		return nil, err
	}
	people := make([]*thunderdome.PrivateFeedbackUser, 0)
	for rows.Next() {
		person := &nullUser{}
		var canAsk bool
		if err := rows.Scan(append(person.fields(), &canAsk)...); err != nil {
			return nil, fmt.Errorf("feedback people scan error: %w", err)
		}
		listed := person.user()
		listed.CanAsk = canAsk
		listed.Leads = leads[listed.ID]
		people = append(people, listed)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("feedback people rows error: %w", err)
	}

	return people, nil
}

// inLinkScope is true when the user, named by an SQL expression, is in the organization of the link l, and in the
// department of its role if it is a department's
func inLinkScope(user string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_organization_user su
			WHERE su.organization_id = l.organization_id AND su.user_id = ` + user + `)
		AND (ro.department_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.active_department_user sd
			WHERE sd.department_id = ro.department_id AND sd.user_id = ` + user + `))`
}

// shareable is true of the links of FeedbackLinks that the user $1 can share feedback along: those saying who someone
// else reports to, in an organization of theirs
var shareable = db.FeedbackLinkCurrent + ` AND l.role_kind = 'reporting' AND l.lead_id <> $1 AND l.user_id <> $1
	AND EXISTS (SELECT 1 FROM thunderdome.active_organization_user mine
		WHERE mine.organization_id = l.organization_id AND mine.user_id = $1
			AND (mine.role = 'ADMIN' OR NOT lo.structure_tree_admins_only))`

// leads are who feedback to each person can be shared with, by their ID
func (s *Service) leads(ctx context.Context, userID string) (map[string][]*thunderdome.PrivateFeedbackUser, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT DISTINCT l.user_id, lower(u.name), `+userColumns+`
		FROM `+db.FeedbackLinks+`
		JOIN thunderdome.users u ON u.id = l.lead_id
		WHERE `+shareable+` AND u.disabled IS NOT TRUE
		ORDER BY l.user_id, lower(u.name), u.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("feedback leads query error: %w", err)
	}
	defer rows.Close()

	result := map[string][]*thunderdome.PrivateFeedbackUser{}
	for rows.Next() {
		var of, sortName string
		lead := &nullUser{}
		if err := rows.Scan(append([]any{&of, &sortName}, lead.fields()...)...); err != nil {
			return nil, fmt.Errorf("feedback leads scan error: %w", err)
		}
		result[of] = append(result[of], lead.user())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("feedback leads rows error: %w", err)
	}

	return result, nil
}

// PrivateFeedbackSubjects lists who the user can ask others about, and who they can ask about each
func (s *Service) PrivateFeedbackSubjects(ctx context.Context, userID string,
) ([]*thunderdome.PrivateFeedbackSubject, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT l.organization_id, lo.name, lower(u.name), colleague.id, `+userColumns+`
		FROM `+db.FeedbackLinks+`
		JOIN thunderdome.users u ON u.id = l.user_id
		JOIN `+colleagues+` ON colleague.can_ask AND colleague.id <> l.user_id AND `+inLinkScope("colleague.id")+`
		WHERE `+db.FeedbackLinkCurrent+` AND l.lead_id = $1 AND ro.can_request_feedback AND u.disabled IS NOT TRUE
		ORDER BY lower(u.name), u.id, lo.name, l.organization_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("feedback subjects query error: %w", err)
	}
	defer rows.Close()

	result := make([]*thunderdome.PrivateFeedbackSubject, 0)
	var last *thunderdome.PrivateFeedbackSubject
	for rows.Next() {
		var organizationID, organizationName, sortName, askID string
		person := &nullUser{}
		if err := rows.Scan(append([]any{&organizationID, &organizationName, &sortName, &askID}, person.fields()...)...); err != nil {
			return nil, fmt.Errorf("feedback subjects scan error: %w", err)
		}
		if last == nil || last.User.ID != person.id.String || last.OrganizationID != organizationID {
			last = &thunderdome.PrivateFeedbackSubject{
				User: person.user(), OrganizationID: organizationID, OrganizationName: organizationName,
			}
			result = append(result, last)
		}
		// two links to the same person give the same people twice
		if !slices.Contains(last.AskIDs, askID) {
			last.AskIDs = append(last.AskIDs, askID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("feedback subjects rows error: %w", err)
	}

	return result, nil
}

// canAskAbout is true when the user can still ask the other about the subject
func canAskAbout(ctx context.Context, tx *sql.Tx, userID string, otherID string, aboutID string, organizationID string,
) (bool, error) {
	var allowed bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM `+db.FeedbackLinks+`
		WHERE `+db.FeedbackLinkCurrent+` AND l.lead_id = $1 AND l.user_id = $2 AND l.organization_id = $3
			AND ro.can_request_feedback AND `+inLinkScope("$4::uuid")+`)`,
		userID, aboutID, organizationID, otherID,
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf("feedback link query error: %w", err)
	}

	return allowed, nil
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

// PrivateFeedbackSend sends a note to a colleague, returning its ID. With a request ID it answers that request, which
// must be the colleague's, of the user. With share, who the colleague reports to get it too.
func (s *Service) PrivateFeedbackSend(ctx context.Context, userID string, recipientID string, message string,
	requestID string, share bool,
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
	var aboutID, organizationID sql.NullString
	if requestID != "" {
		if uuid.Validate(requestID) != nil {
			return "", thunderdome.ErrPrivateFeedbackNotFound
		}
		err := tx.QueryRowContext(ctx, `DELETE FROM thunderdome.private_feedback_request
			WHERE id = $1 AND responder_id = $2 AND requester_id = $3
			RETURNING message, about_id, about_organization_id`,
			requestID, userID, recipientID,
		).Scan(&prompt, &aboutID, &organizationID)
		if errors.Is(err, sql.ErrNoRows) {
			return "", thunderdome.ErrPrivateFeedbackNotFound
		}
		if err != nil {
			return "", fmt.Errorf("feedback answer request error: %w", err)
		}
		requested = true
	}
	if aboutID.Valid {
		// what a lead asked about someone is for the lead alone
		if share {
			return "", thunderdome.ErrPrivateFeedbackInvalid
		}
		allowed, err := canAskAbout(ctx, tx, recipientID, userID, aboutID.String, organizationID.String)
		if err != nil {
			return "", err
		}
		if !allowed {
			return "", thunderdome.ErrPrivateFeedbackNotFound
		}
	}

	var id string
	if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.private_feedback
		(author_id, recipient_id, message, requested, prompt, about_id, about_organization_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		userID, recipientID, message, requested, prompt, aboutID, organizationID,
	).Scan(&id); err != nil {
		return "", fmt.Errorf("feedback send error: %w", err)
	}
	if err := notify(ctx, tx, recipientID, thunderdome.NotificationTypePrivateFeedbackReceived, id, userID); err != nil {
		return "", err
	}
	if share {
		if err := shareWithLeads(ctx, tx, userID, recipientID, id); err != nil {
			return "", err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("feedback send commit error: %w", err)
	}

	return id, nil
}

// shareWithLeads gives feedback to who its recipient reports to, and tells them
func shareWithLeads(ctx context.Context, tx *sql.Tx, userID string, recipientID string, feedbackID string) error {
	rows, err := tx.QueryContext(ctx, `INSERT INTO thunderdome.private_feedback_share (feedback_id, user_id, organization_id)
		SELECT DISTINCT $3::uuid, l.lead_id, l.organization_id
		FROM `+db.FeedbackLinks+`
		WHERE `+shareable+` AND l.user_id = $2
		RETURNING user_id`, userID, recipientID, feedbackID)
	if err != nil {
		return fmt.Errorf("feedback share error: %w", err)
	}
	defer rows.Close()

	leads := []string{}
	for rows.Next() {
		var lead string
		if err := rows.Scan(&lead); err != nil {
			return fmt.Errorf("feedback share scan error: %w", err)
		}
		leads = append(leads, lead)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("feedback share rows error: %w", err)
	}
	if len(leads) == 0 {
		return thunderdome.ErrPrivateFeedbackNoLead
	}
	slices.Sort(leads)
	for _, lead := range slices.Compact(leads) {
		if err := notify(ctx, tx, lead, thunderdome.NotificationTypePrivateFeedbackShared, feedbackID, userID); err != nil {
			return err
		}
	}

	return nil
}

const feedbackColumns = `f.id, f.message, f.requested, f.prompt, f.created_date,
	a.id, a.name, a.avatar, a.email, a.picture, r.id, r.name, r.avatar, r.email, r.picture,
	ab.id, ab.name, ab.avatar, ab.email, ab.picture`

const feedbackJoins = `FROM thunderdome.private_feedback f
	LEFT JOIN thunderdome.users a ON a.id = f.author_id
	JOIN thunderdome.users r ON r.id = f.recipient_id
	LEFT JOIN thunderdome.users ab ON ab.id = f.about_id`

// boxes are the conditions for what the user $1 has on each side, and for whether it has been read on that side
var boxes = map[string]struct{ condition, read string }{
	thunderdome.PrivateFeedbackSent: {
		condition: `f.author_id = $1`,
		read:      `(f.read_date IS NOT NULL OR f.shared_read_date IS NOT NULL)`,
	},
	// what is about someone is only for as long as the user leads them
	thunderdome.PrivateFeedbackReceived: {
		condition: `f.recipient_id = $1 AND ` + db.AboutFeedbackCurrent("f", "$1"),
		read:      `f.read_date IS NOT NULL`,
	},
	// and what was shared only for as long as the recipient reports to them
	thunderdome.PrivateFeedbackShared: {
		condition: db.SharedFeedbackCurrent("f", "$1"),
		read: `EXISTS (SELECT 1 FROM thunderdome.private_feedback_share sr
			WHERE sr.feedback_id = f.id AND sr.user_id = $1 AND sr.read_date IS NOT NULL)`,
	},
}

func scanFeedback(row interface{ Scan(...any) error }) (*thunderdome.PrivateFeedback, error) {
	entry := &thunderdome.PrivateFeedback{}
	author, recipient, about := &nullUser{}, &nullUser{}, &nullUser{}
	fields := []any{&entry.ID, &entry.Message, &entry.Requested, &entry.Prompt, &entry.CreatedDate}
	fields = slices.Concat(fields, author.fields(), recipient.fields(), about.fields(), []any{&entry.Read})
	if err := row.Scan(fields...); err != nil {
		return nil, err
	}
	entry.Author, entry.Recipient, entry.About = author.user(), recipient.user(), about.user()

	return entry, nil
}

// addSharedWith fills in who each entry was shared with
func (s *Service) addSharedWith(ctx context.Context, userID string, entries []*thunderdome.PrivateFeedback) error {
	found := map[string]*thunderdome.PrivateFeedback{}
	ids := []string{}
	for _, entry := range entries {
		found[entry.ID] = entry
		ids = append(ids, entry.ID)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT DISTINCT sh.feedback_id, lower(u.name), `+userColumns+`
		FROM thunderdome.private_feedback_share sh
		JOIN thunderdome.private_feedback f ON f.id = sh.feedback_id
		JOIN thunderdome.users u ON u.id = sh.user_id
		WHERE sh.feedback_id = ANY($1::text[]::uuid[])
			AND (f.author_id = $2 OR f.recipient_id = $2 OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
				WHERE ou.organization_id = sh.organization_id AND ou.user_id = $2))
		ORDER BY lower(u.name), u.id`, ids, userID)
	if err != nil {
		return fmt.Errorf("feedback shares query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, sortName string
		person := &nullUser{}
		if err := rows.Scan(append([]any{&id, &sortName}, person.fields()...)...); err != nil {
			return fmt.Errorf("feedback shares scan error: %w", err)
		}
		found[id].SharedWith = append(found[id].SharedWith, person.user())
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("feedback shares rows error: %w", err)
	}

	return nil
}

// PrivateFeedbackList gives one side of the user's feedback, what they received, sent or had shared with them, newest
// first. What they have not opened of others' comes without its message.
func (s *Service) PrivateFeedbackList(ctx context.Context, userID string, box string, limit int, offset int,
) ([]*thunderdome.PrivateFeedback, int, error) {
	side, ok := boxes[box]
	if !ok {
		return nil, 0, thunderdome.ErrPrivateFeedbackInvalid
	}

	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.private_feedback f WHERE `+side.condition, userID,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("feedback count error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT `+feedbackColumns+`, `+side.read+` `+feedbackJoins+`
		WHERE `+side.condition+` ORDER BY f.created_date DESC, f.id LIMIT $2 OFFSET $3`, userID, limit, offset)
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
		if box != thunderdome.PrivateFeedbackSent && !entry.Read {
			entry.Message = ""
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("feedback list rows error: %w", err)
	}
	if err := s.addSharedWith(ctx, userID, entries); err != nil {
		return nil, 0, err
	}

	return entries, count, nil
}

// markRead records that the user opened feedback sent to them, or shared with them, saying which of the two it was
func (s *Service) markRead(ctx context.Context, userID string, feedbackID string) (string, error) {
	for _, step := range []struct{ box, update string }{
		{thunderdome.PrivateFeedbackReceived, `UPDATE thunderdome.private_feedback f
			SET read_date = COALESCE(f.read_date, NOW()) WHERE f.id = $2 AND `},
		// the feedback's own row is written, so that it can't be withdrawn while a lead is opening it
		{thunderdome.PrivateFeedbackShared, `WITH opened AS (UPDATE thunderdome.private_feedback f
			SET shared_read_date = COALESCE(f.shared_read_date, NOW()) WHERE f.id = $2 AND `},
	} {
		query := step.update + boxes[step.box].condition
		if step.box == thunderdome.PrivateFeedbackShared {
			query += ` RETURNING f.id)
				UPDATE thunderdome.private_feedback_share SET read_date = COALESCE(read_date, NOW())
				WHERE user_id = $1 AND feedback_id IN (SELECT id FROM opened)`
		}
		result, err := s.DB.ExecContext(ctx, query, userID, feedbackID)
		if err != nil {
			return "", fmt.Errorf("feedback read error: %w", err)
		}
		updated, err := result.RowsAffected()
		if err != nil {
			return "", fmt.Errorf("feedback read error: %w", err)
		}
		if updated > 0 {
			return step.box, nil
		}
	}

	return "", thunderdome.ErrPrivateFeedbackNotFound
}

// PrivateFeedbackRead opens feedback sent to or shared with the user, after which it can't be withdrawn
func (s *Service) PrivateFeedbackRead(ctx context.Context, userID string, feedbackID string) (*thunderdome.PrivateFeedback, error) {
	if uuid.Validate(feedbackID) != nil {
		return nil, thunderdome.ErrPrivateFeedbackNotFound
	}
	box, err := s.markRead(ctx, userID, feedbackID)
	if err != nil {
		return nil, err
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.notification SET read_date = NOW()
		WHERE user_id = $1 AND type = ANY($2::text[]) AND reference_id = $3 AND read_date IS NULL`,
		userID, []string{
			thunderdome.NotificationTypePrivateFeedbackReceived, thunderdome.NotificationTypePrivateFeedbackShared,
		}, feedbackID,
	); err != nil {
		return nil, fmt.Errorf("feedback notification read error: %w", err)
	}

	entry, err := scanFeedback(s.DB.QueryRowContext(ctx, `SELECT `+feedbackColumns+`, TRUE `+feedbackJoins+`
		WHERE f.id = $2 AND `+boxes[box].condition, userID, feedbackID))
	if err != nil {
		return nil, fmt.Errorf("feedback query error: %w", err)
	}
	if err := s.addSharedWith(ctx, userID, []*thunderdome.PrivateFeedback{entry}); err != nil {
		return nil, err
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
		`DELETE FROM thunderdome.private_feedback WHERE id = $1 AND author_id = $2 AND read_date IS NULL AND shared_read_date IS NULL`,
		feedbackID, userID)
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

// PrivateFeedbackRequestCreate asks colleagues for feedback about the user, or with aboutID and organizationID about
// someone the user leads there. Asking someone again replaces what was asked.
func (s *Service) PrivateFeedbackRequestCreate(ctx context.Context, userID string, responderIDs []string,
	message string, aboutID string, organizationID string,
) error {
	message = strings.TrimSpace(message)
	responders := slices.Clone(responderIDs)
	slices.Sort(responders)
	responders = slices.Compact(responders)
	if len(responders) == 0 || len(responders) > thunderdome.PrivateFeedbackRequestMaxPeople ||
		utf8.RuneCountInString(message) > thunderdome.PrivateFeedbackPromptMaxLength {
		return thunderdome.ErrPrivateFeedbackInvalid
	}
	if aboutID != "" && (uuid.Validate(aboutID) != nil || uuid.Validate(organizationID) != nil) {
		return thunderdome.ErrPrivateFeedbackNotFound
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("feedback request begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := areColleagues(ctx, tx, userID, responders, true); err != nil {
		return err
	}
	if aboutID != "" {
		if err := canAskEach(ctx, tx, userID, responders, aboutID, organizationID); err != nil {
			return err
		}
	}
	for _, responderID := range responders {
		var id string
		var first bool
		if err := tx.QueryRowContext(ctx, `INSERT INTO thunderdome.private_feedback_request (requester_id, responder_id, message, about_id, about_organization_id)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, CASE WHEN $4 <> '' THEN NULLIF($5, '')::uuid END)
			ON CONFLICT ON CONSTRAINT private_feedback_request_unique DO UPDATE SET message = EXCLUDED.message, created_date = NOW()
			RETURNING id, xmax = 0`, userID, responderID, message, aboutID, organizationID,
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

// canAskEach checks that the user leads the subject and can ask each of the others about them
func canAskEach(ctx context.Context, tx *sql.Tx, userID string, others []string, aboutID string, organizationID string,
) error {
	var leads bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM `+db.FeedbackLinks+`
		WHERE `+db.FeedbackLinkCurrent+` AND l.lead_id = $1 AND l.user_id = $2 AND l.organization_id = $3
			AND ro.can_request_feedback)`, userID, aboutID, organizationID,
	).Scan(&leads); err != nil {
		return fmt.Errorf("feedback link query error: %w", err)
	}
	if !leads {
		return thunderdome.ErrPrivateFeedbackNotFound
	}
	for _, other := range others {
		allowed, err := canAskAbout(ctx, tx, userID, other, aboutID, organizationID)
		if err != nil {
			return err
		}
		if !allowed || other == aboutID {
			return thunderdome.ErrPrivateFeedbackRecipientInvalid
		}
	}

	return nil
}

// PrivateFeedbackRequests lists the requests waiting on the user, and those of theirs waiting on others
func (s *Service) PrivateFeedbackRequests(ctx context.Context, userID string) (*thunderdome.PrivateFeedbackRequests, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT fr.id, fr.message, fr.created_date,
			a.id, a.name, a.avatar, a.email, a.picture, r.id, r.name, r.avatar, r.email, r.picture,
			fr.responder_id = $1 AND EXISTS (SELECT 1 FROM `+colleagues+` WHERE colleague.id = fr.requester_id)
				AND (fr.about_id IS NULL OR EXISTS (SELECT 1 FROM `+db.FeedbackLinks+`
					WHERE `+db.FeedbackLinkCurrent+` AND l.lead_id = fr.requester_id AND l.user_id = fr.about_id
						AND l.organization_id = fr.about_organization_id AND ro.can_request_feedback
						AND `+inLinkScope("$1::uuid")+`)),
			ab.id, ab.name, ab.avatar, ab.email, ab.picture
		FROM thunderdome.private_feedback_request fr
		JOIN thunderdome.users a ON a.id = fr.requester_id
		JOIN thunderdome.users r ON r.id = fr.responder_id
		LEFT JOIN thunderdome.users ab ON ab.id = fr.about_id
		WHERE (fr.requester_id = $1 OR fr.responder_id = $1) AND `+db.AboutFeedbackCurrent("fr", "fr.requester_id")+`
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
		requester, responder, about := &nullUser{}, &nullUser{}, &nullUser{}
		fields := []any{&request.ID, &request.Message, &request.CreatedDate}
		if err := rows.Scan(slices.Concat(fields, requester.fields(), responder.fields(), []any{&request.CanAnswer}, about.fields())...); err != nil {
			return nil, fmt.Errorf("feedback requests scan error: %w", err)
		}
		request.Requester, request.Responder, request.About = requester.user(), responder.user(), about.user()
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
