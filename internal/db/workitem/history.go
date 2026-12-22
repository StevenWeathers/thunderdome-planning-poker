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
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// historyFields are the fields compared after a change, in the order their entries are recorded
var historyFields = []string{
	thunderdome.ItemHistoryType, thunderdome.ItemHistoryStatus, thunderdome.ItemHistoryPriority,
	thunderdome.ItemHistoryTitle, thunderdome.ItemHistoryDescription, thunderdome.ItemHistoryParent,
	thunderdome.ItemHistoryRelease, thunderdome.ItemHistorySprint, thunderdome.ItemHistoryCooldown,
	thunderdome.ItemHistoryAssignees, thunderdome.ItemHistoryReporter, thunderdome.ItemHistoryLabels,
	thunderdome.ItemHistorySkills,
	thunderdome.ItemHistoryStoryPoints, thunderdome.ItemHistoryOriginalEstimate, thunderdome.ItemHistoryTechDebt,
	thunderdome.ItemHistoryDebtImpact, thunderdome.ItemHistoryDebtEffort, thunderdome.ItemHistoryStartDate,
	thunderdome.ItemHistoryEndDate,
	thunderdome.ItemHistoryExternalReferenceID, thunderdome.ItemHistoryExternalReferenceLink,
	thunderdome.ItemHistorySolution, thunderdome.ItemHistoryRabbitHoles, thunderdome.ItemHistoryNoGos,
	thunderdome.ItemHistoryAppetite, thunderdome.ItemHistoryBetState, thunderdome.ItemHistoryNiceToHave,
}

// itemState holds the values of an item's fields as history records them
type itemState map[string][]thunderdome.ItemHistoryValue

// textValue is the SQL for a field holding one text value, or none when blank
func textValue(expression string) string {
	return fmt.Sprintf(`CASE WHEN COALESCE(%[1]s, '') = '' THEN '[]'::jsonb
		ELSE jsonb_build_array(jsonb_build_object('name', %[1]s)) END`, expression)
}

// lookupValue is the SQL for a type, status or priority, or none when the item has none
func lookupValue(alias string, keyColumn string, extra string) string {
	return fmt.Sprintf(`CASE WHEN %[1]s.id IS NULL THEN '[]'::jsonb
		ELSE jsonb_build_array(jsonb_build_object('id', %[1]s.id, 'name', %[1]s.name, 'key', %[1]s.%[2]s,
			'isGlobal', %[1]s.organization_id IS NULL AND %[1]s.team_id IS NULL%[3]s)) END`, alias, keyColumn, extra)
}

// the description is only compared, by its hash
var itemStateQuery = `SELECT jsonb_build_object(
		'type', ` + lookupValue("t", "type_key", "") + `,
		'status', ` + lookupValue("s", "status_key", ", 'category', s.category") + `,
		'priority', ` + lookupValue("p", "priority_key", "") + `,
		'title', ` + textValue("i.title") + `,
		'description', ` + textValue("md5(NULLIF(i.description, ''))") + `,
		'parent', CASE WHEN parent.id IS NULL THEN '[]'::jsonb
			ELSE jsonb_build_array(jsonb_build_object('id', parent.id, 'name', parent.item_key)) END,
		'release', CASE WHEN rel.id IS NULL THEN '[]'::jsonb
			ELSE jsonb_build_array(jsonb_build_object('id', rel.id, 'name', rel.name)) END,
		'sprint', CASE WHEN sprint.id IS NULL THEN '[]'::jsonb
			ELSE jsonb_build_array(jsonb_build_object('id', sprint.id, 'name', sprint.name)) END,
		'cooldown', CASE WHEN cooldown.id IS NULL THEN '[]'::jsonb
			ELSE jsonb_build_array(jsonb_build_object('id', cooldown.id, 'name', cooldown.name)) END,
		'assignees', (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', a.user_id) ORDER BY a.user_id), '[]'::jsonb)
			FROM thunderdome.project_item_assignee a WHERE a.item_id = i.id),
		'reporter', CASE WHEN i.reporter_id IS NULL THEN '[]'::jsonb
			ELSE jsonb_build_array(jsonb_build_object('id', i.reporter_id)) END,
		'labels', (SELECT COALESCE(jsonb_agg(jsonb_build_object('name', label) ORDER BY lower(label)), '[]'::jsonb)
			FROM unnest(i.labels) AS label),
		'skills', (SELECT COALESCE(jsonb_agg(jsonb_build_object('id', os.id, 'name', os.name) ORDER BY lower(os.name), os.id),
				'[]'::jsonb)
			FROM thunderdome.project_item_skill k JOIN thunderdome.organization_skill os ON os.id = k.skill_id
			WHERE k.item_id = i.id),
		'storyPoints', ` + textValue("i.story_points") + `,
		'originalEstimate', ` + textValue("NULLIF(trim_scale(i.original_estimate_hours), 0)::text") + `,
		'techDebt', ` + textValue("CASE WHEN i.tech_debt THEN 'yes' END") + `,
		'debtImpact', ` + textValue("i.debt_impact") + `,
		'debtEffort', ` + textValue("i.debt_effort") + `,
		'startDate', ` + textValue("to_char(i.start_date, 'YYYY-MM-DD')") + `,
		'endDate', ` + textValue("to_char(i.end_date, 'YYYY-MM-DD')") + `,
		'externalReferenceId', ` + textValue("i.external_reference_id") + `,
		'externalReferenceLink', ` + textValue("i.external_reference_link") + `,
		'solution', ` + textValue("md5(NULLIF(pitch.solution, ''))") + `,
		'rabbitHoles', ` + textValue("md5(NULLIF(pitch.rabbit_holes, ''))") + `,
		'noGos', ` + textValue("md5(NULLIF(pitch.no_gos, ''))") + `,
		'appetite', ` + textValue("pitch.appetite") + `,
		'betState', ` + textValue("CASE WHEN t.is_pitch THEN COALESCE(pitch.bet_state, 'shaping') ELSE pitch.bet_state END") + `,
		'niceToHave', ` + textValue("CASE WHEN i.nice_to_have THEN 'true' END") + `
	)
	FROM thunderdome.project_item i
	JOIN thunderdome.item_type t ON t.id = i.type_id
	JOIN thunderdome.item_status s ON s.id = i.status_id
	LEFT JOIN thunderdome.item_priority p ON p.id = i.priority_id
	LEFT JOIN thunderdome.project_item parent ON parent.id = i.parent_id
	LEFT JOIN thunderdome.project_release rel ON rel.id = i.release_id
	LEFT JOIN thunderdome.project_sprint sprint ON sprint.id = i.sprint_id
	LEFT JOIN thunderdome.project_sprint cooldown ON cooldown.id = i.cooldown_sprint_id
	LEFT JOIN thunderdome.project_item_pitch pitch ON pitch.item_id = i.id
	WHERE i.id = $1`

