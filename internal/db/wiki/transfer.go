package wiki

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const uuidPattern = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

var (
	// fileAddress finds the address of an image or file of a wiki, as it is written in a page. It begins at /api, so
	// whatever the instance puts before that is kept.
	fileAddress = regexp.MustCompile(`/api/[^"'\s)<>]*?/wiki/(files|attachments)/(` + uuidPattern + `)`)
	// pageAddress finds the address of a page of a wiki in the app, under any owner's
	pageAddress = regexp.MustCompile(`(?:/projects/` + uuidPattern + `|(?:/organization/` + uuidPattern + `)?` +
		`(?:/department/` + uuidPattern + `)?/team/` + uuidPattern + `|/organization/` + uuidPattern +
		`(?:/department/` + uuidPattern + `)?)/wiki/(` + uuidPattern + `)`)
	// pageAnchor finds a link to a page of a wiki in HTML, with the page's ID and what the link shows
	pageAnchor = regexp.MustCompile(`(?s)<a\b[^>]*?\bhref="[^"]*?/wiki/(` + uuidPattern + `)(?:[#?][^"]*)?"[^>]*>(.*?)</a>`)
	// pageMarkdownLink is pageAnchor for Markdown
	pageMarkdownLink = regexp.MustCompile(`\[([^\]]*)\]\([^)\s]*?/wiki/(` + uuidPattern +
		`)(?:[#?][^)\s]*)?(?:\s+"[^"]*")?\)`)
)

// fileRefs adds the IDs of the images and files of a wiki that the text shows or links to
func fileRefs(refs map[string]bool, text string) {
	for _, found := range fileAddress.FindAllStringSubmatch(text, -1) {
		refs[found[2]] = true
	}
}

// pageCopy is what a copied page's text is made with: the new IDs of what it points to, and the pages of the old wiki
// that aren't copied, whose links would lead where the new wiki's readers may not be able to go
type pageCopy struct {
	files, pages map[string]string
	outside      map[string]bool
	// filesAddress and pagesAddress are where the new wiki's files and pages are, without the IDs
	filesAddress, pagesAddress string
}

// rewrite points the text's links at the copies. A link to a page that isn't copied is left as the text it shows.
func (c *pageCopy) rewrite(text string, markdown bool) string {
	// id and shown are the groups of a link's page and of what it shows
	unlink := func(re *regexp.Regexp, id int, shown int) {
		text = re.ReplaceAllStringFunc(text, func(link string) string {
			found := re.FindStringSubmatch(link)
			if _, copied := c.pages[found[id]]; !copied && c.outside[found[id]] {
				return found[shown]
			}
			return link
		})
	}
	if markdown {
		unlink(pageMarkdownLink, 2, 1)
	} else {
		unlink(pageAnchor, 1, 2)
	}

	text = pageAddress.ReplaceAllStringFunc(text, func(link string) string {
		if id, copied := c.pages[pageAddress.FindStringSubmatch(link)[1]]; copied {
			return c.pagesAddress + "/" + id
		}
		return link
	})

	return fileAddress.ReplaceAllStringFunc(text, func(link string) string {
		found := fileAddress.FindStringSubmatch(link)
		if id, copied := c.files[found[2]]; copied {
			return c.filesAddress + "/" + found[1] + "/" + id
		}
		return link
	})
}

// transferFile is a file of the old wiki, with the copy that is made of it
type transferFile struct {
	id, kind, name, contentType string
	size                        int64
	data                        []byte
	// place and key are where the copy's bytes are kept, place being the database when they are in data
	newID, place, key string
}

// transferPage is a page of the pages being sent
type transferPage struct {
	id       string
	parentID *string
}

