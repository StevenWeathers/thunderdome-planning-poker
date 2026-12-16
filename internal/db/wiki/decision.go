package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetDecision gets what makes a page a decision record, nil when it isn't one. The records it replaces and those that
// replace it are listed when the reader can open them.
func (s *Service) GetDecision(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiDecision, error) {
	decision := &thunderdome.WikiDecision{SupersededBy: make([]*thunderdome.WikiDecisionLink, 0)}
	var supersedes sql.NullString
	err := s.DB.QueryRowContext(ctx,
		`SELECT d.number, d.status, COALESCE(to_char(d.decided_on, 'YYYY-MM-DD'), ''), d.supersedes_page_id::text
		FROM thunderdome.wiki_decision d
		JOIN thunderdome.wiki_page p ON p.id = d.page_id AND p.deleted_at IS NULL
		WHERE d.wiki_id = $1 AND d.page_id = $2`, wikiID, pageID,
	).Scan(&decision.Number, &decision.Status, &decision.DecidedOn, &supersedes)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki decision error: %w", err)
	}

	visible, visibleArgs := accessOf(ctx).can("p", false, 3)
	// the page's own record is found by the page it replaces, and the others by the page that replaces it
	links, err := s.decisionLinks(ctx, `d.supersedes_page_id = $2 AND d.wiki_id = $1`, wikiID, pageID, visible, visibleArgs)
	if err != nil {
		return nil, err
	}
	decision.SupersededBy = links
	if supersedes.Valid {
		found, err := s.decisionLinks(ctx, `d.page_id = $2 AND d.wiki_id = $1`, wikiID, supersedes.String, visible,
			visibleArgs)
		if err != nil {
			return nil, err
		}
		if len(found) > 0 {
			decision.Supersedes = found[0]
		}
	}

	return decision, nil
}

func (s *Service) decisionLinks(ctx context.Context, condition string, wikiID string, pageID string, visible string,
	visibleArgs []any,
) ([]*thunderdome.WikiDecisionLink, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT p.id, d.number, p.title, d.status FROM thunderdome.wiki_decision d
		JOIN thunderdome.wiki_page p ON p.id = d.page_id AND p.deleted_at IS NULL
		WHERE `+condition+` AND `+visible+` ORDER BY d.number DESC`, append([]any{wikiID, pageID}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("get wiki decision links error: %w", err)
	}
	defer rows.Close()

	links := make([]*thunderdome.WikiDecisionLink, 0)
	for rows.Next() {
		link := &thunderdome.WikiDecisionLink{}
		if err := rows.Scan(&link.PageID, &link.Number, &link.Title, &link.Status); err != nil {
			return nil, fmt.Errorf("scan wiki decision link error: %w", err)
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki decision links rows error: %w", err)
	}

	return links, nil
}

// SetDecision makes a page a decision record, giving it the next number of the wiki, or changes the record it is. A
// record that replaces another makes it superseded. A record that has reviewers can only be accepted once they have
// approved it.
func (s *Service) SetDecision(ctx context.Context, wikiID string, pageID string, input thunderdome.WikiDecisionInput,
) error {
	if err := input.Normalize(); err != nil {
		return err
	}

	return s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, true); err != nil {
			return err
		}
		var approval string
		if err := tx.QueryRowContext(ctx,
			`SELECT approval_status FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
			wikiID, pageID,
		).Scan(&approval); errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiPageNotFound
		} else if err != nil {
			return fmt.Errorf("get wiki page for decision error: %w", err)
		}

		var status string
		var decided sql.NullString
		err := tx.QueryRowContext(ctx,
			`SELECT status, to_char(decided_on, 'YYYY-MM-DD') FROM thunderdome.wiki_decision WHERE page_id = $1`, pageID,
		).Scan(&status, &decided)
		exists := !errors.Is(err, sql.ErrNoRows)
		if err != nil && exists {
			return fmt.Errorf("get wiki decision error: %w", err)
		}

		if input.Status == thunderdome.WikiDecisionAccepted && status != thunderdome.WikiDecisionAccepted &&
			approval != thunderdome.WikiApprovalNone && approval != thunderdome.WikiApprovalApproved {
			return thunderdome.ErrWikiDecisionNeedsApproval
		}

		if input.SupersedesID != "" {
			if err := checkSuperseded(ctx, tx, wikiID, pageID, input.SupersedesID); err != nil {
				return err
			}
		}

		// the day is the one given, or today for a record that is decided, or what it was
		decidedOn := input.DecidedOn
		if decidedOn == "" {
			decidedOn = decided.String
		}
		if input.DecidedOn == "" && decidedOn == "" &&
			slices.Contains([]string{thunderdome.WikiDecisionAccepted, thunderdome.WikiDecisionRejected}, input.Status) {
			decidedOn = "today"
		}

		if !exists {
			var number int
			if err := tx.QueryRowContext(ctx,
				`UPDATE thunderdome.wiki SET decision_seq = decision_seq + 1 WHERE id = $1 RETURNING decision_seq`, wikiID,
			).Scan(&number); err != nil {
				return fmt.Errorf("number wiki decision error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_decision (page_id, wiki_id, number) VALUES ($1, $2, $3)`,
				pageID, wikiID, number); err != nil {
				return fmt.Errorf("create wiki decision error: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_decision SET status = $2, supersedes_page_id = NULLIF($3, '')::uuid,
				decided_on = CASE WHEN $4 = 'today' THEN CURRENT_DATE ELSE NULLIF($4, '')::date END,
				updated_at = CURRENT_TIMESTAMP
			WHERE page_id = $1`, pageID, input.Status, input.SupersedesID, decidedOn); err != nil {
			return fmt.Errorf("update wiki decision error: %w", err)
		}
		if input.SupersedesID != "" {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.wiki_decision SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE page_id = $1`,
				input.SupersedesID, thunderdome.WikiDecisionSuperseded); err != nil {
				return fmt.Errorf("supersede wiki decision error: %w", err)
			}
		}

		return nil
	})
}

