package workitem

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListItemCodeLinks gets the commits and pull requests that mention an item, newest first
func (s *Service) ListItemCodeLinks(ctx context.Context, projectID string, itemID string,
) ([]*thunderdome.ItemCodeLink, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, item_id, kind, repository, reference, url, title, status, author, branch, created_at, updated_at
		FROM thunderdome.project_item_code_link WHERE item_id = $1 ORDER BY created_at DESC, id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item code links error: %w", err)
	}
	defer rows.Close()

	links := make([]*thunderdome.ItemCodeLink, 0)
	for rows.Next() {
		l := &thunderdome.ItemCodeLink{}
		if err := rows.Scan(&l.ID, &l.ItemID, &l.Kind, &l.Repository, &l.Reference, &l.URL, &l.Title, &l.Status,
			&l.Author, &l.Branch, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan item code link error: %w", err)
		}
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item code links error: %w", err)
	}

	return links, nil
}

// RecordCodeEvent links a commit or pull request to the work items of a project that it names, in its text or its
// item keys. One that is already linked is updated, as a pull request's title and state change. It says which work
// items were linked, and which the project's status rules moved, or would have moved if their workflow had allowed it.
// Work items that don't exist, and those that have as many links as they may, are skipped, because a host can't be
// told to send something else.
func (s *Service) RecordCodeEvent(ctx context.Context, projectID string, event thunderdome.CodeEvent,
) (thunderdome.CodeEventResult, error) {
	event, err := event.Normalize()
	if err != nil {
		return thunderdome.CodeEventResult{}, err
	}

	result := thunderdome.CodeEventResult{Linked: make([]string, 0), Moved: make([]string, 0), Skipped: make([]string, 0)}
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var projectKey string
		if err := tx.QueryRowContext(ctx,
			`SELECT project_key FROM thunderdome.project WHERE id = $1`, projectID,
		).Scan(&projectKey); err != nil {
			return fmt.Errorf("get project key error: %w", err)
		}

		texts := append([]string{event.Title, event.Branch, event.Text}, event.ItemKeys...)
		wanted := make([]string, 0)
		for _, number := range thunderdome.MentionedItemNumbers(projectKey, texts...) {
			wanted = append(wanted, projectKey+"-"+strconv.Itoa(number))
		}
		if len(wanted) == 0 {
			return nil
		}
		// a merged pull request only finishes the work it says it finishes, or is on a branch of
		finishes := make(map[string]bool)
		for _, number := range slices.Concat(
			thunderdome.ClosingItemNumbers(projectKey, event.Title, event.Text),
			thunderdome.MentionedItemNumbers(projectKey, slices.Concat([]string{event.Branch}, event.ItemKeys)...),
		) {
			finishes[projectKey+"-"+strconv.Itoa(number)] = true
		}

		rows, err := tx.QueryContext(ctx,
			`SELECT i.id, i.item_key, i.archived_at IS NOT NULL, s.category
			FROM thunderdome.project_item i JOIN thunderdome.item_status s ON s.id = i.status_id
			WHERE i.project_id = $1 AND i.item_key = ANY($2::text[]) ORDER BY i.item_key`, projectID, wanted)
		if err != nil {
			return fmt.Errorf("find mentioned items error: %w", err)
		}
		type found struct {
			id, key, category string
			archived          bool
		}
		items := make([]found, 0, len(wanted))
		for rows.Next() {
			var f found
			if err := rows.Scan(&f.id, &f.key, &f.archived, &f.category); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan mentioned item error: %w", err)
			}
			items = append(items, f)
		}
		_ = rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("find mentioned items error: %w", err)
		}

		var rules thunderdome.CodeStatusRules
		if event.Kind == thunderdome.CodeLinkPullRequest {
			if rules, err = codeStatusRules(ctx, tx, projectID); err != nil {
				return err
			}
		}

		for _, item := range items {
			// what the pull request was when last told of, to see whether it changed
			known, previous, wasDraft := false, "", false
			if event.Kind == thunderdome.CodeLinkPullRequest {
				err := tx.QueryRowContext(ctx,
					`SELECT status, draft FROM thunderdome.project_item_code_link
					WHERE item_id = $1 AND kind = $2 AND repository = $3 AND reference = $4`,
					item.id, event.Kind, event.Repository, event.Reference,
				).Scan(&previous, &wasDraft)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("get code link error: %w", err)
				}
				known = err == nil
			}

			// the project lock keeps simultaneous events from passing the limit together
			var created bool
			err := tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.project_item_code_link
					(project_id, item_id, kind, repository, reference, url, title, status, author, branch, draft)
				SELECT $1::uuid, $2::uuid, $3::text, $4::text, $5::text, $6::text, $7::text, $8::text, $9::text, $10::text,
					$12::boolean
				WHERE EXISTS (SELECT 1 FROM thunderdome.project_item_code_link
						WHERE item_id = $2 AND kind = $3 AND repository = $4 AND reference = $5)
					OR (SELECT COUNT(*) FROM thunderdome.project_item_code_link WHERE item_id = $2) < $11::int
				ON CONFLICT (item_id, kind, repository, reference) DO UPDATE SET
					url = EXCLUDED.url, title = EXCLUDED.title, status = EXCLUDED.status,
					-- not every event says who the author is
					author = COALESCE(NULLIF(EXCLUDED.author, ''), project_item_code_link.author), branch = EXCLUDED.branch, draft = EXCLUDED.draft, updated_at = NOW()
				RETURNING xmax = 0`,
				projectID, item.id, event.Kind, event.Repository, event.Reference, event.URL, event.Title,
				event.Status, event.Author, event.Branch, thunderdome.CodeLinkMaxPerItem, event.Draft,
			).Scan(&created)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return fmt.Errorf("record code link error: %w", err)
			}
			result.Linked = append(result.Linked, item.key)

			// only the first time is history, the state of a pull request changes often
			if created {
				if err := recordCodeLink(ctx, tx, item.id, event.Title); err != nil {
					return err
				}
			}

			fired := firedCodeRule(event, known, previous, wasDraft)
			statusID := rules[fired]
			switch {
			case statusID == "" || item.archived:
			case fired == thunderdome.CodeEventMerged && !finishes[item.key]:
			// work that is done stays done when its pull request is opened again or abandoned
			case fired != thunderdome.CodeEventMerged && item.category == "done":
			default:
				moved, err := s.moveByCodeRule(ctx, tx, projectID, item.id, statusID, event.Title)
				if err != nil {
					return err
				}
				switch moved {
				case codeRuleMoved:
					result.Moved = append(result.Moved, item.key)
				case codeRuleSkipped:
					result.Skipped = append(result.Skipped, item.key)
				}
			}
		}

		return nil
	})
	if err != nil {
		return thunderdome.CodeEventResult{}, err
	}

	return result, nil
}

// firedCodeRule says which of a project's rules a pull request sets off for an item, none when it isn't one or its
// state is the same as when last told of. A draft hasn't been opened for review yet.
func firedCodeRule(event thunderdome.CodeEvent, known bool, previous string, wasDraft bool) string {
	if event.Kind != thunderdome.CodeLinkPullRequest {
		return ""
	}
	switch event.Status {
	case thunderdome.CodeLinkMerged:
		if !known || previous != thunderdome.CodeLinkMerged {
			return thunderdome.CodeEventMerged
		}
	case thunderdome.CodeLinkClosed:
		if !known || previous != thunderdome.CodeLinkClosed {
			return thunderdome.CodeEventClosed
		}
	case thunderdome.CodeLinkOpen:
		if !event.Draft && (!known || previous != thunderdome.CodeLinkOpen || wasDraft) {
			return thunderdome.CodeEventOpened
		}
	}

	return ""
}

type codeRuleOutcome int

const (
	codeRuleUnchanged codeRuleOutcome = iota
	codeRuleMoved
	codeRuleSkipped
)

// moveByCodeRule gives an item the status a rule asks for, as nobody's doing. A move the item's workflow doesn't
// allow is left undone, and shows in its history, as it is no reason to refuse the code event.
func (s *Service) moveByCodeRule(ctx context.Context, tx *sql.Tx, projectID string, itemID string, statusID string,
	title string,
) (codeRuleOutcome, error) {
	var current string
	var lastHistory int64
	if err := tx.QueryRowContext(ctx,
		`SELECT status_id, (SELECT COALESCE(MAX(id), 0) FROM thunderdome.project_item_history WHERE item_id = $1)
		FROM thunderdome.project_item WHERE id = $1`, itemID,
	).Scan(&current, &lastHistory); err != nil {
		return codeRuleUnchanged, fmt.Errorf("get item status error: %w", err)
	}
	if current == statusID {
		return codeRuleUnchanged, nil
	}

	if _, err := tx.ExecContext(ctx, `SAVEPOINT code_status_rule`); err != nil {
		return codeRuleUnchanged, fmt.Errorf("save code status rule point error: %w", err)
	}
	err := s.setStatus(ctx, tx, projectID, itemID, "", statusID, false)
	if err == nil {
		if _, err := tx.ExecContext(ctx, `RELEASE SAVEPOINT code_status_rule`); err != nil {
			return codeRuleUnchanged, fmt.Errorf("release code status rule point error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item_history SET source = $3 WHERE item_id = $1 AND id > $2`,
			itemID, lastHistory, thunderdome.ItemHistorySourceCodeHost,
		); err != nil {
			return codeRuleUnchanged, fmt.Errorf("mark item history source error: %w", err)
		}

		return codeRuleMoved, nil
	}

	if _, rollback := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT code_status_rule`); rollback != nil {
		return codeRuleUnchanged, fmt.Errorf("undo code status rule error: %w", rollback)
	}
	var missing *thunderdome.ItemFieldsRequiredError
	if !errors.Is(err, thunderdome.ErrItemTransitionNotAllowed) && !errors.Is(err, thunderdome.ErrItemStatusUnavailable) &&
		!errors.As(err, &missing) && !errors.Is(err, thunderdome.ErrDefinitionUnmet) {
		return codeRuleUnchanged, err
	}

	var wanted thunderdome.ItemHistoryValue
	if err := tx.QueryRowContext(ctx,
		`SELECT id, name, status_key, organization_id IS NULL AND team_id IS NULL
		FROM thunderdome.item_status WHERE id = $1`, statusID,
	).Scan(&wanted.ID, &wanted.Name, &wanted.Key, &wanted.IsGlobal); err != nil {
		return codeRuleUnchanged, fmt.Errorf("get wanted status error: %w", err)
	}
	if err := addHistorySource(ctx, tx, itemID, "", thunderdome.ItemHistorySourceCodeHost,
		thunderdome.ItemHistoryStatusSkipped, []thunderdome.ItemHistoryValue{{Name: title}},
		[]thunderdome.ItemHistoryValue{wanted}); err != nil {
		return codeRuleUnchanged, err
	}

	return codeRuleSkipped, nil
}

// codeStatusRules gets the statuses a project's pull request events move work items to, by event
func codeStatusRules(ctx context.Context, q querier, projectID string) (thunderdome.CodeStatusRules, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT pr_event, status_id FROM thunderdome.project_code_status_rule WHERE project_id = $1`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get code status rules error: %w", err)
	}
	defer rows.Close()

	rules := make(thunderdome.CodeStatusRules)
	for rows.Next() {
		var event, statusID string
		if err := rows.Scan(&event, &statusID); err != nil {
			return nil, fmt.Errorf("scan code status rule error: %w", err)
		}
		rules[event] = statusID
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get code status rules error: %w", err)
	}

	return rules, nil
}

