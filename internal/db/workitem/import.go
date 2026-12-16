package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ImportChunkSize is how many issues are written in one transaction
const ImportChunkSize = 50

// the number at the end of an issue's key, after the dash of Jira's or the hash of GitHub's
var sourceNumber = regexp.MustCompile(`[-#]([0-9]{1,9})$`)

// a staged issue to write
type stagedIssue struct {
	key  string
	item thunderdome.ImportItem
}

// WriteImportChunk makes work items of the next staged issues of a running import, parents before the issues under
// them, and reports how many are still to do. It sends no notifications and adds no watchers, as nobody did anything
// the people of the project need to hear of. An issue that can't be written is marked as failed and the others go on.
func (s *Service) WriteImportChunk(ctx context.Context, imp thunderdome.ProjectImport, limit int) (int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("write import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the import is held while it is written, so that cancelling it waits for the chunk
	var rawMapping, rawStructures []byte
	err = tx.QueryRowContext(ctx,
		`SELECT mapping, structures FROM thunderdome.project_import
		WHERE id = $1 AND project_id = $2 AND state = 'running' FOR UPDATE`,
		imp.ID, imp.ProjectID).Scan(&rawMapping, &rawStructures)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, thunderdome.ErrImportState
	} else if err != nil {
		return 0, fmt.Errorf("write import: %w", err)
	}
	var mapping thunderdome.ImportMapping
	if err := json.Unmarshal(rawMapping, &mapping); err != nil {
		return 0, fmt.Errorf("read import mapping: %w", err)
	}

	// the sprints and releases are made before the first issue
	var structures importStructures
	if rawStructures != nil {
		if err := json.Unmarshal(rawStructures, &structures); err != nil {
			return 0, fmt.Errorf("read import groups: %w", err)
		}
	} else if structures, err = s.ensureImportStructures(ctx, tx, imp); err != nil {
		return 0, err
	}

	// archived issues that weren't asked for are dropped, so that they are counted as neither made nor failed
	if !mapping.IncludeArchived {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_import_item
			WHERE import_id = $1 AND state = 'pending' AND data->>'archived' = 'true'`, imp.ID); err != nil {
			return 0, fmt.Errorf("write import: %w", err)
		}
	}

	issues, err := nextStaged(ctx, tx, imp.ID, limit)
	if err != nil {
		return 0, err
	}

	if len(issues) == 0 {
		// what is left has a type the mapping doesn't cover, which it should, so it must not be waited for
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_import_item SET state = 'failed', reason = $2
			WHERE import_id = $1 AND state = 'pending'`, imp.ID, thunderdome.ImportItemFailed); err != nil {
			return 0, fmt.Errorf("write import: %w", err)
		}

		return 0, tx.Commit()
	}

	var projectKey, lastRank string
	if err := tx.QueryRowContext(ctx, `SELECT project_key FROM thunderdome.project WHERE id = $1`, imp.ProjectID).
		Scan(&projectKey); err != nil {
		return 0, fmt.Errorf("get project key: %w", err)
	}
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(rank), '') FROM thunderdome.project_item WHERE project_id = $1`, imp.ProjectID,
	).Scan(&lastRank); err != nil {
		return 0, fmt.Errorf("get last item rank: %w", err)
	}

	for _, issue := range issues {
		// one issue that can't be written must not take the others with it
		if _, err := tx.ExecContext(ctx, `SAVEPOINT import_item`); err != nil {
			return 0, fmt.Errorf("write import: %w", err)
		}
		itemID, rank, existed, err := s.importIssue(ctx, tx, imp, mapping, structures, projectKey, lastRank, issue.item)
		if err != nil {
			if _, rollbackErr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT import_item`); rollbackErr != nil {
				return 0, fmt.Errorf("write import: %w", rollbackErr)
			}
			s.Logger.Ctx(ctx).Warn("import issue failed", zap.Error(err), zap.String("import_id", imp.ID),
				zap.String("source_key", issue.key))
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_import_item SET state = 'failed', reason = $3
				WHERE import_id = $1 AND source_key = $2`, imp.ID, issue.key, thunderdome.ImportItemFailed); err != nil {
				return 0, fmt.Errorf("write import: %w", err)
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `RELEASE SAVEPOINT import_item`); err != nil {
			return 0, fmt.Errorf("write import: %w", err)
		}

		state, reason := "created", ""
		if existed {
			state, reason = "skipped", thunderdome.ImportItemAlreadyImported
		} else {
			lastRank = rank
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_import_item SET state = $3, reason = $4, item_id = $5
			WHERE import_id = $1 AND source_key = $2`, imp.ID, issue.key, state, reason, itemID); err != nil {
			return 0, fmt.Errorf("write import: %w", err)
		}
	}

	// a chunk done is progress, which gives the import its attempts back
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET attempts = 0, updated_at = NOW() WHERE id = $1`, imp.ID); err != nil {
		return 0, fmt.Errorf("write import: %w", err)
	}

	var remaining int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_import_item WHERE import_id = $1 AND state = 'pending'`, imp.ID,
	).Scan(&remaining); err != nil {
		return 0, fmt.Errorf("write import: %w", err)
	}

	return remaining, tx.Commit()
}

