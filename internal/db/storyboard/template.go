package storyboard

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/fracdex"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const storyboardTemplateColumns = `id, name, description, data, is_public, COALESCE(created_by::text, ''),
	organization_id, team_id, created_at, updated_at`

// GetStoryboardTemplates gets the storyboard templates saved in a scope, both empty meaning the built in ones
func (d *Service) GetStoryboardTemplates(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.StoryboardTemplate, error) {
	return d.queryStoryboardTemplates(ctx,
		`SELECT `+storyboardTemplateColumns+`
		FROM thunderdome.storyboard_template
		WHERE `+personaTemplateScopeCondition+`
		ORDER BY lower(name);`,
		organizationID, teamID,
	)
}

// GetAvailableStoryboardTemplates gets the templates a new storyboard of a team can start from: the built in ones plus
// those of the team and its organization. With no team that is the built in ones. When subscriptions are enabled the
// team and organization templates require an active subscription.
func (d *Service) GetAvailableStoryboardTemplates(ctx context.Context, teamID string, subscriptionsEnabled bool) ([]*thunderdome.StoryboardTemplate, error) {
	return d.queryStoryboardTemplates(ctx,
		`WITH storyboard_team AS (
			SELECT t.id AS team_id, COALESCE(t.organization_id, od.organization_id) AS organization_id
			FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = NULLIF($1, '')::uuid
		),
		subscribed AS (
			SELECT
				NOT $2::boolean OR EXISTS (
					SELECT 1 FROM thunderdome.subscription s, storyboard_team st
					WHERE s.organization_id = st.organization_id AND s.active AND s.expires > CURRENT_TIMESTAMP
				) AS organization,
				NOT $2::boolean OR EXISTS (
					SELECT 1 FROM thunderdome.subscription s, storyboard_team st
					WHERE s.team_id = st.team_id AND s.active AND s.expires > CURRENT_TIMESTAMP
				) AS team
		)
		SELECT `+storyboardTemplateColumns+`
		FROM thunderdome.storyboard_template
		WHERE is_public = true
			OR organization_id = (SELECT st.organization_id FROM storyboard_team st, subscribed s WHERE s.organization)
			OR team_id = (SELECT st.team_id FROM storyboard_team st, subscribed s WHERE s.team OR s.organization)
		-- the most specific templates are listed first
		ORDER BY (team_id IS NULL), is_public, created_at, lower(name);`,
		teamID, subscriptionsEnabled,
	)
}

// CreateStoryboardTemplateFromStoryboard saves the structure of a storyboard as a template in the scope set on the
// template: its goals and columns, color legend, personas and whether it shows a journey
func (d *Service) CreateStoryboardTemplateFromStoryboard(ctx context.Context, storyboardID string, template *thunderdome.StoryboardTemplate) error {
	board, err := d.GetStoryboardByID(storyboardID, "")
	if err != nil {
		return err
	}

	data := thunderdome.StoryboardTemplateData{
		JourneyEnabled: board.Journey != nil && board.Journey.Enabled,
		ColorLegend:    make([]*thunderdome.Color, 0, len(board.ColorLegend)),
		Personas:       make([]*thunderdome.PersonaTemplatePersona, 0, len(board.Personas)),
		Goals:          make([]*thunderdome.StoryboardTemplateGoal, 0, len(board.Goals)),
	}
	data.ColorLegend = append(data.ColorLegend, board.ColorLegend...)
	for _, p := range board.Personas {
		data.Personas = append(data.Personas, &thunderdome.PersonaTemplatePersona{
			Name: p.Name, Role: p.Role, Description: p.Description,
		})
	}
	for _, g := range board.Goals {
		goal := &thunderdome.StoryboardTemplateGoal{
			Name:              g.Name,
			Description:       g.Description,
			DefaultStoryColor: g.DefaultStoryColor,
			Columns:           make([]*thunderdome.StoryboardTemplateColumn, 0, len(g.Columns)),
		}
		activities := make(map[string]int, len(g.Activities))
		for i, a := range g.Activities {
			activities[a.ID] = i + 1
			goal.Activities = append(goal.Activities, a.Name)
		}
		for _, c := range g.Columns {
			column := &thunderdome.StoryboardTemplateColumn{Name: c.Name, DefaultStoryColor: c.DefaultStoryColor}
			if c.ActivityID != nil {
				column.Activity = activities[*c.ActivityID]
			}
			goal.Columns = append(goal.Columns, column)
		}
		if len(goal.Columns) > thunderdome.StoryboardTemplateMaxColumnsPerGoal {
			return thunderdome.ErrStoryboardTemplateTooLarge
		}
		data.Goals = append(data.Goals, goal)
	}
	if len(data.Goals) > thunderdome.StoryboardTemplateMaxGoals || len(data.Personas) > thunderdome.StoryboardTemplateMaxPersonas {
		return thunderdome.ErrStoryboardTemplateTooLarge
	}
	template.Data = data

	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("create storyboard template marshal error: %w", err)
	}
	template.IsPublic = template.OrganizationID == nil && template.TeamID == nil

	if err := d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.storyboard_template (
			name, description, data, is_public, created_by, organization_id, team_id
		)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6, $7)
		RETURNING id, created_at, updated_at;`,
		template.Name, template.Description, string(encoded), template.IsPublic, template.CreatedBy,
		template.OrganizationID, template.TeamID,
	).Scan(&template.ID, &template.CreatedAt, &template.UpdatedAt); err != nil {
		return fmt.Errorf("create storyboard template query error: %w", err)
	}

	return nil
}

