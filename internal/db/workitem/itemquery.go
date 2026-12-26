package workitem

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/customfieldsql"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemquery"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// queryOrderTerm is one field of a query's ORDER BY. Terms of a custom field are built where the arguments are known.
type queryOrderTerm struct {
	terms      []string
	field      *thunderdome.CustomField
	descending bool
}

// compiledQuery is a query turned into a condition on the items `i` and their order
type compiledQuery struct {
	condition string
	order     []queryOrderTerm
	// archived is set when the query speaks of archived items, which then take the place of the default of leaving
	// them out
	archived bool
}

func queryError(pos int, format string, args ...any) error {
	return &thunderdome.ItemQueryError{Message: fmt.Sprintf(format, args...), Position: pos}
}

// queryCompiler turns the tree of a query into SQL. Names the person wrote are looked up and only the IDs found reach
// the SQL, as parameters, along with the values.
type queryCompiler struct {
	ctx       context.Context
	names     queryNames
	projectID string
	userID    string
	loc       *time.Location
	now       time.Time
	args      []any
	lookups   *thunderdome.ItemLookups
	users     []*thunderdome.ItemAssignee
	usersRead bool
	fields    []*thunderdome.CustomField
	archived  bool
	// cross is a query over the projects the person can open, where names are matched in SQL as they differ between
	// projects, and a name that matches nothing in one is no error
	cross bool
}

// queryNames is where a query's names are looked up: the people of a project and the IDs of its named rows. The compiler
// reads nothing else from the database, so that a query can be compiled without one.
type queryNames interface {
	assignableUsers(ctx context.Context, projectID string) ([]*thunderdome.ItemAssignee, error)
	idsByName(ctx context.Context, projectID string, table string, column string, names []string) (map[string][]string, error)
}

// serviceNames looks names up in the database
type serviceNames struct{ s *Service }

func (n serviceNames) assignableUsers(ctx context.Context, projectID string) ([]*thunderdome.ItemAssignee, error) {
	return n.s.GetItemAssignableUsers(ctx, projectID)
}

// idsByName looks up the IDs of a project's rows by the lowercase name in a column
func (n serviceNames) idsByName(ctx context.Context, projectID string, table string, column string,
	names []string) (map[string][]string, error) {
	rows, err := n.s.DB.QueryContext(ctx,
		fmt.Sprintf(`SELECT lower(%s), id::text FROM thunderdome.%s WHERE project_id = $1 AND lower(%s) = ANY($2::text[])`,
			column, table, column), projectID, names)
	if err != nil {
		return nil, fmt.Errorf("look up query names error: %w", err)
	}
	defer rows.Close()

	found := make(map[string][]string)
	for rows.Next() {
		var name, id string
		if err := rows.Scan(&name, &id); err != nil {
			return nil, fmt.Errorf("look up query names error: %w", err)
		}
		found[name] = append(found[name], id)
	}

	return found, rows.Err()
}

func (c *queryCompiler) param(value any) string {
	c.args = append(c.args, value)

	return fmt.Sprintf("$%d", len(c.args))
}

// compileItemQuery reads and compiles the query of a filter, args being those of the conditions so far
func (s *Service) compileItemQuery(ctx context.Context, projectID string, filter thunderdome.ItemFilter, args []any,
) (*compiledQuery, []any, error) {
	return s.compileItemQueryFor(ctx, projectID, filter, args, false)
}

// compileItemQueryFor compiles the query for one project, or for every project the person can open
func (s *Service) compileItemQueryFor(ctx context.Context, projectID string, filter thunderdome.ItemFilter, args []any,
	cross bool,
) (*compiledQuery, []any, error) {
	parsed, err := itemquery.Parse(filter.Query)
	if err != nil {
		return nil, nil, err
	}
	loc := time.UTC
	if filter.QueryTimeZone != "" {
		if loc, err = time.LoadLocation(filter.QueryTimeZone); err != nil {
			return nil, nil, thunderdome.ErrItemQueryInvalid
		}
	}
	var lookups *thunderdome.ItemLookups
	var fields []*thunderdome.CustomField
	if !cross {
		if lookups, err = s.projectLookups(ctx, s.DB, projectID); err != nil {
			return nil, nil, err
		}
		if fields, err = s.projectCustomFields(ctx, s.DB, projectID); err != nil {
			return nil, nil, err
		}
	}

	return compileQuery(ctx, queryInput{
		query: parsed, names: serviceNames{s}, projectID: projectID, userID: filter.QueryUserID, loc: loc,
		now: time.Now().In(loc), args: args, lookups: lookups, fields: fields, cross: cross,
	})
}

