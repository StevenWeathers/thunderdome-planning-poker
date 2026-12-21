// Package wiki stores wikis and their pages
package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/markdown"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the wiki database service. Every page is read and written by its wiki as well as its ID, so a
// page can't be reached through a wiki it isn't in.
type Service struct {
	DB                  *sql.DB
	Logger              *otelzap.Logger
	HTMLSanitizerPolicy *bluemonday.Policy
	// Storage keeps images outside the database when the site is set to
	Storage *storage.Store
	// AppURL is where the app is, without a closing slash, which links in what webhooks are told begin with
	AppURL string
	// AESHashKey seals the secrets of outbound webhooks
	AESHashKey string
}

// owner is the column that says whose wiki it is, and the owner's ID
func owner(scope thunderdome.WikiScope) (column string, id string) {
	switch {
	case scope.ProjectID != "":
		return "project_id", scope.ProjectID
	case scope.TeamID != "":
		return "team_id", scope.TeamID
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID
	default:
		return "organization_id", scope.OrganizationID
	}
}

// WikiID gets the ID of the owner's wiki, empty when nothing has been written in it yet
func (s *Service) WikiID(ctx context.Context, scope thunderdome.WikiScope) (string, error) {
	column, ownerID := owner(scope)
	var id string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM thunderdome.wiki WHERE `+column+` = $1`, ownerID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get wiki error: %w", err)
	}

	return id, nil
}

// EnsureWiki gets the ID of the owner's wiki, making it if there is none
func (s *Service) EnsureWiki(ctx context.Context, scope thunderdome.WikiScope) (string, error) {
	column, ownerID := owner(scope)
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki (`+column+`) VALUES ($1) ON CONFLICT (`+column+`) DO NOTHING`, ownerID,
	); err != nil {
		return "", fmt.Errorf("create wiki error: %w", err)
	}

	return s.WikiID(ctx, scope)
}

