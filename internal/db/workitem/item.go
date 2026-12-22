package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/customfieldsql"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectScope is the project's owner, whose lookups, with those of the owner's parents, the project offers along with
// its own
func projectScope(ctx context.Context, q querier, projectID string) (thunderdome.ItemScope, error) {
	var scope thunderdome.ItemScope
	err := q.QueryRowContext(ctx,
		`SELECT COALESCE(organization_id::text, ''), COALESCE(department_id::text, ''), COALESCE(team_id::text, '')
		FROM thunderdome.project WHERE id = $1`,
		projectID,
	).Scan(&scope.OrganizationID, &scope.DepartmentID, &scope.TeamID)
	if errors.Is(err, sql.ErrNoRows) {
		return scope, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return scope, fmt.Errorf("get project item scope error: %w", err)
	}

	return scope, nil
}

// projectChain is the project with the parents it inherits from
func projectChain(ctx context.Context, q querier, projectID string) (chain, error) {
	scope, err := projectScope(ctx, q, projectID)
	if err != nil {
		return chain{}, err
	}
	c, err := resolveScope(ctx, q, scope)
	if err != nil {
		return chain{}, err
	}
	c.projectID, c.level = projectID, levelProject

	return c, nil
}

// GetProjectItemLookups gets the types, statuses and priorities of a project, including the hidden ones
func (s *Service) GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error) {
	return s.projectLookups(ctx, s.DB, projectID)
}

// projectLookups gets the types, statuses and priorities of a project. Without a subscription, where the instance
// requires one, the defaults are offered and nothing else: custom entries stay with the items already using them.
// Defaults hidden by an owner are offered again, as hiding them may rely on custom ones to replace them.
func (s *Service) projectLookups(ctx context.Context, q querier, projectID string) (*thunderdome.ItemLookups, error) {
	c, err := projectChain(ctx, q, projectID)
	if err != nil {
		return nil, err
	}
	lookups, err := allLookups(ctx, q, c)
	if err != nil {
		return nil, err
	}
	pitches, err := pitchesOn(ctx, q, projectID)
	if err != nil {
		return nil, err
	}
	if !s.SubscriptionsEnabled {
		if !pitches {
			offerPitches(lookups, false)
		}

		return lookups, nil
	}

	var subscribed bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = $1 AND `+project.Subscribed()+`)`,
		projectID,
	).Scan(&subscribed); err != nil {
		return nil, fmt.Errorf("get project subscription error: %w", err)
	}
	if !subscribed {
		for _, entry := range slices.Concat(lookups.Types, lookups.Statuses, lookups.Priorities) {
			entry.Hidden, entry.HiddenByParent = !entry.IsGlobal, false
		}
	}
	if !pitches {
		offerPitches(lookups, false)
	}

	return lookups, nil
}

const itemColumns = `i.id, i.project_id, i.parent_id, COALESCE(parent.item_key, ''), i.item_key, i.title,
	i.type_id, i.status_id, i.priority_id, COALESCE(i.story_points, ''), i.rank,
	COALESCE(to_char(i.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(i.end_date, 'YYYY-MM-DD'), ''),
	i.created_by, COALESCE(i.external_reference_id, ''), COALESCE(i.external_reference_link, ''),
	i.created_at, i.updated_at, i.archived_at, array_to_json(i.labels), reporter.id, COALESCE(reporter.name, ''),
	COALESCE(reporter.email, ''), COALESCE(reporter.avatar, ''), COALESCE(reporter.picture, ''), i.release_id,
	COALESCE(rel.name, ''), i.sprint_id, COALESCE(sprint.name, ''), i.cooldown_sprint_id, COALESCE(cooldown.name, ''), COALESCE(parent.title, ''), i.imported_reporter,
	i.imported_assignee, i.flag_reason, i.flagged_at, i.flagged_by, COALESCE(flagger.name, ''), i.custom_fields,
	i.original_estimate_hours, i.checklist_total, i.checklist_done, i.approval_status, i.approval_changed,
	i.acceptance_total, i.acceptance_met, i.tech_debt, i.tech_debt_at, i.debt_impact, i.debt_effort, i.score, i.nice_to_have, i.hill_position`

const itemTables = `FROM thunderdome.project_item i
	LEFT JOIN thunderdome.project_item parent ON parent.id = i.parent_id
	LEFT JOIN thunderdome.users reporter ON reporter.id = i.reporter_id
	LEFT JOIN thunderdome.project_release rel ON rel.id = i.release_id
	LEFT JOIN thunderdome.project_sprint sprint ON sprint.id = i.sprint_id
	LEFT JOIN thunderdome.project_sprint cooldown ON cooldown.id = i.cooldown_sprint_id
	LEFT JOIN thunderdome.users flagger ON flagger.id = i.flagged_by`

func scanItem(row interface{ Scan(dest ...any) error }, item *thunderdome.Item, extra ...any) error {
	item.Assignees = make([]*thunderdome.ItemAssignee, 0)
	item.Labels = make([]string, 0)
	var labels string
	var reporterID sql.NullString
	var reporter thunderdome.ItemAssignee
	var reporterEmail string
	var flagReason sql.NullString
	var flaggedAt sql.NullTime
	var flaggedBy sql.NullString
	var flaggedByName string
	var customFields []byte

	if err := row.Scan(append([]any{
		&item.ID, &item.ProjectID, &item.ParentID, &item.ParentKey, &item.ItemKey, &item.Title,
		&item.TypeID, &item.StatusID, &item.PriorityID, &item.StoryPoints, &item.Rank,
		&item.StartDate, &item.EndDate,
		&item.CreatedBy, &item.ExternalReferenceID, &item.ExternalReferenceLink,
		&item.CreatedAt, &item.UpdatedAt, &item.ArchivedAt, &labels, &reporterID, &reporter.Name, &reporterEmail, &reporter.Avatar,
		&reporter.PictureURL, &item.ReleaseID, &item.ReleaseName, &item.SprintID, &item.SprintName,
		&item.CooldownSprintID, &item.CooldownSprintName, &item.ParentTitle,
		&item.ImportedReporter, &item.ImportedAssignee,
		&flagReason, &flaggedAt, &flaggedBy, &flaggedByName, &customFields, &item.OriginalEstimateHours,
		&item.ChecklistTotal, &item.ChecklistDone, &item.ApprovalStatus, &item.ApprovalChanged,
		&item.AcceptanceTotal, &item.AcceptanceMet,
		&item.TechDebt, &item.TechDebtAt, &item.DebtImpact, &item.DebtEffort, &item.Score, &item.NiceToHave, &item.HillPosition,
	}, extra...)...); err != nil {
		return err
	}
	item.CustomFields = make(map[string]any)
	if err := json.Unmarshal(customFields, &item.CustomFields); err != nil {
		return err
	}
	if reporterID.Valid {
		reporter.ID = reporterID.String
		reporter.GravatarHash = db.CreateGravatarHash(reporterEmail)
		item.Reporter = &reporter
	}
	if flagReason.Valid && flaggedAt.Valid {
		item.Flag = &thunderdome.ItemFlag{Reason: flagReason.String, FlaggedAt: flaggedAt.Time, FlaggedByName: flaggedByName}
		if flaggedBy.Valid {
			item.Flag.FlaggedBy = &flaggedBy.String
		}
	}

	return json.Unmarshal([]byte(labels), &item.Labels)
}

func scanAssignee(row interface{ Scan(dest ...any) error }, a *thunderdome.ItemAssignee, extra ...any) error {
	var email string
	if err := row.Scan(append([]any{&a.ID, &a.Name, &email, &a.Avatar, &a.PictureURL}, extra...)...); err != nil {
		return err
	}
	a.GravatarHash = db.CreateGravatarHash(email)

	return nil
}

const assigneeColumns = `u.id, u.name, COALESCE(u.email, ''), u.avatar, COALESCE(u.picture, '')`

// markDisabledReporters marks the reporters of the items who are disabled where the project belongs
func (s *Service) markDisabledReporters(ctx context.Context, byID map[string]*thunderdome.Item, ids []string) error {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id FROM thunderdome.project_item i
		WHERE i.id = ANY($1::text[]::uuid[]) AND i.reporter_id IS NOT NULL
		AND `+db.DisabledInProject("i.project_id", "i.reporter_id"),
		ids,
	)
	if err != nil {
		return fmt.Errorf("list disabled reporters error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var itemID string
		if err := rows.Scan(&itemID); err != nil {
			return fmt.Errorf("scan disabled reporter error: %w", err)
		}
		if item := byID[itemID]; item != nil && item.Reporter != nil {
			item.Reporter.Disabled = true
		}
	}

	return rows.Err()
}

