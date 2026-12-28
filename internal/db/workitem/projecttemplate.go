package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// templateStatusLimit starts the key of a status in the limits of a template's board
const templateStatusLimit = "status:"

// projectImages matches the images of a project in rich text, which a template leaves out
var projectImages = regexp.MustCompile(`(?i)<img[^>]*/api/projects/[0-9a-f-]{36}/images/[^>]*>`)

// templateOwner is the organization, department or team that a project's templates belong to: the most specific of
// those that own the project
func templateOwner(scope thunderdome.ItemScope) thunderdome.ItemScope {
	switch {
	case scope.TeamID != "":
		return thunderdome.ItemScope{TeamID: scope.TeamID}
	case scope.DepartmentID != "":
		return thunderdome.ItemScope{DepartmentID: scope.DepartmentID}
	default:
		return thunderdome.ItemScope{OrganizationID: scope.OrganizationID}
	}
}

// ownerArgs are the organization, department and team columns of a template owned by the scope
func ownerArgs(scope thunderdome.ItemScope) []any {
	null := func(id string) any {
		if id == "" {
			return nil
		}

		return id
	}

	return []any{null(scope.OrganizationID), null(scope.DepartmentID), null(scope.TeamID)}
}

// ownedTemplate matches the templates owned by exactly the scope, whose columns are the three parameters from first
func ownedTemplate(first int) string {
	return fmt.Sprintf(`t.organization_id IS NOT DISTINCT FROM $%d::uuid AND t.department_id IS NOT DISTINCT FROM $%d::uuid
		AND t.team_id IS NOT DISTINCT FROM $%d::uuid`, first, first+1, first+2)
}

// templateAvailable matches the templates of the organization, department and team named by parameters $1 to $3
func templateAvailable() string {
	return `(t.organization_id = NULLIF($1, '')::uuid OR t.department_id = NULLIF($2, '')::uuid
		OR t.team_id = NULLIF($3, '')::uuid)`
}

const projectTemplateColumns = `t.id, t.name, t.item_count, t.created_at, t.updated_at, COALESCE(t.content->'disabledFeatures', '[]'),
	CASE WHEN t.team_id IS NOT NULL THEN 3 WHEN t.department_id IS NOT NULL THEN 2 ELSE 1 END`

func projectTemplateWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrProjectTemplateExists
	}

	return fmt.Errorf("%s error: %w", action, err)
}

// scanProjectTemplate reads a template, which is inherited when its owner is above the level given
func scanProjectTemplate(row interface{ Scan(dest ...any) error }, level int) (*thunderdome.ProjectTemplate, error) {
	t := &thunderdome.ProjectTemplate{}
	var owner int
	var features []byte
	if err := row.Scan(&t.ID, &t.Name, &t.ItemCount, &t.CreatedAt, &t.UpdatedAt, &features, &owner); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(features, &t.DisabledFeatures); err != nil {
		return nil, err
	}
	if t.DisabledFeatures == nil {
		t.DisabledFeatures = make([]string, 0)
	}
	t.Inherited = owner < level

	return t, nil
}

// ListProjectTemplates gets the templates available to the scope: its own and those of its parents, by name
func (s *Service) ListProjectTemplates(ctx context.Context, scope thunderdome.ItemScope,
) ([]*thunderdome.ProjectTemplate, error) {
	c, err := resolveScope(ctx, s.DB, scope)
	if errors.Is(err, thunderdome.ErrItemLookupNotFound) {
		return nil, thunderdome.ErrProjectTemplateNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+projectTemplateColumns+` FROM thunderdome.project_template t
		WHERE `+templateAvailable()+` ORDER BY lower(t.name), t.id`, c.args()[:3]...)
	if err != nil {
		return nil, fmt.Errorf("list project templates error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.ProjectTemplate, 0)
	for rows.Next() {
		t, err := scanProjectTemplate(rows, c.level)
		if err != nil {
			return nil, fmt.Errorf("scan project template error: %w", err)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project templates error: %w", err)
	}

	return templates, nil
}

// CreateProjectTemplate saves the setup of a project as a template of the organization, department or team that owns
// it. The input must be normalized.
func (s *Service) CreateProjectTemplate(ctx context.Context, projectID string, userID string,
	input thunderdome.ProjectTemplateInput,
) (*thunderdome.ProjectTemplate, error) {
	scope, err := projectScope(ctx, s.DB, projectID)
	if err != nil {
		return nil, err
	}

	content, count, err := s.snapshotProject(ctx, projectID, input.ItemIDs)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("encode project template error: %w", err)
	}

	row := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_template AS t (organization_id, department_id, team_id, name, content,
			item_count, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::uuid)
		RETURNING `+projectTemplateColumns,
		append(ownerArgs(templateOwner(scope)), input.Name, raw, count, userID)...)
	template, err := scanProjectTemplate(row, 0)
	if err != nil {
		return nil, projectTemplateWriteError("create project template", err)
	}

	return template, nil
}

// ReplaceProjectTemplate saves the setup of a project over a template, which has to belong to the project's owner
func (s *Service) ReplaceProjectTemplate(ctx context.Context, projectID string, templateID string,
	input thunderdome.ProjectTemplateInput,
) (*thunderdome.ProjectTemplate, error) {
	scope, err := projectScope(ctx, s.DB, projectID)
	if err != nil {
		return nil, err
	}

	content, count, err := s.snapshotProject(ctx, projectID, input.ItemIDs)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("encode project template error: %w", err)
	}

	row := s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.project_template t SET content = $5, item_count = $6, updated_at = NOW()
		WHERE t.id = $1 AND `+ownedTemplate(2)+`
		RETURNING `+projectTemplateColumns,
		append(append([]any{templateID}, ownerArgs(templateOwner(scope))...), raw, count)...)
	template, err := scanProjectTemplate(row, 0)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrProjectTemplateNotFound
	}
	if err != nil {
		return nil, projectTemplateWriteError("replace project template", err)
	}

	return template, nil
}