// nextStaged reads the next issues to write: those of the highest levels first, so that a parent is there before its
// children, and in the order of their numbers within a level. A Trello card's place in its list is what ranks it, so
// those keep the order they were staged in.
func nextStaged(ctx context.Context, tx *sql.Tx, importID string, limit int) ([]stagedIssue, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT i.source_key, i.data
		FROM thunderdome.project_import_item i
		JOIN thunderdome.project_import p ON p.id = i.import_id
		JOIN thunderdome.item_type t ON t.id = (p.mapping->'types'->>(i.data->>'type'))::uuid
		WHERE i.import_id = $1 AND i.state = 'pending'
		ORDER BY t.hierarchy_level,
			CASE WHEN p.provider = $3 THEN 0
				ELSE COALESCE((regexp_match(i.source_key, '[-#]([0-9]{1,9})$'))[1]::bigint, 0) END,
			i.position
		LIMIT $2`, importID, limit, thunderdome.ImportProviderTrello)
	if err != nil {
		return nil, fmt.Errorf("get staged issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	issues := make([]stagedIssue, 0, limit)
	for rows.Next() {
		var issue stagedIssue
		var data []byte
		if err := rows.Scan(&issue.key, &data); err != nil {
			return nil, fmt.Errorf("get staged issues: %w", err)
		}
		if err := json.Unmarshal(data, &issue.item); err != nil {
			return nil, fmt.Errorf("read staged issue: %w", err)
		}
		issues = append(issues, issue)
	}

	return issues, rows.Err()
}

// importIssue writes one issue as a work item at the end of the project, or finds the one an earlier import made of it
func (s *Service) importIssue(ctx context.Context, tx *sql.Tx, imp thunderdome.ProjectImport,
	mapping thunderdome.ImportMapping, structures importStructures, projectKey string, lastRank string,
	issue thunderdome.ImportItem,
) (itemID string, rank string, existed bool, err error) {
	// an issue imported before is left as it is, whatever was done with it since
	err = tx.QueryRowContext(ctx,
		`SELECT pi.id FROM thunderdome.external_link l
		JOIN thunderdome.project_item pi ON pi.id = l.project_item_id
		WHERE l.provider = $1 AND l.base_url = $2 AND l.external_id = $3 AND pi.project_id = $4 LIMIT 1`,
		imp.Provider, imp.BaseURL, issue.ID, imp.ProjectID).Scan(&itemID)
	if err == nil {
		return itemID, "", true, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", "", false, fmt.Errorf("find imported issue: %w", err)
	}

	var level int
	typeID := mapping.Types[issue.Type]
	if err := tx.QueryRowContext(ctx, `SELECT hierarchy_level FROM thunderdome.item_type WHERE id = $1`, typeID).
		Scan(&level); err != nil {
		return "", "", false, fmt.Errorf("get type level: %w", err)
	}
	// the database only notices a status that isn't there when the transaction ends, which must not be for them all
	var statusExists bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.item_status WHERE id = $1)`, mapping.Statuses[issue.Status],
	).Scan(&statusExists); err != nil {
		return "", "", false, fmt.Errorf("check status: %w", err)
	}
	if !statusExists {
		return "", "", false, thunderdome.ErrItemStatusUnavailable
	}

	// the parent stays when it is a work item of the project one level above, otherwise the two are linked as related
	var parentID string
	if issue.ParentKey != "" {
		err := tx.QueryRowContext(ctx,
			`SELECT pi.id FROM thunderdome.project_import_item ii
			JOIN thunderdome.project_item pi ON pi.id = ii.item_id
			JOIN thunderdome.item_type t ON t.id = pi.type_id
			WHERE ii.import_id = $1 AND ii.source_key = $2 AND pi.project_id = $3 AND pi.archived_at IS NULL
				AND t.hierarchy_level = $4`,
			imp.ID, issue.ParentKey, imp.ProjectID, level-1).Scan(&parentID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", "", false, fmt.Errorf("find parent: %w", err)
		}
	}

	number, err := nextNumber(ctx, tx, imp, issue.Key)
	if err != nil {
		return "", "", false, err
	}
	rank, err = fracdex.KeyBetween(lastRank, "")
	if err != nil {
		return "", "", false, fmt.Errorf("rank item: %w", err)
	}

	title := cut(strings.TrimSpace(issue.Title), thunderdome.ItemTitleMaxLength)
	if title == "" {
		title = issue.Key
	}
	points := issue.StoryPoints
	if utf8.RuneCountInString(points) > thunderdome.ItemStoryPointsMaxLength {
		points = ""
	}
	labels, err := managedLabels(ctx, tx, imp.ProjectID, importLabels(issue.Labels))
	if err != nil {
		return "", "", false, err
	}

	reporterID, reporterName := person(mapping, issue.Reporter)
	assigneeIDs, assigneeName, err := assigneesOf(ctx, tx, imp.ProjectID, mapping, issue)
	if err != nil {
		return "", "", false, err
	}
	if reporterID != "" {
		users, err := assignableUsers(ctx, tx, imp.ProjectID, []string{reporterID})
		if err != nil {
			return "", "", false, err
		}
		if len(users) != 1 {
			reporterID, reporterName = "", issue.Reporter.Name
		}
	}

	created, updated := issue.CreatedAt, issue.UpdatedAt
	if created.IsZero() {
		created = time.Now()
	}
	if updated.IsZero() || updated.Before(created) {
		updated = created
	}

	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_item (project_id, parent_id, item_key, title, description, type_id, status_id,
			priority_id, story_points, rank, created_by, external_reference_id, external_reference_link, reporter_id,
			labels, created_at, updated_at, imported_reporter, imported_assignee, release_id, sprint_id, start_date,
			end_date, archived_at, checklist_total, checklist_done, acceptance_total, acceptance_met, tech_debt,
			tech_debt_at, debt_impact, debt_effort)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, $9, $10, $11, $12, $13,
			NULLIF($14, '')::uuid, $15::text[], $16, $17, $18, $19, NULLIF($20, '')::uuid, NULLIF($21, '')::uuid,
			NULLIF($22, '')::date, NULLIF($23, '')::date, CASE WHEN $24::boolean THEN NOW() END, $25, $26, $27, $28, $29, CASE WHEN $29::boolean THEN $16::timestamptz END, $30, $31)
		RETURNING id`,
		imp.ProjectID, parentID, fmt.Sprintf("%s-%d", projectKey, number), title, s.sanitize(issue.DescriptionHTML), typeID,
		mapping.Statuses[issue.Status], mapping.Priorities[issue.Priority], points, rank, imp.UserID,
		cut(issue.Key, thunderdome.ItemExternalIDMaxLength), webAddress(issue.URL), reporterID, labels, created, updated,
		reporterName, assigneeName, pickRelease(issue, structures), pickSprint(issue, structures),
		day(startDate(issue)), day(issue.DueDate), issue.Archived, len(issue.Checklist), checkedCount(issue.Checklist),
		len(issue.AcceptanceCriteria), metCount(issue.AcceptanceCriteria),
		issue.TechDebt, issue.DebtImpact, issue.DebtEffort,
	).Scan(&itemID)
	if err != nil {
		return "", "", false, fmt.Errorf("create item: %w", err)
	}

	if len(assigneeIDs) > 0 {
		if err := setAssignees(ctx, tx, imp.ProjectID, itemID, assigneeIDs); err != nil {
			return "", "", false, err
		}
	}
	if err := importChecklist(ctx, tx, imp.ProjectID, itemID, issue.Checklist); err != nil {
		return "", "", false, err
	}
	if err := importAcceptance(ctx, tx, imp.ProjectID, itemID, imp.UserID, issue.AcceptanceCriteria); err != nil {
		return "", "", false, err
	}
	if err := importWebLinks(ctx, tx, imp, itemID, issue.WebLinks); err != nil {
		return "", "", false, err
	}
	if err := s.importFields(ctx, tx, imp.ProjectID, itemID, typeID, mapping, issue.Fields); err != nil {
		return "", "", false, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.external_link (provider, base_url, container_key, external_id, external_key, url, origin,
			created_by, project_item_id)
		VALUES ($1, $2, $3, $4, $5, $6, 'imported', $7, $8)`,
		imp.Provider, imp.BaseURL, imp.ContainerKey, issue.ID, issue.Key, issue.URL, imp.UserID, itemID); err != nil {
		return "", "", false, fmt.Errorf("link imported item: %w", err)
	}
	if err := addHistory(ctx, tx, itemID, imp.UserID, thunderdome.ItemHistoryImported, nil,
		[]thunderdome.ItemHistoryValue{{Name: issue.Key}}); err != nil {
		return "", "", false, err
	}
	if err := s.importComments(ctx, tx, itemID, mapping, issue.Comments); err != nil {
		return "", "", false, err
	}

	return itemID, rank, false, nil
}

