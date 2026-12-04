package workitem

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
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
// item keys. One that is already linked is updated, as a pull request's title and state change. It returns the
// keys of the work items that were linked. Work items that don't exist, and those that have as many links as they
// may, are skipped, because a host can't be told to send something else.
func (s *Service) RecordCodeEvent(ctx context.Context, projectID string, event thunderdome.CodeEvent) ([]string, error) {
	event, err := event.Normalize()
	if err != nil {
		return nil, err
	}

	keys := make([]string, 0)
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

		rows, err := tx.QueryContext(ctx,
			`SELECT id, item_key FROM thunderdome.project_item
			WHERE project_id = $1 AND item_key = ANY($2::text[]) ORDER BY item_key`, projectID, wanted)
		if err != nil {
			return fmt.Errorf("find mentioned items error: %w", err)
		}
		type found struct{ id, key string }
		items := make([]found, 0, len(wanted))
		for rows.Next() {
			var f found
			if err := rows.Scan(&f.id, &f.key); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan mentioned item error: %w", err)
			}
			items = append(items, f)
		}
		_ = rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("find mentioned items error: %w", err)
		}

		for _, item := range items {
			// the project lock keeps simultaneous events from passing the limit together
			var created bool
			err := tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.project_item_code_link
					(project_id, item_id, kind, repository, reference, url, title, status, author, branch)
				SELECT $1::uuid, $2::uuid, $3::text, $4::text, $5::text, $6::text, $7::text, $8::text, $9::text, $10::text
				WHERE EXISTS (SELECT 1 FROM thunderdome.project_item_code_link
						WHERE item_id = $2 AND kind = $3 AND repository = $4 AND reference = $5)
					OR (SELECT COUNT(*) FROM thunderdome.project_item_code_link WHERE item_id = $2) < $11::int
				ON CONFLICT (item_id, kind, repository, reference) DO UPDATE SET
					url = EXCLUDED.url, title = EXCLUDED.title, status = EXCLUDED.status,
					author = EXCLUDED.author, branch = EXCLUDED.branch, updated_at = NOW()
				RETURNING xmax = 0`,
				projectID, item.id, event.Kind, event.Repository, event.Reference, event.URL, event.Title,
				event.Status, event.Author, event.Branch, thunderdome.CodeLinkMaxPerItem,
			).Scan(&created)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return fmt.Errorf("record code link error: %w", err)
			}
			keys = append(keys, item.key)

			// only the first time is history, the state of a pull request changes often
			if created {
				if err := recordCodeLink(ctx, tx, item.id, event.Title); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return keys, nil
}

// recordCodeLink adds a code link to an item's history, as nobody's doing, and marks the item changed
func recordCodeLink(ctx context.Context, tx *sql.Tx, itemID string, title string) error {
	if err := addHistory(ctx, tx, itemID, "", thunderdome.ItemHistoryCodeLinks, nil,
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
