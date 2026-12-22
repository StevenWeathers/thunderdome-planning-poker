// Package workitem stores work items and the types, statuses and priorities they use
package workitem

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents a PostgreSQL implementation of the work item data service
type Service struct {
	DB                  *sql.DB
	Logger              *otelzap.Logger
	HTMLSanitizerPolicy *bluemonday.Policy
	// SubscriptionsEnabled limits projects without a subscription to what is free
	SubscriptionsEnabled bool
	// Storage is where the bytes of images are kept, in the database when nil
	Storage *storage.Store
	// AESHashKey seals the secrets of code webhooks
	AESHashKey string
	// exporting holds the projects being exported, as one at a time is enough
	exporting sync.Map
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// The levels an entry can be owned at, a scope inherits from the levels below its own
const (
	levelOrganization = 1
	levelDepartment   = 2
	levelTeam         = 3
	levelProject      = 4
)

// chain is a scope along with its parents
type chain struct {
	organizationID, departmentID, teamID, projectID string
	level                                           int
}

// args are the parameters $1 to $4 the helpers below use, followed by the extra ones
func (c chain) args(extra ...any) []any {
	return append([]any{c.organizationID, c.departmentID, c.teamID, c.projectID}, extra...)
}

// withoutProject is the chain of the project's owner, where things shared by everyone in it are made
func (c chain) withoutProject() chain {
	c.projectID = ""
	switch {
	case c.teamID != "":
		c.level = levelTeam
	case c.departmentID != "":
		c.level = levelDepartment
	default:
		c.level = levelOrganization
	}

	return c
}

// owner returns the scope columns of the entries and hidden rows the scope itself owns
func (c chain) owner() []any {
	null := func(id string) any {
		if id == "" {
			return nil
		}
		return id
	}

	switch c.level {
	case levelProject:
		return []any{nil, nil, nil, c.projectID}
	case levelTeam:
		return []any{nil, nil, c.teamID, nil}
	case levelDepartment:
		return []any{c.organizationID, c.departmentID, nil, nil}
	default:
		return []any{null(c.organizationID), nil, nil, nil}
	}
}

// inChain matches rows of the alias owned by the scope or its parents, given by parameters $1 to $4
func inChain(alias string) string {
	return fmt.Sprintf(`((%[1]s.team_id IS NULL AND %[1]s.department_id IS NULL
			AND %[1]s.organization_id = NULLIF($1, '')::uuid)
		OR (%[1]s.team_id IS NULL AND %[1]s.department_id = NULLIF($2, '')::uuid)
		OR %[1]s.team_id = NULLIF($3, '')::uuid
		OR %[1]s.project_id = NULLIF($4, '')::uuid)`, alias)
}

// available matches entries of alias l the scope can see: global ones and those of its chain
func available() string {
	return `(num_nonnulls(l.organization_id, l.department_id, l.team_id, l.project_id) = 0 OR ` + inChain("l") + `)`
}

// ownedBy matches rows owned by exactly the scope, whose columns are the four parameters starting at first
func ownedBy(alias string, first int) string {
	return fmt.Sprintf(`%[1]s.organization_id IS NOT DISTINCT FROM $%[2]d::uuid
		AND %[1]s.department_id IS NOT DISTINCT FROM $%[3]d::uuid
		AND %[1]s.team_id IS NOT DISTINCT FROM $%[4]d::uuid
		AND %[1]s.project_id IS NOT DISTINCT FROM $%[5]d::uuid`, alias, first, first+1, first+2, first+3)
}

func resolveScope(ctx context.Context, q querier, scope thunderdome.ItemScope) (chain, error) {
	var c chain
	var err error

	switch {
	case scope.ProjectID != "":
		// the project's owner, which may be inherited, is what the project's own entries sit below
		owner, ownerErr := projectScope(ctx, q, scope.ProjectID)
		if errors.Is(ownerErr, thunderdome.ErrProjectNotFound) {
			return c, thunderdome.ErrItemLookupNotFound
		}
		if ownerErr != nil {
			return c, ownerErr
		}
		if c, err = resolveScope(ctx, q, owner); err != nil {
			return c, err
		}
		c.projectID, c.level = scope.ProjectID, levelProject

		return c, nil
	case scope.TeamID != "":
		c = chain{teamID: scope.TeamID, level: levelTeam}
		err = q.QueryRowContext(ctx,
			`SELECT COALESCE(COALESCE(t.organization_id, od.organization_id)::text, ''),
				COALESCE(t.department_id::text, '')
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = $1`,
			scope.TeamID,
		).Scan(&c.organizationID, &c.departmentID)
	case scope.DepartmentID != "":
		c = chain{departmentID: scope.DepartmentID, level: levelDepartment}
		err = q.QueryRowContext(ctx,
			`SELECT organization_id FROM thunderdome.organization_department WHERE id = $1`, scope.DepartmentID,
		).Scan(&c.organizationID)
	case scope.OrganizationID != "":
		return chain{organizationID: scope.OrganizationID, level: levelOrganization}, nil
	default:
		return c, thunderdome.ErrItemLookupNotFound
	}
	if errors.Is(err, sql.ErrNoRows) {
		return c, thunderdome.ErrItemLookupNotFound
	}
	if err != nil {
		return c, fmt.Errorf("resolve item scope error: %w", err)
	}

	return c, nil
}

// lookupTable describes where a kind of lookup is stored
type lookupTable struct {
	name, keyColumn, hiddenColumn string
	// sortOrder, category, level and notDelivered are select expressions over alias l
	sortOrder, category, level, notDelivered, requirement, incident, pitch string
}

var lookupTables = map[thunderdome.ItemLookupKind]lookupTable{
	thunderdome.ItemLookupType: {
		name: "thunderdome.item_type", keyColumn: "type_key", hiddenColumn: "type_id",
		sortOrder: "0", category: "''", level: "l.hierarchy_level", notDelivered: "FALSE", requirement: "l.is_requirement", incident: "l.is_incident", pitch: "l.is_pitch",
	},
	thunderdome.ItemLookupStatus: {
		name: "thunderdome.item_status", keyColumn: "status_key", hiddenColumn: "status_id",
		sortOrder: "COALESCE(l.sort_order, 0)", category: "l.category", level: "1", notDelivered: "l.not_delivered", requirement: "FALSE", incident: "FALSE", pitch: "FALSE",
	},
	thunderdome.ItemLookupPriority: {
		name: "thunderdome.item_priority", keyColumn: "priority_key", hiddenColumn: "priority_id",
		sortOrder: "l.priority_level", category: "''", level: "1", notDelivered: "FALSE", requirement: "FALSE", incident: "FALSE", pitch: "FALSE",
	},
}

func table(kind thunderdome.ItemLookupKind) (lookupTable, error) {
	t, ok := lookupTables[kind]
	if !ok {
		return t, thunderdome.ErrItemLookupNotFound
	}

	return t, nil
}

// listLookups returns the entries of a kind available to the scope, in display order
func listLookups(ctx context.Context, q querier, c chain, kind thunderdome.ItemLookupKind) ([]*thunderdome.ItemLookup, error) {
	t, err := table(kind)
	if err != nil {
		return nil, err
	}
	entries := make([]*thunderdome.ItemLookup, 0)

	rows, err := q.QueryContext(ctx, fmt.Sprintf(
		`SELECT l.id, l.name, l.%[1]s, COALESCE(l.description, ''), COALESCE(l.color::text, ''),
			%[2]s AS sort_order, %[3]s AS category, %[4]s AS hierarchy_level,
			CASE WHEN l.project_id IS NOT NULL THEN 4 WHEN l.team_id IS NOT NULL THEN 3
				WHEN l.department_id IS NOT NULL THEN 2 WHEN l.organization_id IS NOT NULL THEN 1 ELSE 0 END AS owner_level,
			-- the highest scope hiding the entry
			(SELECT MIN(CASE WHEN h.project_id IS NOT NULL THEN 4 WHEN h.team_id IS NOT NULL THEN 3
					WHEN h.department_id IS NOT NULL THEN 2 ELSE 1 END)
				FROM thunderdome.item_lookup_hidden h WHERE h.%[5]s = l.id AND %[6]s),
			%[9]s AS not_delivered, %[10]s AS is_requirement, %[11]s AS is_incident, %[12]s AS is_pitch
		FROM %[7]s l
		WHERE COALESCE(l.is_active, TRUE) AND %[8]s
		ORDER BY hierarchy_level, sort_order, owner_level, lower(l.name), l.id`,
		t.keyColumn, t.sortOrder, t.category, t.level, t.hiddenColumn, inChain("h"), t.name, available(), t.notDelivered, t.requirement, t.incident, t.pitch,
	), c.args()...)
	if err != nil {
		return nil, fmt.Errorf("list item %s error: %w", kind, err)
	}
	defer rows.Close()

	for rows.Next() {
		e := &thunderdome.ItemLookup{}
		var ownerLevel int
		var hiddenAt sql.NullInt64
		if err := rows.Scan(&e.ID, &e.Name, &e.Key, &e.Description, &e.Color, &e.SortOrder, &e.Category,
			&e.HierarchyLevel, &ownerLevel, &hiddenAt, &e.NotDelivered, &e.IsRequirement, &e.IsIncident, &e.IsPitch); err != nil {
			return nil, fmt.Errorf("scan item %s error: %w", kind, err)
		}
		e.IsGlobal = ownerLevel == 0
		e.Inherited = ownerLevel < c.level
		e.Hidden = hiddenAt.Valid
		e.HiddenByParent = hiddenAt.Valid && int(hiddenAt.Int64) < c.level
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item %s error: %w", kind, err)
	}

	return entries, nil
}

func allLookups(ctx context.Context, q querier, c chain) (*thunderdome.ItemLookups, error) {
	types, err := listLookups(ctx, q, c, thunderdome.ItemLookupType)
	if err != nil {
		return nil, err
	}
	statuses, err := listLookups(ctx, q, c, thunderdome.ItemLookupStatus)
	if err != nil {
		return nil, err
	}
	priorities, err := listLookups(ctx, q, c, thunderdome.ItemLookupPriority)
	if err != nil {
		return nil, err
	}

	return &thunderdome.ItemLookups{Types: types, Statuses: statuses, Priorities: priorities}, nil
}

// GetItemLookups gets the types, statuses and priorities available to a scope, including the hidden ones
func (s *Service) GetItemLookups(ctx context.Context, scope thunderdome.ItemScope) (*thunderdome.ItemLookups, error) {
	c, err := resolveScope(ctx, s.DB, scope)
	if err != nil {
		return nil, err
	}

	lookups, err := allLookups(ctx, s.DB, c)
	if err != nil {
		return nil, err
	}
	if lookups.CustomFields, err = scopeCustomFields(ctx, s.DB, c); err != nil {
		return nil, err
	}

	return lookups, nil
}

// scopeCustomFields lists the custom fields the items of a scope have, whether or not it is subscribed: those of the
// organization or team that owns it, and of the project itself
func scopeCustomFields(ctx context.Context, q querier, c chain) ([]*thunderdome.CustomField, error) {
	var fields []*thunderdome.CustomField
	var err error
	switch {
	case c.organizationID != "":
		fields, err = listCustomFields(ctx, q, organizationFields(c.organizationID))
	case c.teamID != "":
		fields, err = listCustomFields(ctx, q, teamFields(c.teamID))
	default:
		fields = make([]*thunderdome.CustomField, 0)
	}
	if err != nil || c.projectID == "" {
		return fields, err
	}

	own, err := listCustomFields(ctx, q, projectFields(c.projectID))
	if err != nil {
		return nil, err
	}
	fields = append(fields, own...)
	slices.SortStableFunc(fields, func(a, b *thunderdome.CustomField) int {
		return cmp.Or(cmp.Compare(a.SortOrder, b.SortOrder), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})

	return fields, nil
}

// changeLookups runs a change to the entries of a scope in a transaction. Changes are serialized so that checks across
// rows hold.
func (s *Service) changeLookups(ctx context.Context, scope thunderdome.ItemScope,
	change func(tx *sql.Tx, c chain) error,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin item lookup change error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtext('thunderdome.item_lookup'))`,
	); err != nil {
		return fmt.Errorf("lock item lookups error: %w", err)
	}

	c, err := resolveScope(ctx, tx, scope)
	if err != nil {
		return err
	}
	if err := change(tx, c); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit item lookup change error: %w", err)
	}

	return nil
}

// ensureKeyFree fails when the scope or a parent already has an entry with the key, other than the one given
func ensureKeyFree(ctx context.Context, tx *sql.Tx, c chain, t lookupTable, key string, exceptID string) error {
	var taken bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM `+t.name+` l WHERE l.`+t.keyColumn+` = $5
			AND l.id IS DISTINCT FROM NULLIF($6, '')::uuid AND `+available()+`)`,
		c.args(key, exceptID)...,
	).Scan(&taken); err != nil {
		return fmt.Errorf("check item lookup key error: %w", err)
	}
	if taken {
		return thunderdome.ErrItemLookupExists
	}

	return nil
}