// importFields puts the values an issue had for the other tool's fields in the custom fields the mapping chose for
// them. A value that doesn't suit its field, or a field that doesn't apply to the item's type, is left out.
func (s *Service) importFields(ctx context.Context, tx *sql.Tx, projectID string, itemID string, typeID string,
	mapping thunderdome.ImportMapping, given []thunderdome.ImportField,
) error {
	if len(given) == 0 || len(mapping.Fields) == 0 {
		return nil
	}
	fields, err := s.projectCustomFields(ctx, tx, projectID)
	if err != nil {
		return err
	}

	values := map[string]any{}
	for _, value := range given {
		i := slices.IndexFunc(fields, func(f *thunderdome.CustomField) bool { return f.ID == mapping.Fields[value.Name] })
		if i < 0 || !fields[i].AppliesTo(typeID) {
			continue
		}
		if normal, ok := fields[i].ImportValue(value.Value); ok {
			values[fields[i].ID] = normal
		}
	}
	if len(values) == 0 {
		return nil
	}
	_, _, err = storeCustomFields(ctx, tx, itemID, values)

	return err
}

// assigneesOf are the users the mapping made of those assigned to an issue, and the names of the others to keep as
// written
func assigneesOf(ctx context.Context, tx *sql.Tx, projectID string, mapping thunderdome.ImportMapping,
	issue thunderdome.ImportItem,
) ([]string, string, error) {
	people := issue.CoAssignees
	if issue.Assignee != nil {
		people = append([]thunderdome.ImportPerson{*issue.Assignee}, people...)
	}

	ids := make([]string, 0, len(people))
	names := make([]string, 0, len(people))
	for _, who := range people {
		id, name := person(mapping, &who)
		if id != "" {
			users, err := assignableUsers(ctx, tx, projectID, []string{id})
			if err != nil {
				return nil, "", err
			}
			// someone who has lost access since the mapping was chosen is kept as the name written on the issue
			if len(users) != 1 {
				id, name = "", who.Name
			}
		}
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		} else if name != "" {
			names = append(names, name)
		}
	}

	return ids, cut(strings.Join(names, ", "), 200), nil
}