func readItemState(ctx context.Context, tx *sql.Tx, itemID string) (itemState, error) {
	var raw []byte
	if err := tx.QueryRowContext(ctx, itemStateQuery, itemID).Scan(&raw); err != nil {
		return nil, fmt.Errorf("read item state error: %w", err)
	}
	var state itemState
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, fmt.Errorf("read item state error: %w", err)
	}

	return state, nil
}

// childStates reads how the item's children are before a change that reaches them
func childStates(ctx context.Context, tx *sql.Tx, itemID string) (map[string]itemState, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM thunderdome.project_item WHERE parent_id = $1`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item children error: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan item child error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item children error: %w", err)
	}

	states := make(map[string]itemState, len(ids))
	for _, id := range ids {
		if states[id], err = readItemState(ctx, tx, id); err != nil {
			return nil, err
		}
	}

	return states, nil
}

// sameValues compares entries and people by ID, whatever they are called, and everything else by name
func sameValues(a []thunderdome.ItemHistoryValue, b []thunderdome.ItemHistoryValue) bool {
	return slices.EqualFunc(a, b, func(x thunderdome.ItemHistoryValue, y thunderdome.ItemHistoryValue) bool {
		if x.ID != "" || y.ID != "" {
			return x.ID == y.ID
		}

		return x.Name == y.Name
	})
}

func addHistory(ctx context.Context, tx *sql.Tx, itemID string, userID string, field string,
	from []thunderdome.ItemHistoryValue, to []thunderdome.ItemHistoryValue,
) error {
	return addHistorySource(ctx, tx, itemID, userID, "", field, from, to)
}

// addHistorySource is addHistory for a change that something other than a person made, with its source
func addHistorySource(ctx context.Context, tx *sql.Tx, itemID string, userID string, source string, field string,
	from []thunderdome.ItemHistoryValue, to []thunderdome.ItemHistoryValue,
) error {
	values := make([]string, 2)
	for index, value := range [][]thunderdome.ItemHistoryValue{from, to} {
		if value == nil {
			value = []thunderdome.ItemHistoryValue{}
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("encode item history error: %w", err)
		}
		values[index] = string(encoded)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_item_history (item_id, user_id, field, old_value, new_value, source)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4::jsonb, $5::jsonb, NULLIF($6, ''))`,
		itemID, userID, field, values[0], values[1], source,
	); err != nil {
		return fmt.Errorf("add item history error: %w", err)
	}

	return nil
}

// recordCreated starts an item's history with the status it began in
func recordCreated(ctx context.Context, tx *sql.Tx, itemID string, userID string) error {
	state, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}

	if err := addHistory(ctx, tx, itemID, userID, thunderdome.ItemHistoryCreated, nil,
		state[thunderdome.ItemHistoryStatus]); err != nil {
		return err
	}
	if err := markBetStarted(ctx, tx, itemID); err != nil {
		return err
	}

	return queueItemWebhook(ctx, tx, itemID, userID, exactly(thunderdome.WebhookEventItemCreated), nil, nil)
}

