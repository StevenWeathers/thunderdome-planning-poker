package storyboard

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// importColors are the colors a story can be given
var importColors = []string{"gray", "red", "orange", "yellow", "green", "teal", "blue", "indigo", "purple", "pink"}

// importKey is a name as goals, columns, releases and labels are matched by it
func importKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// importLink is the link when it is an absolute web address, empty when it isn't
func importLink(link string) string {
	link = strings.TrimSpace(link)
	parsed, err := url.Parse(link)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}

	return link
}

type importColumn struct {
	id   string
	last string
	// activity is the matching name of the column's activity, empty when it is in none
	activity string
	// existing is whether the column was there before the import
	existing bool
}

type importGoal struct {
	id string
	// columns are those of each name, in order
	columns map[string][]*importColumn
	// activities are the ids of the activities the goal had before the import, by matching name
	activities map[string]string
	// openName and openID are of an activity the import made that the last column of the goal is in
	openName string
	openID   string
	lastCol  string
}

func newImportGoal(id string) *importGoal {
	return &importGoal{id: id, columns: map[string][]*importColumn{}, activities: map[string]string{}}
}

// matchImportColumn finds the column of a row among those of its name. A row with an activity takes the column in
// that activity, or else one in none. When the goal had no activity of that name, as after a rename, it takes a column
// that was there before. A column that is taken is left as it is.
func matchImportColumn(columns []*importColumn, activity string, known bool) *importColumn {
	var loose, renamed *importColumn
	for _, c := range columns {
		if activity == "" || c.activity == activity {
			return c
		}
		if loose == nil && c.activity == "" {
			loose = c
		}
		if renamed == nil && c.existing && !known {
			renamed = c
		}
	}
	if loose != nil {
		return loose
	}

	return renamed
}

// importState is what the rows of an import are matched against, and what they have added
type importState struct {
	goals    map[string]*importGoal
	lastGoal string
	releases map[string]string
	people   map[string][]string
	labels   map[string]string
	nLabels  int
	result   *thunderdome.StoryboardImportResult
}

func (st *importState) issue(list *[]thunderdome.StoryboardImportIssue, row int, code string) {
	*list = append(*list, thunderdome.StoryboardImportIssue{Row: row, Code: code})
}

// ImportStoryboardRows adds stories to a storyboard, each under the goal and column it names. Goals, columns and
// labels that aren't there are made, and releases and people are matched by name. Nothing is changed or removed, and
// nothing is added if a row has an error. With dryRun it says what would be added, and adds nothing.
func (d *Service) ImportStoryboardRows(ctx context.Context, storyboardID string, userID string,
	rows []thunderdome.StoryboardImportRow, dryRun bool,
) (*thunderdome.StoryboardImportResult, error) {
	result := &thunderdome.StoryboardImportResult{
		Errors:   make([]thunderdome.StoryboardImportIssue, 0),
		Warnings: make([]thunderdome.StoryboardImportIssue, 0),
	}
	if len(rows) == 0 || len(rows) > thunderdome.StoryboardImportMaxRows {
		return nil, thunderdome.ErrStoryboardImportInvalid
	}

	for i, row := range rows {
		for _, name := range []string{row.Goal, row.Column, row.Story} {
			name = strings.TrimSpace(name)
			if name == "" {
				result.Errors = append(result.Errors, thunderdome.StoryboardImportIssue{Row: i + 1, Code: thunderdome.StoryboardImportNameRequired})
				break
			}
			if utf8.RuneCountInString(name) > thunderdome.StoryboardImportNameMaxLength {
				result.Errors = append(result.Errors, thunderdome.StoryboardImportIssue{Row: i + 1, Code: thunderdome.StoryboardImportNameTooLong})
				break
			}
		}
	}
	if len(result.Errors) > 0 {
		return result, nil
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("import storyboard begin error: %w", err)
	}
	defer tx.Rollback()

	// one import at a time per board, so that the orders they append at don't meet
	if _, err := tx.ExecContext(ctx, `SELECT id FROM thunderdome.storyboard WHERE id = $1 FOR UPDATE`, storyboardID); err != nil {
		return nil, fmt.Errorf("import storyboard lock error: %w", err)
	}
	st, err := d.loadImportState(ctx, tx, storyboardID)
	if err != nil {
		return nil, err
	}
	st.result = result

	for i, row := range rows {
		if err := d.importRow(ctx, tx, st, storyboardID, userID, i+1, row); err != nil {
			return nil, err
		}
	}

	if dryRun {
		return result, nil
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("import storyboard commit error: %w", err)
	}
	result.Applied = true

	return result, nil
}

