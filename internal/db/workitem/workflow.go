package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownerLevel is the level a workflow row is owned at
func ownerLevel(departmentID string, teamID string, projectID string) int {
	switch {
	case projectID != "":
		return levelProject
	case teamID != "":
		return levelTeam
	case departmentID != "":
		return levelDepartment
	default:
		return levelOrganization
	}
}

// chainWorkflows reads the workflows of the scopes in the chain, a type taking those of its most specific scope that
// has any. The chain's own are marked as not inherited.
func chainWorkflows(ctx context.Context, q querier, c chain) ([]*thunderdome.ItemWorkflow, error) {
	type rows struct {
		level        int
		transitions  []*thunderdome.ItemWorkflowTransition
		requirements map[string][]string
	}
	byType := make(map[string]map[int]*rows)
	slot := func(typeID string, level int) *rows {
		if byType[typeID] == nil {
			byType[typeID] = make(map[int]*rows)
		}
		if byType[typeID][level] == nil {
			byType[typeID][level] = &rows{level: level, requirements: make(map[string][]string)}
		}

		return byType[typeID][level]
	}

	transitionRows, err := q.QueryContext(ctx,
		`SELECT w.type_id, COALESCE(w.department_id::text, ''), COALESCE(w.team_id::text, ''),
			COALESCE(w.project_id::text, ''), w.from_status_id, w.to_status_id
		FROM thunderdome.item_workflow_transition w WHERE `+inChain("w")+` ORDER BY w.created_at, w.id`,
		c.args()...,
	)
	if err != nil {
		return nil, fmt.Errorf("get item workflow transitions error: %w", err)
	}
	defer transitionRows.Close()
	for transitionRows.Next() {
		var typeID, departmentID, teamID, projectID string
		t := &thunderdome.ItemWorkflowTransition{}
		if err := transitionRows.Scan(&typeID, &departmentID, &teamID, &projectID, &t.FromStatusID, &t.ToStatusID); err != nil {
			return nil, fmt.Errorf("get item workflow transitions error: %w", err)
		}
		r := slot(typeID, ownerLevel(departmentID, teamID, projectID))
		r.transitions = append(r.transitions, t)
	}
	if err := transitionRows.Err(); err != nil {
		return nil, fmt.Errorf("get item workflow transitions error: %w", err)
	}

	requirementRows, err := q.QueryContext(ctx,
		`SELECT w.type_id, COALESCE(w.department_id::text, ''), COALESCE(w.team_id::text, ''),
			COALESCE(w.project_id::text, ''), w.status_id, w.field
		FROM thunderdome.item_workflow_requirement w WHERE `+inChain("w")+` ORDER BY w.created_at, w.id`,
		c.args()...,
	)
	if err != nil {
		return nil, fmt.Errorf("get item workflow requirements error: %w", err)
	}
	defer requirementRows.Close()
	for requirementRows.Next() {
		var typeID, departmentID, teamID, projectID, statusID, field string
		if err := requirementRows.Scan(&typeID, &departmentID, &teamID, &projectID, &statusID, &field); err != nil {
			return nil, fmt.Errorf("get item workflow requirements error: %w", err)
		}
		r := slot(typeID, ownerLevel(departmentID, teamID, projectID))
		r.requirements[statusID] = append(r.requirements[statusID], field)
	}
	if err := requirementRows.Err(); err != nil {
		return nil, fmt.Errorf("get item workflow requirements error: %w", err)
	}

	workflows := make([]*thunderdome.ItemWorkflow, 0, len(byType))
	for typeID, levels := range byType {
		best := slices.Max(mapKeys(levels))
		r := levels[best]
		workflow := &thunderdome.ItemWorkflow{
			TypeID: typeID, Transitions: r.transitions, Inherited: best != c.level,
			Requirements: make([]*thunderdome.ItemWorkflowRequirement, 0, len(r.requirements)),
		}
		if workflow.Transitions == nil {
			workflow.Transitions = make([]*thunderdome.ItemWorkflowTransition, 0)
		}
		for statusID, fields := range r.requirements {
			slices.Sort(fields)
			workflow.Requirements = append(workflow.Requirements,
				&thunderdome.ItemWorkflowRequirement{StatusID: statusID, Fields: fields})
		}
		slices.SortFunc(workflow.Requirements, func(a, b *thunderdome.ItemWorkflowRequirement) int {
			return compareStrings(a.StatusID, b.StatusID)
		})
		workflows = append(workflows, workflow)
	}
	slices.SortFunc(workflows, func(a, b *thunderdome.ItemWorkflow) int { return compareStrings(a.TypeID, b.TypeID) })

	return workflows, nil
}

func mapKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	return keys
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}

	return 0
}

// GetItemWorkflows gets the workflows in effect for the scope, those of its parents included
func (s *Service) GetItemWorkflows(ctx context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ItemWorkflow, error) {
	c, err := resolveScope(ctx, s.DB, scope)
	if err != nil {
		return nil, err
	}

	return chainWorkflows(ctx, s.DB, c)
}

// SetItemWorkflow replaces the workflow the scope itself owns for an item type, an empty one removing it so that the
// parents' apply again. The workflow must be normalized.
func (s *Service) SetItemWorkflow(ctx context.Context, scope thunderdome.ItemScope, workflow thunderdome.ItemWorkflow,
) error {
	return s.changeLookups(ctx, scope, func(tx *sql.Tx, c chain) error {
		return setWorkflow(ctx, tx, c, workflow)
	})
}

// setWorkflow replaces the workflow the chain's own scope owns for an item type
func setWorkflow(ctx context.Context, tx *sql.Tx, c chain, workflow thunderdome.ItemWorkflow) error {
	// types and statuses must be ones the scope offers, hidden or not
	offered := func(table string, id string) (bool, error) {
		var found bool
		err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM `+table+` l WHERE l.id = $5 AND `+available()+`)`, c.args(id)...,
		).Scan(&found)
		if err != nil {
			return false, fmt.Errorf("check item workflow entry error: %w", err)
		}

		return found, nil
	}
	ok, err := offered("thunderdome.item_type", workflow.TypeID)
	if err != nil {
		return err
	}
	if !ok {
		return thunderdome.ErrItemWorkflowInvalid
	}
	statuses := make([]string, 0, len(workflow.Transitions)*2+len(workflow.Requirements))
	for _, t := range workflow.Transitions {
		statuses = append(statuses, t.FromStatusID, t.ToStatusID)
	}
	for _, req := range workflow.Requirements {
		statuses = append(statuses, req.StatusID)
	}
	slices.Sort(statuses)
	for _, id := range slices.Compact(statuses) {
		if ok, err := offered("thunderdome.item_status", id); err != nil {
			return err
		} else if !ok {
			return thunderdome.ErrItemWorkflowInvalid
		}
	}

	if err := checkWorkflowCustomFields(ctx, tx, c, workflow); err != nil {
		return err
	}

	owner := c.owner()
	for _, table := range []string{"item_workflow_transition", "item_workflow_requirement"} {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.`+table+` w WHERE w.type_id = $1 AND `+ownedBy("w", 2),
			append([]any{workflow.TypeID}, owner...)...,
		); err != nil {
			return fmt.Errorf("clear item workflow error: %w", err)
		}
	}
	for _, t := range workflow.Transitions {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.item_workflow_transition
				(organization_id, department_id, team_id, project_id, type_id, from_status_id, to_status_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			append(slices.Clone(owner), workflow.TypeID, t.FromStatusID, t.ToStatusID)...,
		); err != nil {
			return fmt.Errorf("create item workflow transition error: %w", err)
		}
	}
	for _, req := range workflow.Requirements {
		for _, field := range req.Fields {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.item_workflow_requirement
					(organization_id, department_id, team_id, project_id, type_id, status_id, field)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				append(slices.Clone(owner), workflow.TypeID, req.StatusID, field)...,
			); err != nil {
				return fmt.Errorf("create item workflow requirement error: %w", err)
			}
		}
	}

	return nil
}

// GetProjectItemWorkflows gets the workflows the project's items follow. Without a subscription, where the instance
// requires one, there are none.
func (s *Service) GetProjectItemWorkflows(ctx context.Context, projectID string) ([]*thunderdome.ItemWorkflow, error) {
	return s.projectWorkflows(ctx, s.DB, projectID)
}