// recordChanges records every field that differs from how the item was before
func recordChanges(ctx context.Context, tx *sql.Tx, itemID string, userID string, before itemState) error {
	after, err := readItemState(ctx, tx, itemID)
	if err != nil {
		return err
	}

	var changes []webhookChange
	for _, field := range historyFields {
		from, to := before[field], after[field]
		if sameValues(from, to) {
			continue
		}
		// rich text is told only to have changed
		if slices.Contains([]string{thunderdome.ItemHistoryDescription, thunderdome.ItemHistorySolution,
			thunderdome.ItemHistoryRabbitHoles, thunderdome.ItemHistoryNoGos}, field) {
			from, to = nil, nil
		}
		if err := addHistory(ctx, tx, itemID, userID, field, from, to); err != nil {
			return err
		}
		// work starts on a bet, or work already started comes under it
		if field == thunderdome.ItemHistoryStatus || field == thunderdome.ItemHistoryParent {
			if err := markBetStarted(ctx, tx, itemID); err != nil {
				return err
			}
		}
		changes = append(changes, webhookChange{Field: field, From: orEmpty(from), To: orEmpty(to)})
	}

	return queueItemChangeWebhook(ctx, tx, itemID, userID, changes)
}

func orEmpty(values []thunderdome.ItemHistoryValue) []thunderdome.ItemHistoryValue {
	if values == nil {
		return []thunderdome.ItemHistoryValue{}
	}

	return values
}

func isPeopleField(field string) bool {
	return field == thunderdome.ItemHistoryAssignees || field == thunderdome.ItemHistoryReporter
}

// namePeople fills in the names of the people in the entries, those whose accounts are gone stay unnamed
func (s *Service) namePeople(ctx context.Context, entries []*thunderdome.ItemHistoryEntry) error {
	var ids []string
	each := func(visit func(value *thunderdome.ItemHistoryValue)) {
		for _, entry := range entries {
			if !isPeopleField(entry.Field) {
				continue
			}
			for _, values := range [][]thunderdome.ItemHistoryValue{entry.From, entry.To} {
				for index := range values {
					visit(&values[index])
				}
			}
		}
	}
	each(func(value *thunderdome.ItemHistoryValue) { ids = append(ids, value.ID) })
	if len(ids) == 0 {
		return nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name FROM thunderdome.users WHERE id = ANY($1::text[]::uuid[])`, ids)
	if err != nil {
		return fmt.Errorf("name item history people error: %w", err)
	}
	defer rows.Close()

	names := make(map[string]string)
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return fmt.Errorf("scan item history person error: %w", err)
		}
		names[strings.ToLower(id)] = name
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("name item history people error: %w", err)
	}
	each(func(value *thunderdome.ItemHistoryValue) { value.Name = names[strings.ToLower(value.ID)] })

	return nil
}

// keysOnly leaves a linked item's key and relation, which is all that someone who can't open it may see
func keysOnly(entries []*thunderdome.ItemHistoryEntry) {
	for _, entry := range entries {
		if entry.Field != thunderdome.ItemHistoryLinks {
			continue
		}
		for _, values := range [][]thunderdome.ItemHistoryValue{entry.From, entry.To} {
			for index := range values {
				values[index].ID = ""
			}
		}
	}
}

// ListItemHistory gets a page of the changes to an item, newest first, along with the total count
func (s *Service) ListItemHistory(ctx context.Context, projectID string, itemID string, limit int, offset int,
) ([]*thunderdome.ItemHistoryEntry, int, error) {
	if err := ensureItem(ctx, s.DB, projectID, itemID); err != nil {
		return nil, 0, err
	}

	// history names skills only where they are shown
	organizationID, err := skillOrganization(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}
	skills := organizationID != ""

	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND ($2 OR field <> 'skills')`,
		itemID, skills,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count item history error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT h.id, h.field, h.old_value, h.new_value, h.created_at, u.id, COALESCE(u.name, ''),
			COALESCE(u.email, ''), COALESCE(u.avatar, ''), COALESCE(u.picture, ''), COALESCE(h.source, '')
		FROM thunderdome.project_item_history h
		LEFT JOIN thunderdome.users u ON u.id = h.user_id
		WHERE h.item_id = $1 AND ($4 OR h.field <> 'skills') ORDER BY h.id DESC LIMIT $2 OFFSET $3`,
		itemID, limit, offset, skills,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list item history error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.ItemHistoryEntry, 0)
	for rows.Next() {
		entry := &thunderdome.ItemHistoryEntry{}
		var from, to []byte
		var userID sql.NullString
		var user thunderdome.ItemAssignee
		var email string
		if err := rows.Scan(&entry.ID, &entry.Field, &from, &to, &entry.CreatedAt, &userID, &user.Name, &email,
			&user.Avatar, &user.PictureURL, &entry.Source); err != nil {
			return nil, 0, fmt.Errorf("scan item history error: %w", err)
		}
		if err := errors.Join(json.Unmarshal(from, &entry.From), json.Unmarshal(to, &entry.To)); err != nil {
			return nil, 0, fmt.Errorf("read item history error: %w", err)
		}
		if userID.Valid {
			user.ID = userID.String
			user.GravatarHash = db.CreateGravatarHash(email)
			entry.User = &user
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list item history error: %w", err)
	}

	keysOnly(entries)

	return entries, count, s.namePeople(ctx, entries)
}