// loadImportState reads the goals, columns, releases, people and labels of the storyboard to match rows against
func (d *Service) loadImportState(ctx context.Context, tx *sql.Tx, storyboardID string) (*importState, error) {
	st := &importState{
		goals:    map[string]*importGoal{},
		releases: map[string]string{},
		people:   map[string][]string{},
		labels:   map[string]string{},
	}
	byID := map[string]*importGoal{}

	rows, err := tx.QueryContext(ctx,
		`SELECT id, name, display_order FROM thunderdome.storyboard_goal WHERE storyboard_id = $1 ORDER BY display_order`, storyboardID)
	if err != nil {
		return nil, fmt.Errorf("import storyboard goals error: %w", err)
	}
	for rows.Next() {
		var id, name, order string
		if err := rows.Scan(&id, &name, &order); err != nil {
			rows.Close()
			return nil, fmt.Errorf("import storyboard goals scan error: %w", err)
		}
		g := newImportGoal(id)
		byID[id] = g
		if _, taken := st.goals[importKey(name)]; !taken {
			st.goals[importKey(name)] = g
		}
		st.lastGoal = order
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx,
		`SELECT c.id, c.goal_id, c.name, c.display_order, COALESCE((
			SELECT max(s.display_order) FROM thunderdome.storyboard_story s WHERE s.column_id = c.id), ''),
			COALESCE(a.id::text, ''), COALESCE(a.name, '')
		FROM thunderdome.storyboard_column c
		LEFT JOIN thunderdome.storyboard_activity a ON a.id = c.activity_id
		WHERE c.storyboard_id = $1 ORDER BY c.display_order`, storyboardID)
	if err != nil {
		return nil, fmt.Errorf("import storyboard columns error: %w", err)
	}
	for rows.Next() {
		var id, goalID, name, order, lastStory, activityID, activity string
		if err := rows.Scan(&id, &goalID, &name, &order, &lastStory, &activityID, &activity); err != nil {
			rows.Close()
			return nil, fmt.Errorf("import storyboard columns scan error: %w", err)
		}
		g := byID[goalID]
		if g == nil {
			continue
		}
		g.columns[importKey(name)] = append(g.columns[importKey(name)],
			&importColumn{id: id, last: lastStory, activity: importKey(activity), existing: true})
		if _, taken := g.activities[importKey(activity)]; activityID != "" && !taken {
			g.activities[importKey(activity)] = activityID
		}
		g.lastCol = order
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx, `SELECT id, name FROM thunderdome.storyboard_release WHERE storyboard_id = $1 ORDER BY display_order`, storyboardID)
	if err != nil {
		return nil, fmt.Errorf("import storyboard releases error: %w", err)
	}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, fmt.Errorf("import storyboard releases scan error: %w", err)
		}
		if _, taken := st.releases[importKey(name)]; !taken {
			st.releases[importKey(name)] = id
		}
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx,
		`SELECT u.id, u.name FROM thunderdome.users u WHERE EXISTS (
			SELECT 1 FROM thunderdome.storyboard_user su WHERE su.storyboard_id = $1 AND su.user_id = u.id)
		OR u.id IN (SELECT pu.user_id FROM thunderdome.active_project_user pu WHERE pu.project_id = (
			SELECT min(project_id::text)::uuid FROM thunderdome.project_storyboard WHERE storyboard_id = $1
			HAVING count(*) = 1))`, storyboardID)
	if err != nil {
		return nil, fmt.Errorf("import storyboard people error: %w", err)
	}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, fmt.Errorf("import storyboard people scan error: %w", err)
		}
		st.people[importKey(name)] = append(st.people[importKey(name)], id)
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}

	rows, err = tx.QueryContext(ctx, `SELECT id, name FROM thunderdome.storyboard_label WHERE storyboard_id = $1`, storyboardID)
	if err != nil {
		return nil, fmt.Errorf("import storyboard labels error: %w", err)
	}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, fmt.Errorf("import storyboard labels scan error: %w", err)
		}
		st.labels[importKey(name)] = id
		st.nLabels++
	}

	return st, closeRows(rows)
}