// ListPages gets the wiki's pages, in order among their siblings
func (s *Service) ListPages(ctx context.Context, wikiID string) ([]*thunderdome.WikiPageSummary, error) {
	visible, visibleArgs := accessOf(ctx).can("wp", false, 2)
	// the same placeholders as the condition above, which are the same values
	editable, _ := accessOf(ctx).can("wp", true, 2)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.parent_id, wp.title, wp.position, wp.icon, COALESCE(wp.review_by < CURRENT_DATE, false), `+verificationStatus("wp")+`,
			wp.updated_at, wp.children_sort, wp.show_children, `+restrictedPage("wp")+`, NOT `+editable+`, wp.approval_status, wp.approval_changed,
			EXISTS (SELECT 1 FROM thunderdome.wiki_page_restriction own WHERE own.page_id = wp.id)
		FROM thunderdome.wiki_page wp
		WHERE wp.wiki_id = $1 AND wp.deleted_at IS NULL AND `+visible+`
		ORDER BY wp.position, wp.created_at, wp.id`, append([]any{wikiID}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("list wiki pages error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiPageSummary, 0)
	for rows.Next() {
		page := &thunderdome.WikiPageSummary{}
		if err := rows.Scan(&page.ID, &page.ParentID, &page.Title, &page.Position, &page.Icon,
			&page.ReviewOverdue, &page.Verification, &page.UpdatedAt, &page.ChildrenSort, &page.ShowChildren, &page.Restricted,
			&page.ReadOnly, &page.ApprovalStatus, &page.ApprovalChanged, &page.RestrictedHere); err != nil {
			return nil, fmt.Errorf("scan wiki page error: %w", err)
		}
		page.LabelIDs = make([]string, 0)
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki pages error: %w", err)
	}

	labels, err := s.pageLabels(ctx, wikiID)
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		if ids, found := labels[page.ID]; found {
			page.LabelIDs = ids
		}
	}

	return pages, nil
}

// GetPage gets one of the wiki's pages
func (s *Service) GetPage(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiPage, error) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	page := &thunderdome.WikiPage{}
	var owner sql.NullString
	editable, editableArgs := accessOf(ctx).can("p", true, 3)
	err := s.DB.QueryRowContext(ctx,
		`SELECT p.id, p.parent_id, p.title, p.position, p.format, p.markdown, p.body_html, p.version, COALESCE(p.created_by::text, ''),
			COALESCE(u.name, ''), p.updated_at, p.icon, p.cover, p.share_token IS NOT NULL AND p.share_locked_at IS NULL,
			COALESCE(p.owner_id, p.created_by)::text, COALESCE(ou.name, ''),
			COALESCE(to_char(p.review_by, 'YYYY-MM-DD'), ''), COALESCE(p.review_by < CURRENT_DATE, false),
			`+verificationStatus("p")+`, COALESCE(p.verified_by::text, ''), COALESCE(vu.name, ''),
			COALESCE(to_char(p.verified_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), ''),
			COALESCE(to_char(p.verified_until, 'YYYY-MM-DD'), ''),
			p.children_sort, p.show_children, `+restrictedPage("p")+`, NOT `+editable+`, p.approval_status, p.approval_changed,
			EXISTS (SELECT 1 FROM thunderdome.wiki_page_restriction own WHERE own.page_id = p.id)
		FROM thunderdome.wiki_page p
		LEFT JOIN thunderdome.users u ON u.id = p.updated_by
		LEFT JOIN thunderdome.users ou ON ou.id = COALESCE(p.owner_id, p.created_by)
		LEFT JOIN thunderdome.users vu ON vu.id = p.verified_by
		WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL`, append([]any{wikiID, pageID}, editableArgs...)...,
	).Scan(&page.ID, &page.ParentID, &page.Title, &page.Position, &page.Format, &page.Markdown, &page.BodyHTML,
		&page.Version, &page.CreatedByID,
		&page.UpdatedByName, &page.UpdatedAt, &page.Icon, &page.Cover, &page.Shared, &owner, &page.OwnerName,
		&page.ReviewBy, &page.ReviewOverdue, &page.Verification.Status, &page.Verification.VerifiedByID,
		&page.Verification.VerifiedByName, &page.Verification.VerifiedAt, &page.Verification.VerifiedUntil, &page.ChildrenSort, &page.ShowChildren, &page.Restricted,
		&page.ReadOnly, &page.ApprovalStatus, &page.ApprovalChanged, &page.RestrictedHere)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki page error: %w", err)
	}
	page.OwnerID = owner.String
	if page.Labels, err = s.pageLabelsOf(ctx, page.ID); err != nil {
		return nil, err
	}
	page.LabelIDs = make([]string, len(page.Labels))
	for i, label := range page.Labels {
		page.LabelIDs[i] = label.ID
	}
	if page.Backlinks, err = s.backlinks(ctx, wikiID, page.ID); err != nil {
		return nil, err
	}
	if page.Decision, err = s.GetDecision(ctx, wikiID, page.ID); err != nil {
		return nil, err
	}
	if page.Runbook, err = s.GetRunbook(ctx, wikiID, page.ID); err != nil {
		return nil, err
	}

	return page, nil
}

// backlinks gets the other pages of the wiki with a link to the page, which is told by where the link ends. Only its
// own wiki is looked in, as whoever reads the page may not be able to read any other.
func (s *Service) backlinks(ctx context.Context, wikiID string, pageID string) ([]*thunderdome.WikiPageLink, error) {
	// quotes in what is written are escaped, so only a link's address matches
	visible, visibleArgs := accessOf(ctx).can("wp", false, 3)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT wp.id, wp.title FROM thunderdome.wiki_page wp
		WHERE wp.wiki_id = $1 AND wp.id <> $2 AND wp.deleted_at IS NULL
			AND wp.body_html ~ ('href="[^"]*/wiki/' || $2::uuid::text || '["#?]') AND `+visible+`
		ORDER BY wp.title, wp.id`, append([]any{wikiID, pageID}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("get wiki backlinks error: %w", err)
	}
	defer rows.Close()

	links := make([]*thunderdome.WikiPageLink, 0)
	for rows.Next() {
		link := &thunderdome.WikiPageLink{}
		if err := rows.Scan(&link.ID, &link.Title); err != nil {
			return nil, fmt.Errorf("scan wiki backlink error: %w", err)
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki backlinks rows error: %w", err)
	}

	return links, nil
}

// changeTree makes a change to where pages are, one at a time for a wiki so that two can't make a loop between them
func (s *Service) changeTree(ctx context.Context, wikiID string, change func(tx *sql.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin wiki change error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM thunderdome.wiki WHERE id = $1 FOR UPDATE`, wikiID); err != nil {
		return fmt.Errorf("lock wiki error: %w", err)
	}
	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit wiki change error: %w", err)
	}

	return nil
}

// siblings gets the IDs of the pages under a parent, or at the top when it is nil, in order
func siblings(ctx context.Context, tx *sql.Tx, wikiID string, parentID *string) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM thunderdome.wiki_page
		WHERE wiki_id = $1 AND parent_id IS NOT DISTINCT FROM $2::uuid AND deleted_at IS NULL
		ORDER BY position, created_at, id`, wikiID, parentID)
	if err != nil {
		return nil, fmt.Errorf("list wiki siblings error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan wiki sibling error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki siblings error: %w", err)
	}

	return ids, nil
}

func requireParent(ctx context.Context, tx *sql.Tx, wikiID string, parentID *string) error {
	if parentID == nil {
		return nil
	}
	var found bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL)`,
		wikiID, *parentID,
	).Scan(&found); err != nil {
		return fmt.Errorf("get wiki parent error: %w", err)
	}
	if !found {
		return thunderdome.ErrWikiParentInvalid
	}

	return nil
}

// CreatePage adds a page after those under the parent, or at the top when it is nil. The input must be normalized.
func (s *Service) CreatePage(ctx context.Context, wikiID string, userID string, parentID *string,
	input thunderdome.WikiPageInput,
) (string, error) {
	body, _, err := s.RenderPage(input)
	if err != nil {
		return "", err
	}
	var id string

	err = s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID,
		).Scan(&count); err != nil {
			return fmt.Errorf("count wiki pages error: %w", err)
		}
		if count >= thunderdome.WikiPagesMax {
			return thunderdome.ErrWikiFull
		}
		if err := requireParent(ctx, tx, wikiID, parentID); err != nil {
			return err
		}
		if parentID != nil {
			if err := requirePageOn(ctx, tx, wikiID, *parentID, true); err != nil {
				return err
			}
		}
		if err := requireShareWritable(ctx, tx, wikiID, parentID, nil); err != nil {
			return err
		}

		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.wiki_page
				(wiki_id, parent_id, position, title, body_html, created_by, updated_by, format, markdown)
			SELECT $1, $2::uuid, COALESCE(MAX(position) + 1, 0), $3, $4, NULLIF($5, '')::uuid, NULLIF($5, '')::uuid,
				COALESCE(NULLIF($6, ''), 'rich'), $7
			FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND parent_id IS NOT DISTINCT FROM $2::uuid AND deleted_at IS NULL
			RETURNING id`,
			wikiID, parentID, input.Title, body, userID, input.Format, input.Markdown,
		).Scan(&id); err != nil {
			return fmt.Errorf("create wiki page error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by, format, markdown)
			VALUES ($1, 1, $2, $3, NULLIF($4, '')::uuid, COALESCE(NULLIF($5, ''), 'rich'), $6)`, id, input.Title, body, userID, input.Format,
			input.Markdown,
		); err != nil {
			return fmt.Errorf("create wiki page version error: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}
	mentioned := s.notifyMentioned(ctx, id, userID, 1, body)
	s.autoWatch(ctx, id, []string{userID})
	// those mentioned were told of that already
	s.tellWatchers(ctx, thunderdome.NotificationTypeWikiPageUpdated, id, userID, false, mentioned)
	s.saveItemLinks(ctx, id, body)
	s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageCreated, id, userID)

	return id, nil
}

// UpdatePage saves over the version of a page it started from, keeping what it saved as a new version. When someone
// else has saved the page since, nothing is changed. The input must be normalized.
func (s *Service) UpdatePage(ctx context.Context, wikiID string, pageID string, userID string, version int,
	input thunderdome.WikiPageInput,
) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	body, _, err := s.RenderPage(input)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`WITH saved AS (
			UPDATE thunderdome.wiki_page
			SET title = $4, body_html = $5, format = COALESCE(NULLIF($7, ''), 'rich'), markdown = $8, version = version + 1, updated_by = NULLIF($6, '')::uuid,
				updated_at = CURRENT_TIMESTAMP, change_kind = 'edited', changed_by = NULLIF($6, '')::uuid,
				changed_at = CURRENT_TIMESTAMP
			WHERE wiki_id = $1 AND id = $2 AND version = $3 AND deleted_at IS NULL
			RETURNING id, version, title, body_html, updated_by, format, markdown
		)
		INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by, format, markdown)
		SELECT id, version, title, body_html, updated_by, format, markdown FROM saved`,
		wikiID, pageID, version, input.Title, body, userID, input.Format, input.Markdown)
	if err != nil {
		return fmt.Errorf("update wiki page error: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("update wiki page error: %w", err)
	} else if n == 0 {
		if _, err := s.GetPage(ctx, wikiID, pageID); err != nil {
			return err
		}
		return thunderdome.ErrWikiPageChanged
	}
	mentioned := s.notifyMentioned(ctx, pageID, userID, version+1, body)
	s.autoWatch(ctx, pageID, []string{userID})
	// those mentioned were told of that already
	s.tellWatchers(ctx, thunderdome.NotificationTypeWikiPageUpdated, pageID, userID, false, mentioned)
	s.saveItemLinks(ctx, pageID, body)
	s.clearVerificationAfterSave(ctx, pageID)
	s.refreshApprovalAfterSave(ctx, pageID)
	s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageUpdated, pageID, userID)

	return nil
}

// MovePage puts a page under a parent, or at the top when it is nil, as that one of its siblings
func (s *Service) MovePage(ctx context.Context, wikiID string, pageID string, userID string, parentID *string,
	position int,
) error {
	var moved bool
	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, true); err != nil {
			return err
		}
		if parentID != nil {
			if err := requirePageOn(ctx, tx, wikiID, *parentID, true); err != nil {
				return err
			}
		}
		if err := requireParent(ctx, tx, wikiID, parentID); err != nil {
			return err
		}
		if parentID != nil {
			var below bool
			if err := tx.QueryRowContext(ctx,
				`WITH RECURSIVE subtree AS (
					SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2
					UNION SELECT c.id FROM thunderdome.wiki_page c JOIN subtree s ON c.parent_id = s.id
				)
				SELECT EXISTS (SELECT 1 FROM subtree WHERE id = $3)`, wikiID, pageID, *parentID,
			).Scan(&below); err != nil {
				return fmt.Errorf("check wiki parent error: %w", err)
			}
			if below {
				return thunderdome.ErrWikiParentInvalid
			}
		}

		var from *string
		err := tx.QueryRowContext(ctx,
			`SELECT parent_id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
			wikiID, pageID,
		).Scan(&from)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiPageNotFound
		}
		if err != nil {
			return fmt.Errorf("get wiki page error: %w", err)
		}
		if err := requireShareWritable(ctx, tx, wikiID, parentID, &pageID); err != nil {
			return err
		}
		before, err := siblings(ctx, tx, wikiID, from)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET parent_id = $3::uuid
			WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID, parentID,
		); err != nil {
			return fmt.Errorf("move wiki page error: %w", err)
		}

		ids, err := siblings(ctx, tx, wikiID, parentID)
		if err != nil {
			return err
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == pageID })
		at := max(0, min(position, len(ids)))

		// putting a page where it already is changes nothing to tell of
		samePlace := (from == nil) == (parentID == nil) && (from == nil || *from == *parentID) &&
			slices.Index(before, pageID) == at
		if !samePlace {
			moved = true
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.wiki_page SET change_kind = 'moved', changed_by = NULLIF($3, '')::uuid,
					changed_at = CURRENT_TIMESTAMP
				WHERE wiki_id = $1 AND id = $2`, wikiID, pageID, userID,
			); err != nil {
				return fmt.Errorf("record wiki page move error: %w", err)
			}
		}

		return setOrder(ctx, tx, wikiID, slices.Insert(ids, at, pageID))
	})
	if err == nil {
		s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageMoved, pageID, userID)
		if moved {
			s.tellWatchers(ctx, thunderdome.NotificationTypeWikiPageMoved, pageID, userID, false)
		}
	}

	return err
}

// setOrder gives the pages, which share a parent, the positions of their place in the list
func setOrder(ctx context.Context, tx *sql.Tx, wikiID string, ids []string) error {
	for i, id := range ids {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET position = $3 WHERE wiki_id = $1 AND id = $2`, wikiID, id, i,
		); err != nil {
			return fmt.Errorf("order wiki pages error: %w", err)
		}
	}

	return nil
}