// UpdateProjectTemplate renames a template the scope owns
func (s *Service) UpdateProjectTemplate(ctx context.Context, scope thunderdome.ItemScope, templateID string,
	name string,
) (*thunderdome.ProjectTemplate, error) {
	row := s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.project_template t SET name = $5, updated_at = NOW()
		WHERE t.id = $1 AND `+ownedTemplate(2)+`
		RETURNING `+projectTemplateColumns,
		append(append([]any{templateID}, ownerArgs(templateOwner(scope))...), name)...)
	template, err := scanProjectTemplate(row, 0)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrProjectTemplateNotFound
	}
	if err != nil {
		return nil, projectTemplateWriteError("update project template", err)
	}

	return template, nil
}

// DeleteProjectTemplate removes a template the scope owns. The projects made from it are left as they are.
func (s *Service) DeleteProjectTemplate(ctx context.Context, scope thunderdome.ItemScope, templateID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_template t WHERE t.id = $1 AND `+ownedTemplate(2),
		append([]any{templateID}, ownerArgs(templateOwner(scope))...)...)
	if err != nil {
		return fmt.Errorf("delete project template error: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return thunderdome.ErrProjectTemplateNotFound
	}

	return nil
}

// snapshotProject reads the setup of a project, with the sample work items asked for or all those unarchived, and how
// many items that is
func (s *Service) snapshotProject(ctx context.Context, projectID string, itemIDs []string,
) (*thunderdome.ProjectTemplateContent, int, error) {
	content := &thunderdome.ProjectTemplateContent{Version: thunderdome.ProjectTemplateVersion}
	scope := thunderdome.ItemScope{ProjectID: projectID}

	disabled, err := disabledFeatures(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}
	content.DisabledFeatures = disabled
	err = s.DB.QueryRowContext(ctx,
		`SELECT sprint_weeks, cycle_weeks, cooldown_weeks, big_appetite_weeks, small_appetite_weeks
		FROM thunderdome.project_setting WHERE project_id = $1`, projectID,
	).Scan(&content.SprintWeeks, &content.CycleWeeks, &content.CooldownWeeks, &content.BigAppetiteWeeks, &content.SmallAppetiteWeeks)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, fmt.Errorf("get project sprint settings error: %w", err)
	}

	lookups, err := s.GetItemLookups(ctx, scope)
	if errors.Is(err, thunderdome.ErrItemLookupNotFound) {
		return nil, 0, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return nil, 0, err
	}
	keys := make(map[string]string)
	own := func(entries []*thunderdome.ItemLookup, hidden *[]string) []thunderdome.TemplateLookup {
		result := make([]thunderdome.TemplateLookup, 0)
		*hidden = make([]string, 0)
		for _, e := range entries {
			keys[e.ID] = e.Key
			if e.Hidden && !e.HiddenByParent {
				*hidden = append(*hidden, e.Key)
			}
			if !e.IsGlobal && !e.Inherited {
				result = append(result, thunderdome.TemplateLookup{
					Name: e.Name, Description: e.Description, Color: e.Color, SortOrder: e.SortOrder,
					Category: e.Category, NotDelivered: e.NotDelivered,
				})
			}
		}

		return result
	}
	content.Types = own(lookups.Types, &content.Hidden.Types)
	content.Statuses = own(lookups.Statuses, &content.Hidden.Statuses)
	content.Priorities = own(lookups.Priorities, &content.Hidden.Priorities)

	workflows, err := s.GetItemWorkflows(ctx, scope)
	if err != nil {
		return nil, 0, err
	}
	content.Workflows = make([]thunderdome.TemplateWorkflow, 0)
	for _, w := range workflows {
		if w.Inherited {
			continue
		}
		workflow := thunderdome.TemplateWorkflow{
			Type: keys[w.TypeID], Transitions: make([]thunderdome.TemplateTransition, 0),
			Requirements: make([]thunderdome.TemplateRequirement, 0),
		}
		for _, t := range w.Transitions {
			workflow.Transitions = append(workflow.Transitions,
				thunderdome.TemplateTransition{From: keys[t.FromStatusID], To: keys[t.ToStatusID]})
		}
		for _, r := range w.Requirements {
			workflow.Requirements = append(workflow.Requirements,
				thunderdome.TemplateRequirement{Status: keys[r.StatusID], Fields: r.Fields})
		}
		content.Workflows = append(content.Workflows, workflow)
	}

	definition, err := listCriteria(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}
	rules, err := listDefinitionRules(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}
	content.Definition = thunderdome.TemplateDefinition{
		Criteria: make([]thunderdome.TemplateCriterion, 0), Rules: make([]thunderdome.TemplateRule, 0),
	}
	for _, c := range definition {
		content.Definition.Criteria = append(content.Definition.Criteria,
			thunderdome.TemplateCriterion{Kind: c.Kind, Type: keys[c.TypeID], Text: c.Text})
	}
	for _, r := range rules {
		content.Definition.Rules = append(content.Definition.Rules,
			thunderdome.TemplateRule{Kind: r.Kind, Status: keys[r.StatusID], Mode: r.Mode})
	}

	scoring, err := loadScoring(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}
	scoringFields, err := s.projectCustomFields(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}
	content.Scoring = templateScoring(scoring, scoringFields)

	board, err := s.GetBoardSettings(ctx, projectID, "")
	if err != nil {
		return nil, 0, err
	}
	limits, err := s.GetBoardLimits(ctx, projectID, "")
	if err != nil {
		return nil, 0, err
	}
	content.Board = thunderdome.TemplateBoard{
		ColumnMode: board.ColumnMode, HideDoneAfterDays: board.HideDoneAfterDays,
		BlockFullColumns: board.BlockFullColumns != nil && *board.BlockFullColumns,
		BacklogStatuses:  make([]string, 0), Limits: make(map[string]int),
	}
	for _, id := range board.BacklogStatusIDs {
		if key := keys[id]; key != "" {
			content.Board.BacklogStatuses = append(content.Board.BacklogStatuses, key)
		}
	}
	for column, limit := range limits {
		if thunderdome.IsStatusColumn(column) {
			if key := keys[column]; key != "" {
				content.Board.Limits[templateStatusLimit+key] = limit
			}
			continue
		}
		content.Board.Limits[column] = limit
	}

	automation, err := s.GetProjectAutomation(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}
	content.Automation = thunderdome.TemplateAutomation{
		ArchiveDoneAfterDays: automation.ArchiveDoneAfterDays, CloseParentWhenDone: automation.CloseParentWhenDone,
	}

	labels, err := s.ListProjectLabels(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}
	content.Labels = make([]thunderdome.ProjectLabelInput, 0, len(labels))
	for _, l := range labels {
		content.Labels = append(content.Labels, thunderdome.ProjectLabelInput{Name: l.Name, Color: l.Color})
	}

	templates, err := s.ListItemTemplates(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}
	content.ItemTemplates = make([]thunderdome.TemplateItemTemplate, 0, len(templates))
	for _, t := range templates {
		content.ItemTemplates = append(content.ItemTemplates, thunderdome.TemplateItemTemplate{
			Name: t.Name, Type: keys[t.TypeID], Priority: keys[t.PriorityID], TitlePrefix: t.TitlePrefix,
			Description: projectImages.ReplaceAllString(t.Description, ""), Labels: t.Labels,
			StoryPoints: t.StoryPoints, SubItems: t.SubItems, Checklist: t.Checklist, AcceptanceCriteria: t.AcceptanceCriteria, IsForm: t.IsForm, FormIntro: t.FormIntro,
			FormFields: t.FormFields,
		})
	}

	views, err := s.snapshotSharedViews(ctx, projectID, keys)
	if err != nil {
		return nil, 0, err
	}
	content.SharedViews = views

	items, err := s.snapshotItems(ctx, projectID, itemIDs)
	if err != nil {
		return nil, 0, err
	}
	content.Items = items

	content.TestFolders, content.TestCases, err = s.snapshotTests(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}

	return content, len(items), nil
}

