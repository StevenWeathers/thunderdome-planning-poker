package integration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// where each kind of record lives. The names are only ever taken from here, never from a request.
type targetTable struct {
	table   string
	session string
	column  string
}

var targetTables = map[string]targetTable{
	thunderdome.IssueTargetRetroAction: {
		table: "thunderdome.retro_action", session: "retro_id", column: "retro_action_id",
	},
	thunderdome.IssueTargetStoryboardStory: {
		table: "thunderdome.storyboard_story", session: "storyboard_id", column: "storyboard_story_id",
	},
	thunderdome.IssueTargetSprintReviewFeedback: {
		table: "thunderdome.sprint_review_feedback", session: "sprint_review_id", column: "sprint_review_feedback_id",
	},
}

// longer than a call to a tool can take, so a creation older than this was interrupted
const abandonedAfter = `interval '2 minutes'`

func tableFor(kind string) (targetTable, error) {
	t, ok := targetTables[kind]
	if !ok {
		return t, fmt.Errorf("unknown issue target %q", kind)
	}

	return t, nil
}

// StartLink records that an issue is about to be made from a record of the session, returning the link's ID. Without
// allowAnother a record that has an issue is refused.
func (s *Service) StartLink(ctx context.Context, target thunderdome.IssueTarget, ref thunderdome.ExternalRef,
	title string, userID string, allowAnother bool,
) (string, error) {
	t, err := tableFor(target.Kind)
	if err != nil {
		return "", err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin start link: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the record is locked, so that two requests can't both pass the checks
	var id string
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM `+t.table+` WHERE `+t.session+` = $1 AND id = $2 FOR NO KEY UPDATE`,
		target.SessionID, target.RecordID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrIssueTargetNotFound
	} else if err != nil {
		return "", fmt.Errorf("find issue target: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.external_link SET state = 'unknown'
			WHERE `+t.column+` = $1 AND state = 'pending' AND created_at < NOW() - `+abandonedAfter,
		target.RecordID,
	); err != nil {
		return "", fmt.Errorf("expire abandoned links: %w", err)
	}
	if !allowAnother {
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.external_link WHERE `+t.column+` = $1 AND state <> 'pending')`,
			target.RecordID,
		).Scan(&exists); err != nil {
			return "", fmt.Errorf("find existing links: %w", err)
		}
		if exists {
			return "", thunderdome.ErrIssueExists
		}
	}

	var linkID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.external_link
				(provider, base_url, container_key, external_id, external_key, url, origin, created_by, state, title,
				`+t.column+`)
			VALUES ($1, $2, $3, '', '', '', $4, $5, 'pending', $6, $7)
			RETURNING id`,
		ref.Provider, ref.BaseURL, ref.ContainerKey, thunderdome.LinkOriginCreated, userID, title, target.RecordID,
	).Scan(&linkID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return "", thunderdome.ErrIssueCreationPending
	} else if err != nil {
		return "", fmt.Errorf("start link: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit start link: %w", err)
	}

	return linkID, nil
}

// CompleteLink records the issue that was made
func (s *Service) CompleteLink(ctx context.Context, linkID string, ref thunderdome.ExternalRef) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.external_link
			SET state = 'linked', external_id = $2, external_key = $3, url = $4 WHERE id = $1`,
		linkID, ref.ExternalID, ref.ExternalKey, ref.URL)
	if err != nil {
		return fmt.Errorf("complete link: %w", err)
	}

	return nil
}

// MarkLinkUnknown records that the issue may or may not have been made
func (s *Service) MarkLinkUnknown(ctx context.Context, linkID string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.external_link SET state = 'unknown' WHERE id = $1`, linkID)
	if err != nil {
		return fmt.Errorf("mark link unknown: %w", err)
	}

	return nil
}

// AbandonLink removes the record of an issue that was not made
func (s *Service) AbandonLink(ctx context.Context, linkID string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.external_link WHERE id = $1 AND state = 'pending'`, linkID)
	if err != nil {
		return fmt.Errorf("abandon link: %w", err)
	}

	return nil
}

// SessionLinks returns the issues made from a session's records
func (s *Service) SessionLinks(ctx context.Context, kind string, sessionID string) ([]*thunderdome.IssueLink, error) {
	links := make([]*thunderdome.IssueLink, 0)
	t, err := tableFor(kind)
	if err != nil {
		return links, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.id, r.id, l.provider, l.external_key, l.url, l.title,
				CASE WHEN l.state = 'pending' AND l.created_at < NOW() - `+abandonedAfter+` THEN 'unknown' ELSE l.state END
			FROM thunderdome.external_link l
			JOIN `+t.table+` r ON r.id = l.`+t.column+`
			WHERE r.`+t.session+` = $1
			ORDER BY l.created_at, l.id`,
		sessionID)
	if err != nil {
		return links, fmt.Errorf("get session links: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var l thunderdome.IssueLink
		if err := rows.Scan(&l.ID, &l.RecordID, &l.Provider, &l.Key, &l.URL, &l.Title, &l.State); err != nil {
			return links, fmt.Errorf("get session links scan: %w", err)
		}
		links = append(links, &l)
	}
	if err := rows.Err(); err != nil {
		return links, fmt.Errorf("get session links rows: %w", err)
	}

	return links, nil
}

// DismissUnknownLink removes a note of an issue that may have been made, once a person has checked
func (s *Service) DismissUnknownLink(ctx context.Context, kind string, sessionID string, linkID string) error {
	t, err := tableFor(kind)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.external_link l USING `+t.table+` r
			WHERE l.id = $1 AND r.id = l.`+t.column+` AND r.`+t.session+` = $2
				AND (l.state = 'unknown' OR (l.state = 'pending' AND l.created_at < NOW() - `+abandonedAfter+`))`,
		linkID, sessionID)
	if err != nil {
		return fmt.Errorf("dismiss link: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("dismiss link rows: %w", err)
	}
	if rows == 0 {
		return thunderdome.ErrIssueLinkNotFound
	}

	return nil
}