// DeletePage moves a page and those below it to the trash. Unless they are an admin, all of them have to be ones the
// person made.
func (s *Service) DeletePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error {
	const subtree = `WITH RECURSIVE subtree AS (
		SELECT id, created_by FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
		UNION SELECT c.id, c.created_by FROM thunderdome.wiki_page c JOIN subtree s ON c.parent_id = s.id
		WHERE c.deleted_at IS NULL
	) `

	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		var pages, others int
		if err := tx.QueryRowContext(ctx,
			subtree+`SELECT COUNT(*), COUNT(*) FILTER (WHERE created_by IS DISTINCT FROM NULLIF($3, '')::uuid)
			FROM subtree`, wikiID, pageID, userID,
		).Scan(&pages, &others); err != nil {
			return fmt.Errorf("get wiki subtree error: %w", err)
		}
		if pages == 0 {
			return thunderdome.ErrWikiPageNotFound
		}
		if err := requireSubtreeEdit(ctx, tx, subtree, wikiID, pageID); err != nil {
			return err
		}
		if !admin && others > 0 {
			return thunderdome.ErrWikiPageForbidden
		}
		if _, err := tx.ExecContext(ctx,
			subtree+`UPDATE thunderdome.wiki_page SET deleted_at = CURRENT_TIMESTAMP, deleted_by = NULLIF($3, '')::uuid,
				share_token = NULL
			WHERE wiki_id = $1 AND id IN (SELECT id FROM subtree)`, wikiID, pageID, userID,
		); err != nil {
			return fmt.Errorf("delete wiki page error: %w", err)
		}

		return nil
	})
	if err == nil {
		s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageDeleted, pageID, userID)
		s.tellWatchers(ctx, thunderdome.NotificationTypeWikiPageDeleted, pageID, userID, true)
	}

	return err
}