// queryInput is everything compileQuery needs, read beforehand
type queryInput struct {
	query     *itemquery.Query
	names     queryNames
	projectID string
	// userID is who me() stands for
	userID  string
	loc     *time.Location
	now     time.Time
	args    []any
	lookups *thunderdome.ItemLookups
	fields  []*thunderdome.CustomField
	cross   bool
}

// compileQuery turns a parsed query into its condition and order, with the arguments after those it was given
func compileQuery(ctx context.Context, in queryInput) (*compiledQuery, []any, error) {
	parsed := in.query
	var err error
	c := &queryCompiler{
		ctx: ctx, names: in.names, projectID: in.projectID, userID: in.userID, loc: in.loc, now: in.now,
		args: in.args, lookups: in.lookups, fields: in.fields, cross: in.cross,
	}
	out := &compiledQuery{}
	if parsed.Where != nil {
		if out.condition, err = c.node(parsed.Where); err != nil {
			return nil, nil, err
		}
	}
	for _, term := range parsed.Order {
		ordered, err := c.orderTerm(term)
		if err != nil {
			return nil, nil, err
		}
		out.order = append(out.order, ordered)
	}
	out.archived = c.archived

	return out, c.args, nil
}

func (c *queryCompiler) orderTerm(term itemquery.OrderTerm) (queryOrderTerm, error) {
	name := strings.ToLower(term.Field)
	for _, sort := range thunderdome.ItemSorts {
		if strings.ToLower(sort) == name {
			return queryOrderTerm{terms: itemOrderTerms[sort], descending: term.Descending}, nil
		}
	}
	if field := c.customField(term.Field); field != nil {
		if !field.Type.CanSort() {
			return queryOrderTerm{}, queryError(term.Pos, "Can't order by %s", field.Name)
		}

		return queryOrderTerm{field: field, descending: term.Descending}, nil
	}

	return queryOrderTerm{}, queryError(term.Pos, "Can't order by %q", term.Field)
}

func (c *queryCompiler) customField(name string) *thunderdome.CustomField {
	for _, field := range c.fields {
		if strings.EqualFold(field.Name, name) {
			return field
		}
	}

	return nil
}

func (c *queryCompiler) node(n itemquery.Node) (string, error) {
	switch n := n.(type) {
	case itemquery.And:
		return c.join(n.Terms, " AND ")
	case itemquery.Or:
		return c.join(n.Terms, " OR ")
	case itemquery.Not:
		inner, err := c.node(n.Term)
		if err != nil {
			return "", err
		}

		return "NOT (" + inner + ")", nil
	case itemquery.Cond:
		// a comparison is true or false, never unknown, so that NOT of it takes in what it leaves out
		sql, err := c.cond(n)
		if err != nil {
			return "", err
		}

		return "COALESCE((" + sql + "), false)", nil
	}

	return "", thunderdome.ErrItemQueryInvalid
}

func (c *queryCompiler) join(nodes []itemquery.Node, sep string) (string, error) {
	parts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		part, err := c.node(n)
		if err != nil {
			return "", err
		}
		parts = append(parts, part)
	}

	return "(" + strings.Join(parts, sep) + ")", nil
}

func negated(cond itemquery.Cond) bool {
	return cond.Op == itemquery.OpNe || cond.Op == itemquery.OpNotIn || cond.Op == itemquery.OpNotEmpty
}

func isSet(op string) bool {
	return op == itemquery.OpEq || op == itemquery.OpNe || op == itemquery.OpIn || op == itemquery.OpNotIn
}

func isEmptiness(op string) bool { return op == itemquery.OpEmpty || op == itemquery.OpNotEmpty }

func isOrdering(op string) bool {
	return op == itemquery.OpLt || op == itemquery.OpLe || op == itemquery.OpGt || op == itemquery.OpGe
}

func unsupported(cond itemquery.Cond) error {
	return queryError(cond.Pos, "%s can't be used with %s", cond.Field, cond.Op)
}

// withNegation wraps a condition for the negated form of the operator
func withNegation(cond itemquery.Cond, sql string) string {
	if negated(cond) {
		return "NOT COALESCE((" + sql + "), false)"
	}

	return sql
}

