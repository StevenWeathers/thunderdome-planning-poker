package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// viewerAccess is the viewer that wiki pages are read as, which holds back none when the context has no one
type viewerAccess struct {
	on     bool
	viewer thunderdome.WikiViewer
}

func accessOf(ctx context.Context) viewerAccess {
	viewer, ok := thunderdome.WikiViewerFrom(ctx)

	return viewerAccess{on: ok && viewer.UserID != "", viewer: viewer}
}

// can is the condition on the page named by an SQL expression, that the viewer can read it, or change it when edit,
// along with the arguments it needs, whose placeholders are numbered from next. A page is held to every restriction
// of the pages above it, so the viewer must be let in at each. The condition names no table but the page's, whose
// alias must not be rp, rs, r, anc or w0.
func (a viewerAccess) can(page string, edit bool, next int) (string, []any) {
	if !a.on {
		return "TRUE", nil
	}

	return canAs(page, edit, "$"+strconv.Itoa(next)+"::uuid", "$"+strconv.Itoa(next+1)+"::boolean"),
		[]any{a.viewer.UserID, a.viewer.Admin}
}

// canAs is access.Can for a viewer and whether they are an admin that are SQL expressions
func canAs(page string, edit bool, user string, admin string) string {
	return access.Can(page, edit, user, admin)
}

// requirePage is the check that the context's viewer can read the page, or change it when edit, for the methods that
// work on one. A page that can't be read is not found, so that its being there isn't told. It does nothing when the
// context has no viewer.
func (s *Service) requirePage(ctx context.Context, wikiID string, pageID string, edit bool) error {
	return requirePageOn(ctx, s.DB, wikiID, pageID, edit)
}

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func requirePageOn(ctx context.Context, db queryRower, wikiID string, pageID string, edit bool) error {
	access := accessOf(ctx)
	if !access.on {
		return nil
	}
	checks := []bool{false}
	if edit {
		checks = append(checks, true)
	}
	for _, check := range checks {
		condition, args := access.can("wp", check, 3)
		var found bool
		if err := db.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page wp WHERE wp.wiki_id = $1 AND wp.id = $2 AND `+condition+`)`,
			append([]any{wikiID, pageID}, args...)...,
		).Scan(&found); err != nil {
			return fmt.Errorf("check wiki page access error: %w", err)
		}
		if !found && !check {
			return thunderdome.ErrWikiPageNotFound
		}
		if !found {
			return thunderdome.ErrWikiPageForbidden
		}
	}

	return nil
}

// requireSubtreeEdit is the check that the context's viewer can change every page of the subtree the query, which
// begins with a WITH RECURSIVE one named subtree of the wiki's $1 and page's $2, selects. A restricted page below can't
// be deleted along with the one above it by one who is not let in to it.
func requireSubtreeEdit(ctx context.Context, tx *sql.Tx, subtree string, wikiID string, pageID string) error {
	access := accessOf(ctx)
	if !access.on {
		return nil
	}
	condition, args := access.can("wp", true, 3)
	var blocked int
	if err := tx.QueryRowContext(ctx,
		subtree+`SELECT COUNT(*) FROM subtree JOIN thunderdome.wiki_page wp ON wp.id = subtree.id
		WHERE NOT `+condition, append([]any{wikiID, pageID}, args...)...,
	).Scan(&blocked); err != nil {
		return fmt.Errorf("check wiki subtree access error: %w", err)
	}
	if blocked > 0 {
		return thunderdome.ErrWikiPageForbidden
	}

	return nil
}

func publicPage(page string) string { return access.Public(page) }

// requireUnrestricted is the check that nothing restricts who can read the page, for what would show it to people who
// can't, such as a public link or a template, which every writer of the wiki can use. It is ErrWikiPageRestricted when
// something does, and ErrWikiPageNotFound when there is no such page.
func requireUnrestricted(ctx context.Context, db queryRower, wikiID string, pageID string) error {
	var open bool
	if err := db.QueryRowContext(ctx,
		`SELECT `+publicPage("wp")+` FROM thunderdome.wiki_page wp
		WHERE wp.wiki_id = $1 AND wp.id = $2 AND wp.deleted_at IS NULL`, wikiID, pageID,
	).Scan(&open); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiPageNotFound
		}

		return fmt.Errorf("check wiki page restriction error: %w", err)
	}
	if !open {
		return thunderdome.ErrWikiPageRestricted
	}

	return nil
}

// copyRestriction gives the page toID the restriction of fromID, with who it lets in, so that a copy of a page isn't
// open to those the page isn't. The person making the copy is let in to a restricted copy, as the page may have been
// theirs to read as its owner. A page with no restriction of its own is left so.
func copyRestriction(ctx context.Context, tx *sql.Tx, fromID string, toID string, toWikiID string, userID string) error {
	result, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_restriction (page_id, wiki_id, read_restricted, edit_restricted, updated_by)
		SELECT $2::uuid, $3::uuid, read_restricted, edit_restricted, NULLIF($4, '')::uuid
		FROM thunderdome.wiki_page_restriction WHERE page_id = $1`, fromID, toID, toWikiID, userID)
	if err != nil {
		return fmt.Errorf("copy wiki page restriction error: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_restriction_user (page_id, user_id, can_edit)
		SELECT $2::uuid, user_id, can_edit FROM thunderdome.wiki_page_restriction_user WHERE page_id = $1`,
		fromID, toID,
	); err != nil {
		return fmt.Errorf("copy wiki page restriction people error: %w", err)
	}
	if userID != "" {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_restriction_user (page_id, user_id, can_edit) VALUES ($1, $2, TRUE)
			ON CONFLICT (page_id, user_id) DO UPDATE SET can_edit = TRUE`, toID, userID,
		); err != nil {
			return fmt.Errorf("let in wiki page restriction copier error: %w", err)
		}
	}

	return nil
}

