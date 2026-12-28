package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sessionRecord is where one kind of record, and the session it is in, are kept. The names are only ever taken from
// here, never from a request.
type sessionRecord struct {
	table         string
	sessionColumn string
	sessionTable  string
	linkColumn    string
	// titleColumn and contentColumn are the record's text, which are one for a retro's action item
	titleColumn   string
	contentColumn string
	// contentIsHTML says the content is formatted text, which the item keeps as it is, and not plain text
	contentIsHTML bool
	// titleIsHTML says the title is taken from formatted text
	titleIsHTML bool
	// typeKey is the item type made, when the project has it
	typeKey string
	// route is where the session is in the app, with the session's ID after it
	route string
	// origin says what the session is, in the description of the item
	origin string
}

var sessionRecords = map[string]sessionRecord{
	thunderdome.IssueTargetRetroAction: {
		table: "thunderdome.retro_action", sessionColumn: "retro_id", sessionTable: "thunderdome.retro",
		linkColumn: "retro_action_id", titleColumn: "content", contentColumn: "content", typeKey: "task",
		route: "/retro/", origin: "Retro",
	},
	thunderdome.IssueTargetStoryboardStory: {
		table: "thunderdome.storyboard_story", sessionColumn: "storyboard_id", sessionTable: "thunderdome.storyboard",
		linkColumn: "storyboard_story_id", titleColumn: "name", contentColumn: "content", typeKey: "story",
		contentIsHTML: true,
		route:         "/storyboard/", origin: "Storyboard",
	},
	thunderdome.IssueTargetSprintReviewFeedback: {
		table: "thunderdome.sprint_review_feedback", sessionColumn: "sprint_review_id",
		sessionTable: "thunderdome.sprint_review", linkColumn: "sprint_review_feedback_id", titleColumn: "comment",
		contentColumn: "comment", contentIsHTML: true, titleIsHTML: true, typeKey: "task", route: "/sprint-review/",
		origin: "Sprint Review",
	},
}

func recordFor(kind string) (sessionRecord, error) {
	r, ok := sessionRecords[kind]
	if !ok {
		return r, fmt.Errorf("unknown session record %q", kind)
	}

	return r, nil
}

// firstLine is a record's text up to its first line, which names the item made from it, and at most a title's length
func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			text = line
			break
		}
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > thunderdome.ItemTitleMaxLength {
		text = string([]rune(text)[:thunderdome.ItemTitleMaxLength])
	}

	return strings.TrimSpace(text)
}

// plainToHTML makes plain text paragraphs, with its line breaks kept
func plainToHTML(text string) string {
	paragraphs := make([]string, 0)
	for _, paragraph := range strings.Split(strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n"), "\n\n") {
		if paragraph = strings.TrimSpace(paragraph); paragraph != "" {
			paragraphs = append(paragraphs,
				"<p>"+strings.ReplaceAll(html.EscapeString(paragraph), "\n", "<br>")+"</p>")
		}
	}

	return strings.Join(paragraphs, "")
}