// TransferPage copies a page of a wiki, and those below it when asked, to another wiki, and with a move trashes them
// in the first once they are in the other. The copies have the text, format, icon and cover, start their history
// again, and have none of the comments, favorites or public link. Images and files the pages show are copied with
// them, so that they belong to the new wiki and its readers, and a link to a page that isn't copied is left as text.
// All of it is done or none, and the new page's ID is returned.
func (s *Service) TransferPage(ctx context.Context, t thunderdome.WikiTransfer) (string, error) {
	if t.SourceWikiID == t.DestWikiID {
		return "", thunderdome.ErrWikiTransferInvalid
	}
	// those below a page that is trashed would be left under a page that isn't there
	t.IncludeChildren = t.IncludeChildren || t.Move
	if err := s.requireTransferable(ctx, t); err != nil {
		return "", err
	}

	pages, others, err := s.transferPages(ctx, s.DB, t)
	if err != nil {
		return "", err
	}
	if t.Move && !t.Admin && others > 0 {
		return "", thunderdome.ErrWikiPageForbidden
	}

	refs := map[string]bool{}
	for _, page := range pages {
		var body, markdown, cover string
		if err := s.DB.QueryRowContext(ctx,
			`SELECT body_html, markdown, cover FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2`,
			t.SourceWikiID, page.id,
		).Scan(&body, &markdown, &cover); err != nil {
			return "", fmt.Errorf("get wiki page text error: %w", err)
		}
		fileRefs(refs, body)
		fileRefs(refs, markdown)
		fileRefs(refs, cover)
	}
	files, err := s.transferFiles(ctx, t, refs)
	if err != nil {
		return "", err
	}

	// the new bytes are kept before anything is locked, and taken away again unless the pages are saved
	var kept []keptFile
	committed := false
	defer func() {
		if !committed {
			for _, file := range kept {
				s.forget(ctx, file.backend, file.key)
			}
		}
	}()
	for _, file := range files {
		backend, err := s.keepTransferFile(ctx, t, file)
		if err != nil {
			return "", err
		}
		if backend != nil {
			kept = append(kept, keptFile{backend: backend, key: file.key})
		}
	}

	outside, err := s.pageIDs(ctx, t.SourceWikiID)
	if err != nil {
		return "", err
	}
	copied := &pageCopy{
		files: map[string]string{}, pages: map[string]string{}, outside: outside,
		filesAddress: t.FilesAddress, pagesAddress: t.PagesAddress,
	}
	for _, file := range files {
		copied.files[file.id] = file.newID
	}
	for _, page := range pages {
		copied.pages[page.id] = uuid.NewString()
	}

	ids := []string{t.SourceWikiID, t.DestWikiID}
	slices.Sort(ids)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin wiki transfer error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// one at a time, in an order that two transfers the other way round can't hold each other up in
	if _, err := tx.ExecContext(ctx,
		`SELECT 1 FROM thunderdome.wiki WHERE id::text = ANY($1::text[]) ORDER BY id FOR UPDATE`, ids,
	); err != nil {
		return "", fmt.Errorf("lock wikis error: %w", err)
	}
	if err := lockUploads(ctx, tx, t.DestScope, t.DestWikiID); err != nil {
		return "", err
	}

	// what was read is what is copied
	again, _, err := s.transferPages(ctx, tx, t)
	if err != nil {
		return "", err
	}
	if !slices.EqualFunc(pages, again, func(a, b transferPage) bool { return a.id == b.id }) {
		return "", thunderdome.ErrWikiPageChanged
	}
	if err := s.takeRoom(ctx, tx, t, len(pages), files); err != nil {
		return "", err
	}

	rootID, err := s.copyPages(ctx, tx, t, pages, copied, files)
	if err != nil {
		return "", err
	}
	if t.Move {
		// those moved here are told of as such, not as new
		newIDs := make([]string, 0, len(pages))
		for _, page := range pages {
			newIDs = append(newIDs, copied.pages[page.id])
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET change_kind = 'moved', changed_by = NULLIF($3, '')::uuid
			WHERE wiki_id = $1 AND id::text = ANY($2::text[])`, t.DestWikiID, newIDs, t.UserID,
		); err != nil {
			return "", fmt.Errorf("record moved wiki pages error: %w", err)
		}
		// what a page is attached to goes with it
		for from, to := range copied.pages {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.session_attachment SET wiki_page_id = $2 WHERE wiki_page_id = $1`, from, to,
			); err != nil {
				return "", fmt.Errorf("move wiki page attachments error: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET deleted_at = CURRENT_TIMESTAMP, deleted_by = NULLIF($3, '')::uuid,
				share_token = NULL
			WHERE wiki_id = $1 AND id::text = ANY($2::text[])`,
			t.SourceWikiID, pageIDsOf(pages), t.UserID,
		); err != nil {
			return "", fmt.Errorf("trash moved wiki pages error: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit wiki transfer error: %w", err)
	}
	committed = true

	for _, page := range pages {
		var body string
		if err := s.DB.QueryRowContext(ctx,
			`SELECT body_html FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2`,
			t.DestWikiID, copied.pages[page.id],
		).Scan(&body); err == nil {
			s.saveItemLinks(ctx, copied.pages[page.id], body)
		}
	}

	s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageCreated, rootID, t.UserID)
	if t.Move {
		s.tellWebhooks(ctx, thunderdome.WebhookEventWikiPageDeleted, t.PageID, t.UserID)
	}

	return rootID, nil
}

type keptFile struct {
	backend storage.Backend
	key     string
}

func pageIDsOf(pages []transferPage) []string {
	ids := make([]string, len(pages))
	for i, page := range pages {
		ids[i] = page.id
	}

	return ids
}

// querier is what reads the pages, a connection or a transaction
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// transferPages gets the page and, when asked, those below it that aren't in the trash, those above first, and how many
// of them someone other than the person made
func (s *Service) transferPages(ctx context.Context, db querier, t thunderdome.WikiTransfer) ([]transferPage, int, error) {
	visible, visibleArgs := accessOf(ctx).can("c", false, 5)
	rows, err := db.QueryContext(ctx,
		`WITH RECURSIVE tree AS (
			SELECT id, parent_id, position, created_by, 0 AS depth FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
			UNION ALL
			SELECT c.id, c.parent_id, c.position, c.created_by, tree.depth + 1 FROM thunderdome.wiki_page c
			JOIN tree ON c.parent_id = tree.id WHERE $3 AND c.wiki_id = $1 AND c.deleted_at IS NULL
				AND `+visible+`
		)
		SELECT id, parent_id, created_by IS DISTINCT FROM NULLIF($4, '')::uuid FROM tree ORDER BY depth, position, id`,
		append([]any{t.SourceWikiID, t.PageID, t.IncludeChildren, t.UserID}, visibleArgs...)...)
	if err != nil {
		return nil, 0, fmt.Errorf("get wiki subtree error: %w", err)
	}
	defer rows.Close()

	var pages []transferPage
	others := 0
	for rows.Next() {
		var page transferPage
		var other bool
		if err := rows.Scan(&page.id, &page.parentID, &other); err != nil {
			return nil, 0, fmt.Errorf("scan wiki subtree error: %w", err)
		}
		pages = append(pages, page)
		if other {
			others++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("get wiki subtree error: %w", err)
	}
	if len(pages) == 0 {
		return nil, 0, thunderdome.ErrWikiPageNotFound
	}

	return pages, others, nil
}

// pageIDs gets the IDs of all the wiki's pages, those in the trash too
func (s *Service) pageIDs(ctx context.Context, wikiID string) (map[string]bool, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID)
	if err != nil {
		return nil, fmt.Errorf("list wiki page ids error: %w", err)
	}
	defer rows.Close()

	ids := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan wiki page id error: %w", err)
		}
		ids[id] = true
	}

	return ids, rows.Err()
}

// transferFiles reads the images and files of the wiki the pages refer to, with their bytes. Anything that isn't one
// of the wiki's is left to point where it did.
func (s *Service) transferFiles(ctx context.Context, t thunderdome.WikiTransfer, refs map[string]bool,
) ([]*transferFile, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(refs))
	for id := range refs {
		ids = append(ids, id)
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, kind, name, content_type, size, data, storage, storage_key FROM thunderdome.wiki_file
		WHERE wiki_id = $1 AND id::text = ANY($2::text[]) ORDER BY created_at, id`, t.SourceWikiID, ids)
	if err != nil {
		return nil, fmt.Errorf("get wiki files error: %w", err)
	}
	defer rows.Close()

	var files []*transferFile
	var places, keys []string
	for rows.Next() {
		file := &transferFile{}
		var place string
		var key sql.NullString
		if err := rows.Scan(&file.id, &file.kind, &file.name, &file.contentType, &file.size, &file.data, &place,
			&key); err != nil {
			return nil, fmt.Errorf("scan wiki file error: %w", err)
		}
		files = append(files, file)
		places, keys = append(places, place), append(keys, key.String)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get wiki files error: %w", err)
	}
	rows.Close()

	for i, file := range files {
		if places[i] == storage.Database {
			continue
		}
		backend, err := s.Storage.Backend(places[i])
		if err != nil {
			return nil, fmt.Errorf("get wiki file error: %w", err)
		}
		maxBytes := int64(thunderdome.ProjectImageMaxBytes)
		if file.kind == "file" {
			maxBytes = thunderdome.ItemAttachmentCeilingBytes
		}
		if file.data, err = backend.Get(ctx, keys[i], maxBytes); err != nil {
			return nil, fmt.Errorf("get wiki file error: %w", err)
		}
	}

	return files, nil
}

// keepTransferFile keeps the bytes of a file's copy where a new one of its kind goes, returning the backend when they
// are kept outside the database
func (s *Service) keepTransferFile(ctx context.Context, t thunderdome.WikiTransfer, file *transferFile,
) (storage.Backend, error) {
	file.newID = uuid.NewString()
	backend := s.Storage.ActiveBackend()
	if file.kind == "file" && (backend == nil || !t.AttachmentsAllowed) {
		return nil, thunderdome.ErrAttachmentsUnavailable
	}
	if backend == nil {
		file.place = storage.Database
		return nil, nil
	}

	key, err := storage.NewKey(storage.KindWikiFile)
	if err != nil {
		return nil, err
	}
	if err := backend.Put(ctx, key, file.contentType, file.data); err != nil {
		return nil, fmt.Errorf("keep wiki file error: %w", err)
	}
	file.place, file.key = backend.Name(), key

	return backend, nil
}

// takeRoom confirms that the destination has room for the pages and for the copies of their images and files, which
// count towards what it may hold as those uploaded to it do
func (s *Service) takeRoom(ctx context.Context, tx *sql.Tx, t thunderdome.WikiTransfer, pages int, files []*transferFile,
) error {
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, t.DestWikiID,
	).Scan(&count); err != nil {
		return fmt.Errorf("count wiki pages error: %w", err)
	}
	if count+pages > thunderdome.WikiPagesMax {
		return thunderdome.ErrWikiFull
	}
	if err := requireParent(ctx, tx, t.DestWikiID, t.ParentID); err != nil {
		return err
	}

	var images, attachments int64
	for _, file := range files {
		if file.kind == "file" {
			attachments += int64(len(file.data))
		} else {
			images += int64(len(file.data))
		}
	}
	if images == 0 && attachments == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, pruneFiles+` AND f.wiki_id = $1`, t.DestWikiID); err != nil {
		return fmt.Errorf("prune wiki files error: %w", err)
	}
	if images > 0 {
		total, err := imagesSize(ctx, tx, t.DestScope, t.DestWikiID)
		if err != nil {
			return err
		}
		if total+images > t.MaxImagesBytes {
			return thunderdome.ErrImageQuotaReached
		}
	}
	if attachments > 0 {
		total, err := attachmentsSize(ctx, tx, t.DestScope, t.DestWikiID)
		if err != nil {
			return err
		}
		if total+attachments > t.MaxAttachmentsBytes {
			return thunderdome.ErrAttachmentQuotaReached
		}
	}

	return nil
}