// ListVersions gets the saves of one of the wiki's pages, newest first
func (s *Service) ListVersions(ctx context.Context, wikiID string, pageID string, limit int, offset int) (
	[]*thunderdome.WikiPageVersionSummary, error,
) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT v.version, v.title, COALESCE(u.name, ''), v.created_at
		FROM thunderdome.wiki_page_version v
		JOIN thunderdome.wiki_page p ON p.id = v.page_id
		LEFT JOIN thunderdome.users u ON u.id = v.created_by
		WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL
		ORDER BY v.version DESC LIMIT $3 OFFSET $4`, wikiID, pageID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list wiki page versions error: %w", err)
	}
	defer rows.Close()

	versions := make([]*thunderdome.WikiPageVersionSummary, 0)
	for rows.Next() {
		version := &thunderdome.WikiPageVersionSummary{}
		if err := rows.Scan(&version.Version, &version.Title, &version.CreatedByName, &version.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan wiki page version error: %w", err)
		}
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page versions error: %w", err)
	}

	return versions, nil
}

// GetVersion gets one of the wiki's pages as it was saved
func (s *Service) GetVersion(ctx context.Context, wikiID string, pageID string, number int) (
	*thunderdome.WikiPageVersion, error,
) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	version := &thunderdome.WikiPageVersion{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT v.version, v.title, COALESCE(u.name, ''), v.created_at, v.format, v.markdown, v.body_html
		FROM thunderdome.wiki_page_version v
		JOIN thunderdome.wiki_page p ON p.id = v.page_id
		LEFT JOIN thunderdome.users u ON u.id = v.created_by
		WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL AND v.version = $3`, wikiID, pageID, number,
	).Scan(&version.Version, &version.Title, &version.CreatedByName, &version.CreatedAt, &version.Format,
		&version.Markdown, &version.BodyHTML)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get wiki page version error: %w", err)
	}

	return version, nil
}