// addAssignees fills in the assignees of the items, and marks a disabled reporter
func (s *Service) addAssignees(ctx context.Context, items []*thunderdome.Item) error {
	if len(items) == 0 {
		return nil
	}
	byID := make(map[string]*thunderdome.Item, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		byID[item.ID] = item
		ids = append(ids, item.ID)
	}
	if err := s.markDisabledReporters(ctx, byID, ids); err != nil {
		return err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+assigneeColumns+`, a.item_id, `+db.DisabledInProject("i.project_id", "u.id")+`
		FROM thunderdome.project_item_assignee a
		JOIN thunderdome.users u ON u.id = a.user_id
		JOIN thunderdome.project_item i ON i.id = a.item_id
		WHERE a.item_id = ANY($1::text[]::uuid[])
		ORDER BY u.name, u.id`,
		ids,
	)
	if err != nil {
		return fmt.Errorf("list item assignees error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		a := &thunderdome.ItemAssignee{}
		var itemID string
		if err := scanAssignee(rows, a, &itemID, &a.Disabled); err != nil {
			return fmt.Errorf("scan item assignee error: %w", err)
		}
		if item := byID[itemID]; item != nil {
			item.Assignees = append(item.Assignees, a)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list item assignees error: %w", err)
	}

	return nil
}

// unfinished is the condition for an item not having a status that finishes it
const unfinished = `NOT EXISTS (SELECT 1 FROM thunderdome.item_status s WHERE s.id = i.status_id AND s.category = 'done')`

// boardIs is the condition for a project_board row pb being the board asked for, its ID the parameter ? that is empty
// for the project's default board
const boardIs = `(CASE WHEN ?::text = '' THEN pb.is_default ELSE pb.id::text = ?::text END)`

// notOldDone is the condition for an item not being done work a board hides: that of a completed sprint, or, when it
// isn't in the running one, done longer ago than the board says. Done since the last move into a done status, or
// since the item was created when history doesn't say, as for imported items.
var notOldDone = fmt.Sprintf(`NOT EXISTS (
	SELECT 1 FROM thunderdome.item_status s
	LEFT JOIN thunderdome.project_sprint sp ON sp.id = i.sprint_id
	LEFT JOIN thunderdome.project_board pb ON pb.project_id = i.project_id AND `+boardIs+`
	CROSS JOIN LATERAL (SELECT COALESCE(pb.hide_done_after_days, %d) AS days) hide
	WHERE s.id = i.status_id AND s.category = 'done' AND (sp.completed_at IS NOT NULL
		OR (sp.started_at IS NULL AND hide.days > 0 AND COALESCE((
			SELECT MAX(h.created_at) FROM thunderdome.project_item_history h
			WHERE h.item_id = i.id AND h.field IN ('%s', '%s') AND h.new_value->0->>'category' = 'done'
				AND COALESCE(h.old_value->0->>'category', '') <> 'done'
		), i.created_at) < NOW() - make_interval(days => hide.days))))`,
	thunderdome.BoardHideDoneDefaultDays, thunderdome.ItemHistoryCreated, thunderdome.ItemHistoryStatus)

// inBacklog is the condition for an item being in one of a board's backlog statuses. One whose category has since
// changed no longer counts.
const inBacklog = `EXISTS (SELECT 1 FROM thunderdome.project_backlog_status b
	JOIN thunderdome.item_status s ON s.id = b.status_id AND s.category = 'todo'
	JOIN thunderdome.project_board pb ON pb.id = b.board_id
	WHERE pb.project_id = i.project_id AND ` + boardIs + ` AND b.status_id = i.status_id)`

// toDo is the condition for an item not having been started
const toDo = `EXISTS (SELECT 1 FROM thunderdome.item_status s WHERE s.id = i.status_id AND s.category = 'todo')`

// itemOrderTerms are the ORDER BY expressions of each sort, fixed here so that a request never builds SQL. Terms
// that are empty for some items put those last.
var itemOrderTerms = map[string][]string{
	"rank":  {"i.rank"},
	"key":   {"substring(i.item_key from '[0-9]+$')::int"},
	"title": {"lower(i.title)"},
	"type":  {"(SELECT lower(t.name) FROM thunderdome.item_type t WHERE t.id = i.type_id)"},
	"status": {
		"(SELECT CASE s.category WHEN 'todo' THEN 0 WHEN 'in_progress' THEN 1 ELSE 2 END FROM thunderdome.item_status s WHERE s.id = i.status_id)",
		"(SELECT s.sort_order FROM thunderdome.item_status s WHERE s.id = i.status_id)",
		"(SELECT lower(s.name) FROM thunderdome.item_status s WHERE s.id = i.status_id)",
	},
	"priority": {"(SELECT p.priority_level FROM thunderdome.item_priority p WHERE p.id = i.priority_id)"},
	"estimate": {"NULLIF(i.original_estimate_hours, 0)"},
	"points": {
		"CASE WHEN i.story_points ~ '" + pointsText + "' THEN i.story_points::numeric END",
		"NULLIF(lower(i.story_points), '')",
	},
	"assignee": {`(SELECT min(lower(u.name)) FROM thunderdome.project_item_assignee a
		JOIN thunderdome.users u ON u.id = a.user_id WHERE a.item_id = i.id)`},
	"sprint":    {"lower(sprint.name)"},
	"release":   {"lower(rel.name)"},
	"startDate": {"i.start_date"},
	"endDate":   {"i.end_date"},
	"created":   {"i.created_at"},
	"updated":   {"i.updated_at"},
	"score":     {"i.score"},
}

// itemGroupTerms are the expressions a group is ordered by
var itemGroupTerms = map[string][]string{
	// of the work across projects
	"project":  {"lower(project.name)"},
	"type":     itemOrderTerms["type"],
	"status":   itemOrderTerms["status"],
	"priority": itemOrderTerms["priority"],
	"assignee": itemOrderTerms["assignee"],
	"sprint":   itemOrderTerms["sprint"],
	"release":  itemOrderTerms["release"],
	"parent":   {"substring(parent.item_key from '[0-9]+$')::int"},
}

// itemOrder is the ORDER BY of a list, the group first, then the sort, then the rank so that pages are stable
//
// A custom field's order has parameters, which are added to args after those of the conditions.
func itemOrder(filter thunderdome.ItemFilter, fields map[string]*thunderdome.CustomField, args []any,
	fromQuery []queryOrderTerm,
) (string, []any, error) {
	direction := "ASC"
	if filter.Descending {
		direction = "DESC"
	}
	var terms []string
	groupTerms := itemGroupTerms[filter.GroupBy]
	if filter.GroupBy != "" && groupTerms == nil {
		field, ok := fields[filter.GroupBy]
		if !ok || !field.Type.CanGroupBy() {
			return "", nil, thunderdome.ErrCustomFieldInvalid
		}
		var term string
		term, args = customfieldsql.OrderTerm(field, args)
		groupTerms = []string{term}
	}
	for _, expression := range groupTerms {
		terms = append(terms, expression+" ASC NULLS LAST")
	}
	switch {
	case len(fromQuery) > 0:
		var queryTerms []string
		queryTerms, args = queryOrder(fromQuery, args)
		terms = append(terms, queryTerms...)
	case filter.Sort != "" && filter.Sort != "rank":
		sortTerms := itemOrderTerms[filter.Sort]
		if sortTerms == nil {
			field, ok := fields[filter.Sort]
			if !ok || !field.Type.CanSort() {
				return "", nil, thunderdome.ErrCustomFieldInvalid
			}
			var term string
			term, args = customfieldsql.OrderTerm(field, args)
			sortTerms = []string{term}
		}
		for _, expression := range sortTerms {
			terms = append(terms, expression+" "+direction+" NULLS LAST")
		}
	case filter.Sort == "rank" && filter.Descending:
		terms = append(terms, "i.rank DESC")
	case filter.RecentFirst:
		terms = append(terms, "i.updated_at DESC")
	}

	return strings.Join(append(terms, "i.rank", "i.id"), ", "), args, nil
}

// itemConditions is what the items of a project, as `i`, have to meet for a filter, and the arguments of that, the
// project first. Custom fields are left to the caller, as they depend on those the project has.
func itemConditions(projectID string, filter thunderdome.ItemFilter) ([]string, []any) {
	archived := "i.archived_at IS NULL"
	if filter.Archived {
		archived = "i.archived_at IS NOT NULL"
	}
	conditions := []string{"i.project_id = $1", archived}
	args := []any{projectID}
	add := func(condition string, value string) {
		if value == "" {
			return
		}
		args = append(args, value)
		conditions = append(conditions, strings.ReplaceAll(condition, "?", fmt.Sprintf("$%d", len(args))))
	}
	if filter.HideUnbetPitches {
		conditions = append(conditions, outsideUnbetPitches)
	}
	add("i.type_id = ?", filter.TypeID)
	add("i.status_id = ?", filter.StatusID)
	add("i.priority_id = ?", filter.PriorityID)
	add("i.parent_id = ?", filter.ParentID)
	add("i.reporter_id = ?", filter.ReporterID)
	add("EXISTS (SELECT 1 FROM thunderdome.item_type t WHERE t.id = i.type_id AND t.hierarchy_level = ?::int)",
		filter.Level)
	if filter.ReleaseID == thunderdome.ItemFilterNoRelease {
		conditions = append(conditions, "i.release_id IS NULL")
	} else {
		add("i.release_id = ?", filter.ReleaseID)
	}
	if filter.SprintID == thunderdome.ItemFilterNoSprint {
		conditions = append(conditions, "i.sprint_id IS NULL")
	} else {
		add("i.sprint_id = ?", filter.SprintID)
	}
	add("i.cooldown_sprint_id = ?", filter.CooldownSprintID)
	if filter.Flagged {
		conditions = append(conditions, "i.flagged_at IS NOT NULL")
	}
	if filter.TechDebt {
		conditions = append(conditions, "i.tech_debt")
	}
	switch filter.Scored {
	case "true":
		conditions = append(conditions, "i.score IS NOT NULL")
	case "false":
		conditions = append(conditions, "i.score IS NULL")
	}
	add("i.score >= ?::numeric", filter.MinScore)
	if filter.UnmetAcceptance {
		conditions = append(conditions, "i.acceptance_met < i.acceptance_total")
	}
	if slices.Contains(thunderdome.ItemApprovalStatuses, filter.Approval) {
		add("i.approval_status = ?", filter.Approval)
	}
	if filter.Unscheduled {
		conditions = append(conditions, "i.start_date IS NULL AND i.end_date IS NULL")
	}
	if filter.ScheduledTo != "" {
		add("COALESCE(i.start_date, i.end_date) <= ?::date", filter.ScheduledTo)
	}
	if filter.ScheduledFrom != "" {
		add("COALESCE(i.end_date, i.start_date) >= ?::date", filter.ScheduledFrom)
	}
	if filter.Open || filter.Backlog {
		conditions = append(conditions, unfinished)
	}
	// the board whose settings the filters on done work and the backlog follow, its default when none is named
	boardBound := func(condition string) string {
		args = append(args, filter.BoardID)

		return strings.ReplaceAll(condition, "?", fmt.Sprintf("$%d", len(args)))
	}
	if filter.HideOldDone {
		conditions = append(conditions, boardBound(notOldDone))
	}
	// work put in a sprint is committed to, so a sprint shows all of its own
	oneSprint := filter.CooldownSprintID != "" || filter.SprintID != "" && filter.SprintID != thunderdome.ItemFilterNoSprint
	if filter.HideBacklog && !oneSprint {
		conditions = append(conditions, "NOT "+boardBound(inBacklog))
	}
	switch filter.Stage {
	case thunderdome.ItemStageBacklog:
		conditions = append(conditions, boardBound(inBacklog))
	case thunderdome.ItemStageReady:
		conditions = append(conditions, toDo, "NOT "+boardBound(inBacklog))
	}
	if filter.Backlog {
		conditions = append(conditions,
			`NOT EXISTS (SELECT 1 FROM thunderdome.project_sprint sp
				WHERE sp.id = i.sprint_id AND sp.completed_at IS NULL)`,
			// work picked for a cooldown that isn't over is planned too
			`NOT EXISTS (SELECT 1 FROM thunderdome.project_sprint sp
				WHERE sp.id = i.cooldown_sprint_id AND `+cooldownNotOver+`)`)
	}
	add(`EXISTS (SELECT 1 FROM thunderdome.project_item_assignee a WHERE a.item_id = i.id AND a.user_id = ?)`,
		filter.AssigneeID)
	add("EXISTS (SELECT 1 FROM unnest(i.labels) AS label WHERE lower(label) = lower(?))", filter.Label)
	// strpos has no wildcards for the search to trip over
	if terms := thunderdome.SearchTerms(filter.Search); len(terms) > 0 {
		args = append(args, terms)
		conditions = append(conditions, searchCondition(len(args)))
	}

	return conditions, args
}

// ListItems gets a page of a project's items in rank order unless the filter asks otherwise, without their
// descriptions, along with the total count
func (s *Service) ListItems(ctx context.Context, projectID string, filter thunderdome.ItemFilter, limit int,
	offset int,
) ([]*thunderdome.Item, int, error) {
	conditions, args := itemConditions(projectID, filter)
	var query *compiledQuery
	if filter.Query != "" {
		var err error
		query, args, err = s.compileItemQuery(ctx, projectID, filter, args)
		if err != nil {
			return nil, 0, err
		}
		if query.archived {
			// the query says which of the archived and active items it wants, conditions[1] being that default
			conditions[1] = "TRUE"
		}
		if query.condition != "" {
			conditions = append(conditions, query.condition)
		}
	}
	var fields map[string]*thunderdome.CustomField
	if customfieldsql.Needed(filter) {
		// only the fields a project has, which is none once its subscription has ended
		projectFields, err := s.projectCustomFields(ctx, s.DB, projectID)
		if err != nil {
			return nil, 0, err
		}
		fields = customfieldsql.ByRef(projectFields)
		extra, withFields, err := customfieldsql.Conditions(fields, filter.CustomFields, args)
		if err != nil {
			return nil, 0, err
		}
		conditions = append(conditions, extra...)
		args = withFields
	}
	where := " WHERE " + strings.Join(conditions, " AND ")

	items := make([]*thunderdome.Item, 0)
	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item i`+where, args...,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count items error: %w", err)
	}

	var queryTerms []queryOrderTerm
	if query != nil {
		queryTerms = query.order
	}
	order, listArgs, err := itemOrder(filter, fields, args, queryTerms)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.DB.QueryContext(ctx,
		fmt.Sprintf(`SELECT %s %s %s ORDER BY %s LIMIT $%d OFFSET $%d`,
			itemColumns, itemTables, where, order, len(listArgs)+1, len(listArgs)+2),
		append(listArgs, limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list items error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		item := &thunderdome.Item{}
		if err := scanItem(rows, item); err != nil {
			return nil, 0, fmt.Errorf("scan item error: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list items error: %w", err)
	}

	if err := s.addAssignees(ctx, items); err != nil {
		return nil, 0, err
	}
	if err := addPitches(ctx, s.DB, items, false); err != nil {
		return nil, 0, err
	}

	return items, count, nil
}

// GetItem gets one of a project's items
func (s *Service) GetItem(ctx context.Context, projectID string, itemID string) (*thunderdome.Item, error) {
	item := &thunderdome.Item{}
	err := scanItem(s.DB.QueryRowContext(ctx,
		`SELECT `+itemColumns+`, COALESCE(i.description, '') `+itemTables+` WHERE i.project_id = $1 AND i.id = $2`,
		projectID, itemID,
	), item, &item.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item error: %w", err)
	}

	if err := s.addAssignees(ctx, []*thunderdome.Item{item}); err != nil {
		return nil, err
	}
	if err := s.addItemSkills(ctx, item); err != nil {
		return nil, err
	}
	if err := addPitches(ctx, s.DB, []*thunderdome.Item{item}, true); err != nil {
		return nil, err
	}

	return item, nil
}

// assignableUsers gets those with access to the project, limited to the IDs when given
func assignableUsers(ctx context.Context, q querier, projectID string, ids []string) ([]*thunderdome.ItemAssignee, error) {
	users := make([]*thunderdome.ItemAssignee, 0)

	args := []any{projectID}
	limit := ""
	if ids != nil {
		args = append(args, ids)
		limit = " AND u.id = ANY($2::text[]::uuid[])"
	}

	// narrow to the users near the project before applying the access rules to each
	rows, err := q.QueryContext(ctx,
		`SELECT `+assigneeColumns+assignableFrom+limit+`
		ORDER BY u.name, u.id`,
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf("list assignable users error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		u := &thunderdome.ItemAssignee{}
		if err := scanAssignee(rows, u); err != nil {
			return nil, fmt.Errorf("scan assignable user error: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list assignable users error: %w", err)
	}

	return users, nil
}

// GetItemAssignableUsers gets the people the project's items can be assigned to: everyone with access to it
func (s *Service) GetItemAssignableUsers(ctx context.Context, projectID string) ([]*thunderdome.ItemAssignee, error) {
	return assignableUsers(ctx, s.DB, projectID, nil)
}

// changeItems runs a change to a project's items in a transaction. Locking the project keeps numbers, ranks and the
// hierarchy consistent while it runs.
func (s *Service) changeItems(ctx context.Context, projectID string, change func(tx *sql.Tx) error) error {
	return s.changeProjects(ctx, []string{projectID}, change)
}

// changeProjects is changeItems for a change reaching more than one project, none of which may be archived. They are
// locked in the same order every time, so that two changes can't wait on each other.
func (s *Service) changeProjects(ctx context.Context, projectIDs []string, change func(tx *sql.Tx) error) error {
	slices.Sort(projectIDs)

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin item change error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, projectID := range slices.Compact(projectIDs) {
		var id string
		var archived bool
		err = tx.QueryRowContext(ctx,
			`SELECT id, archived_at IS NOT NULL FROM thunderdome.project WHERE id = $1 FOR NO KEY UPDATE`, projectID,
		).Scan(&id, &archived)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrProjectNotFound
		}
		if err != nil {
			return fmt.Errorf("lock project error: %w", err)
		}
		// an archived project is read only
		if archived {
			return thunderdome.ErrProjectArchived
		}
	}

	if err := change(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit item change error: %w", err)
	}

	return nil
}

// current holds what a stored item already uses, which it may keep even when no longer offered
type current struct {
	typeID, statusID, priorityID string
}

// checked is what the validation of an item's input resolves
type checked struct {
	statusID string
	level    int
}

func findEntry(entries []*thunderdome.ItemLookup, id string) *thunderdome.ItemLookup {
	index := slices.IndexFunc(entries, func(e *thunderdome.ItemLookup) bool { return e.ID == id })
	if index < 0 {
		return nil
	}

	return entries[index]
}

// checkLookups confirms the project offers the type, status and priority, choosing a status when none is named
func (s *Service) checkLookups(ctx context.Context, tx *sql.Tx, projectID string, input thunderdome.ItemInput,
	stored current,
) (checked, error) {
	var result checked

	// holds back deleting the entries until the item is saved
	for table, id := range map[string]string{
		"item_type": input.TypeID, "item_status": input.StatusID, "item_priority": input.PriorityID,
	} {
		if id == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`SELECT 1 FROM thunderdome.`+table+` WHERE id = $1 FOR KEY SHARE`, id,
		); err != nil {
			return result, fmt.Errorf("lock %s error: %w", table, err)
		}
	}

	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return result, err
	}
	offered := func(entries []*thunderdome.ItemLookup, id string, kept string) *thunderdome.ItemLookup {
		entry := findEntry(entries, id)
		if entry == nil || (entry.Hidden && id != kept) {
			return nil
		}

		return entry
	}

	itemType := offered(lookups.Types, input.TypeID, stored.typeID)
	if itemType == nil {
		return result, thunderdome.ErrItemTypeUnavailable
	}
	result.level = itemType.HierarchyLevel

	result.statusID = input.StatusID
	if result.statusID == "" {
		result.statusID = stored.statusID
	}
	if result.statusID == "" {
		// a requirement starts as a draft, and an incident as being investigated
		first := func(e *thunderdome.ItemLookup) bool { return !e.Hidden }
		if start := startStatus(itemType); start != "" {
			first = func(e *thunderdome.ItemLookup) bool {
				return !e.Hidden && e.IsGlobal && e.Key == start
			}
		}
		index := slices.IndexFunc(lookups.Statuses, first)
		if index < 0 {
			index = slices.IndexFunc(lookups.Statuses, func(e *thunderdome.ItemLookup) bool { return !e.Hidden })
		}
		if index < 0 {
			return result, thunderdome.ErrItemStatusUnavailable
		}
		result.statusID = lookups.Statuses[index].ID
	} else if offered(lookups.Statuses, result.statusID, stored.statusID) == nil {
		return result, thunderdome.ErrItemStatusUnavailable
	}

	if input.PriorityID != "" && offered(lookups.Priorities, input.PriorityID, stored.priorityID) == nil {
		return result, thunderdome.ErrItemPriorityUnavailable
	}

	return result, nil
}

// checkParent confirms the parent is another item of the project one level above, and not archived
func checkParent(ctx context.Context, tx *sql.Tx, projectID string, itemID string, parentID string, level int) error {
	if parentID == "" {
		return nil
	}
	if parentID == itemID {
		return thunderdome.ErrItemParentInvalid
	}

	var parentLevel int
	err := tx.QueryRowContext(ctx,
		`SELECT t.hierarchy_level FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.project_id = $1 AND i.id = $2 AND i.archived_at IS NULL`,
		projectID, parentID,
	).Scan(&parentLevel)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemParentInvalid
	}
	if err != nil {
		return fmt.Errorf("get parent item error: %w", err)
	}
	if parentLevel != level-1 {
		return thunderdome.ErrItemParentInvalid
	}

	return nil
}

// setAssignees replaces the item's assignees. Those already assigned may stay after losing access to the project.
func setAssignees(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userIDs []string) error {
	added := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		var assigned bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item_assignee WHERE item_id = $1 AND user_id = $2)`,
			itemID, userID,
		).Scan(&assigned); err != nil {
			return fmt.Errorf("get item assignee error: %w", err)
		}
		if !assigned {
			added = append(added, userID)
		}
	}

	if len(added) > 0 {
		users, err := assignableUsers(ctx, tx, projectID, added)
		if err != nil {
			return err
		}
		if len(users) != len(added) {
			return thunderdome.ErrItemAssigneeInvalid
		}
	}

	keep := userIDs
	if keep == nil {
		keep = []string{}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_item_assignee WHERE item_id = $1 AND NOT user_id = ANY($2::text[]::uuid[])`,
		itemID, keep,
	); err != nil {
		return fmt.Errorf("remove item assignees error: %w", err)
	}
	for _, userID := range added {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_assignee (item_id, user_id) VALUES ($1, $2)`, itemID, userID,
		); err != nil {
			return fmt.Errorf("add item assignee error: %w", err)
		}
	}

	return nil
}