// requireNoInheritedRestriction is the check that no page above the page restricts it, for a copy of a page into another
// wiki, which can't carry what is above it. ErrWikiPageRestricted says one does.
func requireNoInheritedRestriction(ctx context.Context, db queryRower, wikiID string, pageID string) error {
	var inherited bool
	if err := db.QueryRowContext(ctx,
		`WITH RECURSIVE anc(id, parent_id) AS (
			SELECT p.id, p.parent_id FROM thunderdome.wiki_page p
			WHERE p.wiki_id = $1 AND p.id = (SELECT parent_id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2)
			UNION ALL SELECT a.id, a.parent_id FROM thunderdome.wiki_page a JOIN anc ON a.id = anc.parent_id)
		SELECT EXISTS (SELECT 1 FROM anc JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = anc.id
			WHERE rs.read_restricted OR rs.edit_restricted)`, wikiID, pageID,
	).Scan(&inherited); err != nil {
		return fmt.Errorf("check inherited wiki page restriction error: %w", err)
	}
	if inherited {
		return thunderdome.ErrWikiPageRestricted
	}

	return nil
}

func restrictedPage(page string) string { return access.Restricted(page) }

// GetPageRestriction gets who a page is restricted to, and the page above it that restricts it, if one does
func (s *Service) GetPageRestriction(ctx context.Context, wikiID string, pageID string,
) (*thunderdome.WikiRestriction, error) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	restriction := &thunderdome.WikiRestriction{People: make([]*thunderdome.WikiRestrictionPerson, 0)}
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL)`,
		wikiID, pageID,
	).Scan(&found); err != nil {
		return nil, fmt.Errorf("find wiki page error: %w", err)
	}
	if !found {
		return nil, thunderdome.ErrWikiPageNotFound
	}

	err := s.DB.QueryRowContext(ctx,
		`SELECT read_restricted, edit_restricted FROM thunderdome.wiki_page_restriction WHERE page_id = $1`, pageID,
	).Scan(&restriction.ReadRestricted, &restriction.EditRestricted)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get wiki page restriction error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.name, ru.can_edit FROM thunderdome.wiki_page_restriction_user ru
		JOIN thunderdome.users u ON u.id = ru.user_id
		WHERE ru.page_id = $1 ORDER BY lower(u.name), u.id`, pageID)
	if err != nil {
		return nil, fmt.Errorf("list wiki page restriction people error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		person := &thunderdome.WikiRestrictionPerson{}
		if err := rows.Scan(&person.UserID, &person.Name, &person.CanEdit); err != nil {
			return nil, fmt.Errorf("scan wiki page restriction person error: %w", err)
		}
		restriction.People = append(restriction.People, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page restriction people error: %w", err)
	}

	// the nearest page above that restricts this one, which the reader can read as they can read this one
	link := &thunderdome.WikiPageLink{}
	err = s.DB.QueryRowContext(ctx,
		`WITH RECURSIVE anc(id, parent_id, depth) AS (
			SELECT p.id, p.parent_id, 1 FROM thunderdome.wiki_page p
			WHERE p.wiki_id = $1 AND p.id = (SELECT parent_id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2)
			UNION ALL SELECT a.id, a.parent_id, anc.depth + 1 FROM thunderdome.wiki_page a JOIN anc ON a.id = anc.parent_id)
		SELECT p.id, p.title FROM anc JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = anc.id
		JOIN thunderdome.wiki_page p ON p.id = anc.id
		WHERE rs.read_restricted OR rs.edit_restricted ORDER BY anc.depth LIMIT 1`, wikiID, pageID,
	).Scan(&link.ID, &link.Title)
	if err == nil {
		restriction.Inherited = link
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get inherited wiki page restriction error: %w", err)
	}

	return restriction, nil
}

// SetPageRestriction restricts who can read or change a page, or lifts the restriction when it holds no one back. It
// is for an admin or the page's owner who can change the page. The people it lets in must be those who can read the
// wiki. A restriction on reading ends the public link of the page and of the pages below it.
func (s *Service) SetPageRestriction(ctx context.Context, wikiID string, pageID string, userID string, admin bool,
	input thunderdome.WikiRestrictionInput,
) error {
	if err := input.Validate(); err != nil {
		return err
	}

	return s.changeTree(ctx, wikiID, func(tx *sql.Tx) error {
		if err := requirePageOn(ctx, tx, wikiID, pageID, true); err != nil {
			return err
		}
		var owner sql.NullString
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(owner_id, created_by)::text FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID,
		).Scan(&owner); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return thunderdome.ErrWikiPageNotFound
			}

			return fmt.Errorf("get wiki page owner error: %w", err)
		}
		if !admin && (userID == "" || owner.String != userID) {
			return thunderdome.ErrWikiPageForbidden
		}

		ids := make([]string, len(input.People))
		for i, person := range input.People {
			ids[i] = person.UserID
		}
		if len(ids) > 0 {
			var readers int
			if err := tx.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM thunderdome.wiki r JOIN thunderdome.users u ON u.id = ANY($2::text[]::uuid[])
				WHERE r.id = $1 AND u.type <> 'GUEST' AND u.disabled IS NOT TRUE
					AND `+notification.OwnerReader("u.id"), wikiID, ids,
			).Scan(&readers); err != nil {
				return fmt.Errorf("check wiki restriction people error: %w", err)
			}
			if readers != len(ids) {
				return thunderdome.ErrWikiRestrictionInvalid
			}
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.wiki_page_restriction WHERE page_id = $1`, pageID,
		); err != nil {
			return fmt.Errorf("clear wiki page restriction error: %w", err)
		}
		if !input.Restricted() {
			return nil
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_restriction (page_id, wiki_id, read_restricted, edit_restricted, updated_by)
			VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid)`,
			pageID, wikiID, input.ReadRestricted, input.EditRestricted, userID,
		); err != nil {
			return fmt.Errorf("set wiki page restriction error: %w", err)
		}
		for _, person := range input.People {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page_restriction_user (page_id, user_id, can_edit) VALUES ($1, $2, $3)`,
				pageID, person.UserID, person.CanEdit,
			); err != nil {
				return fmt.Errorf("set wiki page restriction person error: %w", err)
			}
		}
		if input.ReadRestricted {
			if _, err := tx.ExecContext(ctx,
				`WITH RECURSIVE subtree AS (
					SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2
					UNION SELECT c.id FROM thunderdome.wiki_page c JOIN subtree s ON c.parent_id = s.id
				)
				UPDATE thunderdome.wiki_page SET share_token = NULL, share_subpages = FALSE
				WHERE wiki_id = $1 AND id IN (SELECT id FROM subtree) AND share_token IS NOT NULL`, wikiID, pageID,
			); err != nil {
				return fmt.Errorf("end wiki page shares error: %w", err)
			}
		}

		return nil
	})
}