// deleted selects a page in the trash and those deleted along with it, which share its time of deletion
const deleted = `WITH RECURSIVE deleted AS (
	SELECT id, created_by, deleted_at FROM thunderdome.wiki_page
	WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NOT NULL
	UNION SELECT c.id, c.created_by, c.deleted_at FROM thunderdome.wiki_page c
	JOIN deleted d ON c.parent_id = d.id AND c.deleted_at = d.deleted_at
) `

// ListTrash gets the wiki's deleted pages, the last deleted first. Those deleted along with one above them are counted
// with it rather than listed.
func (s *Service) ListTrash(ctx context.Context, wikiID string) ([]*thunderdome.WikiTrashedPage, error) {
	visible, visibleArgs := accessOf(ctx).can("p", false, 2)
	rows, err := s.DB.QueryContext(ctx,
		`WITH RECURSIVE deleted AS (
			SELECT p.id AS root, p.id, p.deleted_at FROM thunderdome.wiki_page p
			LEFT JOIN thunderdome.wiki_page parent ON parent.id = p.parent_id
			WHERE p.wiki_id = $1 AND p.deleted_at IS NOT NULL AND parent.deleted_at IS DISTINCT FROM p.deleted_at
				AND `+visible+`
			UNION SELECT d.root, c.id, c.deleted_at FROM thunderdome.wiki_page c
			JOIN deleted d ON c.parent_id = d.id AND c.deleted_at = d.deleted_at
		)
		SELECT p.id, p.title, COUNT(*), COALESCE(p.created_by::text, ''), COALESCE(u.name, ''), p.deleted_at
		FROM deleted d
		JOIN thunderdome.wiki_page p ON p.id = d.root
		LEFT JOIN thunderdome.users u ON u.id = p.deleted_by
		GROUP BY p.id, u.name
		ORDER BY p.deleted_at DESC, p.title, p.id`, append([]any{wikiID}, visibleArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("list wiki trash error: %w", err)
	}
	defer rows.Close()

	pages := make([]*thunderdome.WikiTrashedPage, 0)
	for rows.Next() {
		page := &thunderdome.WikiTrashedPage{}
		if err := rows.Scan(&page.ID, &page.Title, &page.Pages, &page.CreatedByID, &page.DeletedByName,
			&page.DeletedAt); err != nil {
			return nil, fmt.Errorf("scan wiki trash error: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki trash error: %w", err)
	}

	return pages, nil
}

// RestorePage takes a page and those deleted with it out of the trash. It goes back where it was, or to the top when
// the page it was under is still deleted. Unless they are an admin, all of them have to be ones the person made.
func (s *Service) RestorePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error {
	err := s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, true); err != nil {
			return err
		}
		var pages, others int
		if err := tx.QueryRowContext(ctx,
			deleted+`SELECT COUNT(*), COUNT(*) FILTER (WHERE created_by IS DISTINCT FROM NULLIF($3, '')::uuid)
			FROM deleted`, wikiID, pageID, userID,
		).Scan(&pages, &others); err != nil {
			return fmt.Errorf("get wiki trash error: %w", err)
		}
		if pages == 0 {
			return thunderdome.ErrWikiPageNotFound
		}
		if !admin && others > 0 {
			return thunderdome.ErrWikiPageForbidden
		}

		var orphan bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page p
				JOIN thunderdome.wiki_page parent ON parent.id = p.parent_id AND parent.deleted_at IS NOT NULL
				WHERE p.wiki_id = $1 AND p.id = $2)`, wikiID, pageID,
		).Scan(&orphan); err != nil {
			return fmt.Errorf("get restored wiki page parent error: %w", err)
		}
		if orphan {
			// what the pages it was under restricted it to goes with it to the top
			if err := keepInheritedRestriction(ctx, tx, wikiID, pageID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.wiki_page SET parent_id = NULL WHERE wiki_id = $1 AND id = $2`, wikiID, pageID,
			); err != nil {
				return fmt.Errorf("move restored wiki page error: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			deleted+`UPDATE thunderdome.wiki_page SET deleted_at = NULL, deleted_by = NULL
			WHERE wiki_id = $1 AND id IN (SELECT id FROM deleted)`, wikiID, pageID,
		); err != nil {
			return fmt.Errorf("restore wiki page error: %w", err)
		}
		// only the page asked for is told of, as with those deleted along with it
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET change_kind = 'restored', changed_by = NULLIF($3, '')::uuid,
				changed_at = CURRENT_TIMESTAMP
			WHERE wiki_id = $1 AND id = $2`, wikiID, pageID, userID,
		); err != nil {
			return fmt.Errorf("record wiki page restore error: %w", err)
		}

		return nil
	})
	if err == nil {
		s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageRestored, pageID, userID)
	}

	return err
}