// snapshotItems reads the work items a template keeps, parents before the items under them. The parents of the items
// asked for are kept too.
func (s *Service) snapshotItems(ctx context.Context, projectID string, itemIDs []string,
) ([]thunderdome.TemplateItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.id, COALESCE(i.parent_id::text, ''), i.title, COALESCE(i.description, ''), t.type_key,
			st.status_key, COALESCE(p.priority_key, ''), COALESCE(i.story_points, ''),
			COALESCE(i.original_estimate_hours, 0), array_to_json(i.labels), COALESCE(pp.solution, ''),
			COALESCE(pp.rabbit_holes, ''), COALESCE(pp.no_gos, ''), COALESCE(pp.appetite, ''), i.nice_to_have
		FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id
		LEFT JOIN thunderdome.project_item_pitch pp ON pp.item_id = i.id AND t.is_pitch
		JOIN thunderdome.item_status st ON st.id = i.status_id
		LEFT JOIN thunderdome.item_priority p ON p.id = i.priority_id
		WHERE i.project_id = $1 AND i.archived_at IS NULL
		ORDER BY t.hierarchy_level, i.rank`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get template items error: %w", err)
	}
	defer rows.Close()

	type found struct {
		id, parent string
		item       thunderdome.TemplateItem
	}
	var all []found
	parents := make(map[string]string)
	for rows.Next() {
		var f found
		var labels []byte
		if err := rows.Scan(&f.id, &f.parent, &f.item.Title, &f.item.Description, &f.item.Type, &f.item.Status,
			&f.item.Priority, &f.item.StoryPoints, &f.item.OriginalEstimateHours, &labels, &f.item.Solution,
			&f.item.RabbitHoles, &f.item.NoGos, &f.item.Appetite, &f.item.NiceToHave); err != nil {
			return nil, fmt.Errorf("scan template item error: %w", err)
		}
		if err := json.Unmarshal(labels, &f.item.Labels); err != nil {
			return nil, fmt.Errorf("decode template item labels error: %w", err)
		}
		for _, text := range []*string{&f.item.Description, &f.item.Solution, &f.item.RabbitHoles, &f.item.NoGos} {
			*text = projectImages.ReplaceAllString(*text, "")
		}
		parents[f.id] = f.parent
		all = append(all, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get template items error: %w", err)
	}

	keep := make(map[string]bool)
	if len(itemIDs) == 0 {
		for _, f := range all {
			keep[f.id] = true
		}
	}
	for _, id := range itemIDs {
		for id != "" && !keep[id] {
			parent, exists := parents[id]
			if !exists {
				break
			}
			keep[id] = true
			id = parent
		}
	}
	if len(keep) > thunderdome.ProjectTemplateMaxItems {
		return nil, thunderdome.ErrProjectTemplateTooManyItems
	}

	refs := make(map[string]int)
	items := make([]thunderdome.TemplateItem, 0, len(keep))
	for _, f := range all {
		if !keep[f.id] {
			continue
		}
		f.item.Ref = len(items) + 1
		refs[f.id] = f.item.Ref
		// a parent that is archived, and so not kept, leaves the item without one
		f.item.Parent = refs[f.parent]
		if f.item.Labels == nil {
			f.item.Labels = make([]string, 0)
		}
		items = append(items, f.item)
	}

	return items, nil
}

// disabledFeatures lists the features the project has turned off
func disabledFeatures(ctx context.Context, q querier, projectID string) ([]string, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT feature FROM thunderdome.project_disabled_feature WHERE project_id = $1 ORDER BY feature`, projectID)
	if err != nil {
		return nil, fmt.Errorf("get project features error: %w", err)
	}
	defer rows.Close()

	disabled := make([]string, 0)
	for rows.Next() {
		var feature string
		if err := rows.Scan(&feature); err != nil {
			return nil, fmt.Errorf("scan project feature error: %w", err)
		}
		disabled = append(disabled, feature)
	}

	return disabled, rows.Err()
}