// ensureRequired fails when the scope offers no standard type, or lacks a status that is done or one that is not
func ensureRequired(ctx context.Context, tx *sql.Tx, c chain, kind thunderdome.ItemLookupKind) error {
	if kind == thunderdome.ItemLookupPriority {
		return nil
	}

	entries, err := listLookups(ctx, tx, c, kind)
	if err != nil {
		return err
	}

	var standard, open, done bool
	for _, e := range entries {
		if e.Hidden {
			continue
		}
		standard = standard || e.HierarchyLevel == thunderdome.ItemLevelStandard
		open = open || e.Category != thunderdome.ItemCategoryDone
		done = done || e.Category == thunderdome.ItemCategoryDone
	}
	satisfied := standard
	if kind == thunderdome.ItemLookupStatus {
		satisfied = open && done
	}
	if !satisfied {
		return thunderdome.ErrItemLookupRequired
	}

	return nil
}

func lookupWriteError(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrItemLookupNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if strings.Contains(pgErr.ConstraintName, "priority_level") {
			return thunderdome.ErrItemPriorityLevelExists
		}
		return thunderdome.ErrItemLookupExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// writeColumns returns the columns and values a create or update sets
func writeColumns(kind thunderdome.ItemLookupKind, t lookupTable, e *thunderdome.ItemLookup) ([]string, []any) {
	columns := []string{"name", t.keyColumn, "description", "color"}
	var color any
	if e.Color != "" {
		color = e.Color
	}
	values := []any{e.Name, e.Key, e.Description, color}

	switch kind {
	case thunderdome.ItemLookupStatus:
		if e.Category == "" {
			e.Category = thunderdome.ItemCategoryToDo
		}
		columns = append(columns, "sort_order", "category", "not_delivered")
		values = append(values, e.SortOrder, e.Category, e.NotDelivered)
	case thunderdome.ItemLookupPriority:
		columns = append(columns, "priority_level")
		values = append(values, e.SortOrder)
	}

	return columns, values
}

// setSaved fills in the values the database decides after a create or update
func setSaved(kind thunderdome.ItemLookupKind, e *thunderdome.ItemLookup) {
	e.HierarchyLevel = thunderdome.ItemLevelStandard
	if kind != thunderdome.ItemLookupStatus {
		e.Category, e.NotDelivered = "", false
	}
	if kind == thunderdome.ItemLookupType {
		e.SortOrder = 0
	}
	e.IsGlobal, e.Inherited = false, false
}

// CreateItemLookup adds a custom type, status or priority to the scope. The entry must be normalized.
func (s *Service) CreateItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind,
	entry *thunderdome.ItemLookup,
) error {
	t, err := table(kind)
	if err != nil {
		return err
	}

	return s.changeLookups(ctx, scope, func(tx *sql.Tx, c chain) error {
		return insertLookup(ctx, tx, c, kind, t, entry)
	})
}