func (c *queryCompiler) cond(cond itemquery.Cond) (string, error) {
	if c.cross {
		if sql, handled, err := c.crossCond(cond); handled || err != nil {
			return sql, err
		}
	}
	if field := c.customField(cond.Field); field != nil && !builtInQueryField(cond.Field) {
		return c.customFieldCond(field, cond)
	}
	switch strings.ToLower(cond.Field) {
	case "type":
		return c.lookupCond(cond, "type", c.lookups.Types, "i.type_id")
	case "status":
		return c.lookupCond(cond, "status", c.lookups.Statuses, "i.status_id")
	case "priority":
		return c.lookupCond(cond, "priority", c.lookups.Priorities, "i.priority_id")
	case "statuscategory":
		return c.categoryCond(cond)
	case "assignee":
		return c.assigneeCond(cond)
	case "reporter":
		return c.reporterCond(cond)
	case "watcher":
		return c.personCond(cond, "project_item_watcher", "w", "w.watching AND ")
	case "parent":
		return c.parentCond(cond)
	case "label", "labels":
		return c.labelCond(cond)
	case "release":
		return c.namedCond(cond, "release", "project_release", "name", "i.release_id", "released_at IS NULL", "unreleased")
	case "sprint":
		return c.namedCond(cond, "sprint", "project_sprint", "name", "i.sprint_id",
			"started_at IS NOT NULL AND completed_at IS NULL", "activesprint")
	case "cooldown":
		return c.namedCond(cond, "cooldown", "project_sprint", "name", "i.cooldown_sprint_id",
			"end_date < CURRENT_DATE AND end_date + 7 * COALESCE((SELECT setting.cooldown_weeks FROM thunderdome.project_setting setting WHERE setting.project_id = project_sprint.project_id), 2) >= CURRENT_DATE", "activecooldown")
	case "key":
		return c.textCond(cond, "i.item_key")
	case "title":
		return c.textCond(cond, "i.title")
	case "text":
		return c.searchCond(cond)
	case "created":
		return c.timeCond(cond, "i.created_at", false)
	case "updated":
		return c.timeCond(cond, "i.updated_at", false)
	case "startdate":
		return c.timeCond(cond, "i.start_date", true)
	case "enddate":
		return c.timeCond(cond, "i.end_date", true)
	case "points":
		return c.numberCond(cond, "(CASE WHEN i.story_points ~ '"+pointsText+"' THEN i.story_points::numeric END)",
			"COALESCE(i.story_points, '') = ''")
	case "estimate":
		return c.numberCond(cond, "NULLIF(i.original_estimate_hours, 0)", "COALESCE(i.original_estimate_hours, 0) = 0")
	case "score":
		return c.numberCond(cond, "i.score", "i.score IS NULL")
	case "flagged":
		return c.booleanCond(cond, "i.flagged_at IS NOT NULL")
	case "techdebt":
		return c.booleanCond(cond, "i.tech_debt")
	case "archived":
		c.archived = true

		return c.booleanCond(cond, "i.archived_at IS NOT NULL")
	}

	return "", queryError(cond.Pos, "Unknown field %q", cond.Field)
}

// builtInQueryField says whether a name is one of the fields every project has, which a custom field can't shadow
func builtInQueryField(name string) bool {
	return slices.Contains([]string{
		"type", "status", "statuscategory", "priority", "assignee", "reporter", "watcher", "parent", "label", "labels", "release",
		"sprint", "cooldown", "key", "title", "text", "created", "updated", "startdate", "enddate", "points", "estimate", "score",
		"flagged", "techdebt", "archived",
	}, strings.ToLower(name))
}

// plain is the text of a value that is a word or a string
func plain(value itemquery.Value) (string, error) {
	if value.Kind != itemquery.KindText {
		return "", queryError(value.Pos, "%s can't be used here", value.Text)
	}

	return value.Text, nil
}

// lookupWord is a name as compared: without case, and with spaces and hyphens alike, as the standard entries are
// named in_progress and sub-task but shown as In progress and Sub-task
func lookupWord(name string) string {
	return strings.NewReplacer(" ", "_", "-", "_").Replace(strings.ToLower(strings.TrimSpace(name)))
}

