package workitem

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// exportReadme is the first file of an export, for whoever opens it without knowing Thunderdome
const exportReadme = `# Thunderdome project export

Everything in this file is the project's own data, in open formats.

- manifest.json: what the export holds, the format and its version, and how many records each file has.
- data/*.jsonl: one JSON object per line, one file for each kind of record. A row keeps the columns of the database,
  camelCase is not applied. Rows refer to each other by id. Names of people are in data/people.jsonl, without email
  addresses.
- data/items.jsonl: the work items, archived ones too. Descriptions are HTML. nice_to_have marks a scope of a pitch
  that can be cut, and hill_position is where its dot is on the hill chart, 0 to 100; data/hill_moves.jsonl
  has how it got there.
- data/pitches.jsonl: the solution, rabbit holes, no-gos and appetite of the pitches among the items, whose problem is
  their description.
- data/time_entries.jsonl: time logged that isn't on a work item, each against one of data/time_categories.jsonl. Time
  on work items is in data/worklogs.jsonl.
- data/ceremonies.jsonl: the scheduled ceremonies. weekdays is one bit for each day, from Sunday (1) to Saturday (64).
  data/ceremony_attendees.jsonl names who is asked when it isn't everyone, data/ceremony_cancellations.jsonl the days
  one is not held, and data/ceremony_responses.jsonl who confirmed or skipped which day. data/ceremony_settings.jsonl
  says how the project treats them, and data/time_suggestion_answers.jsonl which suggested time was confirmed or
  dismissed.
- attachments/<attachment id>/<file name>: the files attached to work items. data/attachments.jsonl says which item
  and who attached each.
- data/test_folders.jsonl, data/test_cases.jsonl (preconditions and steps are HTML) and data/test_case_items.jsonl,
  the work items each case checks. data/test_plans.jsonl and data/test_plan_cases.jsonl say what was to be run,
  data/test_runs.jsonl and data/test_run_cases.jsonl what was, and data/test_results.jsonl what came of it, each with
  the case as it read then. data/test_result_files.jsonl and data/test_result_bugs.jsonl belong to the results.
- test-attachments/<attachment id>/<file name>: the files of test cases and results, listed in
  data/test_attachments.jsonl.
- data/release_notes.jsonl: what was written about each release, drafts too. The body is HTML.
- images/<image id>.<extension>: the pictures in descriptions, comments and release notes. Their HTML points at
  /api/projects/<project id>/images/<image id>.
- data/wiki_pages.jsonl: the pages of the project's wiki, those in the trash too, with data/wiki_page_versions.jsonl
  what each was after every save. Pages written in Markdown keep it. data/wiki_page_comments.jsonl holds what was
  said about them, and data/wiki_templates.jsonl what new pages can start with.
- wiki/files/<file id>.<extension> and wiki/attachments/<file id>/<file name>: the pictures and files in wiki pages.
  Their HTML points at /api/projects/<project id>/wiki/files/<file id> and .../wiki/attachments/<file id>.

Left out: webhook and code integration secrets, API keys, email addresses, invitations and form submissions.
`

type exportQuery struct {
	file  string
	query string
}