func (s *Service) sanitize(description string) string {
	return s.HTMLSanitizerPolicy.Sanitize(description)
}

// newItemRelease is the release a new item starts in: the one asked for, otherwise its parent's if that is upcoming
func newItemRelease(ctx context.Context, tx *sql.Tx, projectID string, input thunderdome.ItemInput) (string, error) {
	if input.ReleaseID != nil {
		if *input.ReleaseID == "" {
			return "", nil
		}

		return *input.ReleaseID, checkRelease(ctx, tx, projectID, *input.ReleaseID)
	}
	if input.ParentID == "" {
		return "", nil
	}

	var releaseID string
	err := tx.QueryRowContext(ctx,
		`SELECT r.id FROM thunderdome.project_item parent
		JOIN thunderdome.project_release r ON r.id = parent.release_id AND r.released_at IS NULL
		WHERE parent.id = $1`,
		input.ParentID,
	).Scan(&releaseID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("get parent item release error: %w", err)
	}

	return releaseID, nil
}

// newItemSprint is the sprint a new item starts in: the one asked for, otherwise its parent's unless completed
func newItemSprint(ctx context.Context, tx *sql.Tx, projectID string, input thunderdome.ItemInput) (string, error) {
	if input.SprintID != nil {
		if *input.SprintID == "" {
			return "", nil
		}

		return *input.SprintID, checkSprint(ctx, tx, projectID, *input.SprintID)
	}
	if input.ParentID == "" {
		return "", nil
	}

	var sprintID string
	err := tx.QueryRowContext(ctx,
		`SELECT sp.id FROM thunderdome.project_item parent
		JOIN thunderdome.project_sprint sp ON sp.id = parent.sprint_id AND sp.completed_at IS NULL
		WHERE parent.id = $1`,
		input.ParentID,
	).Scan(&sprintID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("get parent item sprint error: %w", err)
	}

	return sprintID, nil
}