func (s *Service) projectWorkflows(ctx context.Context, q querier, projectID string) ([]*thunderdome.ItemWorkflow, error) {
	c, err := projectChain(ctx, q, projectID)
	if err != nil {
		return nil, err
	}

	if s.SubscriptionsEnabled {
		var subscribed bool
		if err := q.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = $1 AND `+project.Subscribed()+`)`,
			projectID,
		).Scan(&subscribed); err != nil {
			return nil, fmt.Errorf("get project subscription error: %w", err)
		}
		if !subscribed {
			return make([]*thunderdome.ItemWorkflow, 0), nil
		}
	}

	// a project's rules are those of its owner, which may be inherited
	return chainWorkflows(ctx, q, c)
}

// checkWorkflowRules confirms an item may enter the status: the type's workflow must allow moving from the status the item
// has, none when creating it, and the item must have the fields it requires. The item is the one being changed, empty
// when creating it, which holds the custom field values the input is given.
func (s *Service) checkWorkflowRules(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	fromStatusID string, toStatusID string, input thunderdome.ItemInput,
) error {
	if fromStatusID == toStatusID {
		return nil
	}
	workflows, err := s.projectWorkflows(ctx, tx, projectID)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(workflows, func(w *thunderdome.ItemWorkflow) bool { return w.TypeID == input.TypeID })
	if index < 0 {
		return nil
	}
	workflow := workflows[index]

	if fromStatusID != "" && !workflow.CanMove(fromStatusID, toStatusID) {
		return thunderdome.ErrItemTransitionNotAllowed
	}
	workflow, input, err = s.withCustomFieldValues(ctx, tx, projectID, itemID, toStatusID, workflow, input)
	if err != nil {
		return err
	}
	missing := workflow.Missing(toStatusID, input)
	// an item that is being created has no criteria to be met yet, so only an existing one can lack them
	if itemID != "" && workflow.Requires(toStatusID, thunderdome.ItemFieldAcceptanceCriteria) {
		unmet, err := unmetAcceptanceCount(ctx, tx, itemID)
		if err != nil {
			return err
		}
		if unmet > 0 {
			missing = append(missing, thunderdome.ItemFieldAcceptanceCriteria)
		}
	}
	if len(missing) > 0 {
		return &thunderdome.ItemFieldsRequiredError{Fields: missing}
	}

	return nil
}

// withCustomFieldValues prepares a check of the custom fields a status requires: the workflow loses the requirements of
// fields the project doesn't offer, and the input is given the values the item holds, those it is being given
// replacing them
func (s *Service) withCustomFieldValues(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	statusID string, workflow *thunderdome.ItemWorkflow, input thunderdome.ItemInput,
) (*thunderdome.ItemWorkflow, thunderdome.ItemInput, error) {
	required := false
	for _, req := range workflow.Requirements {
		if req.StatusID != statusID {
			continue
		}
		for _, field := range req.Fields {
			_, custom := thunderdome.ParseCustomFieldRef(field)
			required = required || custom
		}
	}
	if !required {
		return workflow, input, nil
	}

	fields, err := s.projectCustomFields(ctx, tx, projectID)
	if err != nil {
		return nil, input, err
	}
	// those that items of the type don't have couldn't be filled in either
	ids := make([]string, 0, len(fields))
	for _, field := range fields {
		if field.AppliesTo(input.TypeID) {
			ids = append(ids, field.ID)
		}
	}

	held := make(map[string]any)
	if itemID != "" {
		var stored []byte
		if err := tx.QueryRowContext(ctx,
			`SELECT custom_fields FROM thunderdome.project_item WHERE id = $1`, itemID,
		).Scan(&stored); err != nil {
			return nil, input, fmt.Errorf("get item custom fields error: %w", err)
		}
		if err := json.Unmarshal(stored, &held); err != nil {
			return nil, input, fmt.Errorf("read item custom fields error: %w", err)
		}
	}
	for id, value := range input.CustomFields {
		held[id] = value
	}
	input.CustomFields = held

	return workflow.WithKnownCustomFields(ids), input, nil
}

// checkWorkflowCustomFields confirms that the custom fields a workflow requires are ones its scope has
func checkWorkflowCustomFields(ctx context.Context, tx *sql.Tx, c chain, workflow thunderdome.ItemWorkflow) error {
	var wanted []string
	for _, req := range workflow.Requirements {
		for _, field := range req.Fields {
			if id, ok := thunderdome.ParseCustomFieldRef(field); ok {
				wanted = append(wanted, id)
			}
		}
	}
	if len(wanted) == 0 {
		return nil
	}

	fields, err := scopeCustomFields(ctx, tx, c)
	if err != nil {
		return err
	}
	for _, id := range wanted {
		if !slices.ContainsFunc(fields, func(field *thunderdome.CustomField) bool { return field.ID == id }) {
			return thunderdome.ErrItemWorkflowInvalid
		}
	}

	return nil
}

// checkWorkflow confirms an item may enter the status, by the workflow of its type and the definition of done the
// project holds it to. A new item has no criteria ticked to speak of, so only the workflow applies when creating one.
func (s *Service) checkWorkflow(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	fromStatusID string, toStatusID string, input thunderdome.ItemInput,
) error {
	if fromStatusID == toStatusID {
		return nil
	}
	if err := s.checkWorkflowRules(ctx, tx, projectID, itemID, fromStatusID, toStatusID, input); err != nil {
		return err
	}
	if itemID == "" {
		return nil
	}

	return checkDefinitionDone(ctx, tx, projectID, itemID, toStatusID)
}