// lookupCond matches a type, status or priority by name or key
func (c *queryCompiler) lookupCond(cond itemquery.Cond, kind string, entries []*thunderdome.ItemLookup, column string,
) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, column+" IS NULL"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var ids []string
	for _, value := range cond.Values {
		name, err := plain(value)
		if err != nil {
			return "", err
		}
		found := false
		for _, entry := range entries {
			if lookupWord(entry.Name) == lookupWord(name) || lookupWord(entry.Key) == lookupWord(name) {
				ids = append(ids, entry.ID)
				found = true
			}
		}
		if !found {
			return "", queryError(value.Pos, "No %s is named %q", kind, name)
		}
	}

	return withNegation(cond, column+" = ANY("+c.param(ids)+"::uuid[])"), nil
}

func (c *queryCompiler) categoryCond(cond itemquery.Cond) (string, error) {
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var categories []string
	for _, value := range cond.Values {
		name, err := plain(value)
		if err != nil {
			return "", err
		}
		category := strings.NewReplacer(" ", "_", "-", "_").Replace(strings.ToLower(name))
		if !slices.Contains([]string{thunderdome.ItemCategoryToDo, thunderdome.ItemCategoryInProgress,
			thunderdome.ItemCategoryDone}, category) {
			return "", queryError(value.Pos, "A status category is todo, in_progress or done")
		}
		categories = append(categories, category)
	}

	return withNegation(cond, `EXISTS (SELECT 1 FROM thunderdome.item_status s WHERE s.id = i.status_id
		AND s.category = ANY(`+c.param(categories)+`::text[]))`), nil
}

// userIDs gives the people the values name: by name among those with access, or the person asking for me()
func (c *queryCompiler) userIDs(values []itemquery.Value) ([]string, error) {
	var ids []string
	for _, value := range values {
		if value.Kind == itemquery.KindFunc {
			if !strings.EqualFold(value.Text, "me") {
				return nil, queryError(value.Pos, "%s() can't be used here", value.Text)
			}
			if c.userID == "" {
				return nil, queryError(value.Pos, "me() needs a signed in person")
			}
			ids = append(ids, c.userID)
			continue
		}
		name, err := plain(value)
		if err != nil {
			return nil, err
		}
		if !c.usersRead {
			users, err := c.names.assignableUsers(c.ctx, c.projectID)
			if err != nil {
				return nil, err
			}
			c.users, c.usersRead = users, true
		}
		found := false
		for _, user := range c.users {
			if strings.EqualFold(user.Name, name) {
				ids = append(ids, user.ID)
				found = true
			}
		}
		if !found {
			return nil, queryError(value.Pos, "No one with access is named %q", name)
		}
	}

	return ids, nil
}

func (c *queryCompiler) assigneeCond(cond itemquery.Cond) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, `NOT EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a
			WHERE a.item_id = i.id)`), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	ids, err := c.userIDs(cond.Values)
	if err != nil {
		return "", err
	}

	return withNegation(cond, `EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a
		WHERE a.item_id = i.id AND a.user_id = ANY(`+c.param(ids)+`::uuid[]))`), nil
}

func (c *queryCompiler) reporterCond(cond itemquery.Cond) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, "i.reporter_id IS NULL"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	ids, err := c.userIDs(cond.Values)
	if err != nil {
		return "", err
	}

	return withNegation(cond, "i.reporter_id = ANY("+c.param(ids)+"::uuid[])"), nil
}

// idsByName looks up the IDs of a project's rows by the lowercase name in a column
func (c *queryCompiler) idsByName(table string, column string, names []string) (map[string][]string, error) {
	return c.names.idsByName(c.ctx, c.projectID, table, column, names)
}

// namedCond matches a project's sprints, releases or parents by name, or by a function that stands for a set of them
func (c *queryCompiler) namedCond(cond itemquery.Cond, kind string, table string, column string, itemColumn string,
	funcCondition string, funcName string,
) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, itemColumn+" IS NULL"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var names []string
	var parts []string
	for _, value := range cond.Values {
		if value.Kind == itemquery.KindFunc {
			if strings.ToLower(value.Text) != funcName {
				return "", queryError(value.Pos, "%s() can't be used here", value.Text)
			}
			parts = append(parts, fmt.Sprintf(`%s IN (SELECT id FROM thunderdome.%s WHERE project_id = $1 AND %s)`,
				itemColumn, table, funcCondition))
			continue
		}
		name, err := plain(value)
		if err != nil {
			return "", err
		}
		names = append(names, strings.ToLower(name))
	}
	if len(names) > 0 {
		found, err := c.idsByName(table, column, names)
		if err != nil {
			return "", err
		}
		var ids []string
		for i, name := range names {
			if len(found[name]) == 0 {
				return "", queryError(plainValues(cond.Values)[i].Pos, "No %s is named %q", kind, plainValues(cond.Values)[i].Text)
			}
			ids = append(ids, found[name]...)
		}
		parts = append(parts, itemColumn+" = ANY("+c.param(ids)+"::uuid[])")
	}

	return withNegation(cond, strings.Join(parts, " OR ")), nil
}