// CreateItem adds an item to the end of a project, numbering it, and with the sub-items of the template it is made
// from. The input must be normalized.
func (s *Service) CreateItem(ctx context.Context, projectID string, userID string,
	input thunderdome.ItemInput,
) (*thunderdome.Item, error) {
	var itemID string

	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		with, err := s.withTemplateCustomFields(ctx, tx, projectID, input)
		if err != nil {
			return err
		}
		itemID, err = s.createItem(ctx, tx, projectID, userID, with)
		if err != nil {
			return err
		}
		// work that just comes in takes the first status, and is not turned away for that being full
		if input.StatusID != "" {
			if err := s.checkBoardLimits(ctx, tx, projectID, itemID, ""); err != nil {
				return err
			}
		}

		if err := createTemplateChecklist(ctx, tx, projectID, itemID, input.TemplateID); err != nil {
			return err
		}
		if err := createTemplateAcceptance(ctx, tx, projectID, itemID, input.TemplateID); err != nil {
			return err
		}

		return s.createTemplateSubItems(ctx, tx, projectID, userID, itemID, input.TemplateID)
	})
	if err != nil {
		return nil, err
	}

	return s.GetItem(ctx, projectID, itemID)
}

// createItem adds an item in a transaction that holds the project's lock, and gives its ID
func (s *Service) createItem(ctx context.Context, tx *sql.Tx, projectID string, userID string,
	input thunderdome.ItemInput,
) (string, error) {
	var itemID string

	values, err := s.checkLookups(ctx, tx, projectID, input, current{})
	if err != nil {
		return "", err
	}
	if err := s.checkWorkflow(ctx, tx, projectID, "", "", values.statusID, input); err != nil {
		return "", err
	}
	if err := checkParent(ctx, tx, projectID, "", input.ParentID, values.level); err != nil {
		return "", err
	}

	// whoever creates the item is the one choosing
	input.ActorID = userID
	reporterID := input.ReporterID
	if reporterID == "" {
		reporterID = userID
	}
	if err := checkReporter(ctx, tx, projectID, reporterID, input); err != nil {
		return "", err
	}

	// a project can have new work go to someone when nobody is named
	if len(input.AssigneeIDs) == 0 && !input.SkipDefaultAssignee {
		assignee, err := defaultAssignee(ctx, tx, projectID)
		if err != nil {
			return "", err
		}
		if assignee != "" {
			input.AssigneeIDs = []string{assignee}
		}
	}
	labels, err := managedLabels(ctx, tx, projectID, input.Labels)
	if err != nil {
		return "", err
	}

	releaseID, err := newItemRelease(ctx, tx, projectID, input)
	if err != nil {
		return "", err
	}

	var cooldownID string
	if input.CooldownSprintID != nil {
		cooldownID = *input.CooldownSprintID
	}
	if cooldownID != "" {
		if input.SprintID != nil && *input.SprintID != "" {
			return "", thunderdome.ErrCooldownInvalid
		}
		// naming a cooldown keeps a sub-item out of its parent's sprint
		input.SprintID = new(string)
		if err := checkCooldown(ctx, tx, projectID, cooldownID, ""); err != nil {
			return "", err
		}
	}
	sprintID, err := newItemSprint(ctx, tx, projectID, input)
	if err != nil {
		return "", err
	}

	var key string
	var number int
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.project SET last_item_number = last_item_number + 1 WHERE id = $1
		RETURNING project_key, last_item_number`,
		projectID,
	).Scan(&key, &number); err != nil {
		return "", fmt.Errorf("number item error: %w", err)
	}

	newKey, err := itemKey(ctx, tx, input.TypeID, key, number)
	if err != nil {
		return "", err
	}

	var last string
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(rank), '') FROM thunderdome.project_item WHERE project_id = $1`, projectID,
	).Scan(&last); err != nil {
		return "", fmt.Errorf("get last item rank error: %w", err)
	}
	rank, err := fracdex.KeyBetween(last, "")
	if err != nil {
		return "", fmt.Errorf("rank item error: %w", err)
	}

	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_item (project_id, parent_id, item_key, title, description, type_id,
			status_id, priority_id, story_points, rank, start_date, end_date, created_by, external_reference_id,
			external_reference_link, reporter_id, labels, release_id, sprint_id, original_estimate_hours, tech_debt,
			tech_debt_at, debt_impact, debt_effort, cooldown_sprint_id)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, $9, $10,
			NULLIF($11, '')::date, NULLIF($12, '')::date, $13, $14, $15, $16, $17::text[], NULLIF($18, '')::uuid, NULLIF($19, '')::uuid, $20, $21,
			CASE WHEN $21 THEN NOW() END, $22, $23, NULLIF($24, '')::uuid)
		RETURNING id`,
		projectID, input.ParentID, newKey, input.Title, s.sanitize(input.Description),
		input.TypeID, values.statusID, input.PriorityID, input.StoryPoints, rank, input.StartDate, input.EndDate,
		userID, input.ExternalReferenceID, input.ExternalReferenceLink, reporterID, labels, releaseID,
		sprintID, input.OriginalEstimateHours, input.TechDebt, input.DebtImpact, input.DebtEffort, cooldownID,
	).Scan(&itemID); err != nil {
		return "", fmt.Errorf("create item error: %w", err)
	}

	if err := setAssignees(ctx, tx, projectID, itemID, input.AssigneeIDs); err != nil {
		return "", err
	}
	if err := setItemSkills(ctx, tx, projectID, itemID, input.SkillIDs); err != nil {
		return "", err
	}

	// part of creating the item, so not a change for its history
	customFields, err := s.normalizeCustomFields(ctx, tx, projectID, input.TypeID, input.CustomFields)
	if err != nil {
		return "", err
	}
	if len(customFields) > 0 {
		if _, _, err := storeCustomFields(ctx, tx, itemID, customFields); err != nil {
			return "", err
		}
	}

	if err := watch(ctx, tx, itemID, []string{userID}, false); err != nil {
		return "", err
	}
	if err := tellOfSave(ctx, tx, itemID, userID, nil, ""); err != nil {
		return "", err
	}

	if err := addDefinitionEntries(ctx, tx, projectID, itemID, input.TypeID); err != nil {
		return "", err
	}

	return itemID, recordCreated(ctx, tx, itemID, userID)
}

// UpdateItem replaces the values of an item. The input must be normalized.
func (s *Service) UpdateItem(ctx context.Context, projectID string, itemID string,
	input thunderdome.ItemInput,
) (*thunderdome.Item, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		return s.updateItem(ctx, tx, projectID, itemID, input, s.sanitize(input.Description))
	})
	if err != nil {
		return nil, err
	}
	s.pruneAfterChange(ctx, projectID)

	return s.GetItem(ctx, projectID, itemID)
}

// PatchItem changes some of an item's fields, leaving the rest as they are stored, so that saving one doesn't undo
// what someone else changed
func (s *Service) PatchItem(ctx context.Context, projectID string, itemID string, patch thunderdome.ItemPatch,
) (*thunderdome.Item, error) {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		// changes to items hold the project's lock, so nothing moves between reading and saving
		input, err := storedInput(ctx, tx, projectID, itemID)
		if err != nil {
			return err
		}
		stored := input.Description
		patch.Apply(&input)
		if err := input.Normalize(); err != nil {
			return err
		}
		// only a new description is cleaned, so that one nobody touched stays exactly as it was
		description := stored
		if patch.Description != nil {
			description = s.sanitize(input.Description)
		}

		return s.updateItem(ctx, tx, projectID, itemID, input, description)
	})
	if err != nil {
		return nil, err
	}
	s.pruneAfterChange(ctx, projectID)

	return s.GetItem(ctx, projectID, itemID)
}

// storedInput is an item's current values as the input that would save it unchanged, keeping its reporter, release
// and sprint
func storedInput(ctx context.Context, tx *sql.Tx, projectID string, itemID string) (thunderdome.ItemInput, error) {
	var input thunderdome.ItemInput
	var labels, assignees string
	err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(i.parent_id::text, ''), i.title, COALESCE(i.description, ''), i.type_id, i.status_id,
			COALESCE(i.priority_id::text, ''), COALESCE(i.story_points, ''), i.original_estimate_hours,
			i.tech_debt, i.debt_impact, i.debt_effort,
			COALESCE(to_char(i.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(i.end_date, 'YYYY-MM-DD'), ''),
			COALESCE(i.external_reference_id, ''), COALESCE(i.external_reference_link, ''), array_to_json(i.labels),
			COALESCE((SELECT json_agg(a.user_id) FROM thunderdome.project_item_assignee a WHERE a.item_id = i.id),
				'[]')
		FROM thunderdome.project_item i WHERE i.project_id = $1 AND i.id = $2`,
		projectID, itemID,
	).Scan(&input.ParentID, &input.Title, &input.Description, &input.TypeID, &input.StatusID, &input.PriorityID,
		&input.StoryPoints, &input.OriginalEstimateHours, &input.TechDebt, &input.DebtImpact, &input.DebtEffort, &input.StartDate, &input.EndDate, &input.ExternalReferenceID,
		&input.ExternalReferenceLink, &labels, &assignees)
	if errors.Is(err, sql.ErrNoRows) {
		return input, thunderdome.ErrItemNotFound
	}
	if err != nil {
		return input, fmt.Errorf("get item to patch error: %w", err)
	}
	if err := errors.Join(
		json.Unmarshal([]byte(labels), &input.Labels), json.Unmarshal([]byte(assignees), &input.AssigneeIDs),
	); err != nil {
		return input, fmt.Errorf("read item to patch error: %w", err)
	}

	return input, nil
}

