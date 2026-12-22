package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemquery"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sqlWord is lookupWord for a column
func sqlWord(column string) string {
	return "replace(replace(lower(" + column + "), ' ', '_'), '-', '_')"
}

// personCond matches the people in a table of items and users, a row of alias, whose condition is added before the
// person is matched: those that are the values by name, or by me()
func (c *queryCompiler) personCond(cond itemquery.Cond, table string, alias string, extra string) (string, error) {
	if isEmptiness(cond.Op) {
		where := ""
		if extra != "" {
			where = " AND " + strings.TrimSuffix(extra, " AND ")
		}

		return withNegation(cond, "NOT EXISTS (SELECT 1 FROM thunderdome."+table+" "+alias+" WHERE "+alias+".item_id = i.id"+
			where+")"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var ids, names []string
	for _, value := range cond.Values {
		if value.Kind == itemquery.KindFunc {
			found, err := c.userIDs([]itemquery.Value{value})
			if err != nil {
				return "", err
			}
			ids = append(ids, found...)
			continue
		}
		name, err := plain(value)
		if err != nil {
			return "", err
		}
		names = append(names, strings.ToLower(name))
	}
	condition := alias + ".user_id = ANY(" + c.param(ids) + "::uuid[]) OR lower(u.name) = ANY(" + c.param(names) + "::text[])"

	return withNegation(cond, "EXISTS (SELECT 1 FROM thunderdome."+table+" "+alias+
		" JOIN thunderdome.users u ON u.id = "+alias+".user_id WHERE "+alias+".item_id = i.id AND "+extra+"("+condition+"))"), nil
}

// crossCond compiles the comparisons that depend on the project, and says whether it was one of them
func (c *queryCompiler) crossCond(cond itemquery.Cond) (string, bool, error) {
	field := strings.ToLower(cond.Field)
	switch field {
	case "type":
		sql, err := c.crossLookup(cond, "item_type", "type_key", "i.type_id")
		return sql, true, err
	case "status":
		sql, err := c.crossLookup(cond, "item_status", "status_key", "i.status_id")
		return sql, true, err
	case "priority":
		sql, err := c.crossLookup(cond, "item_priority", "priority_key", "i.priority_id")
		return sql, true, err
	case "assignee":
		sql, err := c.personCond(cond, "project_item_assignee", "a", "")
		return sql, true, err
	case "reporter":
		if isEmptiness(cond.Op) {
			return withNegation(cond, "i.reporter_id IS NULL"), true, nil
		}
		if !isSet(cond.Op) {
			return "", true, unsupported(cond)
		}
		ids, names, err := c.peopleValues(cond.Values)
		if err != nil {
			return "", true, err
		}

		return withNegation(cond, "(i.reporter_id = ANY("+c.param(ids)+"::uuid[]) OR EXISTS (SELECT 1 FROM thunderdome.users u"+
			" WHERE u.id = i.reporter_id AND lower(u.name) = ANY("+c.param(names)+"::text[])))"), true, nil
	case "project":
		if !isSet(cond.Op) {
			return "", true, unsupported(cond)
		}
		words, err := c.words(cond.Values)
		if err != nil {
			return "", true, err
		}
		param := c.param(words)

		return withNegation(cond, "(lower(project.project_key) = ANY("+param+"::text[]) OR lower(project.name) = ANY("+
			param+"::text[]))"), true, nil
	case "sprint":
		sql, err := c.crossNamed(cond, "project_sprint", "i.sprint_id", "activesprint",
			"x.started_at IS NOT NULL AND x.completed_at IS NULL")
		return sql, true, err
	case "cooldown":
		sql, err := c.crossNamed(cond, "project_sprint", "i.cooldown_sprint_id", "activecooldown",
			"x.end_date < CURRENT_DATE AND x.end_date + 7 * COALESCE((SELECT setting.cooldown_weeks FROM thunderdome.project_setting setting WHERE setting.project_id = x.project_id), 2) >= CURRENT_DATE")
		return sql, true, err
	case "release":
		sql, err := c.crossNamed(cond, "project_release", "i.release_id", "unreleased", "x.released_at IS NULL")
		return sql, true, err
	case "parent":
		if isEmptiness(cond.Op) {
			return withNegation(cond, "i.parent_id IS NULL"), true, nil
		}
		if !isSet(cond.Op) {
			return "", true, unsupported(cond)
		}
		words, err := c.words(cond.Values)
		if err != nil {
			return "", true, err
		}

		return withNegation(cond, "EXISTS (SELECT 1 FROM thunderdome.project_item pa WHERE pa.id = i.parent_id AND lower(pa.item_key) = ANY("+
			c.param(words)+"::text[]))"), true, nil
	}
	if !builtInQueryField(cond.Field) {
		return "", true, queryError(cond.Pos, "Unknown field %q, and custom fields are read in one project at a time", cond.Field)
	}

	return "", false, nil
}

func (c *queryCompiler) words(values []itemquery.Value) ([]string, error) {
	words := make([]string, 0, len(values))
	for _, value := range values {
		word, err := plain(value)
		if err != nil {
			return nil, err
		}
		words = append(words, strings.ToLower(word))
	}

	return words, nil
}

// peopleValues are the values of a person's comparison as IDs, for me(), and lowercase names
func (c *queryCompiler) peopleValues(values []itemquery.Value) ([]string, []string, error) {
	ids, names := []string{}, []string{}
	for _, value := range values {
		if value.Kind == itemquery.KindFunc {
			found, err := c.userIDs([]itemquery.Value{value})
			if err != nil {
				return nil, nil, err
			}
			ids = append(ids, found...)
			continue
		}
		name, err := plain(value)
		if err != nil {
			return nil, nil, err
		}
		names = append(names, strings.ToLower(name))
	}

	return ids, names, nil
}

// crossLookup matches a type, status or priority by its name or key, which projects spell their own way
func (c *queryCompiler) crossLookup(cond itemquery.Cond, table string, key string, column string) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, column+" IS NULL"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var words []string
	for _, value := range cond.Values {
		word, err := plain(value)
		if err != nil {
			return "", err
		}
		words = append(words, lookupWord(word))
	}
	param := c.param(words)

	return withNegation(cond, "EXISTS (SELECT 1 FROM thunderdome."+table+" x WHERE x.id = "+column+" AND ("+
		sqlWord("x.name")+" = ANY("+param+"::text[]) OR "+sqlWord("x."+key)+" = ANY("+param+"::text[])))"), nil
}

// crossNamed matches the sprints or releases of the projects by name, or by the function that stands for some of them
func (c *queryCompiler) crossNamed(cond itemquery.Cond, table string, column string, funcName string,
	funcCondition string,
) (string, error) {
	if isEmptiness(cond.Op) {
		return withNegation(cond, column+" IS NULL"), nil
	}
	if !isSet(cond.Op) {
		return "", unsupported(cond)
	}
	var names, parts []string
	for _, value := range cond.Values {
		if value.Kind == itemquery.KindFunc {
			if strings.ToLower(value.Text) != funcName {
				return "", queryError(value.Pos, "%s() can't be used here", value.Text)
			}
			parts = append(parts, funcCondition)
			continue
		}
		name, err := plain(value)
		if err != nil {
			return "", err
		}
		names = append(names, strings.ToLower(name))
	}
	if len(names) > 0 {
		parts = append(parts, "lower(x.name) = ANY("+c.param(names)+"::text[])")
	}

	return withNegation(cond, "EXISTS (SELECT 1 FROM thunderdome."+table+" x WHERE x.id = "+column+" AND ("+
		strings.Join(parts, " OR ")+"))"), nil
}

const crossColumns = `, project.name, project.project_key,
	t.name, t.type_key, t.organization_id IS NULL AND t.team_id IS NULL, COALESCE(t.color::text, ''),
	st.name, st.status_key, st.organization_id IS NULL AND st.team_id IS NULL, COALESCE(st.color::text, ''), st.category,
	st.not_delivered, pr.name, pr.priority_key, pr.organization_id IS NULL AND pr.team_id IS NULL, pr.color::text`

const crossTables = ` JOIN thunderdome.project ON project.id = i.project_id
	JOIN thunderdome.item_type t ON t.id = i.type_id
	JOIN thunderdome.item_status st ON st.id = i.status_id
	LEFT JOIN thunderdome.item_priority pr ON pr.id = i.priority_id`

// QueryItems gets a page of the work items, in every project the viewer can open, that meet a query. The archived
// projects are left out unless asked for, and so are the archived items unless the query speaks of them.
func (s *Service) QueryItems(ctx context.Context, viewer thunderdome.ItemViewer, input thunderdome.CrossItemQuery,
	limit int, offset int,
) ([]*thunderdome.CrossItem, int, error) {
	args := []any{viewerParam(viewer)}
	conditions := []string{project.OpenTo("$1")}
	if !input.IncludeArchivedProjects {
		conditions = append(conditions, project.Active)
	}

	filter := thunderdome.ItemFilter{
		Query: input.Query, QueryUserID: viewer.UserID, QueryTimeZone: input.TimeZone, RecentFirst: true,
		GroupBy: input.GroupBy,
	}
	var queryOrder []queryOrderTerm
	archived := "i.archived_at IS NULL"
	if input.Query != "" {
		compiled, withQuery, err := s.compileItemQueryFor(ctx, "", filter, args, true)
		if err != nil {
			return nil, 0, err
		}
		args, queryOrder = withQuery, compiled.order
		if compiled.archived {
			archived = "TRUE"
		}
		if compiled.condition != "" {
			conditions = append(conditions, compiled.condition)
		}
	}
	conditions = append(conditions, archived)
	where := " WHERE " + strings.Join(conditions, " AND ")

	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+itemTables+crossTables+where, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count query items error: %w", err)
	}
	order, listArgs, err := itemOrder(filter, nil, args, queryOrder)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.DB.QueryContext(ctx,
		fmt.Sprintf(`SELECT %s%s %s%s%s ORDER BY %s LIMIT $%d OFFSET $%d`,
			itemColumns, crossColumns, itemTables, crossTables, where, order, len(listArgs)+1, len(listArgs)+2),
		append(listArgs, limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list query items error: %w", err)
	}
	defer rows.Close()

	items := make([]*thunderdome.CrossItem, 0)
	plainItems := make([]*thunderdome.Item, 0)
	for rows.Next() {
		found := &thunderdome.CrossItem{}
		var priority crossPriority
		if err := scanItem(rows, &found.Item, &found.ProjectName, &found.ProjectKey,
			&found.Type.Name, &found.Type.Key, &found.Type.IsGlobal, &found.Type.Color,
			&found.Status.Name, &found.Status.Key, &found.Status.IsGlobal, &found.Status.Color, &found.Status.Category,
			&found.Status.NotDelivered, &priority.name, &priority.key, &priority.global, &priority.color,
		); err != nil {
			return nil, 0, fmt.Errorf("scan query item error: %w", err)
		}
		if priority.name.Valid {
			found.Priority = &thunderdome.LookupSummary{
				Name: priority.name.String, Key: priority.key.String, IsGlobal: priority.global.Bool, Color: priority.color.String,
			}
		}
		items = append(items, found)
		plainItems = append(plainItems, &found.Item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list query items error: %w", err)
	}
	if err := s.addAssignees(ctx, plainItems); err != nil {
		return nil, 0, err
	}

	return items, count, nil
}

// crossPriority is the priority of an item, which it may not have
type crossPriority struct {
	name, key, color sql.NullString
	global           sql.NullBool
}
