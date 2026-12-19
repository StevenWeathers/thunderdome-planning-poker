package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// onboardingOwnerColumn is the column that names the owner of a template, and the owner's ID
func onboardingOwnerColumn(owner thunderdome.OnboardingOwner) (string, string, error) {
	switch {
	case owner.TeamID != "":
		return "team_id", owner.TeamID, nil
	case owner.DepartmentID != "":
		return "department_id", owner.DepartmentID, nil
	case owner.OrganizationID != "":
		return "organization_id", owner.OrganizationID, nil
	}

	return "", "", thunderdome.ErrOnboardingInvalid
}

// onboardingTemplateColumns are what a template is read with, the scope being that of its owner
const onboardingTemplateColumns = `t.id, t.name, t.description, t.steps, t.auto_start,
	CASE WHEN t.team_id IS NOT NULL THEN 'team' WHEN t.department_id IS NOT NULL THEN 'department'
		ELSE 'organization' END, t.created_at, t.updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOnboardingTemplate(row rowScanner) (*thunderdome.OnboardingTemplate, error) {
	template := &thunderdome.OnboardingTemplate{}
	var steps []byte
	if err := row.Scan(&template.ID, &template.Name, &template.Description, &steps, &template.AutoStart,
		&template.Scope, &template.CreatedAt, &template.UpdatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(steps, &template.Steps); err != nil {
		return nil, fmt.Errorf("onboarding template steps decode error: %w", err)
	}
	if template.Steps == nil {
		template.Steps = make([]*thunderdome.OnboardingTemplateStep, 0)
	}

	return template, nil
}

func (d *Service) queryOnboardingTemplates(ctx context.Context, query string, args ...any,
) ([]*thunderdome.OnboardingTemplate, error) {
	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("onboarding templates query error: %w", err)
	}
	defer rows.Close()

	templates := make([]*thunderdome.OnboardingTemplate, 0)
	for rows.Next() {
		template, err := scanOnboardingTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("onboarding templates scan error: %w", err)
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("onboarding templates rows error: %w", err)
	}

	return templates, nil
}

// OnboardingTemplateList gets the templates an owner made, by name
func (d *Service) OnboardingTemplateList(ctx context.Context, owner thunderdome.OnboardingOwner,
) ([]*thunderdome.OnboardingTemplate, error) {
	column, id, err := onboardingOwnerColumn(owner)
	if err != nil {
		return nil, err
	}

	return d.queryOnboardingTemplates(ctx,
		`SELECT `+onboardingTemplateColumns+` FROM thunderdome.onboarding_template t
		WHERE t.`+column+` = $1 ORDER BY lower(t.name), t.id`, id)
}

// onboardingTemplateAppliesTo is the condition that the template t is one the team tm, whose department is dep, may
// start: one of its own, its department's or its organization's
const onboardingTemplateAppliesTo = `(t.team_id = tm.id OR t.department_id = tm.department_id
	OR t.organization_id = COALESCE(tm.organization_id, dep.organization_id))`

// OnboardingTemplatesForTeam gets the templates a team can start, its own and those of its department and
// organization, by name
func (d *Service) OnboardingTemplatesForTeam(ctx context.Context, teamID string,
) ([]*thunderdome.OnboardingTemplate, error) {
	return d.queryOnboardingTemplates(ctx,
		`SELECT `+onboardingTemplateColumns+` FROM thunderdome.onboarding_template t
		JOIN thunderdome.team tm ON tm.id = $1
		LEFT JOIN thunderdome.organization_department dep ON dep.id = tm.department_id
		WHERE `+onboardingTemplateAppliesTo+` ORDER BY lower(t.name), t.id`, teamID)
}

func onboardingTemplateError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return thunderdome.ErrOnboardingNotFound
	}

	return err
}

// OnboardingTemplateCreate makes a template for an owner. The input must be normalized.
func (d *Service) OnboardingTemplateCreate(ctx context.Context, owner thunderdome.OnboardingOwner,
	input thunderdome.OnboardingTemplateInput,
) (*thunderdome.OnboardingTemplate, error) {
	column, id, err := onboardingOwnerColumn(owner)
	if err != nil {
		return nil, err
	}
	steps, err := json.Marshal(input.Steps)
	if err != nil {
		return nil, fmt.Errorf("onboarding template steps encode error: %w", err)
	}

	var count int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.onboarding_template WHERE `+column+` = $1`, id).Scan(&count); err != nil {
		return nil, fmt.Errorf("onboarding template count query error: %w", err)
	}
	if count >= thunderdome.OnboardingMaxTemplates {
		return nil, thunderdome.ErrOnboardingLimitReached
	}

	template, err := scanOnboardingTemplate(d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.onboarding_template AS t (`+column+`, name, description, steps, auto_start)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+onboardingTemplateColumns,
		id, input.Name, input.Description, steps, input.AutoStart))
	if err != nil {
		return nil, fmt.Errorf("onboarding template create query error: %w", onboardingTemplateError(err))
	}

	return template, nil
}