// CreateProjectFromTemplate creates the project with the content of a template its owner has, or a parent of its
// owner. The project keeps no link to the template. Everything is made in one transaction, so that a failure leaves
// no project behind. Where subscriptions are used, only a subscribed project may start from a template, unless the
// caller says that is waived.
func (s *Service) CreateProjectFromTemplate(ctx context.Context, p *thunderdome.Project, templateID string,
	userID string, waiveSubscription bool,
) error {
	var owner thunderdome.ItemScope
	if p.OrganizationID != nil {
		owner.OrganizationID = *p.OrganizationID
	}
	if p.DepartmentID != nil {
		owner.DepartmentID = *p.DepartmentID
	}
	if p.TeamID != nil {
		owner.TeamID = *p.TeamID
	}
	c, err := resolveScope(ctx, s.DB, templateOwner(owner))
	if errors.Is(err, thunderdome.ErrItemLookupNotFound) {
		return thunderdome.ErrProjectTemplateNotFound
	}
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin project from template error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var raw []byte
	err = tx.QueryRowContext(ctx,
		`SELECT t.content FROM thunderdome.project_template t WHERE t.id = $4 AND `+templateAvailable(),
		append(c.args()[:3], templateID)...).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrProjectTemplateNotFound
	}
	if err != nil {
		return fmt.Errorf("get project template error: %w", err)
	}
	var content thunderdome.ProjectTemplateContent
	if err := json.Unmarshal(raw, &content); err != nil {
		return fmt.Errorf("decode project template error: %w", err)
	}

	// features the request names win over those of the template
	if p.DisabledFeatures == nil {
		asked := p.EnabledFeatures
		p.DisabledFeatures = slices.DeleteFunc(slices.Clone(content.DisabledFeatures), func(feature string) bool {
			return slices.Contains(asked, feature)
		})
		p.EnabledFeatures = append(thunderdome.OptInFeaturesOn(content.DisabledFeatures), asked...)
	}
	if err := project.InsertProject(ctx, tx, p); err != nil {
		return err
	}
	if !waiveSubscription {
		subscribed, err := s.projectSubscribed(ctx, tx, p.ID)
		if err != nil {
			return err
		}
		if !subscribed {
			return thunderdome.ErrProjectTemplateSubscriptionRequired
		}
	}
	if err := s.applyTemplate(ctx, tx, p.ID, userID, &content); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit project from template error: %w", err)
	}

	return nil
}