// startDate is when the issue was to start, unless that is after it was due, which a work item's dates can't say
func startDate(issue thunderdome.ImportItem) time.Time {
	if !issue.DueDate.IsZero() && day(issue.StartDate) > day(issue.DueDate) {
		return time.Time{}
	}

	return issue.StartDate
}

func checkedCount(entries []thunderdome.ImportChecklistEntry) (n int) {
	for _, entry := range entries {
		if entry.Checked {
			n++
		}
	}

	return n
}

func metCount(criteria []thunderdome.ImportAcceptanceCriterion) (n int) {
	for _, c := range criteria {
		if c.Met {
			n++
		}
	}

	return n
}

// importAcceptance adds an imported issue's acceptance criteria, the counts of which are on the item already. Those
// that are met were met by the person importing, as the other tool doesn't say who.
func importAcceptance(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string,
	criteria []thunderdome.ImportAcceptanceCriterion,
) error {
	for position, c := range criteria {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_acceptance_criterion (project_id, item_id, text, met, met_by, met_at,
				position)
			VALUES ($1, $2, $3, $4, CASE WHEN $4 THEN NULLIF($5, '')::uuid END, CASE WHEN $4 THEN NOW() END, $6)`,
			projectID, itemID, c.Text, c.Met, userID, position); err != nil {
			return fmt.Errorf("create imported acceptance criterion: %w", err)
		}
	}

	return nil
}

// importChecklist adds an imported issue's checklist, the counts of which are on the item already
func importChecklist(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	entries []thunderdome.ImportChecklistEntry,
) error {
	for position, entry := range entries {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, checked, position)
			VALUES ($1, $2, $3, $4, $5)`, projectID, itemID, entry.Text, entry.Checked, position); err != nil {
			return fmt.Errorf("create imported checklist entry: %w", err)
		}
	}

	return nil
}

