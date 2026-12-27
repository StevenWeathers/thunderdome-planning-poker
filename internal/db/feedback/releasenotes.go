package feedback

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ReleaseNotesPortal is the condition of a portal, queried as `f`, that can show release notes: a served one of a
// project that has Releases. The HTTP layer also asks that the project is subscribed.
const ReleaseNotesPortal = servedPortal + ` AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature od
	WHERE od.project_id = f.project_id AND od.feature = '` + thunderdome.ProjectFeatureReleases + `')`

// postReleaseID is the release a post p is in, by its own link or its work item's
const postReleaseID = `COALESCE(p.release_id,
	(SELECT i.release_id FROM thunderdome.project_item i WHERE i.id = p.item_id))`

// publishedNotesFrom and publishedNotesWhere pick the release notes, queried as `n` with their release `r`, that the
// public is shown
const (
	publishedNotesFrom = `FROM thunderdome.project_release_notes n
		JOIN thunderdome.project_release r ON r.id = n.release_id AND r.released_at IS NOT NULL
		JOIN thunderdome.feedback_portal f ON f.project_id = n.project_id`
	publishedNotesWhere = `n.published_at IS NOT NULL AND ` + ReleaseNotesPortal
	publishedNotes      = `SELECT 1 ` + publishedNotesFrom + ` WHERE ` + publishedNotesWhere
)

const publicNotesSelect = `SELECT n.release_id, n.title, n.body, r.released_at ` + publishedNotesFrom +
	` WHERE n.project_id = $1 AND ` + publishedNotesWhere

func scanPublicNotes(row interface{ Scan(dest ...any) error }) (*thunderdome.FeedbackReleaseNotes, error) {
	notes := &thunderdome.FeedbackReleaseNotes{Ideas: make([]*thunderdome.FeedbackReleaseIdea, 0)}
	err := row.Scan(&notes.ReleaseID, &notes.Title, &notes.Body, &notes.ReleasedAt)

	return notes, err
}

// ListPublicReleaseNotes gets a page of a project's published release notes, newest release first
func (s *Service) ListPublicReleaseNotes(ctx context.Context, projectID string, limit int, offset int,
) (*thunderdome.FeedbackReleaseNotesPage, error) {
	page := &thunderdome.FeedbackReleaseNotesPage{Entries: make([]*thunderdome.FeedbackReleaseNotes, 0)}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) `+publishedNotesFrom+` WHERE n.project_id = $1 AND `+publishedNotesWhere, projectID,
	).Scan(&page.Total); err != nil {
		return nil, fmt.Errorf("count public release notes error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		publicNotesSelect+` ORDER BY r.released_at DESC, r.id LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list public release notes error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		notes, err := scanPublicNotes(rows)
		if err != nil {
			return nil, fmt.Errorf("scan public release notes error: %w", err)
		}
		page.Entries = append(page.Entries, notes)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list public release notes error: %w", err)
	}

	return page, s.addIdeas(ctx, projectID, page.Entries)
}

// GetPublicReleaseNotes gets the published notes of one of a project's releases
func (s *Service) GetPublicReleaseNotes(ctx context.Context, projectID string, releaseID string,
) (*thunderdome.FeedbackReleaseNotes, error) {
	notes, err := scanPublicNotes(s.DB.QueryRowContext(ctx,
		publicNotesSelect+` AND n.release_id = $2`, projectID, releaseID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrReleaseNotesNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get public release notes error: %w", err)
	}

	return notes, s.addIdeas(ctx, projectID, []*thunderdome.FeedbackReleaseNotes{notes})
}

// addIdeas gives each entry the public posts linked to its release or to the work items in it, but for those declined
func (s *Service) addIdeas(ctx context.Context, projectID string, entries []*thunderdome.FeedbackReleaseNotes) error {
	byRelease := make(map[string]*thunderdome.FeedbackReleaseNotes, len(entries))
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		byRelease[entry.ReleaseID] = entry
		ids = append(ids, entry.ReleaseID)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+postReleaseID+`, p.id, p.title, p.status
		FROM thunderdome.feedback_post p
		WHERE p.project_id = $1 AND p.state IN ('open', 'closed') AND p.status <> 'declined'
			AND `+postReleaseID+` = ANY($2::text[]::uuid[])
		ORDER BY p.vote_count DESC, p.created_at, p.id`, projectID, ids)
	if err != nil {
		return fmt.Errorf("list release notes ideas error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var releaseID string
		idea := &thunderdome.FeedbackReleaseIdea{}
		if err := rows.Scan(&releaseID, &idea.ID, &idea.Title, &idea.Status); err != nil {
			return fmt.Errorf("scan release notes idea error: %w", err)
		}
		byRelease[releaseID].Ideas = append(byRelease[releaseID].Ideas, idea)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list release notes ideas error: %w", err)
	}

	return nil
}

// PublicReleaseNotesImage tells whether published release notes show the image, which makes it public
func (s *Service) PublicReleaseNotesImage(ctx context.Context, projectID string, imageID string) (bool, error) {
	var shown bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (`+publishedNotes+` AND n.project_id = $1 AND strpos(n.body, $2) > 0)`,
		projectID, "/api/projects/"+projectID+"/images/"+imageID,
	).Scan(&shown)
	if err != nil {
		return false, fmt.Errorf("find release notes image error: %w", err)
	}

	return shown, nil
}