// copyPages saves the copies of the files and of the pages, returning the ID of the first page's
func (s *Service) copyPages(ctx context.Context, tx *sql.Tx, t thunderdome.WikiTransfer, pages []transferPage,
	copied *pageCopy, files []*transferFile,
) (string, error) {
	for _, file := range files {
		var data []byte
		if file.place == storage.Database {
			data = file.data
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_file (id, wiki_id, created_by, kind, name, content_type, size, data, storage,
				storage_key)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8, $9, NULLIF($10, ''))`,
			file.newID, t.DestWikiID, t.UserID, file.kind, file.name, file.contentType, len(file.data), data,
			file.place, file.key,
		); err != nil {
			return "", fmt.Errorf("copy wiki file error: %w", err)
		}
	}

	title := strings.TrimSpace(strings.ToValidUTF8(t.Title, ""))
	if utf8.RuneCountInString(title) > thunderdome.WikiPageTitleMaxLength {
		title = string([]rune(title)[:thunderdome.WikiPageTitleMaxLength])
	}
	for i, page := range pages {
		var from thunderdome.WikiPageInput
		var icon, cover string
		var position int
		var reviewBy sql.NullTime
		if err := tx.QueryRowContext(ctx,
			`SELECT title, format, body_html, markdown, icon, cover, position, review_by FROM thunderdome.wiki_page
			WHERE wiki_id = $1 AND id = $2`, t.SourceWikiID, page.id,
		).Scan(&from.Title, &from.Format, &from.BodyHTML, &from.Markdown, &icon, &cover, &position, &reviewBy); err != nil {
			return "", fmt.Errorf("get wiki page error: %w", err)
		}
		// a page that changed since its files were read may show one that wasn't copied
		refs := map[string]bool{}
		fileRefs(refs, from.BodyHTML)
		fileRefs(refs, from.Markdown)
		fileRefs(refs, cover)
		for id := range refs {
			if _, found := copied.files[id]; !found && s.ownsFile(ctx, tx, t.SourceWikiID, id) {
				return "", thunderdome.ErrWikiPageChanged
			}
		}

		if i == 0 && title != "" {
			from.Title = title
		}
		if from.Format == thunderdome.WikiFormatMarkdown {
			from.Markdown = copied.rewrite(from.Markdown, true)
			body, _, err := s.RenderPage(from)
			if err != nil {
				return "", err
			}
			from.BodyHTML = body
		} else {
			from.BodyHTML = copied.rewrite(from.BodyHTML, false)
		}
		cover = copied.rewrite(cover, false)

		id := copied.pages[page.id]
		if i == 0 {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page
					(id, wiki_id, parent_id, position, title, body_html, created_by, updated_by, format, markdown, icon,
						cover, review_by)
				SELECT $1::uuid, $2, $3::uuid, COALESCE(MAX(position) + 1, 0), $4, $5, NULLIF($6, '')::uuid,
					NULLIF($6, '')::uuid, $7, $8, $9, $10, $11
				FROM thunderdome.wiki_page
				WHERE wiki_id = $2 AND parent_id IS NOT DISTINCT FROM $3::uuid AND deleted_at IS NULL`,
				id, t.DestWikiID, t.ParentID, from.Title, from.BodyHTML, t.UserID, from.Format, from.Markdown, icon,
				cover, reviewBy,
			); err != nil {
				return "", fmt.Errorf("copy wiki page error: %w", err)
			}
		} else {
			parent := copied.pages[*page.parentID]
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.wiki_page
					(id, wiki_id, parent_id, position, title, body_html, created_by, updated_by, format, markdown, icon,
						cover, review_by)
				VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::uuid, NULLIF($7, '')::uuid, $8, $9, $10, $11, $12)`,
				id, t.DestWikiID, parent, position, from.Title, from.BodyHTML, t.UserID, from.Format, from.Markdown,
				icon, cover, reviewBy,
			); err != nil {
				return "", fmt.Errorf("copy wiki page error: %w", err)
			}
		}
		// a move takes an admin's lock on sharing along, while a copy is a new page that needs its own
		if t.Move {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.wiki_page n SET share_locked_at = o.share_locked_at,
					share_locked_by = o.share_locked_by, share_lock_reason = o.share_lock_reason
				FROM thunderdome.wiki_page o WHERE n.id = $1 AND o.wiki_id = $2 AND o.id = $3`,
				id, t.SourceWikiID, page.id,
			); err != nil {
				return "", fmt.Errorf("move wiki page share lock error: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html, created_by, format, markdown)
			VALUES ($1, 1, $2, $3, NULLIF($4, '')::uuid, $5, $6)`,
			id, from.Title, from.BodyHTML, t.UserID, from.Format, from.Markdown,
		); err != nil {
			return "", fmt.Errorf("copy wiki page version error: %w", err)
		}
		if err := s.copyLabels(ctx, tx, t.SourceWikiID, page.id, t.DestWikiID, id); err != nil {
			return "", err
		}
		if t.Move {
			// a moved page is the same page, so it stays as verified as it was. A copy is not, and starts unverified.
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.wiki_page n SET verified_by = o.verified_by, verified_at = o.verified_at,
					verified_until = o.verified_until, verified_version = n.version
				FROM thunderdome.wiki_page o WHERE n.id = $1 AND o.id = $2 AND o.verified_at IS NOT NULL`, id, page.id,
			); err != nil {
				return "", fmt.Errorf("move wiki page verification error: %w", err)
			}
		}
		if err := copyRestriction(ctx, tx, page.id, id, t.DestWikiID, t.UserID); err != nil {
			return "", err
		}
	}

	return copied.pages[pages[0].id], nil
}