// OnboardingTemplateUpdate changes a template of an owner, which checklists already started are not
func (d *Service) OnboardingTemplateUpdate(ctx context.Context, owner thunderdome.OnboardingOwner, templateID string,
	input thunderdome.OnboardingTemplateInput,
) (*thunderdome.OnboardingTemplate, error) {
	column, id, err := onboardingOwnerColumn(owner)
	if err != nil {
		return nil, err
	}
	steps, err := json.Marshal(input.Steps)
	if err != nil {
		return nil, fmt.Errorf("onboarding template steps encode error: %w", err)
	}

	template, err := scanOnboardingTemplate(d.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.onboarding_template AS t
		SET name = $3, description = $4, steps = $5, auto_start = $6, updated_at = CURRENT_TIMESTAMP
		WHERE t.`+column+` = $1 AND t.id = $2 RETURNING `+onboardingTemplateColumns,
		id, templateID, input.Name, input.Description, steps, input.AutoStart))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOnboardingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("onboarding template update query error: %w", err)
	}

	return template, nil
}

// OnboardingTemplateDelete removes a template of an owner, which checklists already started are kept without
func (d *Service) OnboardingTemplateDelete(ctx context.Context, owner thunderdome.OnboardingOwner, templateID string,
) error {
	column, id, err := onboardingOwnerColumn(owner)
	if err != nil {
		return err
	}

	res, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.onboarding_template WHERE `+column+` = $1 AND id = $2`, id, templateID)
	if err != nil {
		return fmt.Errorf("onboarding template delete query error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrOnboardingNotFound
	}

	return nil
}

// onboardingColumns are what a checklist is read with. The steps are counted, the member, buddy and who started it
// being those of the aliases mem, bud and sb.
var onboardingColumns = `o.id, o.team_id, tm.name, COALESCE(COALESCE(tm.organization_id, dep.organization_id)::text, ''),
	COALESCE(tm.department_id::text, ''), o.title, COALESCE(o.template_id::text, ''),
	` + parkingLotUser("mem") + `, ` + parkingLotUser("bud") + `, ` + parkingLotUser("sb") + `,
	o.started_at, o.completed_at,
	(SELECT count(*) FROM thunderdome.onboarding_step s WHERE s.onboarding_id = o.id),
	(SELECT count(*) FROM thunderdome.onboarding_step s WHERE s.onboarding_id = o.id AND s.done_at IS NOT NULL),
	(SELECT count(*) FROM thunderdome.onboarding_step s
		WHERE s.onboarding_id = o.id AND s.done_at IS NULL AND s.due_on < CURRENT_DATE)`

const onboardingFrom = ` FROM thunderdome.onboarding o
	JOIN thunderdome.team tm ON tm.id = o.team_id
	LEFT JOIN thunderdome.organization_department dep ON dep.id = tm.department_id
	JOIN thunderdome.users mem ON mem.id = o.user_id
	LEFT JOIN thunderdome.users bud ON bud.id = o.buddy_id
	LEFT JOIN thunderdome.users sb ON sb.id = o.started_by `

func onboardingPerson(id, name, email, avatar, picture string) *thunderdome.OnboardingPerson {
	if id == "" {
		return nil
	}

	return &thunderdome.OnboardingPerson{
		ID: id, Name: name, Avatar: avatar, PictureURL: picture, GravatarHash: db.CreateGravatarHash(email),
	}
}

// queryOnboardings reads the checklists the query gives, with their steps when asked
func (d *Service) queryOnboardings(ctx context.Context, withSteps bool, where string, args ...any,
) ([]*thunderdome.Onboarding, error) {
	rows, err := d.DB.QueryContext(ctx,
		`SELECT `+onboardingColumns+onboardingFrom+where, args...)
	if err != nil {
		return nil, fmt.Errorf("onboarding query error: %w", err)
	}
	defer rows.Close()

	list := make([]*thunderdome.Onboarding, 0)
	byID := map[string]*thunderdome.Onboarding{}
	ids := make([]string, 0)
	for rows.Next() {
		o := &thunderdome.Onboarding{Steps: make([]*thunderdome.OnboardingStep, 0)}
		var mem, bud, sb [5]string
		if err := rows.Scan(&o.ID, &o.TeamID, &o.TeamName, &o.OrganizationID, &o.DepartmentID, &o.Title, &o.TemplateID,
			&mem[0], &mem[1], &mem[2], &mem[3], &mem[4], &bud[0], &bud[1], &bud[2], &bud[3], &bud[4],
			&sb[0], &sb[1], &sb[2], &sb[3], &sb[4], &o.StartedAt, &o.CompletedAt,
			&o.StepsTotal, &o.StepsDone, &o.StepsOverdue); err != nil {
			return nil, fmt.Errorf("onboarding scan error: %w", err)
		}
		o.Member = onboardingPerson(mem[0], mem[1], mem[2], mem[3], mem[4])
		o.Buddy = onboardingPerson(bud[0], bud[1], bud[2], bud[3], bud[4])
		o.StartedBy = onboardingPerson(sb[0], sb[1], sb[2], sb[3], sb[4])
		list = append(list, o)
		byID[o.ID] = o
		ids = append(ids, o.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("onboarding rows error: %w", err)
	}
	rows.Close()

	if !withSteps || len(ids) == 0 {
		return list, nil
	}
	steps, err := d.DB.QueryContext(ctx,
		`SELECT s.onboarding_id, s.id, s.position, s.text, s.link, COALESCE(to_char(s.due_on, 'YYYY-MM-DD'), ''),
			s.done_at, COALESCE(s.done_at IS NULL AND s.due_on < CURRENT_DATE, FALSE),
			COALESCE(s.work_item_id::text, ''), COALESCE(s.project_id::text, ''), `+parkingLotUser("dn")+`
		FROM thunderdome.onboarding_step s LEFT JOIN thunderdome.users dn ON dn.id = s.done_by
		WHERE s.onboarding_id = ANY($1::text[]::uuid[]) ORDER BY s.onboarding_id, s.position`, ids)
	if err != nil {
		return nil, fmt.Errorf("onboarding steps query error: %w", err)
	}
	defer steps.Close()
	for steps.Next() {
		var onboardingID string
		var done [5]string
		step := &thunderdome.OnboardingStep{}
		if err := steps.Scan(&onboardingID, &step.ID, &step.Position, &step.Text, &step.Link, &step.DueOn,
			&step.DoneAt, &step.Overdue, &step.WorkItemID, &step.ProjectID,
			&done[0], &done[1], &done[2], &done[3], &done[4]); err != nil {
			return nil, fmt.Errorf("onboarding steps scan error: %w", err)
		}
		step.Done = step.DoneAt != nil
		step.DoneBy = onboardingPerson(done[0], done[1], done[2], done[3], done[4])
		byID[onboardingID].Steps = append(byID[onboardingID].Steps, step)
	}
	if err := steps.Err(); err != nil {
		return nil, fmt.Errorf("onboarding steps rows error: %w", err)
	}

	return list, nil
}

// OnboardingList gets the checklists in progress of a team, the longest running first. Unless all is set, those that
// concern the person: theirs, or one they are the buddy of.
func (d *Service) OnboardingList(ctx context.Context, teamID string, userID string, all bool,
) ([]*thunderdome.Onboarding, error) {
	where := `WHERE o.team_id = $1 AND o.completed_at IS NULL`
	args := []any{teamID}
	if !all {
		where += ` AND (o.user_id = $2 OR o.buddy_id = $2)`
		args = append(args, userID)
	}

	return d.queryOnboardings(ctx, true, where+` ORDER BY o.started_at, o.id`, args...)
}

// OnboardingListForUser gets the checklists in progress of a person across teams, as the member or as the buddy
func (d *Service) OnboardingListForUser(ctx context.Context, userID string) ([]*thunderdome.Onboarding, error) {
	return d.queryOnboardings(ctx, true,
		`WHERE o.completed_at IS NULL AND (o.user_id = $1 OR o.buddy_id = $1)
			AND EXISTS (SELECT 1 FROM thunderdome.active_team_user m WHERE m.team_id = o.team_id AND m.user_id = $1)
		ORDER BY o.started_at, o.id`, userID)
}

// OnboardingGet gets a checklist of a team with its steps
func (d *Service) OnboardingGet(ctx context.Context, teamID string, onboardingID string,
) (*thunderdome.Onboarding, error) {
	list, err := d.queryOnboardings(ctx, true, `WHERE o.team_id = $1 AND o.id = $2`, teamID, onboardingID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, thunderdome.ErrOnboardingNotFound
	}

	return list[0], nil
}

// onboardingStartTx starts a checklist from a template in a transaction, giving its ID
func onboardingStartTx(ctx context.Context, tx *sql.Tx, teamID string, userID string, buddyID string, startedBy string,
	templateID string, title string, steps []*thunderdome.OnboardingTemplateStep,
) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.onboarding (team_id, user_id, buddy_id, template_id, title, started_by)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, NULLIF($6, '')::uuid) RETURNING id`,
		teamID, userID, buddyID, templateID, title, startedBy).Scan(&id)
	if err != nil {
		return "", err
	}

	for position, step := range steps {
		var dueOffset *int
		if step.DueOffsetDays > 0 {
			dueOffset = &step.DueOffsetDays
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.onboarding_step (onboarding_id, position, text, link, due_on)
			VALUES ($1, $2, $3, $4, CASE WHEN $5::int IS NULL THEN NULL ELSE CURRENT_DATE + $5::int END)`,
			id, position, step.Text, step.Link, dueOffset); err != nil {
			return "", fmt.Errorf("onboarding step insert error: %w", err)
		}
	}

	return id, nil
}