// projectSubscribed says whether the project gets the paid features, where subscriptions are used
func (s *Service) projectSubscribed(ctx context.Context, tx *sql.Tx, projectID string) (bool, error) {
	if !s.SubscriptionsEnabled {
		return true, nil
	}

	var subscribed bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = $1 AND `+project.Subscribed()+`)`,
		projectID,
	).Scan(&subscribed); err != nil {
		return false, fmt.Errorf("get project subscription error: %w", err)
	}

	return subscribed, nil
}

// applyTemplate fills a new project with the content of a template. The order matters: the project's own entries
// first, then the work items, and the rules that would turn them away last.
func (s *Service) applyTemplate(ctx context.Context, tx *sql.Tx, projectID string, userID string,
	content *thunderdome.ProjectTemplateContent,
) error {
	custom, err := s.projectSubscribed(ctx, tx, projectID)
	if err != nil {
		return err
	}
	c, err := projectChain(ctx, tx, projectID)
	if err != nil {
		return err
	}
	if custom {
		if err := applyTemplateLookups(ctx, tx, c, content); err != nil {
			return err
		}
	}

	ids, err := s.templateIDs(ctx, tx, projectID)
	if err != nil {
		return err
	}
	if err := applyTemplateLabels(ctx, tx, projectID, content); err != nil {
		return err
	}
	if err := applyTemplateItemTemplates(ctx, tx, projectID, content, ids); err != nil {
		return err
	}
	if err := applyTemplateSharedViews(ctx, tx, projectID, userID, content, ids); err != nil {
		return err
	}
	if err := applyTemplateDefinition(ctx, tx, projectID, content, ids); err != nil {
		return err
	}
	if err := s.applyTemplateScoring(ctx, tx, projectID, content); err != nil {
		return err
	}
	if err := s.applyTemplateItems(ctx, tx, projectID, userID, content, ids); err != nil {
		return err
	}
	if err := applyTemplateTests(ctx, tx, projectID, userID, content); err != nil {
		return err
	}
	if custom {
		if err := applyTemplateHidden(ctx, tx, c, content); err != nil {
			return err
		}
		if err := applyTemplateWorkflows(ctx, tx, c, content); err != nil {
			return err
		}
	}

	return s.applyTemplateSettings(ctx, tx, projectID, content)
}

// templateIDs are the IDs of the entries a project offers, by key
type templateIDs struct {
	types, statuses, priorities map[string]string
}

// templateIDs finds the entries work items of the project can use, which are not the hidden ones
func (s *Service) templateIDs(ctx context.Context, tx *sql.Tx, projectID string) (*templateIDs, error) {
	lookups, err := s.projectLookups(ctx, tx, projectID)
	if err != nil {
		return nil, err
	}
	byKey := func(entries []*thunderdome.ItemLookup) map[string]string {
		ids := make(map[string]string, len(entries))
		for _, e := range entries {
			if !e.Hidden {
				ids[e.Key] = e.ID
			}
		}

		return ids
	}

	return &templateIDs{
		types: byKey(lookups.Types), statuses: byKey(lookups.Statuses), priorities: byKey(lookups.Priorities),
	}, nil
}

// applyTemplateLookups makes the types, statuses and priorities the template's project made for itself, leaving out
// those whose key the new project already has
func applyTemplateLookups(ctx context.Context, tx *sql.Tx, c chain, content *thunderdome.ProjectTemplateContent,
) error {
	if _, err := tx.ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtext('thunderdome.item_lookup'))`,
	); err != nil {
		return fmt.Errorf("lock item lookups error: %w", err)
	}
	existing, err := allLookups(ctx, tx, c)
	if err != nil {
		return err
	}

	for kind, set := range map[thunderdome.ItemLookupKind]struct {
		entries []thunderdome.TemplateLookup
		have    []*thunderdome.ItemLookup
	}{
		thunderdome.ItemLookupType:     {content.Types, existing.Types},
		thunderdome.ItemLookupStatus:   {content.Statuses, existing.Statuses},
		thunderdome.ItemLookupPriority: {content.Priorities, existing.Priorities},
	} {
		t, err := table(kind)
		if err != nil {
			return err
		}
		for _, saved := range set.entries {
			entry := &thunderdome.ItemLookup{
				Name: saved.Name, Description: saved.Description, Color: saved.Color, SortOrder: saved.SortOrder,
				Category: saved.Category, NotDelivered: saved.NotDelivered,
			}
			if err := thunderdome.NormalizeItemLookup(entry); err != nil {
				return err
			}
			if slices.ContainsFunc(set.have, func(e *thunderdome.ItemLookup) bool { return e.Key == entry.Key }) {
				continue
			}
			if err := insertLookup(ctx, tx, c, kind, t, entry); err != nil {
				return err
			}
		}
	}

	return nil
}

func applyTemplateLabels(ctx context.Context, tx *sql.Tx, projectID string,
	content *thunderdome.ProjectTemplateContent,
) error {
	for _, label := range content.Labels {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_label (project_id, name, color) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, projectID, label.Name, label.Color); err != nil {
			return fmt.Errorf("create template label error: %w", err)
		}
	}

	return nil
}