// checkSuperseded checks that the page of a record can be the one another replaces: that it is a record of the wiki,
// not the other itself nor one that is already replaced by it further back, and that the reader can open it
func checkSuperseded(ctx context.Context, tx *sql.Tx, wikiID string, pageID string, supersedesID string) error {
	if supersedesID == pageID {
		return thunderdome.ErrWikiDecisionInvalid
	}
	if err := requirePageOn(ctx, tx, wikiID, supersedesID, false); err != nil {
		return err
	}
	var valid bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_decision d
			JOIN thunderdome.wiki_page p ON p.id = d.page_id AND p.deleted_at IS NULL
			WHERE d.wiki_id = $1 AND d.page_id = $2)
		AND NOT EXISTS (
			WITH RECURSIVE chain AS (
				SELECT page_id, supersedes_page_id FROM thunderdome.wiki_decision WHERE page_id = $2
				UNION
				SELECT d.page_id, d.supersedes_page_id FROM thunderdome.wiki_decision d
				JOIN chain c ON d.page_id = c.supersedes_page_id
			) SELECT 1 FROM chain WHERE page_id = $3)`, wikiID, supersedesID, pageID,
	).Scan(&valid); err != nil {
		return fmt.Errorf("check wiki decision replaced error: %w", err)
	}
	if !valid {
		return thunderdome.ErrWikiDecisionInvalid
	}

	return nil
}

// RemoveDecision makes a decision record a plain page again. Its number isn't given again.
func (s *Service) RemoveDecision(ctx context.Context, wikiID string, pageID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_decision WHERE wiki_id = $1 AND page_id = $2`, wikiID, pageID); err != nil {
		return fmt.Errorf("remove wiki decision error: %w", err)
	}

	return nil
}

// DecisionLog lists the decision records of the wiki that the reader can open, by number
func (s *Service) DecisionLog(ctx context.Context, wikiID string, query thunderdome.WikiDecisionQuery,
) ([]*thunderdome.WikiDecisionRow, error) {
	rows := make([]*thunderdome.WikiDecisionRow, 0)
	if wikiID == "" {
		return rows, nil
	}
	query.Status = strings.ToLower(strings.TrimSpace(query.Status))
	if query.Status != "" && !slices.Contains(thunderdome.WikiDecisionStatuses, query.Status) {
		return nil, thunderdome.ErrWikiDecisionInvalid
	}

	conditions := []string{"d.wiki_id = $1", "p.deleted_at IS NULL"}
	args := []any{wikiID}
	if query.Status != "" {
		args = append(args, query.Status)
		conditions = append(conditions, fmt.Sprintf("d.status = $%d", len(args)))
	}
	if label := strings.TrimSpace(query.Label); label != "" {
		args = append(args, label)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (SELECT 1 FROM thunderdome.wiki_page_label pl
			JOIN thunderdome.wiki_label l ON l.id = pl.label_id
			WHERE pl.page_id = p.id AND lower(l.name) = lower($%d))`, len(args)))
	}
	visible, visibleArgs := accessOf(ctx).can("p", false, len(args)+1)
	conditions = append(conditions, visible)
	args = append(args, visibleArgs...)
	args = append(args, thunderdome.WikiDecisionMaxRows)

	found, err := s.DB.QueryContext(ctx,
		`SELECT p.id, d.number, p.title, p.icon, d.status,
			COALESCE(to_char(d.decided_on, 'YYYY-MM-DD'), to_char(d.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD')),
			COALESCE(ou.name, ''),
			COALESCE((SELECT string_agg(l.name, '`+assigneeSeparator+`' ORDER BY lower(l.name), l.id)
				FROM thunderdome.wiki_page_label pl JOIN thunderdome.wiki_label l ON l.id = pl.label_id
				WHERE pl.page_id = p.id), ''),
			COALESCE((SELECT max(n.number) FROM thunderdome.wiki_decision n
				JOIN thunderdome.wiki_page np ON np.id = n.page_id AND np.deleted_at IS NULL
				WHERE n.supersedes_page_id = d.page_id), 0)
		FROM thunderdome.wiki_decision d
		JOIN thunderdome.wiki_page p ON p.id = d.page_id
		LEFT JOIN thunderdome.users ou ON ou.id = COALESCE(p.owner_id, p.created_by)
		WHERE `+strings.Join(conditions, " AND ")+
			fmt.Sprintf(" ORDER BY d.number LIMIT $%d", len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("get wiki decision log error: %w", err)
	}
	defer found.Close()

	for found.Next() {
		row := &thunderdome.WikiDecisionRow{}
		var labels string
		if err := found.Scan(&row.PageID, &row.Number, &row.Title, &row.Icon, &row.Status, &row.Date, &row.OwnerName,
			&labels, &row.SupersededByNumber); err != nil {
			return nil, fmt.Errorf("scan wiki decision log row error: %w", err)
		}
		row.Labels = make([]string, 0)
		if labels != "" {
			row.Labels = strings.Split(labels, assigneeSeparator)
		}
		rows = append(rows, row)
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("get wiki decision log rows error: %w", err)
	}

	return rows, nil
}
