package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// sprintChoicesLimit is the most sprints offered at once
const sprintChoicesLimit = 1000

// sprintsShown is the condition that the project named by an SQL expression has both sprints and retros on
func sprintsShown(projectID string) string {
	return `NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f WHERE f.project_id = ` + projectID + `
		AND f.feature IN ('` + thunderdome.ProjectFeatureSprints + `', '` + thunderdome.ProjectFeatureRetros + `'))`
}

const sprintChoiceColumns = `sp.id, sp.name, project.id, project.name,
	COALESCE(sp.team_id::text, project.team_id::text, ''),
	CASE WHEN sp.completed_at IS NOT NULL THEN 'completed' WHEN sp.started_at IS NOT NULL THEN 'active'
		ELSE 'planned' END,
	COALESCE(to_char(sp.start_date, 'YYYY-MM-DD'), ''), COALESCE(to_char(sp.end_date, 'YYYY-MM-DD'), ''),
	sp.completed_at`

const sprintChoiceFrom = ` FROM thunderdome.project_sprint sp
	JOIN thunderdome.project ON project.id = sp.project_id`

func scanSprintChoice(row rowScanner, extra ...any) (*thunderdome.SprintChoice, error) {
	c := &thunderdome.SprintChoice{}
	err := row.Scan(append([]any{&c.ID, &c.Name, &c.ProjectID, &c.ProjectName, &c.TeamID, &c.State, &c.StartDate,
		&c.EndDate, &c.CompletedAt}, extra...)...)

	return c, err
}

// ListSprintChoices gets the sprints of the projects the viewer can open that a retro could be linked to, optionally
// those of one team or project: the active ones, then those completed, newest first, then those planned. An empty
// viewer is a global admin. Whether the viewer may only look is left to the caller.
func (s *Service) ListSprintChoices(ctx context.Context, viewerID string, teamID string, projectID string,
) ([]*thunderdome.SprintChoice, error) {
	const team = "NULLIF($2::text, '')::uuid"
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+sprintChoiceColumns+sprintChoiceFrom+`
		WHERE project.archived_at IS NULL AND `+sprintsShown("project.id")+`
			AND ($3::text = '' OR project.id = NULLIF($3::text, '')::uuid)
			AND ($2::text = '' OR sp.team_id = `+team+` OR (sp.team_id IS NULL AND `+TeamProjects(team)+`))
			AND `+OpenTo("$1")+`
		ORDER BY sp.completed_at IS NOT NULL OR sp.started_at IS NULL, sp.completed_at DESC NULLS LAST,
			sp.start_date NULLS LAST, lower(project.name), sp.created_at, sp.id
		LIMIT $4`,
		viewerID, teamID, projectID, sprintChoicesLimit)
	if err != nil {
		return nil, fmt.Errorf("list sprint choices error: %w", err)
	}
	defer rows.Close()

	choices := make([]*thunderdome.SprintChoice, 0)
	for rows.Next() {
		choice, err := scanSprintChoice(rows)
		if err != nil {
			return nil, fmt.Errorf("scan sprint choice error: %w", err)
		}
		choices = append(choices, choice)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sprint choices error: %w", err)
	}

	return choices, nil
}

// GetSprintChoice gets a sprint a retro can be linked to: one of a project that isn't archived and has sprints and
// retros on
func (s *Service) GetSprintChoice(ctx context.Context, sprintID string) (*thunderdome.SprintChoice, error) {
	choice, err := scanSprintChoice(s.DB.QueryRowContext(ctx,
		`SELECT `+sprintChoiceColumns+sprintChoiceFrom+`
		WHERE sp.id = $1 AND project.archived_at IS NULL AND `+sprintsShown("project.id"),
		sprintID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSprintInvalid
	}
	if err != nil {
		return nil, fmt.Errorf("get sprint choice error: %w", err)
	}

	return choice, nil
}

// GetRetroSprint gets the sprint a retro is linked to, nil when it has none, and whether it is to be shown, which it
// isn't while its project has sprints or retros off
func (s *Service) GetRetroSprint(ctx context.Context, retroID string) (*thunderdome.SprintChoice, bool, error) {
	var shown bool
	choice, err := scanSprintChoice(s.DB.QueryRowContext(ctx,
		`SELECT `+sprintChoiceColumns+`, `+sprintsShown("project.id")+sprintChoiceFrom+`
		JOIN thunderdome.project_retro pr ON pr.sprint_id = sp.id
		WHERE pr.retro_id = $1`,
		retroID), &shown)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get retro sprint error: %w", err)
	}

	return choice, shown, nil
}

// SetRetroSprint links the retro to the sprint and its project in place of any sprint it had, an empty sprint clears
// it. The retro stays on the projects it was on.
func (s *Service) SetRetroSprint(ctx context.Context, retroID string, projectID string, sprintID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set retro sprint begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// two changes of one retro's sprint take turns
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM thunderdome.retro WHERE id = $1 FOR NO KEY UPDATE`, retroID); err != nil {
		return fmt.Errorf("lock retro error: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_retro SET sprint_id = NULL WHERE retro_id = $1 AND sprint_id IS NOT NULL`, retroID,
	); err != nil {
		return fmt.Errorf("clear retro sprint error: %w", err)
	}
	if sprintID != "" {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_retro (retro_id, project_id, sprint_id) VALUES ($1, $2, $3)
			ON CONFLICT (retro_id, project_id) DO UPDATE SET sprint_id = EXCLUDED.sprint_id`,
			retroID, projectID, sprintID,
		); err != nil {
			var pgErr *pgconn.PgError
			// the sprint isn't the project's, or has just been deleted
			if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "project_retro_sprint_fkey" {
				return thunderdome.ErrSprintInvalid
			}

			return fmt.Errorf("set retro sprint error: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set retro sprint commit error: %w", err)
	}

	return nil
}