// plainValues are the values that are words or strings
func plainValues(values []itemquery.Value) []itemquery.Value {
	return slices.DeleteFunc(slices.Clone(values), func(v itemquery.Value) bool { return v.Kind == itemquery.KindFunc })
}

func (c *queryCompiler) parentCond(cond itemquery.Cond) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, "i.parent_id IS NULL"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var keys []string
	for _, value := range cond.Values {
		key, err := plain(value)
		if err != nil {
			return "", err
		}
		keys = append(keys, strings.ToLower(key))
	}
	found, err := c.idsByName("project_item", "item_key", keys)
	if err != nil {
		return "", err
	}
	var ids []string
	for i, key := range keys {
		if len(found[key]) == 0 {
			return "", queryError(cond.Values[i].Pos, "No item has the key %q", cond.Values[i].Text)
		}
		ids = append(ids, found[key]...)
	}

	return withNegation(cond, "i.parent_id = ANY("+c.param(ids)+"::uuid[])"), nil
}

func (c *queryCompiler) labelCond(cond itemquery.Cond) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, "COALESCE(cardinality(i.labels), 0) = 0"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var labels []string
	for _, value := range cond.Values {
		label, err := plain(value)
		if err != nil {
			return "", err
		}
		labels = append(labels, strings.ToLower(label))
	}

	return withNegation(cond, "EXISTS (SELECT 1 FROM unnest(i.labels) AS l WHERE lower(l) = ANY("+
		c.param(labels)+"::text[]))"), nil
}

// textCond compares text with exact values, or with ~ for a part of it
func (c *queryCompiler) textCond(cond itemquery.Cond, column string) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, "COALESCE("+column+", '') = ''"), nil
	}
	if cond.Op == itemquery.OpContains {
		text, err := plain(cond.Values[0])
		if err != nil {
			return "", err
		}

		// strpos has no wildcards for the text to trip over
		return "strpos(lower(" + column + "), lower(" + c.param(text) + ")) > 0", nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var texts []string
	for _, value := range cond.Values {
		text, err := plain(value)
		if err != nil {
			return "", err
		}
		texts = append(texts, strings.ToLower(text))
	}
	return withNegation(cond, "lower("+column+") = ANY("+c.param(texts)+"::text[])"), nil
}

// searchCond is the search of the filters: items holding all the words in their key, title, description or comments
func (c *queryCompiler) searchCond(cond itemquery.Cond) (string, error) {
	if cond.Op != itemquery.OpContains {
		return "", unsupported(cond)
	}
	text, err := plain(cond.Values[0])
	if err != nil {
		return "", err
	}
	terms := thunderdome.SearchTerms(text)
	if len(terms) == 0 {
		return "", queryError(cond.Values[0].Pos, "Text needs a word to look for")
	}

	c.param(terms)

	return searchCondition(len(c.args)), nil
}

// day is the calendar day a value stands for, in the person's time zone
func (c *queryCompiler) day(value itemquery.Value) (time.Time, error) {
	today := time.Date(c.now.Year(), c.now.Month(), c.now.Day(), 0, 0, 0, 0, c.loc)
	switch value.Kind {
	case itemquery.KindText:
		day, err := time.ParseInLocation(time.DateOnly, value.Text, c.loc)
		if err != nil {
			return time.Time{}, queryError(value.Pos, "%q isn't a date, write it as YYYY-MM-DD", value.Text)
		}

		return day, nil
	case itemquery.KindRelative:
		switch value.Unit {
		case 'd':
			return today.AddDate(0, 0, value.Amount), nil
		case 'w':
			return today.AddDate(0, 0, 7*value.Amount), nil
		case 'm':
			return today.AddDate(0, value.Amount, 0), nil
		default:
			return today.AddDate(value.Amount, 0, 0), nil
		}
	}

	weekStart := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, c.loc)
	yearStart := time.Date(today.Year(), 1, 1, 0, 0, 0, 0, c.loc)
	switch strings.ToLower(value.Text) {
	case "today", "startofday":
		return today, nil
	case "endofday":
		return today, nil
	case "startofweek":
		return weekStart, nil
	case "endofweek":
		return weekStart.AddDate(0, 0, 6), nil
	case "startofmonth":
		return monthStart, nil
	case "endofmonth":
		return monthStart.AddDate(0, 1, -1), nil
	case "startofyear":
		return yearStart, nil
	case "endofyear":
		return yearStart.AddDate(1, 0, -1), nil
	}

	return time.Time{}, queryError(value.Pos, "%s() can't be used here", value.Text)
}