// exportQueries read the rows of the project, one JSON value each, with $1 the project. Columns that hold secrets,
// bytes kept elsewhere, or text made for searching are taken out.
var exportQueries = []exportQuery{
	{"project", `SELECT to_jsonb(t) FROM thunderdome.project t WHERE t.id = $1`},
	{"settings", `SELECT to_jsonb(t) FROM thunderdome.project_setting t WHERE t.project_id = $1`},
	{"members", `SELECT to_jsonb(t) FROM thunderdome.project_user t WHERE t.project_id = $1 ORDER BY t.created_at, t.user_id`},
	{"teams", `SELECT to_jsonb(t) FROM thunderdome.project_team t WHERE t.project_id = $1 ORDER BY t.created_at`},
	{"disabled_features", `SELECT to_jsonb(t) FROM thunderdome.project_disabled_feature t WHERE t.project_id = $1`},
	{"labels", `SELECT to_jsonb(t) FROM thunderdome.project_label t WHERE t.project_id = $1 ORDER BY t.name`},
	{"releases", `SELECT to_jsonb(t) FROM thunderdome.project_release t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"release_notes", `SELECT to_jsonb(t) FROM thunderdome.project_release_notes t WHERE t.project_id = $1
		ORDER BY t.created_at, t.release_id`},
	{"sprints", `SELECT to_jsonb(t) FROM thunderdome.project_sprint t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"sprint_capacity", `SELECT to_jsonb(t) FROM thunderdome.project_sprint_capacity t
		JOIN thunderdome.project_sprint s ON s.id = t.sprint_id WHERE s.project_id = $1 ORDER BY t.sprint_id, t.user_id`},
	{"sprint_items", `SELECT to_jsonb(t) FROM thunderdome.project_sprint_item t
		JOIN thunderdome.project_sprint s ON s.id = t.sprint_id WHERE s.project_id = $1 ORDER BY t.sprint_id, t.item_id`},
	{"sprint_drops", `SELECT to_jsonb(t) FROM thunderdome.project_sprint_drop t
		JOIN thunderdome.project_sprint s ON s.id = t.sprint_id WHERE s.project_id = $1 ORDER BY t.sprint_id, t.item_id`},
	{"sprint_bet_moves", `SELECT to_jsonb(t) FROM thunderdome.project_sprint_bet_move t
		JOIN thunderdome.project_sprint s ON s.id = t.sprint_id WHERE s.project_id = $1 ORDER BY t.sprint_id, t.item_id`},
	{"boards", `SELECT to_jsonb(t) FROM thunderdome.project_board t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"backlog_statuses", `SELECT to_jsonb(t) FROM thunderdome.project_backlog_status t
		JOIN thunderdome.project_board b ON b.id = t.board_id WHERE b.project_id = $1 ORDER BY t.board_id, t.status_id`},
	{"board_limits", `SELECT to_jsonb(t) FROM thunderdome.project_board_limit t
		JOIN thunderdome.project_board b ON b.id = t.board_id WHERE b.project_id = $1 ORDER BY t.board_id, t.category`},
	{"board_status_limits", `SELECT to_jsonb(t) FROM thunderdome.project_board_status_limit t
		JOIN thunderdome.project_board b ON b.id = t.board_id WHERE b.project_id = $1 ORDER BY t.board_id, t.status_id`},
	{"code_status_rules", `SELECT to_jsonb(t) FROM thunderdome.project_code_status_rule t WHERE t.project_id = $1`},
	{"webhooks", `SELECT to_jsonb(t) - 'secret' - 'secret_version' FROM thunderdome.project_webhook t
		WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"item_templates", `SELECT to_jsonb(t) FROM thunderdome.project_item_template t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	// the views people keep to themselves are theirs
	{"item_views", `SELECT to_jsonb(t) FROM thunderdome.project_item_view t WHERE t.project_id = $1 AND t.shared ORDER BY t.created_at, t.id`},
	{"status_updates", `SELECT to_jsonb(t) FROM thunderdome.project_update t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"poker_games", `SELECT to_jsonb(t) FROM thunderdome.project_poker t WHERE t.project_id = $1 ORDER BY t.created_at`},
	{"retros", `SELECT to_jsonb(t) FROM thunderdome.project_retro t WHERE t.project_id = $1 ORDER BY t.created_at`},
	{"storyboards", `SELECT to_jsonb(t) FROM thunderdome.project_storyboard t WHERE t.project_id = $1 ORDER BY t.created_at`},
	{"item_former_keys", `SELECT to_jsonb(t) FROM thunderdome.project_item_former_key t WHERE t.project_id = $1 ORDER BY t.moved_at`},
	{"items", `SELECT to_jsonb(t) - 'search_text' FROM thunderdome.project_item t WHERE t.project_id = $1 ORDER BY t.rank, t.id`},
	{"hill_moves", `SELECT to_jsonb(t) FROM thunderdome.project_item_hill_move t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id, t.created_at`},
	{"pitches", `SELECT to_jsonb(t) - 'search_text' FROM thunderdome.project_item_pitch t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id`},
	{"item_assignees", `SELECT to_jsonb(t) FROM thunderdome.project_item_assignee t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id, t.created_at, t.user_id`},
	// a deleted comment keeps its place in the thread without its words
	{"comments", `SELECT CASE WHEN t.deleted_at IS NULL THEN to_jsonb(t) - 'search_text'
			ELSE (to_jsonb(t) - 'search_text') || '{"content": ""}'::jsonb END
		FROM thunderdome.project_item_comment t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id, t.created_at, t.id`},
	{"comment_reactions", `SELECT to_jsonb(t) FROM thunderdome.project_item_comment_reaction t
		JOIN thunderdome.project_item_comment c ON c.id = t.comment_id
		JOIN thunderdome.project_item i ON i.id = c.item_id WHERE i.project_id = $1
		ORDER BY t.comment_id, t.created_at, t.id`},
	{"history", `SELECT to_jsonb(t) FROM thunderdome.project_item_history t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id, t.created_at, t.id`},
	{"links", `SELECT to_jsonb(t) FROM thunderdome.project_item_link t
		JOIN thunderdome.project_item i ON i.id = t.source_item_id WHERE i.project_id = $1 ORDER BY t.created_at, t.id`},
	{"approval_reviewers", `SELECT to_jsonb(t) FROM thunderdome.project_item_approval_reviewer t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id, t.user_id`},
	{"approval_decisions", `SELECT to_jsonb(t) FROM thunderdome.project_item_approval_decision t
		JOIN thunderdome.project_item i ON i.id = t.item_id WHERE i.project_id = $1 ORDER BY t.item_id, t.created_at, t.id`},
	{"web_links", `SELECT to_jsonb(t) FROM thunderdome.project_item_web_link t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"checklist_entries", `SELECT to_jsonb(t) FROM thunderdome.project_item_checklist_entry t WHERE t.project_id = $1
		ORDER BY t.item_id, t.position, t.id`},
	{"acceptance_criteria", `SELECT to_jsonb(t) FROM thunderdome.project_item_acceptance_criterion t
		WHERE t.project_id = $1 ORDER BY t.item_id, t.position, t.id`},
	{"code_links", `SELECT to_jsonb(t) FROM thunderdome.project_item_code_link t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"worklogs", `SELECT to_jsonb(t) FROM thunderdome.project_item_worklog t WHERE t.project_id = $1 ORDER BY t.started_at, t.id`},
	{"time_categories", `SELECT to_jsonb(t) FROM thunderdome.project_time_category t WHERE t.project_id = $1
		ORDER BY t.sort_order, t.name, t.id`},
	{"time_entries", `SELECT to_jsonb(t) FROM thunderdome.project_time_entry t WHERE t.project_id = $1
		ORDER BY t.started_at, t.id`},
	{"ceremonies", `SELECT to_jsonb(t) FROM thunderdome.project_ceremony t WHERE t.project_id = $1
		ORDER BY t.created_at, t.id`},
	{"ceremony_attendees", `SELECT to_jsonb(t) FROM thunderdome.project_ceremony_attendee t
		JOIN thunderdome.project_ceremony c ON c.id = t.ceremony_id WHERE c.project_id = $1
		ORDER BY t.ceremony_id, t.user_id`},
	{"ceremony_cancellations", `SELECT to_jsonb(t) FROM thunderdome.project_ceremony_cancellation t
		JOIN thunderdome.project_ceremony c ON c.id = t.ceremony_id WHERE c.project_id = $1
		ORDER BY t.ceremony_id, t.occurrence_date`},
	{"ceremony_responses", `SELECT to_jsonb(t) FROM thunderdome.project_ceremony_response t
		JOIN thunderdome.project_ceremony c ON c.id = t.ceremony_id WHERE c.project_id = $1
		ORDER BY t.ceremony_id, t.occurrence_date, t.user_id`},
	{"ceremony_settings", `SELECT to_jsonb(t) FROM thunderdome.project_ceremony_setting t WHERE t.project_id = $1`},
	{"time_suggestion_answers", `SELECT to_jsonb(t) FROM thunderdome.project_time_suggestion_answer t
		WHERE t.project_id = $1 ORDER BY t.created_at, t.source_type, t.source_id, t.user_id`},
	{"attachments", `SELECT to_jsonb(t) - 'storage' - 'storage_key' FROM thunderdome.project_item_attachment t
		WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"images", `SELECT to_jsonb(t) - 'data' - 'storage' - 'storage_key' FROM thunderdome.project_image t
		WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"wiki_pages", `SELECT to_jsonb(t) - 'search_text' - 'share_token'
		- 'share_locked_at' - 'share_locked_by' - 'share_lock_reason' FROM thunderdome.wiki_page t
		JOIN thunderdome.wiki w ON w.id = t.wiki_id WHERE w.project_id = $1 ORDER BY t.created_at, t.id`},
	{"wiki_page_versions", `SELECT to_jsonb(t) FROM thunderdome.wiki_page_version t
		JOIN thunderdome.wiki_page p ON p.id = t.page_id JOIN thunderdome.wiki w ON w.id = p.wiki_id
		WHERE w.project_id = $1 ORDER BY t.page_id, t.version`},
	{"wiki_page_comments", `SELECT to_jsonb(t) FROM thunderdome.wiki_page_comment t
		JOIN thunderdome.wiki_page p ON p.id = t.page_id JOIN thunderdome.wiki w ON w.id = p.wiki_id
		WHERE w.project_id = $1 ORDER BY t.page_id, t.created_date, t.id`},
	{"wiki_templates", `SELECT to_jsonb(t) FROM thunderdome.wiki_template t
		JOIN thunderdome.wiki w ON w.id = t.wiki_id WHERE w.project_id = $1 ORDER BY t.created_at, t.id`},
	{"wiki_files", `SELECT to_jsonb(t) - 'data' - 'storage' - 'storage_key' FROM thunderdome.wiki_file t
		JOIN thunderdome.wiki w ON w.id = t.wiki_id WHERE w.project_id = $1 ORDER BY t.created_at, t.id`},
	{"test_folders", `SELECT to_jsonb(t) FROM thunderdome.test_folder t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"test_cases", `SELECT to_jsonb(t) FROM thunderdome.test_case t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"test_case_items", `SELECT to_jsonb(t) FROM thunderdome.test_case_item t
		JOIN thunderdome.test_case c ON c.id = t.case_id WHERE c.project_id = $1 ORDER BY t.case_id, t.item_id`},
	{"test_plans", `SELECT to_jsonb(t) FROM thunderdome.test_plan t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"test_plan_cases", `SELECT to_jsonb(t) FROM thunderdome.test_plan_case t
		JOIN thunderdome.test_plan p ON p.id = t.plan_id WHERE p.project_id = $1 ORDER BY t.plan_id, t.case_id`},
	{"test_runs", `SELECT to_jsonb(t) FROM thunderdome.test_run t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"test_run_cases", `SELECT to_jsonb(t) FROM thunderdome.test_run_case t
		JOIN thunderdome.test_run r ON r.id = t.run_id WHERE r.project_id = $1 ORDER BY t.run_id, t.case_id`},
	{"test_results", `SELECT to_jsonb(t) FROM thunderdome.test_result t WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	{"test_result_files", `SELECT to_jsonb(t) FROM thunderdome.test_result_file t
		JOIN thunderdome.test_result r ON r.id = t.result_id WHERE r.project_id = $1
		ORDER BY t.result_id, t.attachment_id`},
	{"test_result_bugs", `SELECT to_jsonb(t) FROM thunderdome.test_result_bug t
		JOIN thunderdome.test_result r ON r.id = t.result_id WHERE r.project_id = $1 ORDER BY t.result_id, t.item_id`},
	{"test_attachments", `SELECT to_jsonb(t) - 'storage' - 'storage_key' FROM thunderdome.test_case_attachment t
		WHERE t.project_id = $1 ORDER BY t.created_at, t.id`},
	// only the names of those who took part, which is the only thing of a person the export holds
	{"people", `SELECT jsonb_build_object('id', u.id, 'name', u.name) FROM thunderdome.users u WHERE u.id IN (
			SELECT user_id FROM thunderdome.project_user WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_item WHERE project_id = $1
			UNION SELECT reporter_id FROM thunderdome.project_item WHERE project_id = $1
			UNION SELECT a.user_id FROM thunderdome.project_item_assignee a
				JOIN thunderdome.project_item i ON i.id = a.item_id WHERE i.project_id = $1
			UNION SELECT c.user_id FROM thunderdome.project_item_comment c
				JOIN thunderdome.project_item i ON i.id = c.item_id WHERE i.project_id = $1
			UNION SELECT r.user_id FROM thunderdome.project_item_comment_reaction r
				JOIN thunderdome.project_item_comment c ON c.id = r.comment_id
				JOIN thunderdome.project_item i ON i.id = c.item_id WHERE i.project_id = $1
			UNION SELECT h.user_id FROM thunderdome.project_item_history h
				JOIN thunderdome.project_item i ON i.id = h.item_id WHERE i.project_id = $1
			UNION SELECT d.user_id FROM thunderdome.project_item_approval_decision d
				JOIN thunderdome.project_item i ON i.id = d.item_id WHERE i.project_id = $1
			UNION SELECT r.user_id FROM thunderdome.project_item_approval_reviewer r
				JOIN thunderdome.project_item i ON i.id = r.item_id WHERE i.project_id = $1
			UNION SELECT l.created_by FROM thunderdome.project_item_link l
				JOIN thunderdome.project_item i ON i.id = l.source_item_id WHERE i.project_id = $1
			UNION SELECT created_by FROM thunderdome.project_item_web_link WHERE project_id = $1
			UNION SELECT user_id FROM thunderdome.project_item_worklog WHERE project_id = $1
			UNION SELECT user_id FROM thunderdome.project_time_entry WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_ceremony WHERE project_id = $1
			UNION SELECT a.user_id FROM thunderdome.project_ceremony_attendee a
				JOIN thunderdome.project_ceremony c ON c.id = a.ceremony_id WHERE c.project_id = $1
			UNION SELECT x.cancelled_by FROM thunderdome.project_ceremony_cancellation x
				JOIN thunderdome.project_ceremony c ON c.id = x.ceremony_id WHERE c.project_id = $1
			UNION SELECT r.user_id FROM thunderdome.project_ceremony_response r
				JOIN thunderdome.project_ceremony c ON c.id = r.ceremony_id WHERE c.project_id = $1
			UNION SELECT user_id FROM thunderdome.project_time_suggestion_answer WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_item_attachment WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_image WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_release WHERE project_id = $1
			UNION SELECT unnest(ARRAY[created_by, updated_by]) FROM thunderdome.project_release_notes WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_sprint WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.project_update WHERE project_id = $1
			UNION SELECT user_id FROM thunderdome.project_sprint_capacity c
				JOIN thunderdome.project_sprint s ON s.id = c.sprint_id WHERE s.project_id = $1
			UNION SELECT unnest(ARRAY[p.created_by, p.updated_by, p.deleted_by, p.changed_by])
				FROM thunderdome.wiki_page p
				JOIN thunderdome.wiki w ON w.id = p.wiki_id WHERE w.project_id = $1
			UNION SELECT v.created_by FROM thunderdome.wiki_page_version v
				JOIN thunderdome.wiki_page p ON p.id = v.page_id
				JOIN thunderdome.wiki w ON w.id = p.wiki_id WHERE w.project_id = $1
			UNION SELECT f.created_by FROM thunderdome.wiki_file f
				JOIN thunderdome.wiki w ON w.id = f.wiki_id WHERE w.project_id = $1
			UNION SELECT created_by FROM thunderdome.test_case WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.test_run WHERE project_id = $1
			UNION SELECT recorded_by FROM thunderdome.test_result WHERE project_id = $1
			UNION SELECT created_by FROM thunderdome.test_case_attachment WHERE project_id = $1
			UNION SELECT c.assignee_id FROM thunderdome.test_run_case c
				JOIN thunderdome.test_run r ON r.id = c.run_id WHERE r.project_id = $1
		) ORDER BY u.name, u.id`},
}

type exportWriter struct {
	zip     *zip.Writer
	now     time.Time
	records map[string]int
}

func (e *exportWriter) create(name string) (io.Writer, error) {
	return e.zip.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: e.now})
}

func (e *exportWriter) writeJSON(name string, value any) error {
	w, err := e.create(name)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(value)
}

// writeLines writes each value on a line of its own
func (e *exportWriter) writeLines(file string, values []any) error {
	w, err := e.create("data/" + file + ".jsonl")
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	for _, value := range values {
		if err := enc.Encode(value); err != nil {
			return err
		}
	}
	e.records[file] = len(values)

	return nil
}

func (e *exportWriter) writeQuery(ctx context.Context, tx *sql.Tx, q exportQuery, projectID string) error {
	rows, err := tx.QueryContext(ctx, q.query, projectID)
	if err != nil {
		return fmt.Errorf("export %s error: %w", q.file, err)
	}
	defer rows.Close()

	w, err := e.create("data/" + q.file + ".jsonl")
	if err != nil {
		return err
	}
	count := 0
	for rows.Next() {
		var line []byte
		if err := rows.Scan(&line); err != nil {
			return fmt.Errorf("scan export %s error: %w", q.file, err)
		}
		if _, err := w.Write(append(line, '\n')); err != nil {
			return err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("export %s error: %w", q.file, err)
	}
	e.records[q.file] = count

	return nil
}

// exportFileName makes a name that is one plain file name in the archive, whatever the attachment was called
func exportFileName(name string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}

		return r
	}, name)
	clean = strings.Trim(clean, ". ")
	if clean == "" {
		return "file"
	}

	return clean
}

func imageExtension(contentType string) string {
	switch contentType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ".bin"
	}
}

type exportFile struct {
	id, itemID, name string
}

// ExportProject writes everything a project holds as a ZIP file: its records as JSON lines, and the attachments and
// images as files. The records are read in one transaction so that they agree with each other. Nothing is written when
// the project isn't found or is already being exported, so that those can be told to the one asking.
func (s *Service) ExportProject(ctx context.Context, projectID string, w io.Writer) error {
	if _, busy := s.exporting.LoadOrStore(projectID, struct{}{}); busy {
		return thunderdome.ErrProjectExportBusy
	}
	defer s.exporting.Delete(projectID)

	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return fmt.Errorf("export project error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	manifest := thunderdome.ProjectExportManifest{
		Format: thunderdome.ProjectExportFormat, Version: thunderdome.ProjectExportVersion,
		ExportedAt: time.Now().UTC(),
	}
	err = tx.QueryRowContext(ctx, `SELECT id, project_key, name FROM thunderdome.project WHERE id = $1`, projectID).
		Scan(&manifest.Project.ID, &manifest.Project.ProjectKey, &manifest.Project.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return fmt.Errorf("export project error: %w", err)
	}

	out := &exportWriter{zip: zip.NewWriter(w), now: manifest.ExportedAt, records: map[string]int{}}
	readme, err := out.create("README.md")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(readme, exportReadme); err != nil {
		return err
	}

	for _, q := range exportQueries {
		if err := out.writeQuery(ctx, tx, q, projectID); err != nil {
			return err
		}
	}
	if err := s.exportOwned(ctx, tx, out, projectID); err != nil {
		return err
	}

	attachments, err := listExportFiles(ctx, tx,
		`SELECT id, item_id, name FROM thunderdome.project_item_attachment WHERE project_id = $1 ORDER BY created_at, id`,
		projectID, true)
	if err != nil {
		return err
	}
	images, err := listExportFiles(ctx, tx,
		`SELECT id, '', content_type FROM thunderdome.project_image WHERE project_id = $1 ORDER BY created_at, id`,
		projectID, false)
	if err != nil {
		return err
	}
	testFiles, err := listExportFiles(ctx, tx,
		`SELECT id, case_id, name FROM thunderdome.test_case_attachment WHERE project_id = $1 ORDER BY created_at, id`,
		projectID, true)
	if err != nil {
		return err
	}
	wikiFiles, err := listWikiExportFiles(ctx, tx, projectID)
	if err != nil {
		return err
	}
	// the files are read from where they are kept, which the records no longer need
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("export project error: %w", err)
	}

	manifest.Attachments.Missing, manifest.Images.Missing = []string{}, []string{}
	for _, file := range attachments {
		attachment, data, err := s.GetItemAttachment(ctx, projectID, file.itemID, file.id)
		if errors.Is(err, thunderdome.ErrAttachmentNotFound) {
			manifest.Attachments.Missing = append(manifest.Attachments.Missing, file.id)
			continue
		}
		if err != nil {
			return err
		}
		if err := out.writeFile("attachments/"+file.id+"/"+exportFileName(attachment.Name), data); err != nil {
			return err
		}
		manifest.Attachments.Exported++
	}
	for _, file := range images {
		image, err := s.GetImage(ctx, projectID, file.id)
		if errors.Is(err, thunderdome.ErrImageNotFound) {
			manifest.Images.Missing = append(manifest.Images.Missing, file.id)
			continue
		}
		if err != nil {
			return err
		}
		if err := out.writeFile("images/"+file.id+imageExtension(image.ContentType), image.Data); err != nil {
			return err
		}
		manifest.Images.Exported++
	}

	manifest.TestAttachments.Missing = []string{}
	for _, file := range testFiles {
		attachment, data, err := s.GetTestCaseAttachment(ctx, projectID, file.itemID, file.id)
		if errors.Is(err, thunderdome.ErrAttachmentNotFound) {
			manifest.TestAttachments.Missing = append(manifest.TestAttachments.Missing, file.id)
			continue
		}
		if err != nil {
			return err
		}
		if err := out.writeFile("test-attachments/"+file.id+"/"+exportFileName(attachment.Name), data); err != nil {
			return err
		}
		manifest.TestAttachments.Exported++
	}

	if err := s.exportWikiFiles(ctx, out, &manifest, wikiFiles); err != nil {
		return err
	}

	manifest.Records = out.records
	if err := out.writeJSON("manifest.json", manifest); err != nil {
		return err
	}

	return out.zip.Close()
}

func (e *exportWriter) writeFile(name string, data []byte) error {
	w, err := e.create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)

	return err
}

func listExportFiles(ctx context.Context, tx *sql.Tx, query string, projectID string, withItem bool,
) ([]exportFile, error) {
	rows, err := tx.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("list export files error: %w", err)
	}
	defer rows.Close()

	files := make([]exportFile, 0)
	for rows.Next() {
		var f exportFile
		if err := rows.Scan(&f.id, &f.itemID, &f.name); err != nil {
			return nil, fmt.Errorf("scan export file error: %w", err)
		}
		files = append(files, f)
	}

	return files, rows.Err()
}

// exportOwned writes what the project uses that its owner offers: item types, statuses and priorities, workflow
// rules and custom fields, as the project sees them. They are not asked about the subscription, as the project's own
// data is the person's to take.
func (s *Service) exportOwned(ctx context.Context, tx *sql.Tx, out *exportWriter, projectID string) error {
	c, err := projectChain(ctx, tx, projectID)
	if err != nil {
		return err
	}

	lookups, err := allLookups(ctx, tx, c)
	if err != nil {
		return err
	}
	workflows, err := s.projectWorkflows(ctx, tx, projectID)
	if err != nil {
		return err
	}
	criteria, err := listCriteria(ctx, tx, projectID)
	if err != nil {
		return err
	}
	rules, err := listDefinitionRules(ctx, tx, projectID)
	if err != nil {
		return err
	}
	fields, err := scopeCustomFields(ctx, tx, c)
	if err != nil {
		return err
	}
	scoring, err := loadScoring(ctx, tx, projectID)
	if err != nil {
		return err
	}
	scoringLines := make([]any, 0, 1)
	if scoring.Model != "" {
		scoringLines = append(scoringLines, scoring)
	}

	for _, owned := range []struct {
		file string
		list []any
	}{
		{"item_types", toAny(lookups.Types)},
		{"item_statuses", toAny(lookups.Statuses)},
		{"item_priorities", toAny(lookups.Priorities)},
		{"workflows", toAny(workflows)},
		{"definition_criteria", toAny(criteria)},
		{"definition_rules", toAny(rules)},
		{"custom_fields", toAny(fields)},
		{"scoring_model", scoringLines},
	} {
		if err := out.writeLines(owned.file, owned.list); err != nil {
			return err
		}
	}

	return nil
}

func toAny[T any](list []T) []any {
	values := make([]any, 0, len(list))
	for _, v := range list {
		values = append(values, v)
	}

	return values
}