// ownsFile reports whether the wiki has the file
func (s *Service) ownsFile(ctx context.Context, tx *sql.Tx, wikiID string, fileID string) bool {
	var found bool
	err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.wiki_file WHERE wiki_id = $1 AND id = $2)`, wikiID, fileID,
	).Scan(&found)

	return err == nil && found
}

// requireTransferable is the check that the context's viewer can read the page to be copied, or change it and all below
// it to move it, and change the page it is to go under in the other wiki. A page that something above it restricts
// can't be sent to another wiki, which couldn't hold what restricts it.
func (s *Service) requireTransferable(ctx context.Context, t thunderdome.WikiTransfer) error {
	if err := requireNoInheritedRestriction(ctx, s.DB, t.SourceWikiID, t.PageID); err != nil {
		return err
	}
	if err := s.requirePage(ctx, t.SourceWikiID, t.PageID, t.Move); err != nil {
		return err
	}
	if t.Move {
		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin wiki transfer check error: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		if err := requireSubtreeEdit(ctx, tx, `WITH RECURSIVE subtree AS (
			SELECT id FROM thunderdome.wiki_page WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL
			UNION SELECT c.id FROM thunderdome.wiki_page c JOIN subtree s ON c.parent_id = s.id WHERE c.deleted_at IS NULL
		) `, t.SourceWikiID, t.PageID); err != nil {
			return err
		}
	}
	if t.ParentID != nil {
		// who the destination's admins are is not told by the source wiki's request
		viewer, _ := thunderdome.WikiViewerFrom(ctx)
		viewer.Admin = false
		dest := thunderdome.WithWikiViewer(ctx, viewer)
		if err := s.requirePage(dest, t.DestWikiID, *t.ParentID, true); err != nil {
			return err
		}
		if err := requireShareWritable(dest, s.DB, t.DestWikiID, t.ParentID, nil); err != nil {
			return err
		}
	}

	return nil
}