// GetCodeStatusRules gets the statuses a project's pull request events move work items to, by event
func (s *Service) GetCodeStatusRules(ctx context.Context, projectID string) (thunderdome.CodeStatusRules, error) {
	var exists bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE id = $1)`, projectID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("get code status rules error: %w", err)
	}
	if !exists {
		return nil, thunderdome.ErrProjectNotFound
	}

	return codeStatusRules(ctx, s.DB, projectID)
}

// SetCodeStatusRules replaces a project's rules, events left out move nothing. The rules must be normalized, and
// their statuses ones the project offers.
func (s *Service) SetCodeStatusRules(ctx context.Context, projectID string, rules thunderdome.CodeStatusRules) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if len(rules) > 0 {
			lookups, err := s.projectLookups(ctx, tx, projectID)
			if err != nil {
				return err
			}
			for _, statusID := range rules {
				if findEntry(lookups.Statuses, statusID) == nil {
					return thunderdome.ErrCodeStatusRuleInvalid
				}
			}
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_code_status_rule WHERE project_id = $1`, projectID); err != nil {
			return fmt.Errorf("clear code status rules error: %w", err)
		}
		for event, statusID := range rules {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.project_code_status_rule (project_id, pr_event, status_id) VALUES ($1, $2, $3)`,
				projectID, event, statusID); err != nil {
				return fmt.Errorf("set code status rule error: %w", err)
			}
		}

		return nil
	})
}

// recordCodeLink adds a code link to an item's history, as nobody's doing, and marks the item changed
func recordCodeLink(ctx context.Context, tx *sql.Tx, itemID string, title string) error {
	if err := addHistorySource(ctx, tx, itemID, "", thunderdome.ItemHistorySourceCodeHost, thunderdome.ItemHistoryCodeLinks, nil,
		[]thunderdome.ItemHistoryValue{{Name: title}}); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET updated_at = NOW() WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("mark item changed error: %w", err)
	}

	return nil
}

// GetCodeWebhook gets when a project's code webhook was made, without its secret
func (s *Service) GetCodeWebhook(ctx context.Context, projectID string) (*thunderdome.CodeWebhook, error) {
	w := &thunderdome.CodeWebhook{ProjectID: projectID}
	err := s.DB.QueryRowContext(ctx,
		`SELECT created_at, updated_at FROM thunderdome.project_code_webhook WHERE project_id = $1`, projectID,
	).Scan(&w.CreatedAt, &w.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrCodeWebhookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get code webhook error: %w", err)
	}

	return w, nil
}

// RotateCodeWebhook makes a project's code webhook, or replaces its secret so that the old one stops working. The
// secret is returned here and can't be read again.
func (s *Service) RotateCodeWebhook(ctx context.Context, projectID string) (*thunderdome.CodeWebhook, error) {
	raw := make([]byte, thunderdome.CodeLinkSecretLength)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("generate code webhook secret error: %w", err)
	}
	secret := hex.EncodeToString(raw)

	sealed, err := integration.SealSecret(thunderdome.ConnectionSecret{Token: secret}, s.AESHashKey)
	if err != nil {
		return nil, fmt.Errorf("seal code webhook secret error: %w", err)
	}

	w := &thunderdome.CodeWebhook{ProjectID: projectID, Secret: secret}
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_code_webhook (project_id, secret, secret_version)
		SELECT id, $2, $3 FROM thunderdome.project WHERE id = $1
		ON CONFLICT (project_id) DO UPDATE SET
			secret = EXCLUDED.secret, secret_version = EXCLUDED.secret_version, updated_at = NOW()
		RETURNING created_at, updated_at`,
		projectID, sealed, integration.SecretVersion,
	).Scan(&w.CreatedAt, &w.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("rotate code webhook error: %w", err)
	}

	return w, nil
}

// DeleteCodeWebhook removes a project's code webhook, so that hosts can no longer tell it of commits
func (s *Service) DeleteCodeWebhook(ctx context.Context, projectID string) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.project_code_webhook WHERE project_id = $1`, projectID)
	if err != nil {
		return fmt.Errorf("delete code webhook error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrCodeWebhookNotFound
	}

	return nil
}

// GetCodeWebhookSecret gets the secret a project's code webhook is checked against
func (s *Service) GetCodeWebhookSecret(ctx context.Context, projectID string) (string, error) {
	var stored string
	var version int
	err := s.DB.QueryRowContext(ctx,
		`SELECT secret, secret_version FROM thunderdome.project_code_webhook WHERE project_id = $1`, projectID,
	).Scan(&stored, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrCodeWebhookNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get code webhook secret error: %w", err)
	}

	secret, err := integration.OpenSecret(stored, version, s.AESHashKey)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("code webhook secret can't be decrypted, was config.aes_hashkey changed? " + err.Error())
		return "", fmt.Errorf("open code webhook secret error: %w", err)
	}

	return secret.Token, nil
}