// OnboardingStart starts a checklist for a member of a team from a template the team can use. The buddy, if there is
// one, must be on the team too, and be someone else.
func (d *Service) OnboardingStart(ctx context.Context, teamID string, startedBy string,
	input thunderdome.OnboardingStartInput,
) (*thunderdome.Onboarding, error) {
	if input.BuddyID == input.UserID {
		return nil, thunderdome.ErrOnboardingInvalid
	}

	var members int
	wanted := []string{input.UserID}
	if input.BuddyID != "" {
		wanted = append(wanted, input.BuddyID)
	}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.active_team_user WHERE team_id = $1 AND user_id = ANY($2::text[]::uuid[])`,
		teamID, wanted).Scan(&members); err != nil {
		return nil, fmt.Errorf("onboarding members query error: %w", err)
	}
	if members != len(wanted) {
		return nil, thunderdome.ErrOnboardingNotTeamMember
	}

	template, err := scanOnboardingTemplate(d.DB.QueryRowContext(ctx,
		`SELECT `+onboardingTemplateColumns+` FROM thunderdome.onboarding_template t
		JOIN thunderdome.team tm ON tm.id = $1
		LEFT JOIN thunderdome.organization_department dep ON dep.id = tm.department_id
		WHERE t.id = $2 AND `+onboardingTemplateAppliesTo, teamID, input.TemplateID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOnboardingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("onboarding template query error: %w", err)
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("onboarding start begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	id, err := onboardingStartTx(ctx, tx, teamID, input.UserID, input.BuddyID, startedBy, template.ID, template.Name,
		template.Steps)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, thunderdome.ErrOnboardingAlreadyStarted
	}
	if err != nil {
		return nil, fmt.Errorf("onboarding start query error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("onboarding start commit error: %w", err)
	}

	return d.OnboardingGet(ctx, teamID, id)
}

// onboardingAutoStart starts the checklists of the templates that start themselves for a member who joined a team.
// What goes wrong is logged, as the member did join.
func (d *Service) onboardingAutoStart(ctx context.Context, teamID string, userID string) {
	templates, err := d.queryOnboardingTemplates(ctx,
		`SELECT `+onboardingTemplateColumns+` FROM thunderdome.onboarding_template t
		JOIN thunderdome.team tm ON tm.id = $1
		LEFT JOIN thunderdome.organization_department dep ON dep.id = tm.department_id
		WHERE t.auto_start AND `+onboardingTemplateAppliesTo+` ORDER BY t.created_at, t.id`, teamID)
	if err != nil || len(templates) == 0 {
		if err != nil {
			d.Logger.Ctx(ctx).Error("onboarding auto start templates error", zap.Error(err),
				zap.String("team_id", teamID))
		}
		return
	}

	for _, template := range templates {
		if err := d.autoStartTemplate(ctx, teamID, userID, template); err != nil {
			d.Logger.Ctx(ctx).Error("onboarding auto start error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("template_id", template.ID))
		}
	}
}

func (d *Service) autoStartTemplate(ctx context.Context, teamID string, userID string,
	template *thunderdome.OnboardingTemplate,
) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = onboardingStartTx(ctx, tx, teamID, userID, "", "", template.ID, template.Name, template.Steps)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

// OnboardingSetStep checks a step of a checklist off, or puts it back. The checklist is complete when every step is
// checked, and is in progress again when one is put back.
func (d *Service) OnboardingSetStep(ctx context.Context, teamID string, onboardingID string, stepID string,
	done bool, userID string,
) (*thunderdome.Onboarding, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("onboarding step begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the checklist row is locked, so that two people checking the last steps both see the other's
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.onboarding WHERE team_id = $1 AND id = $2 FOR UPDATE`, teamID, onboardingID,
	).Scan(&locked); errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrOnboardingNotFound
	} else if err != nil {
		return nil, fmt.Errorf("onboarding step lock error: %w", err)
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.onboarding_step
		SET done_at = CASE WHEN $3 THEN COALESCE(done_at, CURRENT_TIMESTAMP) END,
			done_by = CASE WHEN $3 THEN COALESCE(done_by, $4::uuid) END
		WHERE onboarding_id = $1 AND id = $2`, onboardingID, stepID, done, userID)
	if err != nil {
		return nil, fmt.Errorf("onboarding step update error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, thunderdome.ErrOnboardingNotFound
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.onboarding o
		SET completed_at = CASE WHEN NOT EXISTS (
				SELECT 1 FROM thunderdome.onboarding_step s WHERE s.onboarding_id = o.id AND s.done_at IS NULL)
			THEN COALESCE(o.completed_at, CURRENT_TIMESTAMP) END
		WHERE o.id = $1`, onboardingID); err != nil {
		return nil, fmt.Errorf("onboarding complete error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("onboarding step commit error: %w", err)
	}

	return d.OnboardingGet(ctx, teamID, onboardingID)
}

// OnboardingSetStepWorkItem notes the work item made for a step
func (d *Service) OnboardingSetStepWorkItem(ctx context.Context, onboardingID string, stepID string,
	projectID string, itemID string,
) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.onboarding_step SET project_id = $3, work_item_id = $4
		WHERE onboarding_id = $1 AND id = $2`, onboardingID, stepID, projectID, itemID); err != nil {
		return fmt.Errorf("onboarding step work item error: %w", err)
	}

	return nil
}

// OnboardingDelete removes a checklist of a team
func (d *Service) OnboardingDelete(ctx context.Context, teamID string, onboardingID string) error {
	res, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.onboarding WHERE team_id = $1 AND id = $2`, teamID, onboardingID)
	if err != nil {
		return fmt.Errorf("onboarding delete error: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return thunderdome.ErrOnboardingNotFound
	}

	return nil
}