func applyTemplateItemTemplates(ctx context.Context, tx *sql.Tx, projectID string,
	content *thunderdome.ProjectTemplateContent, ids *templateIDs,
) error {
	for _, t := range content.ItemTemplates {
		typeID := ids.types[t.Type]
		// a form needs a type to make its items of
		isForm := t.IsForm && typeID != ""
		// the custom fields of the project this was saved from are not those of this one
		formFields := slices.DeleteFunc(slices.Clone(t.FormFields), func(field string) bool {
			_, custom := thunderdome.ParseCustomFieldRef(field)
			return custom
		})
		// criteria that don't fit the limits are left out, as the rest of a template is
		criteria, err := thunderdome.NormalizeItemAcceptanceCriteria(t.AcceptanceCriteria)
		if err != nil {
			criteria = []thunderdome.ItemAcceptanceCriterionInput{}
		}
		acceptance, err := encodeAcceptanceCriteria(criteria)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_template (project_id, name, type_id, priority_id, title_prefix,
				description, labels, story_points, sub_items, is_form, form_intro, form_fields,
				checklist, acceptance_criteria)
			VALUES ($1, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid, $5, $6, COALESCE($7::text[], '{}'), $8,
				COALESCE($9::text[], '{}'), $10, $11,
				COALESCE($12::text[], '{}'), COALESCE($13::text[], '{}'), $14::jsonb)
			ON CONFLICT DO NOTHING`,
			projectID, t.Name, typeID, ids.priorities[t.Priority], t.TitlePrefix,
			t.Description, t.Labels, t.StoryPoints, t.SubItems, isForm, t.FormIntro, formFields, t.Checklist,
			acceptance,
		); err != nil {
			return fmt.Errorf("create template item template error: %w", err)
		}
	}

	return nil
}

// applyTemplateItems makes the sample work items, each by the same rules as one made by hand. An item whose type the
// project doesn't offer is left out with those under it, a status or priority it doesn't offer becomes the first, or
// none, and one that the workflow of the owner would turn away starts in the first status.
func (s *Service) applyTemplateItems(ctx context.Context, tx *sql.Tx, projectID string, userID string,
	content *thunderdome.ProjectTemplateContent, ids *templateIDs,
) error {
	made := make(map[int]string)
	for _, saved := range content.Items {
		typeID := ids.types[saved.Type]
		if typeID == "" || (saved.Parent != 0 && made[saved.Parent] == "") {
			continue
		}

		input := thunderdome.ItemInput{
			ParentID: made[saved.Parent], Title: saved.Title, Description: saved.Description, TypeID: typeID,
			StatusID: ids.statuses[saved.Status], PriorityID: ids.priorities[saved.Priority],
			StoryPoints: saved.StoryPoints, OriginalEstimateHours: saved.OriginalEstimateHours, Labels: saved.Labels,
			SkipDefaultAssignee: true, ActorID: userID,
		}
		if err := input.Normalize(); err != nil {
			return err
		}

		id, err := s.createItem(ctx, tx, projectID, userID, input)
		var required *thunderdome.ItemFieldsRequiredError
		if errors.As(err, &required) || errors.Is(err, thunderdome.ErrItemTransitionNotAllowed) {
			input.StatusID = ""
			id, err = s.createItem(ctx, tx, projectID, userID, input)
		}
		if err != nil {
			return err
		}
		if saved.Solution != "" || saved.RabbitHoles != "" || saved.NoGos != "" || saved.Appetite != "" {
			if err := writePitch(ctx, tx, id, thunderdome.ItemPitch{
				Solution: s.sanitize(saved.Solution), RabbitHoles: s.sanitize(saved.RabbitHoles),
				NoGos: s.sanitize(saved.NoGos), Appetite: saved.Appetite, State: thunderdome.PitchStateShaping,
			}); err != nil {
				return err
			}
		}
		if saved.NiceToHave {
			if _, err := tx.ExecContext(ctx,
				`UPDATE thunderdome.project_item SET nice_to_have = TRUE WHERE id = $1`, id,
			); err != nil {
				return fmt.Errorf("apply template item nice to have error: %w", err)
			}
		}
		made[saved.Ref] = id
	}

	return nil
}

// entryID finds the ID of the entry with the key
func entryID(entries []*thunderdome.ItemLookup, key string) *thunderdome.ItemLookup {
	index := slices.IndexFunc(entries, func(e *thunderdome.ItemLookup) bool { return e.Key == key })
	if index < 0 {
		return nil
	}

	return entries[index]
}

// applyTemplateHidden hides the entries the template's project hid, those the new project has
func applyTemplateHidden(ctx context.Context, tx *sql.Tx, c chain, content *thunderdome.ProjectTemplateContent,
) error {
	lookups, err := allLookups(ctx, tx, c)
	if err != nil {
		return err
	}

	for kind, set := range map[thunderdome.ItemLookupKind]struct {
		keys    []string
		entries []*thunderdome.ItemLookup
	}{
		thunderdome.ItemLookupType:     {content.Hidden.Types, lookups.Types},
		thunderdome.ItemLookupStatus:   {content.Hidden.Statuses, lookups.Statuses},
		thunderdome.ItemLookupPriority: {content.Hidden.Priorities, lookups.Priorities},
	} {
		t, err := table(kind)
		if err != nil {
			return err
		}
		hid := false
		for _, key := range set.keys {
			entry := entryID(set.entries, key)
			if entry == nil || entry.Hidden {
				continue
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.item_lookup_hidden (`+t.hiddenColumn+`, project_id) VALUES ($1, $2)
				ON CONFLICT DO NOTHING`, entry.ID, c.projectID); err != nil {
				return fmt.Errorf("hide template %s error: %w", kind, err)
			}
			hid = true
		}
		if hid {
			if err := ensureRequired(ctx, tx, c, kind); err != nil {
				return err
			}
		}
	}

	return nil
}