func closeRows(rows *sql.Rows) error {
	defer rows.Close()

	return rows.Err()
}

// importRow adds the story of a row, and the goal, column and labels it needs
func (d *Service) importRow(ctx context.Context, tx *sql.Tx, st *importState, storyboardID string, userID string,
	n int, row thunderdome.StoryboardImportRow,
) error {
	goal, err := d.importGoalFor(ctx, tx, st, storyboardID, strings.TrimSpace(row.Goal))
	if err != nil {
		return err
	}
	warn := func(code string) { st.issue(&st.result.Warnings, n, code) }

	activity := strings.TrimSpace(row.Activity)
	if activity != "" {
		if _, err := thunderdome.NormalizeStoryboardActivityName(activity); err != nil {
			activity = ""
			warn(thunderdome.StoryboardImportActivityDropped)
		}
	}
	col, err := d.importColumnFor(ctx, tx, st, storyboardID, goal, strings.TrimSpace(row.Column), activity)
	if err != nil {
		return err
	}

	points := strings.TrimSpace(row.Points)
	if utf8.RuneCountInString(points) > thunderdome.StoryboardStoryPointsMaxLength {
		points = ""
		warn(thunderdome.StoryboardImportPointsDropped)
	}
	color := importKey(row.Color)
	if color != "" && !slices.Contains(importColors, color) {
		warn(thunderdome.StoryboardImportColorUnknown)
		color = ""
	}
	link := ""
	if strings.TrimSpace(row.Link) != "" {
		if link = importLink(row.Link); link == "" {
			warn(thunderdome.StoryboardImportLinkInvalid)
		}
	}
	due, err := thunderdome.NormalizeStoryboardDueDate(row.Due)
	if err != nil {
		due = ""
		warn(thunderdome.StoryboardImportDueInvalid)
	}
	var releaseID, assigneeID any
	if strings.TrimSpace(row.Release) != "" {
		if id, ok := st.releases[importKey(row.Release)]; ok {
			releaseID = id
		} else {
			warn(thunderdome.StoryboardImportReleaseUnknown)
		}
	}
	if strings.TrimSpace(row.Assignee) != "" {
		switch ids := st.people[importKey(row.Assignee)]; len(ids) {
		case 0:
			warn(thunderdome.StoryboardImportAssigneeUnknown)
		case 1:
			assigneeID = ids[0]
		default:
			warn(thunderdome.StoryboardImportAssigneeAmbigous)
		}
	}
	status := thunderdome.StoryboardStoryStatusToDo
	if row.Closed {
		status = thunderdome.StoryboardStoryStatusDone
	}

	order, err := fracdex.KeyBetween(col.last, "")
	if err != nil {
		return fmt.Errorf("import storyboard story order error: %w", err)
	}
	var storyID string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_story
			(storyboard_id, goal_id, column_id, name, points, color, link, status, release_id, assignee_id, due_date,
			display_order, author_id)
		SELECT $1, $2, $3, $4, $5,
			COALESCE(NULLIF($6::text, ''), c.default_story_color,
				(SELECT default_story_color FROM thunderdome.storyboard_goal WHERE id = c.goal_id), 'gray'),
			NULLIF($7, ''), $8, $9::uuid, $10::uuid, NULLIF($11, '')::date, $12, $13::uuid
		FROM thunderdome.storyboard_column c WHERE c.id = $3
		RETURNING id`,
		storyboardID, goal.id, col.id, strings.TrimSpace(row.Story), points, color, link, status, releaseID, assigneeID,
		due, order, userID,
	).Scan(&storyID); err != nil {
		return fmt.Errorf("import storyboard story error: %w", err)
	}
	col.last = order
	st.result.Stories++

	return d.importStoryExtras(ctx, tx, st, storyboardID, storyID, n, row)
}

// importStoryExtras gives an imported story its labels and criteria, up to what a story may have
func (d *Service) importStoryExtras(ctx context.Context, tx *sql.Tx, st *importState, storyboardID string,
	storyID string, n int, row thunderdome.StoryboardImportRow,
) error {
	seen := map[string]bool{}
	for _, raw := range row.Labels {
		name, _, err := thunderdome.NormalizeStoryboardLabel(raw, "gray")
		if err != nil || seen[importKey(name)] {
			continue
		}
		if len(seen) >= thunderdome.StoryboardStoryMaxLabels {
			st.issue(&st.result.Warnings, n, thunderdome.StoryboardImportLabelsDropped)
			break
		}
		id, ok := st.labels[importKey(name)]
		if !ok {
			if st.nLabels >= thunderdome.StoryboardLabelMaxPerBoard {
				st.issue(&st.result.Warnings, n, thunderdome.StoryboardImportLabelLimit)
				continue
			}
			if err := tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.storyboard_label (storyboard_id, name, color) VALUES ($1, $2, 'gray') RETURNING id`,
				storyboardID, name,
			).Scan(&id); err != nil {
				return fmt.Errorf("import storyboard label error: %w", err)
			}
			st.labels[importKey(name)] = id
			st.nLabels++
			st.result.Labels++
		}
		seen[importKey(name)] = true
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_story_label (story_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			storyID, id,
		); err != nil {
			return fmt.Errorf("import storyboard story label error: %w", err)
		}
	}

	added := 0
	for _, criterion := range row.Criteria {
		text, err := thunderdome.NormalizeStoryboardCriterion(criterion.Text)
		if err != nil {
			continue
		}
		if added >= thunderdome.StoryboardStoryMaxCriteria {
			st.issue(&st.result.Warnings, n, thunderdome.StoryboardImportCriteriaDropped)
			break
		}
		// the clock moves on within a transaction, and now() does not, so that the criteria keep their order
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_story_criterion (storyboard_id, story_id, text, done, created_date)
			VALUES ($1, $2, $3, $4, clock_timestamp())`,
			storyboardID, storyID, text, criterion.Done,
		); err != nil {
			return fmt.Errorf("import storyboard story criterion error: %w", err)
		}
		added++
	}

	return nil
}

func (d *Service) importGoalFor(ctx context.Context, tx *sql.Tx, st *importState, storyboardID string, name string) (*importGoal, error) {
	if g, ok := st.goals[importKey(name)]; ok {
		return g, nil
	}
	order, err := fracdex.KeyBetween(st.lastGoal, "")
	if err != nil {
		return nil, fmt.Errorf("import storyboard goal order error: %w", err)
	}
	g := newImportGoal("")
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order) VALUES ($1, $2, $3) RETURNING id`,
		storyboardID, name, order,
	).Scan(&g.id); err != nil {
		return nil, fmt.Errorf("import storyboard goal error: %w", err)
	}
	st.lastGoal = order
	st.goals[importKey(name)] = g
	st.result.Goals++

	return g, nil
}