// timeCond compares a date, or the moment something happened, with days. A day covers all of it in the person's time
// zone, so created = -1d is anything yesterday and updated <= -1d anything up to the end of yesterday.
func (c *queryCompiler) timeCond(cond itemquery.Cond, column string, isDate bool) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, column+" IS NULL"), nil
	}
	if !isSet(cond.Op) && !isOrdering(cond.Op) || cond.Op == itemquery.OpIn || cond.Op == itemquery.OpNotIn {
		return "", unsupported(cond)
	}
	day, err := c.day(cond.Values[0])
	if err != nil {
		return "", err
	}
	start, next := day, day.AddDate(0, 0, 1)
	bound := func(t time.Time) string {
		if isDate {
			return c.param(t.Format(time.DateOnly)) + "::date"
		}

		return c.param(t)
	}
	switch cond.Op {
	case itemquery.OpEq, itemquery.OpNe:
		if isDate {
			return withNegation(cond, column+" = "+bound(start)), nil
		}

		return withNegation(cond, column+" >= "+bound(start)+" AND "+column+" < "+bound(next)), nil
	case itemquery.OpLt:
		return column + " < " + bound(start), nil
	case itemquery.OpLe:
		if isDate {
			return column + " <= " + bound(start), nil
		}

		return column + " < " + bound(next), nil
	case itemquery.OpGt:
		if isDate {
			return column + " > " + bound(start), nil
		}

		return column + " >= " + bound(next), nil
	}

	return column + " >= " + bound(start), nil
}

func number(value itemquery.Value) (string, error) {
	text, err := plain(value)
	if err != nil {
		return "", err
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return "", queryError(value.Pos, "%q isn't a number", text)
	}

	return text, nil
}

// numberCond compares a number, expression being null for an item without one
func (c *queryCompiler) numberCond(cond itemquery.Cond, expression string, empty string) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, empty), nil
	}
	if cond.Op == itemquery.OpContains {
		return "", unsupported(cond)
	}
	numbers := make([]string, 0, len(cond.Values))
	for _, value := range cond.Values {
		text, err := number(value)
		if err != nil {
			return "", err
		}
		numbers = append(numbers, text)
	}
	if isSet(cond.Op) {
		return withNegation(cond, expression+" = ANY("+c.param(numbers)+"::numeric[])"), nil
	}

	return expression + " " + cond.Op + " " + c.param(numbers[0]) + "::numeric", nil
}

func (c *queryCompiler) booleanCond(cond itemquery.Cond, expression string) (string, error) {
	if cond.Op != itemquery.OpEq && cond.Op != itemquery.OpNe {
		return "", unsupported(cond)
	}
	text, err := plain(cond.Values[0])
	if err != nil {
		return "", err
	}
	var want bool
	switch strings.ToLower(text) {
	case "true", "yes":
		want = true
	case "false", "no":
		want = false
	default:
		return "", queryError(cond.Values[0].Pos, "%s is true or false", cond.Field)
	}
	if want == (cond.Op == itemquery.OpEq) {
		return expression, nil
	}

	return "NOT (" + expression + ")", nil
}