// updateItem saves an active item's values within a change to its project
func (s *Service) updateItem(ctx context.Context, tx *sql.Tx, projectID string, itemID string, input thunderdome.ItemInput,
	description string,
) error {
	// values for custom fields are set apart from the item, and only count for a new one
	input.CustomFields = nil
	var stored current
	var storedReporter, storedDescription, storedRelease, storedSprint, storedCooldown string
	err := tx.QueryRowContext(ctx,
		`SELECT type_id, status_id, COALESCE(priority_id::text, ''), COALESCE(reporter_id::text, ''),
				COALESCE(description, ''), COALESCE(release_id::text, ''),
				COALESCE(sprint_id::text, ''), COALESCE(cooldown_sprint_id::text, '')
			FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`,
		projectID, itemID,
	).Scan(&stored.typeID, &stored.statusID, &stored.priorityID, &storedReporter, &storedDescription,
		&storedRelease, &storedSprint, &storedCooldown)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemNotFound
	}
	if err != nil {
		return fmt.Errorf("get item to update error: %w", err)
	}

	values, err := s.checkLookups(ctx, tx, projectID, input, stored)
	if err != nil {
		return err
	}
	if err := s.checkWorkflow(ctx, tx, projectID, itemID, stored.statusID, values.statusID, input); err != nil {
		return err
	}
	if err := checkParent(ctx, tx, projectID, itemID, input.ParentID, values.level); err != nil {
		return err
	}

	var misplaced bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item i
				JOIN thunderdome.item_type t ON t.id = i.type_id
				WHERE i.parent_id = $1 AND t.hierarchy_level <> $2)`,
		itemID, values.level+1,
	).Scan(&misplaced); err != nil {
		return fmt.Errorf("check item children error: %w", err)
	}
	if misplaced {
		return thunderdome.ErrItemChildrenInvalid
	}

	// the reporter already named stays, whoever is saving
	reporterID := input.ReporterID
	if reporterID == "" {
		reporterID = storedReporter
	} else if reporterID != storedReporter {
		if err := checkReporter(ctx, tx, projectID, reporterID, input); err != nil {
			return err
		}
	}
	labels, err := managedLabels(ctx, tx, projectID, input.Labels)
	if err != nil {
		return err
	}

	// a release the item is already in may stay, released or not
	releaseID := storedRelease
	if input.ReleaseID != nil && *input.ReleaseID != storedRelease {
		releaseID = *input.ReleaseID
		if !input.ActorIsProjectAdmin {
			if err := checkLeavingReleased(ctx, tx, []string{itemID}, releaseID); err != nil {
				return err
			}
		}
		if releaseID != "" {
			if err := checkRelease(ctx, tx, projectID, releaseID); err != nil {
				return err
			}
		}
	}

	sprintID := storedSprint
	if input.SprintID != nil && *input.SprintID != storedSprint {
		sprintID = *input.SprintID
		if sprintID != "" {
			if err := checkSprint(ctx, tx, projectID, sprintID); err != nil {
				return err
			}
			if err := checkDefinitionReady(ctx, tx, projectID, itemID); err != nil {
				return err
			}
		}
	}

	cooldownID := storedCooldown
	if input.CooldownSprintID != nil {
		cooldownID = *input.CooldownSprintID
	}
	switch {
	case cooldownID != "" && cooldownID != storedCooldown:
		if input.SprintID != nil && *input.SprintID != "" && *input.SprintID != storedSprint {
			return thunderdome.ErrCooldownInvalid
		}
		sprintID = ""
		if err := checkCooldown(ctx, tx, projectID, cooldownID, itemID); err != nil {
			return err
		}
		if err := checkDefinitionReady(ctx, tx, projectID, itemID); err != nil {
			return err
		}
	case sprintID != "":
		cooldownID = ""
	}

	before, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}
	content, err := readItemContent(ctx, tx, itemID)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET parent_id = NULLIF($3, '')::uuid, title = $4, description = $5,
				type_id = $6, status_id = $7, priority_id = NULLIF($8, '')::uuid, story_points = $9,
				start_date = NULLIF($10, '')::date, end_date = NULLIF($11, '')::date, external_reference_id = $12,
				external_reference_link = $13, reporter_id = NULLIF($14, '')::uuid, labels = $15::text[],
				release_id = NULLIF($16, '')::uuid, sprint_id = NULLIF($17, '')::uuid,
				cooldown_sprint_id = NULLIF($22, '')::uuid, original_estimate_hours = $18, tech_debt_at = CASE WHEN NOT $19 THEN NULL WHEN tech_debt THEN tech_debt_at
					ELSE NOW() END, tech_debt = $19, debt_impact = $20, debt_effort = $21, updated_at = NOW()
			WHERE project_id = $1 AND id = $2`,
		projectID, itemID, input.ParentID, input.Title, description, input.TypeID,
		values.statusID, input.PriorityID, input.StoryPoints, input.StartDate, input.EndDate,
		input.ExternalReferenceID, input.ExternalReferenceLink, reporterID, labels, releaseID,
		sprintID, input.OriginalEstimateHours, input.TechDebt, input.DebtImpact, input.DebtEffort,
		cooldownID,
	); err != nil {
		return fmt.Errorf("update item error: %w", err)
	}
	if err := keepPitchRules(ctx, tx, projectID, itemID, storedDescription); err != nil {
		return err
	}
	if err := followPitch(ctx, tx, input.ActorID, itemID, storedSprint, sprintID, true); err != nil {
		return err
	}

	if err := setAssignees(ctx, tx, projectID, itemID, input.AssigneeIDs); err != nil {
		return err
	}
	if err := setItemSkills(ctx, tx, projectID, itemID, input.SkillIDs); err != nil {
		return err
	}
	if err := refreshApprovalAfterSave(ctx, tx, projectID, itemID, content); err != nil {
		return err
	}

	if err := tellOfSave(ctx, tx, itemID, input.ActorID, before, storedDescription); err != nil {
		return err
	}

	if err := recordChanges(ctx, tx, itemID, input.ActorID, before); err != nil {
		return err
	}
	if values.statusID != stored.statusID || input.TypeID != stored.typeID {
		if err := syncIncidentResolution(ctx, tx, itemID); err != nil {
			return err
		}
	}
	if values.statusID == stored.statusID {
		return nil
	}
	if err := s.checkBoardLimits(ctx, tx, projectID, itemID, stored.statusID); err != nil {
		return err
	}

	return s.closeParentIfDone(ctx, tx, projectID, itemID)
}