// CreateSessionWorkItem makes a work item in a project from a record of a session, a retro's action item or a
// storyboard's story, and links the two. The record gives the item its title and description, which also names the
// session with a link back to it. A record has one work item.
func (s *Service) CreateSessionWorkItem(ctx context.Context, projectID string, userID string,
	target thunderdome.IssueTarget, pathPrefix string,
) (*thunderdome.SessionWorkItem, error) {
	kind, err := recordFor(target.Kind)
	if err != nil {
		return nil, err
	}

	var title, content, sessionName string
	err = s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(r.`+kind.titleColumn+`, ''), COALESCE(r.`+kind.contentColumn+`, ''), COALESCE(session.name, '')
		FROM `+kind.table+` r JOIN `+kind.sessionTable+` session ON session.id = r.`+kind.sessionColumn+`
		WHERE r.id = $1 AND r.`+kind.sessionColumn+` = $2`, target.RecordID, target.SessionID,
	).Scan(&title, &content, &sessionName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSessionRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session record error: %w", err)
	}

	var linked bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.session_work_item WHERE `+kind.linkColumn+` = $1)`, target.RecordID,
	).Scan(&linked); err != nil {
		return nil, fmt.Errorf("find session work item error: %w", err)
	}
	if linked {
		return nil, thunderdome.ErrSessionWorkItemExists
	}

	lookups, err := s.GetProjectItemLookups(ctx, projectID)
	if err != nil {
		return nil, err
	}
	typeID := ""
	for _, entry := range lookups.Types {
		if entry.Hidden {
			continue
		}
		if entry.Key == kind.typeKey && entry.IsGlobal {
			typeID = entry.ID
			break
		}
		// any other standard type will do
		if typeID == "" && entry.HierarchyLevel == 1 {
			typeID = entry.ID
		}
	}

	if kind.titleIsHTML {
		title = sanitize.PlainText(title)
	}
	title = firstLine(title)
	if title == "" {
		title = firstLine(sessionName)
	}
	description := plainToHTML(content)
	if kind.contentIsHTML {
		description = content
	}
	if sessionName != "" {
		description += `<p>` + html.EscapeString(kind.origin) + `: <a href="` +
			html.EscapeString(pathPrefix+kind.route+target.SessionID) + `">` + html.EscapeString(sessionName) +
			`</a></p>`
	}

	input := thunderdome.ItemInput{
		Title: title, Description: description, TypeID: typeID, ActorID: userID, TechDebt: target.TechDebt,
	}
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	item, err := s.CreateItem(ctx, projectID, userID, input)
	if err != nil {
		return nil, err
	}

	_, err = s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.session_work_item (item_id, `+kind.linkColumn+`, created_by)
		VALUES ($1, $2, NULLIF($3, '')::uuid)`, item.ID, target.RecordID, userID)
	if err != nil {
		// the item has no use without its link, so it goes again
		if delErr := s.DeleteItem(context.WithoutCancel(ctx), projectID, item.ID, userID, true); delErr != nil {
			s.Logger.Ctx(ctx).Warn("remove item without session link error")
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, thunderdome.ErrSessionWorkItemExists
		}
		return nil, fmt.Errorf("link session work item error: %w", err)
	}

	found, err := s.GetLinkedItems(ctx, thunderdome.ItemViewer{UserID: userID}, []string{item.ID})
	if err != nil {
		return nil, err
	}
	linkedItem := found[item.ID]
	if linkedItem == nil {
		return nil, thunderdome.ErrItemNotFound
	}

	return &thunderdome.SessionWorkItem{RecordID: target.RecordID, Item: *linkedItem}, nil
}

// SessionWorkItems gets the work items made from the records of a session, as the viewer may see them
func (s *Service) SessionWorkItems(ctx context.Context, kindName string, sessionID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.SessionWorkItem, error) {
	kind, err := recordFor(kindName)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT l.`+kind.linkColumn+`, `+linkedColumns+`, `+project.VisibleTo("$2")+`
		FROM thunderdome.session_work_item l
		JOIN `+kind.table+` r ON r.id = l.`+kind.linkColumn+` AND r.`+kind.sessionColumn+` = $1
		JOIN thunderdome.project_item i ON i.id = l.item_id
		`+linkedTables+`
		ORDER BY l.created_at, l.id`,
		sessionID, viewerParam(viewer),
	)
	if err != nil {
		return nil, fmt.Errorf("list session work items error: %w", err)
	}
	defer rows.Close()

	links := make([]*thunderdome.SessionWorkItem, 0)
	for rows.Next() {
		link := &thunderdome.SessionWorkItem{}
		var open bool
		if err := rows.Scan(append([]any{&link.RecordID}, linkedDest(&link.Item, &open)...)...); err != nil {
			return nil, fmt.Errorf("scan session work item error: %w", err)
		}
		if !open {
			link.Item = thunderdome.LinkedItem{ItemKey: link.Item.ItemKey, Restricted: true}
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list session work items error: %w", err)
	}

	return links, nil
}

// linkedDest is what scanning linkedColumns and then the viewer's access reads into
func linkedDest(item *thunderdome.LinkedItem, open *bool) []any {
	return []any{
		&item.ID, &item.ProjectID, &item.ProjectName, &item.ItemKey, &item.Title, &item.Status.Name,
		&item.Status.Key, &item.Status.IsGlobal, &item.Status.Color, &item.Status.Category,
		&item.Status.NotDelivered, &item.Archived, open,
	}
}

// UnlinkSessionWorkItem takes the link from a record to its work item away, which stays as it is
func (s *Service) UnlinkSessionWorkItem(ctx context.Context, target thunderdome.IssueTarget) error {
	kind, err := recordFor(target.Kind)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.session_work_item l USING `+kind.table+` r
		WHERE l.`+kind.linkColumn+` = r.id AND r.id = $1 AND r.`+kind.sessionColumn+` = $2`,
		target.RecordID, target.SessionID)
	if err != nil {
		return fmt.Errorf("unlink session work item error: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return thunderdome.ErrSessionWorkItemNotFound
	}

	return nil
}