// importWebLinks adds the web pages an imported issue points to, leaving out any that a web link can't be
func importWebLinks(ctx context.Context, tx *sql.Tx, imp thunderdome.ProjectImport, itemID string,
	links []thunderdome.ImportWebLink,
) error {
	for _, link := range links {
		input, err := thunderdome.NewItemWebLinkInput(link.URL, cut(link.Title, thunderdome.ItemWebLinkMaxTitleLength))
		if err != nil {
			continue
		}
		// links are listed by when they were added, which within a transaction NOW() would make the same
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_web_link (project_id, item_id, created_by, url, title, created_at)
			VALUES ($1, $2, $3, $4, $5, clock_timestamp()) ON CONFLICT (item_id, url) DO NOTHING`,
			imp.ProjectID, itemID, imp.UserID, input.URL, input.Title); err != nil {
			return fmt.Errorf("create imported web link: %w", err)
		}
	}

	return nil
}

// nextNumber is the number of the next work item. The number an issue had is kept when the project hadn't issued it
// when the import started, otherwise the project's next is used.
func nextNumber(ctx context.Context, tx *sql.Tx, imp thunderdome.ProjectImport, key string) (int, error) {
	if match := sourceNumber.FindStringSubmatch(key); match != nil {
		n, err := strconv.Atoi(match[1])
		if err == nil && n > imp.StartNumber && n <= thunderdome.ImportMaxKeptNumber {
			var taken bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM thunderdome.project p
					JOIN thunderdome.project_item i ON i.project_id = p.id AND i.item_key = p.project_key || '-' || $2::text
					WHERE p.id = $1)`, imp.ProjectID, strconv.Itoa(n)).Scan(&taken); err != nil {
				return 0, fmt.Errorf("check item number: %w", err)
			}
			if !taken {
				return n, nil
			}
		}
	}

	var number int
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.project SET last_item_number = last_item_number + 1 WHERE id = $1 RETURNING last_item_number`,
		imp.ProjectID).Scan(&number); err != nil {
		return 0, fmt.Errorf("number item: %w", err)
	}

	return number, nil
}

// person is the user a mapping made of someone, or otherwise their name to keep as written
func person(mapping thunderdome.ImportMapping, who *thunderdome.ImportPerson) (userID string, name string) {
	if who == nil {
		return "", ""
	}
	if id := mapping.People[who.Key()]; id != "" {
		return id, ""
	}

	return "", cut(who.Name, 200)
}

// importLabels keeps the labels a work item can have: the first of them that are not repeated, none too long
func importLabels(labels []string) []string {
	kept := make([]string, 0, min(len(labels), thunderdome.ItemMaxLabels))
	for _, label := range labels {
		label = cut(strings.TrimSpace(label), thunderdome.ItemLabelMaxLength)
		if label == "" || slices.ContainsFunc(kept, func(k string) bool { return strings.EqualFold(k, label) }) {
			continue
		}
		if len(kept) == thunderdome.ItemMaxLabels {
			break
		}
		kept = append(kept, label)
	}

	return kept
}

// cut shortens text to a number of characters
func cut(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}

	return string([]rune(text)[:limit])
}

// webAddress is the address when it is a web page, as the link to where an item came from
func webAddress(address string) string {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		len(address) > thunderdome.ItemExternalLinkMaxLength {
		return ""
	}

	return address
}

// WriteImportLinks joins the work items of a running import as their issues were joined, and links an item to the
// parent it couldn't be put under. Both ends have to be work items of the import, or ones an earlier import made.
func (s *Service) WriteImportLinks(ctx context.Context, imp thunderdome.ProjectImport) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("write import links: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx,
		`SELECT item_id, data FROM thunderdome.project_import_item
		WHERE import_id = $1 AND state = 'created' AND item_id IS NOT NULL ORDER BY position`, imp.ID)
	if err != nil {
		return fmt.Errorf("write import links: %w", err)
	}
	type staged struct {
		itemID string
		item   thunderdome.ImportItem
	}
	var created []staged
	for rows.Next() {
		var row staged
		var data []byte
		if err := rows.Scan(&row.itemID, &data); err != nil {
			_ = rows.Close()
			return fmt.Errorf("write import links: %w", err)
		}
		if err := json.Unmarshal(data, &row.item); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read staged issue: %w", err)
		}
		created = append(created, row)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("write import links: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("write import links: %w", err)
	}

	// what an issue key became, among the issues of this import
	itemOf := func(key string) string {
		var itemID string
		err := tx.QueryRowContext(ctx,
			`SELECT item_id FROM thunderdome.project_import_item
			WHERE import_id = $1 AND source_key = $2 AND item_id IS NOT NULL`, imp.ID, key).Scan(&itemID)
		if err != nil {
			return ""
		}
		return itemID
	}
	link := func(source string, target string, linkType string) error {
		if source == "" || target == "" || source == target {
			return nil
		}
		// the pair is linked once, whichever issue says so
		_, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type, created_by)
			VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, source, target, linkType, imp.UserID)
		return err
	}

	for _, row := range created {
		for _, l := range row.item.Links {
			other := itemOf(l.Key)
			linkType := importLinkType(l.Kind)
			source, target := row.itemID, other
			// a link read from the other end says that issue blocks or duplicates this one
			if !l.Outward && linkType != "relates" {
				source, target = other, row.itemID
			}
			if err := link(source, target, linkType); err != nil {
				return fmt.Errorf("write import links: %w", err)
			}
		}

		if row.item.ParentKey == "" {
			continue
		}
		var parentID *string
		if err := tx.QueryRowContext(ctx, `SELECT parent_id FROM thunderdome.project_item WHERE id = $1`, row.itemID).
			Scan(&parentID); err != nil {
			return fmt.Errorf("write import links: %w", err)
		}
		if parentID == nil {
			if err := link(row.itemID, itemOf(row.item.ParentKey), "relates"); err != nil {
				return fmt.Errorf("write import links: %w", err)
			}
		}
	}

	return tx.Commit()
}

// importLinkType is what another tool's name for a link becomes, which is related for any a work item has no kind for
func importLinkType(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "blocks", "blocker":
		return "blocks"
	case "duplicate", "duplicates":
		return "duplicates"
	default:
		return "relates"
	}
}

// CreateImportLookup makes a custom type, status or priority in the owner of the project, for an import to match issues
// to. The entry must be normalized.
func (s *Service) CreateImportLookup(ctx context.Context, projectID string, kind thunderdome.ItemLookupKind,
	entry *thunderdome.ItemLookup,
) error {
	scope, err := projectScope(ctx, s.DB, projectID)
	if err != nil {
		return err
	}

	return s.CreateItemLookup(ctx, scope, kind, entry)
}