// applyTemplateWorkflows sets the rules the template's project set, those whose type and statuses the new project has
func applyTemplateWorkflows(ctx context.Context, tx *sql.Tx, c chain, content *thunderdome.ProjectTemplateContent,
) error {
	lookups, err := allLookups(ctx, tx, c)
	if err != nil {
		return err
	}
	idOf := func(entries []*thunderdome.ItemLookup, key string) string {
		if entry := entryID(entries, key); entry != nil {
			return entry.ID
		}

		return ""
	}

workflows:
	for _, saved := range content.Workflows {
		workflow := thunderdome.ItemWorkflow{TypeID: idOf(lookups.Types, saved.Type)}
		if workflow.TypeID == "" {
			continue
		}
		for _, t := range saved.Transitions {
			from, to := idOf(lookups.Statuses, t.From), idOf(lookups.Statuses, t.To)
			if from == "" || to == "" {
				continue workflows
			}
			workflow.Transitions = append(workflow.Transitions,
				&thunderdome.ItemWorkflowTransition{FromStatusID: from, ToStatusID: to})
		}
		for _, r := range saved.Requirements {
			status := idOf(lookups.Statuses, r.Status)
			if status == "" {
				continue workflows
			}
			workflow.Requirements = append(workflow.Requirements,
				&thunderdome.ItemWorkflowRequirement{StatusID: status, Fields: r.Fields})
		}
		if err := workflow.Normalize(); err != nil {
			return err
		}
		if err := setWorkflow(ctx, tx, c, workflow); err != nil {
			return err
		}
	}

	return nil
}

// applyTemplateSettings sets how the board is laid out, the limits of its columns and what the project does on its own
func (s *Service) applyTemplateSettings(ctx context.Context, tx *sql.Tx, projectID string,
	content *thunderdome.ProjectTemplateContent,
) error {
	mode := content.Board.ColumnMode
	if mode != thunderdome.BoardColumnModeStatus {
		mode = thunderdome.BoardColumnModeCategory
	}
	boardID, err := resolveBoard(ctx, tx, projectID, "")
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_board SET column_mode = $2, hide_done_after_days = COALESCE($3::int, $4),
			block_full_columns = $5, updated_at = NOW()
		WHERE id = $1`,
		boardID, mode, content.Board.HideDoneAfterDays, thunderdome.BoardHideDoneDefaultDays,
		content.Board.BlockFullColumns,
	); err != nil {
		return fmt.Errorf("set template board settings error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.project_setting (project_id, archive_done_after_days, close_parent_when_done)
		VALUES ($1, $2, $3)
		ON CONFLICT (project_id) DO UPDATE SET archive_done_after_days = EXCLUDED.archive_done_after_days,
			close_parent_when_done = EXCLUDED.close_parent_when_done, updated_at = NOW()`,
		projectID, content.Automation.ArchiveDoneAfterDays, content.Automation.CloseParentWhenDone,
	); err != nil {
		return fmt.Errorf("set template settings error: %w", err)
	}
	if thunderdome.ValidSprintWeeks(content.SprintWeeks) {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_setting SET sprint_weeks = $2 WHERE project_id = $1`, projectID, content.SprintWeeks,
		); err != nil {
			return fmt.Errorf("set template sprint length error: %w", err)
		}
	}
	if thunderdome.ValidCycleWeeks(content.CycleWeeks) {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_setting SET cycle_weeks = $2 WHERE project_id = $1`, projectID, content.CycleWeeks,
		); err != nil {
			return fmt.Errorf("set template cycle length error: %w", err)
		}
	}
	appetites := thunderdome.AppetiteSettings{
		BigAppetiteWeeks: content.BigAppetiteWeeks, SmallAppetiteWeeks: content.SmallAppetiteWeeks,
	}
	if appetites.Valid() {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_setting SET
				big_appetite_weeks = COALESCE(NULLIF($2::int, 0), big_appetite_weeks),
				small_appetite_weeks = COALESCE(NULLIF($3::int, 0), small_appetite_weeks)
			WHERE project_id = $1`,
			projectID, appetites.BigAppetiteWeeks, appetites.SmallAppetiteWeeks,
		); err != nil {
			return fmt.Errorf("apply template appetite settings error: %w", err)
		}
	}
	if thunderdome.ValidCooldownWeeks(content.CooldownWeeks) {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_setting SET cooldown_weeks = $2 WHERE project_id = $1`,
			projectID, content.CooldownWeeks,
		); err != nil {
			return fmt.Errorf("set template cooldown length error: %w", err)
		}
	}

	ids, err := s.templateIDs(ctx, tx, projectID)
	if err != nil {
		return err
	}

	backlog := make([]string, 0, len(content.Board.BacklogStatuses))
	for _, key := range content.Board.BacklogStatuses {
		if id := ids.statuses[key]; id != "" {
			backlog = append(backlog, id)
		}
	}
	if len(backlog) > 0 {
		// a status the new project can't hold back, or the last one to start from, is left as it is
		if err := s.setBacklogStatuses(ctx, tx, projectID, boardID, backlog); err != nil &&
			!errors.Is(err, thunderdome.ErrBoardBacklogStatusInvalid) {
			return err
		}
	}

	for column, limit := range content.Board.Limits {
		query := `INSERT INTO thunderdome.project_board_limit (board_id, category, wip_limit) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`
		target := column
		if key, isStatus := strings.CutPrefix(column, templateStatusLimit); isStatus {
			target = ids.statuses[key]
			if target == "" {
				continue
			}
			query = `INSERT INTO thunderdome.project_board_status_limit (board_id, status_id, wip_limit)
				VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`
		} else if !slices.Contains(thunderdome.BoardColumns, column) {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, boardID, target, limit); err != nil {
			return fmt.Errorf("set template board limit error: %w", err)
		}
	}

	return nil
}