// DeleteItem removes an item, its children stay without a parent. Only project admins and the creator may.
func (s *Service) DeleteItem(ctx context.Context, projectID string, itemID string, userID string, isAdmin bool) error {
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var createdBy sql.NullString
		err := tx.QueryRowContext(ctx,
			`SELECT created_by FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`, projectID, itemID,
		).Scan(&createdBy)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrItemNotFound
		}
		if err != nil {
			return fmt.Errorf("get item to delete error: %w", err)
		}
		if !isAdmin && createdBy.String != userID {
			return thunderdome.ErrItemDeleteForbidden
		}

		children, err := childStates(ctx, tx, itemID)
		if err != nil {
			return err
		}
		if err := dropRelations(ctx, tx, projectID, itemID, userID); err != nil {
			return err
		}
		// told of before the item is gone, what is queued doesn't depend on it
		if err := queueItemWebhook(ctx, tx, itemID, userID, exactly(thunderdome.WebhookEventItemDeleted), nil, nil); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`, projectID, itemID,
		); err != nil {
			return fmt.Errorf("delete item error: %w", err)
		}

		for childID, before := range children {
			if err := recordChanges(ctx, tx, childID, userID, before); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}
	s.pruneAfterChange(ctx, projectID)

	return nil
}

// placeItem ranks an item directly after afterID, or directly before beforeID when afterID is empty. When both are
// given they must be in order.
func placeItem(ctx context.Context, tx *sql.Tx, projectID string, itemID string, afterID string, beforeID string) error {
	if afterID == itemID || beforeID == itemID {
		return thunderdome.ErrItemRankInvalid
	}

	rankOf := func(id string, missing error) (string, error) {
		var rank string
		err := tx.QueryRowContext(ctx,
			`SELECT rank FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`, projectID, id,
		).Scan(&rank)
		if errors.Is(err, sql.ErrNoRows) {
			return "", missing
		}
		if err != nil {
			return "", fmt.Errorf("get item rank error: %w", err)
		}

		return rank, nil
	}
	if _, err := rankOf(itemID, thunderdome.ErrItemNotFound); err != nil {
		return err
	}

	var low, high string
	var err error
	if afterID != "" {
		if low, err = rankOf(afterID, thunderdome.ErrItemRankInvalid); err != nil {
			return err
		}
		if beforeID != "" {
			before, err := rankOf(beforeID, thunderdome.ErrItemRankInvalid)
			if err != nil {
				return err
			}
			if before <= low {
				return thunderdome.ErrItemRankInvalid
			}
		}
		err = tx.QueryRowContext(ctx,
			`SELECT COALESCE(MIN(rank), '') FROM thunderdome.project_item
			WHERE project_id = $1 AND rank > $2 AND id <> $3`,
			projectID, low, itemID,
		).Scan(&high)
	} else {
		if high, err = rankOf(beforeID, thunderdome.ErrItemRankInvalid); err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(rank), '') FROM thunderdome.project_item
			WHERE project_id = $1 AND rank < $2 AND id <> $3`,
			projectID, high, itemID,
		).Scan(&low)
	}
	if err != nil {
		return fmt.Errorf("get neighbor item rank error: %w", err)
	}

	rank, err := fracdex.KeyBetween(low, high)
	if err != nil {
		return fmt.Errorf("rank item error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET rank = $3, updated_at = NOW() WHERE project_id = $1 AND id = $2`,
		projectID, itemID, rank,
	); err != nil {
		return fmt.Errorf("update item rank error: %w", err)
	}

	return nil
}