// DeleteStoryboardTemplate removes a template from a scope, storyboards made from it are kept as they are
func (d *Service) DeleteStoryboardTemplate(ctx context.Context, organizationID string, teamID string, templateID string) error {
	if !isUUID(templateID) {
		return thunderdome.ErrStoryboardTemplateNotFound
	}
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.storyboard_template WHERE `+personaTemplateScopeCondition+` AND id = $3;`,
		organizationID, teamID, templateID,
	)
	if err != nil {
		return fmt.Errorf("delete storyboard template query error: %w", err)
	}
	if count, err := result.RowsAffected(); err == nil && count == 0 {
		return thunderdome.ErrStoryboardTemplateNotFound
	}

	return nil
}

// ApplyStoryboardTemplate adds the goals, columns and personas of a template that is available to the team to a
// storyboard, and turns its journey on when the template has one. The template's color legend is used when useLegend
// is set.
func (d *Service) ApplyStoryboardTemplate(ctx context.Context, storyboardID string, teamID string, templateID string, subscriptionsEnabled bool, useLegend bool) error {
	templates, err := d.GetAvailableStoryboardTemplates(ctx, teamID, subscriptionsEnabled)
	if err != nil {
		return err
	}
	var template *thunderdome.StoryboardTemplate
	for _, t := range templates {
		if t.ID == templateID {
			template = t
			break
		}
	}
	if template == nil {
		return thunderdome.ErrStoryboardTemplateNotFound
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("apply storyboard template begin transaction error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	goalKey := ""
	for _, g := range template.Data.Goals {
		goalKey, err = fracdex.KeyBetween(goalKey, "")
		if err != nil {
			return fmt.Errorf("apply storyboard template goal order error: %w", err)
		}
		var goalID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order, default_story_color, description)
			VALUES ($1, $2, $3, $4, $5) RETURNING id;`,
			storyboardID, g.Name, goalKey, g.DefaultStoryColor, g.Description,
		).Scan(&goalID); err != nil {
			return fmt.Errorf("apply storyboard template goal error: %w", err)
		}

		activityIDs := make([]string, len(g.Activities))
		for i, name := range g.Activities {
			if err := tx.QueryRowContext(ctx,
				`INSERT INTO thunderdome.storyboard_activity (storyboard_id, name) VALUES ($1, $2) RETURNING id;`,
				storyboardID, name,
			).Scan(&activityIDs[i]); err != nil {
				return fmt.Errorf("apply storyboard template activity error: %w", err)
			}
		}

		columnKey := ""
		for _, c := range g.Columns {
			var activityID any
			if c.Activity > 0 && c.Activity <= len(activityIDs) {
				activityID = activityIDs[c.Activity-1]
			}
			columnKey, err = fracdex.KeyBetween(columnKey, "")
			if err != nil {
				return fmt.Errorf("apply storyboard template column order error: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order, default_story_color, activity_id)
				VALUES ($1, $2, $3, $4, $5, $6);`,
				storyboardID, goalID, c.Name, columnKey, c.DefaultStoryColor, activityID,
			); err != nil {
				return fmt.Errorf("apply storyboard template column error: %w", err)
			}
		}
	}

	for _, p := range template.Data.Personas {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.storyboard_persona (storyboard_id, name, role, description)
			VALUES ($1, $2, $3, $4) ON CONFLICT (storyboard_id, name) DO NOTHING;`,
			storyboardID, p.Name, p.Role, p.Description,
		); err != nil {
			return fmt.Errorf("apply storyboard template persona error: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.storyboard SET journey_enabled = $2, updated_date = NOW() WHERE id = $1;`,
		storyboardID, template.Data.JourneyEnabled,
	); err != nil {
		return fmt.Errorf("apply storyboard template journey error: %w", err)
	}

	if useLegend && len(template.Data.ColorLegend) > 0 {
		legend, err := buildStoryboardColorLegendJSON(template.Data.ColorLegend)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.storyboard SET color_legend = $2, updated_date = NOW() WHERE id = $1;`,
			storyboardID, legend,
		); err != nil {
			return fmt.Errorf("apply storyboard template legend error: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("apply storyboard template commit error: %w", err)
	}

	return nil
}

func (d *Service) queryStoryboardTemplates(ctx context.Context, query string, args ...any) ([]*thunderdome.StoryboardTemplate, error) {
	templates := make([]*thunderdome.StoryboardTemplate, 0)

	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get storyboard templates query error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		t := &thunderdome.StoryboardTemplate{}
		var data []byte
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Description, &data, &t.IsPublic, &t.CreatedBy,
			&t.OrganizationID, &t.TeamID, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("get storyboard templates scan error: %w", err)
		}
		if err := json.Unmarshal(data, &t.Data); err != nil {
			return nil, fmt.Errorf("get storyboard templates unmarshal error: %w", err)
		}
		if t.Data.ColorLegend == nil {
			t.Data.ColorLegend = make([]*thunderdome.Color, 0)
		}
		if t.Data.Personas == nil {
			t.Data.Personas = make([]*thunderdome.PersonaTemplatePersona, 0)
		}
		if t.Data.Goals == nil {
			t.Data.Goals = make([]*thunderdome.StoryboardTemplateGoal, 0)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard templates rows error: %w", err)
	}

	return templates, nil
}