// applyTemplateDefinition gives the project the criteria and rules of the template, those whose type and status the
// project has. It is not a premium feature, so it applies for any project.
func applyTemplateDefinition(ctx context.Context, tx *sql.Tx, projectID string, content *thunderdome.ProjectTemplateContent,
	ids *templateIDs,
) error {
	next := make(map[string]int)
	for _, saved := range content.Definition.Criteria {
		typeID := ids.types[saved.Type]
		if (saved.Type != "" && typeID == "") || !thunderdome.ValidDefinitionKind(saved.Kind) ||
			next[saved.Kind] >= thunderdome.DefinitionMaxCriteria {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_definition_criterion (project_id, kind, type_id, text, position)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5)`, projectID, saved.Kind, typeID, saved.Text, next[saved.Kind],
		); err != nil {
			return fmt.Errorf("apply template criterion error: %w", err)
		}
		next[saved.Kind]++
	}

	rules := make([]*thunderdome.DefinitionRule, 0, len(content.Definition.Rules))
	for _, saved := range content.Definition.Rules {
		rule := &thunderdome.DefinitionRule{Kind: saved.Kind, Mode: saved.Mode}
		if saved.Kind == thunderdome.DefinitionDone {
			if rule.StatusID = ids.statuses[saved.Status]; rule.StatusID == "" {
				continue
			}
		}
		rules = append(rules, rule)
	}
	if thunderdome.NormalizeDefinitionRules(rules) != nil {
		return nil
	}

	return setDefinitionRules(ctx, tx, projectID, rules)
}

// templateViewLookups are the filters of a view that hold the ID of a type, status or priority
var templateViewLookups = []string{"typeId", "statusId", "priorityId"}

// snapshotSharedViews reads the project's shared views for a template. Filters that name the people, sprints, releases,
// parents or custom fields of this project are left out, and a view with nothing left is not kept.
func (s *Service) snapshotSharedViews(ctx context.Context, projectID string, keys map[string]string,
) ([]thunderdome.TemplateView, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+viewColumns+` FROM thunderdome.project_item_view WHERE project_id = $1 AND shared
		ORDER BY lower(name), id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list shared item views error: %w", err)
	}
	defer rows.Close()

	result := make([]thunderdome.TemplateView, 0)
	for rows.Next() {
		v, err := scanView(rows)
		if err != nil {
			return nil, fmt.Errorf("scan shared item view error: %w", err)
		}
		filters := make(map[string]string, len(v.Filters))
		for name, value := range v.Filters {
			switch {
			case slices.Contains(templateViewLookups, name):
				if key := keys[value]; key != "" {
					filters[name] = key
				}
			case slices.Contains(thunderdome.ItemViewLayout, name):
				filters[name] = value
			case name == "assigneeId" || name == "reporterId" || name == "parentId" || name == "releaseId" ||
				name == "sprintId":
			default:
				if _, custom := thunderdome.ParseCustomFieldRef(name); !custom {
					filters[name] = value
				}
			}
		}
		// a layout alone is the list as it is
		input := thunderdome.ItemViewInput{Name: v.Name, Filters: filters}
		if input.Normalize() == nil && hasViewFilter(input.Filters) {
			result = append(result, thunderdome.TemplateView{Name: input.Name, Filters: input.Filters})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list shared item views error: %w", err)
	}

	return result, nil
}

// hasViewFilter says whether a view's values hold a filter and not only how the list is shown
func hasViewFilter(values map[string]string) bool {
	for name := range values {
		if !slices.Contains(thunderdome.ItemViewLayout, name) {
			return true
		}
	}

	return false
}

// applyTemplateSharedViews makes the shared views for the project, kept by the person who made the project. A filter
// whose entry the project doesn't offer is left out, as is a view with nothing left.
func applyTemplateSharedViews(ctx context.Context, tx *sql.Tx, projectID string, userID string,
	content *thunderdome.ProjectTemplateContent, ids *templateIDs,
) error {
	made := 0
	for _, saved := range content.SharedViews {
		if made >= thunderdome.ItemViewMaxShared {
			break
		}
		byName := map[string]map[string]string{"typeId": ids.types, "statusId": ids.statuses, "priorityId": ids.priorities}
		filters := make(map[string]string, len(saved.Filters))
		for name, value := range saved.Filters {
			if lookup, ok := byName[name]; ok {
				if id := lookup[value]; id != "" {
					filters[name] = id
				}
				continue
			}
			filters[name] = value
		}
		input := thunderdome.ItemViewInput{Name: saved.Name, Filters: filters}
		if input.Normalize() != nil || !hasViewFilter(input.Filters) {
			continue
		}
		encoded, err := json.Marshal(input.Filters)
		if err != nil {
			return fmt.Errorf("encode template view error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_view (project_id, user_id, name, shared, filters)
			VALUES ($1, $2, $3, true, $4::jsonb) ON CONFLICT DO NOTHING`,
			projectID, userID, input.Name, string(encoded)); err != nil {
			return fmt.Errorf("create template shared view error: %w", err)
		}
		made++
	}

	return nil
}