// requireOwnerOrAdmin is the check that the context's viewer owns the page or administers the wiki's owner, for what
// decides who answers for a page: its owner and who signs it off. Being able to change the page isn't enough, as its
// owner is let in to it whatever restricts it. It does nothing when the context has no viewer.
func requireOwnerOrAdmin(ctx context.Context, db queryRower, wikiID string, pageID string) error {
	access := accessOf(ctx)
	if !access.on || access.viewer.Admin {
		return nil
	}
	var owner sql.NullString
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(owner_id, created_by)::text FROM thunderdome.wiki_page
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID,
	).Scan(&owner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiPageNotFound
		}

		return fmt.Errorf("get wiki page owner error: %w", err)
	}
	if owner.String != access.viewer.UserID {
		return thunderdome.ErrWikiPageForbidden
	}

	return nil
}

// keepInheritedRestriction gives a page that is about to be taken from under the pages above it, as its own, what they
// restrict it to: it is restricted as any of them is, to those who are let in at every one of them and at the page.
// Without it a page restored from the trash to the top of the wiki, as the page it was under is gone, would be open to
// everyone the wiki is. An owner of the page who wasn't let in to it stops being its owner, who would be let in from
// then on, in favor of whoever is doing this. A page that nothing above it restricts is left as it is.
func keepInheritedRestriction(ctx context.Context, tx *sql.Tx, wikiID string, pageID string) error {
	const above = `WITH RECURSIVE up(id, parent_id) AS (
			SELECT p.id, p.parent_id FROM thunderdome.wiki_page p WHERE p.wiki_id = $1 AND p.id = $2
			UNION ALL SELECT p.id, p.parent_id FROM thunderdome.wiki_page p JOIN up ON p.id = up.parent_id) `

	var inherited, read, edit sql.NullBool
	if err := tx.QueryRowContext(ctx,
		above+`SELECT bool_or(up.id <> $2), bool_or(rs.read_restricted), bool_or(rs.edit_restricted)
		FROM up JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = up.id`, wikiID, pageID,
	).Scan(&inherited, &read, &edit); err != nil {
		return fmt.Errorf("get inherited wiki page restriction error: %w", err)
	}
	if !inherited.Bool {
		return nil
	}

	// those any of the restrictions names, and the owners of the pages that have them, of whom the ones let in at
	// every one are kept
	rows, err := tx.QueryContext(ctx,
		above+`, named AS (
			SELECT ru.user_id FROM up JOIN thunderdome.wiki_page_restriction_user ru ON ru.page_id = up.id
			UNION SELECT COALESCE(p.owner_id, p.created_by) FROM up
				JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = up.id
				JOIN thunderdome.wiki_page p ON p.id = up.id
		)
		SELECT named.user_id, `+access.Can("wp", true, "named.user_id", "FALSE")+`
		FROM named JOIN thunderdome.wiki_page wp ON wp.id = $2
		WHERE named.user_id IS NOT NULL AND `+access.Can("wp", false, "named.user_id", "FALSE")+`
		ORDER BY named.user_id`, wikiID, pageID)
	if err != nil {
		return fmt.Errorf("list inherited wiki page restriction people error: %w", err)
	}
	type person struct {
		id      string
		canEdit bool
	}
	var people []person
	for rows.Next() {
		var found person
		if err := rows.Scan(&found.id, &found.canEdit); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan inherited wiki page restriction person error: %w", err)
		}
		people = append(people, found)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return fmt.Errorf("list inherited wiki page restriction people error: %w", err)
	}

	// who the page goes to when its owner wasn't let in to it: whoever is doing this, or else one who can change it
	heir := accessOf(ctx).viewer.UserID
	for _, found := range people {
		if heir == "" && found.canEdit {
			heir = found.id
		}
	}
	if heir != "" {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page wp SET owner_id = $3
			WHERE wp.wiki_id = $1 AND wp.id = $2
				AND NOT `+access.Can("wp", false, "COALESCE(wp.owner_id, wp.created_by)", "FALSE"), wikiID, pageID, heir,
		); err != nil {
			return fmt.Errorf("pass on restricted wiki page error: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_restriction (page_id, wiki_id, read_restricted, edit_restricted)
		VALUES ($2, $1, $3, $4)
		ON CONFLICT (page_id) DO UPDATE SET read_restricted = EXCLUDED.read_restricted,
			edit_restricted = EXCLUDED.edit_restricted, updated_at = CURRENT_TIMESTAMP`,
		wikiID, pageID, read.Bool, edit.Bool,
	); err != nil {
		return fmt.Errorf("keep inherited wiki page restriction error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_page_restriction_user WHERE page_id = $1`, pageID,
	); err != nil {
		return fmt.Errorf("clear wiki page restriction people error: %w", err)
	}
	for _, found := range people {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_restriction_user (page_id, user_id, can_edit) VALUES ($1, $2, $3)`,
			pageID, found.id, found.canEdit,
		); err != nil {
			return fmt.Errorf("keep inherited wiki page restriction person error: %w", err)
		}
	}

	return nil
}

// requireShareWritable is the check that the context's viewer may put a page under the parent, in a wiki that leaves
// adding to what its public links show to the admins of its owner: a page under one whose link covers its sub pages
// is public at once. A page that is under such a page already, as from says, is no more public for being moved within
// it. It does nothing when the context has no viewer.
func requireShareWritable(ctx context.Context, db queryRower, wikiID string, parentID *string, from *string) error {
	access := accessOf(ctx)
	if parentID == nil || !access.on || access.viewer.Admin {
		return nil
	}
	covered := func(pageID string) (bool, error) {
		var found bool
		err := db.QueryRowContext(ctx,
			`WITH RECURSIVE up(id, parent_id, shared) AS (
				SELECT p.id, p.parent_id, p.share_token IS NOT NULL AND p.share_subpages FROM thunderdome.wiki_page p
				WHERE p.wiki_id = $1 AND p.id = $2
				UNION ALL SELECT p.id, p.parent_id, p.share_token IS NOT NULL AND p.share_subpages
				FROM thunderdome.wiki_page p JOIN up ON p.id = up.parent_id)
			SELECT EXISTS (SELECT 1 FROM up WHERE shared)
				AND EXISTS (SELECT 1 FROM thunderdome.wiki w WHERE w.id = $1 AND w.share_admin_only)`, wikiID, pageID,
		).Scan(&found)
		if err != nil {
			return false, fmt.Errorf("check wiki page public link error: %w", err)
		}

		return found, nil
	}

	public, err := covered(*parentID)
	if err != nil || !public {
		return err
	}
	if from != nil {
		if already, err := covered(*from); err != nil || already {
			return err
		}
	}

	return thunderdome.ErrWikiSharedAdminOnly
}

// verificationStatus is the SQL that says whether a page is unverified, verified, expiring or expired, for the pages
// called alias
func verificationStatus(alias string) string {
	return access.VerificationStatus(alias)
}