// customFieldCond compares the value of a custom field, by what its type allows
func (c *queryCompiler) customFieldCond(field *thunderdome.CustomField, cond itemquery.Cond) (string, error) {
	c.args = append(c.args, field.ID)
	id := len(c.args)
	text, value := customfieldsql.Text(id), customfieldsql.Value(id)
	if isEmptiness(cond.Op) {
		return withNegation(cond, "COALESCE("+text+", '') IN ('', '[]')"), nil
	}

	switch field.Type {
	case thunderdome.CustomFieldText, thunderdome.CustomFieldURL:
		if cond.Op == itemquery.OpContains {
			word, err := plain(cond.Values[0])
			if err != nil {
				return "", err
			}

			return "strpos(lower(COALESCE(" + text + ", '')), lower(" + c.param(word) + ")) > 0", nil
		}
		if !isSet(cond.Op) {
			return "", unsupported(cond)
		}
		words := make([]string, 0, len(cond.Values))
		for _, v := range cond.Values {
			word, err := plain(v)
			if err != nil {
				return "", err
			}
			words = append(words, strings.ToLower(word))
		}

		return withNegation(cond, "lower("+text+") = ANY("+c.param(words)+"::text[])"), nil
	case thunderdome.CustomFieldSelect, thunderdome.CustomFieldMultiSelect:
		if !isSet(cond.Op) {
			return "", unsupported(cond)
		}
		var options []string
		for _, v := range cond.Values {
			word, err := plain(v)
			if err != nil {
				return "", err
			}
			index := slices.IndexFunc(field.Options, func(o string) bool { return strings.EqualFold(o, word) })
			if index < 0 {
				return "", queryError(v.Pos, "%s has no choice %q", field.Name, word)
			}
			options = append(options, field.Options[index])
		}
		if field.Type == thunderdome.CustomFieldMultiSelect {
			return withNegation(cond, "jsonb_exists_any("+value+", "+c.param(options)+"::text[])"), nil
		}

		return withNegation(cond, text+" = ANY("+c.param(options)+"::text[])"), nil
	case thunderdome.CustomFieldPerson:
		if !isSet(cond.Op) {
			return "", unsupported(cond)
		}
		ids, err := c.userIDs(cond.Values)
		if err != nil {
			return "", err
		}

		return withNegation(cond, text+" = ANY("+c.param(ids)+"::text[])"), nil
	case thunderdome.CustomFieldCheckbox:
		return c.customCheckbox(cond, value)
	case thunderdome.CustomFieldNumber:
		if cond.Op == itemquery.OpContains {
			return "", unsupported(cond)
		}
		numbers := make([]string, 0, len(cond.Values))
		for _, v := range cond.Values {
			n, err := number(v)
			if err != nil {
				return "", err
			}
			numbers = append(numbers, n)
		}
		expression := customfieldsql.Number(id)
		if isSet(cond.Op) {
			return withNegation(cond, expression+" = ANY("+c.param(numbers)+"::numeric[])"), nil
		}

		return expression + " " + cond.Op + " " + c.param(numbers[0]) + "::numeric", nil
	case thunderdome.CustomFieldDate:
		if cond.Op == itemquery.OpContains || cond.Op == itemquery.OpIn || cond.Op == itemquery.OpNotIn {
			return "", unsupported(cond)
		}
		day, err := c.day(cond.Values[0])
		if err != nil {
			return "", err
		}
		// dates are kept as YYYY-MM-DD, which order as text
		operator := cond.Op
		if operator == itemquery.OpNe {
			operator = itemquery.OpEq
		}

		return withNegation(cond, text+" "+operator+" "+c.param(day.Format(time.DateOnly))), nil
	}

	return "", unsupported(cond)
}

func (c *queryCompiler) customCheckbox(cond itemquery.Cond, value string) (string, error) {
	if cond.Op != itemquery.OpEq && cond.Op != itemquery.OpNe {
		return "", unsupported(cond)
	}
	word, err := plain(cond.Values[0])
	if err != nil {
		return "", err
	}
	var want bool
	switch strings.ToLower(word) {
	case "true", "yes":
		want = true
	case "false", "no":
		want = false
	default:
		return "", queryError(cond.Values[0].Pos, "%s is true or false", cond.Field)
	}
	if want == (cond.Op == itemquery.OpEq) {
		return value + " = 'true'::jsonb", nil
	}

	return value + " IS DISTINCT FROM 'true'::jsonb", nil
}

// queryOrder is the ORDER BY terms of a query, with the arguments custom fields add
func queryOrder(order []queryOrderTerm, args []any) ([]string, []any) {
	var terms []string
	for _, o := range order {
		direction := " ASC NULLS LAST"
		if o.descending {
			direction = " DESC NULLS LAST"
		}
		if o.field != nil {
			var term string
			term, args = customfieldsql.OrderTerm(o.field, args)
			terms = append(terms, term+direction)
			continue
		}
		for _, term := range o.terms {
			terms = append(terms, term+direction)
		}
	}

	return terms, args
}