func (d *Service) importColumnFor(ctx context.Context, tx *sql.Tx, st *importState, storyboardID string, g *importGoal,
	name string, activity string,
) (*importColumn, error) {
	key := importKey(activity)
	existingID, known := g.activities[key]
	if c := matchImportColumn(g.columns[importKey(name)], key, known); c != nil {
		return c, nil
	}
	order, err := fracdex.KeyBetween(g.lastCol, "")
	if err != nil {
		return nil, fmt.Errorf("import storyboard column order error: %w", err)
	}
	c := &importColumn{activity: key}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order) VALUES ($1, $2, $3, $4) RETURNING id`,
		storyboardID, g.id, name, order,
	).Scan(&c.id); err != nil {
		return nil, fmt.Errorf("import storyboard column error: %w", err)
	}
	g.lastCol = order
	g.columns[importKey(name)] = append(g.columns[importKey(name)], c)
	st.result.Columns++

	// an activity that was there takes the column, moving it next to the others
	if known {
		return c, setColumnActivity(ctx, tx, storyboardID, c.id, existingID)
	}
	if key == "" {
		g.openName, g.openID = "", ""
		return c, nil
	}
	// the new activities of a file are of neighbouring columns, so the same name further on starts another
	if key != g.openName {
		if g.openID, err = insertActivity(ctx, tx, storyboardID, activity); err != nil {
			return nil, err
		}
		g.openName = key
	}

	return c, writeColumnActivity(ctx, tx, []string{c.id}, g.openID)
}