// RankItem moves an item directly after afterID, or directly before beforeID when afterID is empty
func (s *Service) RankItem(ctx context.Context, projectID string, itemID string, afterID string, beforeID string) error {
	if afterID == "" && beforeID == "" {
		return thunderdome.ErrItemRankInvalid
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		return placeItem(ctx, tx, projectID, itemID, afterID, beforeID)
	})
}

// MoveItem changes an item's status, its place in the order, or both at once. Empty values are left as they are.
func (s *Service) MoveItem(ctx context.Context, projectID string, itemID string, userID string, statusID string,
	afterID string, beforeID string,
) error {
	if statusID == "" && afterID == "" && beforeID == "" {
		return thunderdome.ErrItemRankInvalid
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if statusID != "" {
			if err := s.setStatus(ctx, tx, projectID, itemID, userID, statusID, true); err != nil {
				return err
			}
		}
		if afterID == "" && beforeID == "" {
			return nil
		}

		return placeItem(ctx, tx, projectID, itemID, afterID, beforeID)
	})
}

// setStatus gives the item a status the project offers, or the one it already has. Only someone moving it is held to
// the limits of the boards, what the project does on its own isn't stopped by a full column.
func (s *Service) setStatus(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string,
	statusID string, keepLimits bool,
) error {
	var current string
	err := tx.QueryRowContext(ctx,
		`SELECT status_id FROM thunderdome.project_item WHERE project_id = $1 AND id = $2`, projectID, itemID,
	).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemNotFound
	}
	if err != nil {
		return fmt.Errorf("get item to move error: %w", err)
	}
	if current == statusID {
		return nil
	}

	// holds back deleting the status until the item is saved
	if _, err := tx.ExecContext(ctx,
		`SELECT 1 FROM thunderdome.item_status WHERE id = $1 FOR KEY SHARE`, statusID,
	); err != nil {
		return fmt.Errorf("lock item status error: %w", err)
	}
	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return err
	}
	if status := findEntry(lookups.Statuses, statusID); status == nil || status.Hidden {
		return thunderdome.ErrItemStatusUnavailable
	}

	input, err := storedInput(ctx, tx, projectID, itemID)
	if err != nil {
		return err
	}
	if err := s.checkWorkflow(ctx, tx, projectID, itemID, current, statusID, input); err != nil {
		return err
	}

	if err := writeStatus(ctx, tx, projectID, itemID, userID, statusID); err != nil {
		return err
	}
	if keepLimits {
		if err := s.checkBoardLimits(ctx, tx, projectID, itemID, current); err != nil {
			return err
		}
	}

	return s.closeParentIfDone(ctx, tx, projectID, itemID)
}