// insertLookup adds a custom entry owned by the scope the chain ends in
func insertLookup(ctx context.Context, tx *sql.Tx, c chain, kind thunderdome.ItemLookupKind, t lookupTable,
	entry *thunderdome.ItemLookup,
) error {
	if err := ensureKeyFree(ctx, tx, c, t, entry.Key, ""); err != nil {
		return err
	}

	columns, values := writeColumns(kind, t, entry)
	columns = append(columns, "organization_id", "department_id", "team_id", "project_id")
	values = append(values, c.owner()...)
	params := make([]string, len(values))
	for i := range params {
		params[i] = fmt.Sprintf("$%d", i+1)
	}

	if err := tx.QueryRowContext(ctx,
		fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) RETURNING id`,
			t.name, strings.Join(columns, ", "), strings.Join(params, ", ")),
		values...,
	).Scan(&entry.ID); err != nil {
		return lookupWriteError("create item "+string(kind), err)
	}
	setSaved(kind, entry)

	return nil
}

// UpdateItemLookup changes a custom entry the scope owns. The entry must be normalized.
func (s *Service) UpdateItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind,
	entry *thunderdome.ItemLookup,
) error {
	t, err := table(kind)
	if err != nil {
		return err
	}

	return s.changeLookups(ctx, scope, func(tx *sql.Tx, c chain) error {
		if err := ensureKeyFree(ctx, tx, c, t, entry.Key, entry.ID); err != nil {
			return err
		}

		columns, values := writeColumns(kind, t, entry)
		sets := make([]string, len(columns))
		for i, column := range columns {
			sets[i] = fmt.Sprintf("%s = $%d", column, i+1)
		}
		idParam := len(values) + 1
		values = append(append(values, entry.ID), c.owner()...)

		if err := tx.QueryRowContext(ctx,
			fmt.Sprintf(`UPDATE %s l SET %s, updated_at = NOW() WHERE l.id = $%d AND %s RETURNING l.id`,
				t.name, strings.Join(sets, ", "), idParam, ownedBy("l", idParam+1)),
			values...,
		).Scan(&entry.ID); err != nil {
			return lookupWriteError("update item "+string(kind), err)
		}
		setSaved(kind, entry)

		return ensureRequired(ctx, tx, c, kind)
	})
}

// DeleteItemLookup removes a custom entry the scope owns, unless work items use it
func (s *Service) DeleteItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind,
	id string,
) error {
	t, err := table(kind)
	if err != nil {
		return err
	}

	return s.changeLookups(ctx, scope, func(tx *sql.Tx, c chain) error {
		// the row lock waits for, and holds back, item writes using the entry (see checkLookups)
		var found string
		if err := tx.QueryRowContext(ctx,
			`SELECT l.id FROM `+t.name+` l WHERE l.id = $1 AND `+ownedBy("l", 2)+` FOR UPDATE`,
			append([]any{id}, c.owner()...)...,
		).Scan(&found); err != nil {
			return lookupWriteError("find item "+string(kind), err)
		}

		var inUse bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item WHERE `+t.hiddenColumn+` = $1)`, id,
		).Scan(&inUse); err != nil {
			return fmt.Errorf("check item %s use error: %w", kind, err)
		}
		if inUse {
			return thunderdome.ErrItemLookupInUse
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM `+t.name+` WHERE id = $1`, id); err != nil {
			return fmt.Errorf("delete item %s error: %w", kind, err)
		}

		return ensureRequired(ctx, tx, c, kind)
	})
}

// SetItemLookupHidden stops or resumes offering an entry in the scope and everything under it. A scope can't show an
// entry a parent hides.
func (s *Service) SetItemLookupHidden(ctx context.Context, scope thunderdome.ItemScope,
	kind thunderdome.ItemLookupKind, id string, hidden bool,
) error {
	t, err := table(kind)
	if err != nil {
		return err
	}

	return s.changeLookups(ctx, scope, func(tx *sql.Tx, c chain) error {
		var found string
		if err := tx.QueryRowContext(ctx,
			`SELECT l.id FROM `+t.name+` l WHERE l.id = $5 AND `+available(), c.args(id)...,
		).Scan(&found); err != nil {
			return lookupWriteError("find item "+string(kind), err)
		}

		args := append([]any{id}, c.owner()...)
		if !hidden {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.item_lookup_hidden h WHERE h.`+t.hiddenColumn+` = $1 AND `+ownedBy("h", 2),
				args...,
			); err != nil {
				return fmt.Errorf("show item %s error: %w", kind, err)
			}
			return nil
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.item_lookup_hidden (`+t.hiddenColumn+`, organization_id, department_id, team_id, project_id)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			args...,
		); err != nil {
			return fmt.Errorf("hide item %s error: %w", kind, err)
		}

		return ensureRequired(ctx, tx, c, kind)
	})
}
