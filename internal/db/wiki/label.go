package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// uniqueViolation is the code of Postgres for a value that is already there
const uniqueViolation = "23505"

// ListLabels gets the wiki's labels by name, with how many pages have each
func (s *Service) ListLabels(ctx context.Context, wikiID string) ([]*thunderdome.WikiLabel, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.id, l.name, (SELECT COUNT(*) FROM thunderdome.wiki_page_label pl
			JOIN thunderdome.wiki_page p ON p.id = pl.page_id
			WHERE pl.label_id = l.id AND p.deleted_at IS NULL)
		FROM thunderdome.wiki_label l WHERE l.wiki_id = $1 ORDER BY lower(l.name), l.id`, wikiID)
	if err != nil {
		return nil, fmt.Errorf("list wiki labels error: %w", err)
	}
	defer rows.Close()

	labels := make([]*thunderdome.WikiLabel, 0)
	for rows.Next() {
		label := &thunderdome.WikiLabel{}
		if err := rows.Scan(&label.ID, &label.Name, &label.Pages); err != nil {
			return nil, fmt.Errorf("scan wiki label error: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki labels error: %w", err)
	}

	return labels, nil
}

// pageLabels gets the labels of each of the wiki's pages, by page ID
func (s *Service) pageLabels(ctx context.Context, wikiID string) (map[string][]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT pl.page_id, pl.label_id FROM thunderdome.wiki_page_label pl
		JOIN thunderdome.wiki_label l ON l.id = pl.label_id
		WHERE l.wiki_id = $1 ORDER BY lower(l.name), l.id`, wikiID)
	if err != nil {
		return nil, fmt.Errorf("list wiki page labels error: %w", err)
	}
	defer rows.Close()

	byPage := make(map[string][]string)
	for rows.Next() {
		var pageID, labelID string
		if err := rows.Scan(&pageID, &labelID); err != nil {
			return nil, fmt.Errorf("scan wiki page label error: %w", err)
		}
		byPage[pageID] = append(byPage[pageID], labelID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page labels error: %w", err)
	}

	return byPage, nil
}

// CreateLabel adds a label to the wiki, whose name must not be that of another, whatever the case
func (s *Service) CreateLabel(ctx context.Context, wikiID string, name string) (*thunderdome.WikiLabel, error) {
	name, err := thunderdome.NormalizeWikiLabelName(name)
	if err != nil {
		return nil, err
	}
	label := &thunderdome.WikiLabel{Name: name}
	// the count and the insert are one statement, so that two at once can't go past the limit
	err = s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.wiki_label (wiki_id, name)
		SELECT $1, $2 WHERE (SELECT COUNT(*) FROM thunderdome.wiki_label WHERE wiki_id = $1) < $3
		RETURNING id`, wikiID, name, thunderdome.WikiLabelsMax,
	).Scan(&label.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiLabelsFull
	}
	if isUniqueViolation(err) {
		return nil, thunderdome.ErrWikiLabelExists
	}
	if err != nil {
		return nil, fmt.Errorf("create wiki label error: %w", err)
	}

	return label, nil
}

// RenameLabel changes a label's name, for every page that has it
func (s *Service) RenameLabel(ctx context.Context, wikiID string, labelID string, name string) error {
	name, err := thunderdome.NormalizeWikiLabelName(name)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(labelID); err != nil {
		return thunderdome.ErrWikiLabelNotFound
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_label SET name = $3 WHERE wiki_id = $1 AND id = $2`, wikiID, labelID, name)
	if isUniqueViolation(err) {
		return thunderdome.ErrWikiLabelExists
	}
	if err != nil {
		return fmt.Errorf("rename wiki label error: %w", err)
	}

	return requireLabel(result)
}