// writeStatus saves an item's new status, telling those who follow it and recording it in its history. Whether the
// item may have the status is the caller's to check.
func writeStatus(ctx context.Context, tx *sql.Tx, projectID string, itemID string, userID string, statusID string) error {
	before, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET status_id = $3, updated_at = NOW() WHERE project_id = $1 AND id = $2`,
		projectID, itemID, statusID,
	); err != nil {
		return fmt.Errorf("update item status error: %w", err)
	}
	after, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}
	if err := tellStatus(ctx, tx, itemID, userID, before, after); err != nil {
		return err
	}

	if err := recordChanges(ctx, tx, itemID, userID, before); err != nil {
		return err
	}

	return syncIncidentResolution(ctx, tx, itemID)
}

// assignableFrom is what the people who can be assigned to a project are selected from, as `u`. The project is $1.
var assignableFrom = `
		FROM thunderdome.project
		LEFT JOIN thunderdome.team owner ON owner.id = project.team_id
		LEFT JOIN thunderdome.organization_department od
			ON od.id = COALESCE(project.department_id, owner.department_id)
		JOIN thunderdome.users u ON u.id IN (
			SELECT pu.user_id FROM thunderdome.active_project_user pu WHERE pu.project_id = project.id
			UNION SELECT tu.user_id FROM thunderdome.active_team_user tu WHERE tu.team_id = project.team_id
			UNION SELECT tu.user_id FROM thunderdome.project_team pt
				JOIN thunderdome.active_team_user tu ON tu.team_id = pt.team_id WHERE pt.project_id = project.id
			UNION SELECT du.user_id FROM thunderdome.active_department_user du WHERE du.department_id = od.id
			UNION SELECT ou.user_id FROM thunderdome.active_organization_user ou
				WHERE ou.organization_id = COALESCE(project.organization_id, owner.organization_id, od.organization_id)
		)
		WHERE project.id = $1 AND ` + project.VisibleTo("u.id")

// AssignableUsersByEmail finds the people with access to the project who have verified one of the emails, so that
// someone else's issues can be matched to them. It returns the user ID of each email, in lower case.
func (s *Service) AssignableUsersByEmail(ctx context.Context, projectID string, emails []string) (map[string]string, error) {
	found := make(map[string]string)
	if len(emails) == 0 {
		return found, nil
	}
	lower := make([]string, 0, len(emails))
	for _, email := range emails {
		lower = append(lower, strings.ToLower(email))
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, LOWER(u.email) `+assignableFrom+` AND u.verified AND LOWER(u.email) = ANY($2::text[])`,
		projectID, lower)
	if err != nil {
		return nil, fmt.Errorf("match users by email error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, email string
		if err := rows.Scan(&id, &email); err != nil {
			return nil, fmt.Errorf("match users by email error: %w", err)
		}
		found[email] = id
	}

	return found, rows.Err()
}