// PurgePage removes a page in the trash for good, with its history and the pages deleted with it
func (s *Service) PurgePage(ctx context.Context, wikiID string, pageID string) error {
	return s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, true); err != nil {
			return err
		}
		// pages under these that were deleted at another time are in the trash by themselves, and stay there, held to
		// what the pages going restricted them to
		rows, err := tx.QueryContext(ctx,
			deleted+`SELECT id FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND parent_id IN (SELECT id FROM deleted) AND id NOT IN (SELECT id FROM deleted)`,
			wikiID, pageID)
		if err != nil {
			return fmt.Errorf("list kept wiki trash error: %w", err)
		}
		var kept []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan kept wiki trash error: %w", err)
			}
			kept = append(kept, id)
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return fmt.Errorf("list kept wiki trash error: %w", err)
		}
		for _, id := range kept {
			if err := keepInheritedRestriction(ctx, tx, wikiID, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx,
			deleted+`UPDATE thunderdome.wiki_page SET parent_id = NULL
			WHERE wiki_id = $1 AND parent_id IN (SELECT id FROM deleted) AND id NOT IN (SELECT id FROM deleted)`,
			wikiID, pageID,
		); err != nil {
			return fmt.Errorf("keep wiki trash error: %w", err)
		}
		result, err := tx.ExecContext(ctx,
			deleted+`DELETE FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id IN (SELECT id FROM deleted)`,
			wikiID, pageID)
		if err != nil {
			return fmt.Errorf("purge wiki page error: %w", err)
		}
		if n, err := result.RowsAffected(); err == nil && n == 0 {
			return thunderdome.ErrWikiPageNotFound
		}

		return nil
	})
}

// RenderPage gets the HTML a page written this way would show, and what of its Markdown rich text couldn't hold
func (s *Service) RenderPage(input thunderdome.WikiPageInput) (string, []string, error) {
	source, lost := input.BodyHTML, make([]string, 0)
	if input.Format == thunderdome.WikiFormatMarkdown {
		rendered, missing, err := markdown.ToHTML(input.Markdown)
		if errors.Is(err, markdown.ErrTooComplex) {
			return "", nil, thunderdome.ErrWikiPageTooComplex
		}
		if err != nil {
			return "", nil, err
		}
		source, lost = rendered, missing
	}

	return s.HTMLSanitizerPolicy.Sanitize(source), lost, nil
}

// ToMarkdown writes a rich text body as Markdown, and says what of it Markdown couldn't hold. It is sanitized first, so
// that the HTML kept in the Markdown is no more than a page may show.
func (s *Service) ToMarkdown(bodyHTML string) (string, []string, error) {
	return markdown.FromHTML(s.HTMLSanitizerPolicy.Sanitize(bodyHTML))
}