// DeleteLabel removes a label, from every page that has it
func (s *Service) DeleteLabel(ctx context.Context, wikiID string, labelID string) error {
	if _, err := uuid.Parse(labelID); err != nil {
		return thunderdome.ErrWikiLabelNotFound
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_label WHERE wiki_id = $1 AND id = $2`, wikiID, labelID)
	if err != nil {
		return fmt.Errorf("delete wiki label error: %w", err)
	}

	return requireLabel(result)
}

// SetPageLabels gives a page exactly the labels, which are the wiki's own. A page has up to
// thunderdome.WikiPageLabelsMax.
func (s *Service) SetPageLabels(ctx context.Context, wikiID string, pageID string, labelIDs []string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	ids := make([]string, 0, len(labelIDs))
	for _, id := range labelIDs {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return thunderdome.ErrWikiLabelNotFound
		}
		ids = append(ids, parsed.String())
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) > thunderdome.WikiPageLabelsMax {
		return thunderdome.ErrWikiLabelsFull
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin wiki page labels error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the page is locked, so that two changes to its labels follow one another
	var found string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL FOR UPDATE`,
		wikiID, pageID,
	).Scan(&found); errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrWikiPageNotFound
	} else if err != nil {
		return fmt.Errorf("find wiki page error: %w", err)
	}
	var own int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.wiki_label WHERE wiki_id = $1 AND id::text = ANY($2::text[])`, wikiID, ids,
	).Scan(&own); err != nil {
		return fmt.Errorf("check wiki labels error: %w", err)
	}
	if own != len(ids) {
		return thunderdome.ErrWikiLabelNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.wiki_page_label WHERE page_id = $1`, pageID); err != nil {
		return fmt.Errorf("clear wiki page labels error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_label (page_id, label_id)
		SELECT $1, id FROM thunderdome.wiki_label WHERE wiki_id = $2 AND id::text = ANY($3::text[])`,
		pageID, wikiID, ids,
	); err != nil {
		return fmt.Errorf("set wiki page labels error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit wiki page labels error: %w", err)
	}

	return nil
}

// pageLabelsOf gets the labels of a page, by name
func (s *Service) pageLabelsOf(ctx context.Context, pageID string) ([]*thunderdome.WikiLabel, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.id, l.name FROM thunderdome.wiki_page_label pl
		JOIN thunderdome.wiki_label l ON l.id = pl.label_id
		WHERE pl.page_id = $1 ORDER BY lower(l.name), l.id`, pageID)
	if err != nil {
		return nil, fmt.Errorf("get wiki page labels error: %w", err)
	}
	defer rows.Close()

	labels := make([]*thunderdome.WikiLabel, 0)
	for rows.Next() {
		label := &thunderdome.WikiLabel{}
		if err := rows.Scan(&label.ID, &label.Name); err != nil {
			return nil, fmt.Errorf("scan wiki page label error: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki page labels error: %w", err)
	}

	return labels, nil
}

// copyLabels gives a copy of a page the labels of the page it was made from. Within a wiki they are the same labels,
// and in another they are those of the same name there, made where there is room.
func (s *Service) copyLabels(ctx context.Context, tx *sql.Tx, fromWikiID string, fromPageID string, toWikiID string,
	toPageID string,
) error {
	if fromWikiID == toWikiID {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_label (page_id, label_id)
			SELECT $2, label_id FROM thunderdome.wiki_page_label WHERE page_id = $1`, fromPageID, toPageID,
		); err != nil {
			return fmt.Errorf("copy wiki page labels error: %w", err)
		}

		return nil
	}

	// the labels the other wiki lacks are made first, as many as it has room for
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_label (wiki_id, name)
		SELECT $3, l.name FROM thunderdome.wiki_page_label pl
		JOIN thunderdome.wiki_label l ON l.id = pl.label_id
		WHERE pl.page_id = $1 AND l.wiki_id = $2
			AND NOT EXISTS (SELECT 1 FROM thunderdome.wiki_label o WHERE o.wiki_id = $3 AND lower(o.name) = lower(l.name))
		ORDER BY lower(l.name)
		LIMIT GREATEST($4::bigint - (SELECT COUNT(*) FROM thunderdome.wiki_label WHERE wiki_id = $3), 0)
		ON CONFLICT DO NOTHING`, fromPageID, fromWikiID, toWikiID, thunderdome.WikiLabelsMax,
	); err != nil {
		return fmt.Errorf("copy wiki labels error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_label (page_id, label_id)
		SELECT $4, o.id FROM thunderdome.wiki_page_label pl
		JOIN thunderdome.wiki_label l ON l.id = pl.label_id
		JOIN thunderdome.wiki_label o ON o.wiki_id = $3 AND lower(o.name) = lower(l.name)
		WHERE pl.page_id = $1 AND l.wiki_id = $2
		ON CONFLICT DO NOTHING`, fromPageID, fromWikiID, toWikiID, toPageID,
	); err != nil {
		return fmt.Errorf("copy wiki page labels error: %w", err)
	}

	return nil
}

func requireLabel(result sql.Result) error {
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiLabelNotFound, err)
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}
