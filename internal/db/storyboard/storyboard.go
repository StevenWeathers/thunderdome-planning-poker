package storyboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// Service represents the storyboard database service
type Service struct {
	DB                  *sql.DB
	Logger              *otelzap.Logger
	AESHashKey          string
	HTMLSanitizerPolicy *bluemonday.Policy
	// ProjectLookups offers the statuses of the project a storyboard belongs to, left unset if there are none
	ProjectLookups ProjectLookups
	// Storage keeps the files attached to stories, left unset where there are none
	Storage *storage.Store
}

// ProjectLookups gets the types, statuses and priorities of a project
type ProjectLookups interface {
	GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error)
}

func buildStoryboardColorLegendJSON(colorLegend []*thunderdome.Color) ([]byte, error) {
	if len(colorLegend) == 0 {
		return nil, nil
	}

	encodedColorLegend, err := json.Marshal(colorLegend)
	if err != nil {
		return nil, fmt.Errorf("marshal storyboard color legend error: %w", err)
	}

	return encodedColorLegend, nil
}

func (d *Service) createStoryboard(ctx context.Context, ownerID string, storyboardName string, joinCode string, facilitatorCode string, teamID *string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error) {
	var encryptedJoinCode string
	var encryptedFacilitatorCode string

	if joinCode != "" {
		encryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("create storyboard encrypt join_code error: %v", codeErr)
		}
		encryptedJoinCode = encryptedCode
	}

	if facilitatorCode != "" {
		encryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("create storyboard encrypt facilitator_code error: %v", codeErr)
		}
		encryptedFacilitatorCode = encryptedCode
	}

	encodedColorLegend, err := buildStoryboardColorLegendJSON(colorLegend)
	if err != nil {
		return nil, err
	}

	storyboard := &thunderdome.Storyboard{
		ID:      "",
		OwnerID: ownerID,
		Name:    storyboardName,
		Users:   make([]*thunderdome.StoryboardUser, 0),
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create storyboard begin transaction error: %v", err)
	}
	defer tx.Rollback()

	if encodedColorLegend == nil {
		err = tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.storyboard (owner_id, name, join_code, facilitator_code, team_id, estimation_scale_id)
			VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::uuid) RETURNING id;`,
			ownerID,
			storyboardName,
			encryptedJoinCode,
			encryptedFacilitatorCode,
			teamID,
			estimationScaleID,
		).Scan(&storyboard.ID)
	} else {
		err = tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.storyboard (owner_id, name, join_code, facilitator_code, team_id, color_legend, estimation_scale_id)
			VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::uuid) RETURNING id;`,
			ownerID,
			storyboardName,
			encryptedJoinCode,
			encryptedFacilitatorCode,
			teamID,
			encodedColorLegend,
			estimationScaleID,
		).Scan(&storyboard.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("create storyboard insert error: %v", err)
	}

	if _, err = tx.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2);`,
		storyboard.ID,
		ownerID,
	); err != nil {
		return nil, fmt.Errorf("create storyboard facilitator insert error: %v", err)
	}

	if _, err = tx.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2);`,
		storyboard.ID,
		ownerID,
	); err != nil {
		return nil, fmt.Errorf("create storyboard user insert error: %v", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("create storyboard commit error: %v", err)
	}

	return storyboard, nil
}

// CreateStoryboard adds a new storyboard
func (d *Service) CreateStoryboard(ctx context.Context, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error) {
	return d.createStoryboard(ctx, ownerID, storyboardName, joinCode, facilitatorCode, nil, estimationScaleID, colorLegend)
}

// TeamCreateStoryboard adds a new storyboard associated to a team
func (d *Service) TeamCreateStoryboard(ctx context.Context, teamID string, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error) {
	return d.createStoryboard(ctx, ownerID, storyboardName, joinCode, facilitatorCode, &teamID, estimationScaleID, colorLegend)
}

// EditStoryboard updates the storyboard by ID. A nil estimationScaleID leaves the point scale unchanged and an empty
// one removes it, callers must confirm the scale is available to the storyboard
func (d *Service) EditStoryboard(storyboardID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID *string) error {
	var encryptedJoinCode string
	var encryptedFacilitatorCode string

	if joinCode != "" {
		encryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return fmt.Errorf("edit storyboard encrypt join_code error: %v", codeErr)
		}
		encryptedJoinCode = encryptedCode
	}

	if facilitatorCode != "" {
		encryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return fmt.Errorf("edit storyboard encrypt facilitator_code error: %v", codeErr)
		}
		encryptedFacilitatorCode = encryptedCode
	}

	if _, err := d.DB.Exec(`UPDATE thunderdome.storyboard
        SET name = $2, join_code = $3, facilitator_code = $4, updated_date = NOW(),
            estimation_scale_id = CASE WHEN $5::text IS NULL THEN estimation_scale_id ELSE NULLIF($5, '')::uuid END
        WHERE id = $1;`,
		storyboardID, storyboardName, encryptedJoinCode, encryptedFacilitatorCode, estimationScaleID,
	); err != nil {
		return fmt.Errorf("edit storyboard query error: %v", err)
	}

	return nil
}

// GetStoryboardByID gets a storyboard by ID
func (d *Service) GetStoryboardByID(storyboardID string, userID string) (*thunderdome.Storyboard, error) {
	var cl string
	var joinCode string
	var facilitators string
	var facilitatorCode string
	var b = &thunderdome.Storyboard{
		ID:           storyboardID,
		OwnerID:      "",
		Name:         "",
		Users:        make([]*thunderdome.StoryboardUser, 0),
		Goals:        make([]*thunderdome.StoryboardGoal, 0),
		ColorLegend:  make([]*thunderdome.Color, 0),
		Personas:     make([]*thunderdome.StoryboardPersona, 0),
		Releases:     make([]*thunderdome.StoryboardRelease, 0),
		Labels:       make([]*thunderdome.StoryboardLabel, 0),
		ProjectUsers: make([]*thunderdome.StoryboardUser, 0),
		Workshop:     thunderdome.NewStoryboardWorkshop(),
		Journey:      thunderdome.NewStoryboardJourney(),
	}

	// get storyboard
	e := d.DB.QueryRow(
		`SELECT
				s.id, s.name, s.owner_id, COALESCE(s.team_id::TEXT, ''), s.color_legend, COALESCE(s.join_code, ''), COALESCE(s.facilitator_code, ''),
				 s.created_date, s.updated_date, COALESCE(s.estimation_scale_id::TEXT, ''),
				COALESCE(json_agg(sf.user_id) FILTER (WHERE sf.storyboard_id IS NOT NULL), '[]') AS facilitators
				FROM thunderdome.storyboard s
				LEFT JOIN thunderdome.storyboard_facilitator sf ON sf.storyboard_id = s.id
				WHERE s.id = $1
				GROUP BY s.id`,
		storyboardID,
	).Scan(
		&b.ID,
		&b.Name,
		&b.OwnerID,
		&b.TeamID,
		&cl,
		&joinCode,
		&facilitatorCode,
		&b.CreatedDate,
		&b.UpdatedDate,
		&b.EstimationScaleID,
		&facilitators,
	)
	if e != nil {
		return nil, fmt.Errorf("get storyboard query error: %v", e)
	}

	clErr := json.Unmarshal([]byte(cl), &b.ColorLegend)
	if clErr != nil {
		d.Logger.Error("color legend json error", zap.Error(clErr))
	}

	facilError := json.Unmarshal([]byte(facilitators), &b.Facilitators)
	if facilError != nil {
		d.Logger.Error("facilitators json error", zap.Error(facilError))
	}
	isFacilitator := db.Contains(b.Facilitators, userID)

	b.Users = d.GetStoryboardUsers(storyboardID)
	b.Goals = d.GetStoryboardGoals(storyboardID)
	b.Personas = d.GetStoryboardPersonas(storyboardID)

	if b.EstimationScaleID != "" {
		scale, scaleErr := d.getEstimationScale(context.Background(), b.EstimationScaleID)
		if scaleErr != nil {
			return nil, fmt.Errorf("get storyboard estimation scale error: %w", scaleErr)
		}
		b.EstimationScale = scale
	}

	projectID, projectErr := d.linkedProjectID(context.Background(), storyboardID)
	if projectErr != nil {
		return nil, projectErr
	}
	b.ProjectID = projectID

	releases, releasesErr := d.GetStoryboardReleases(context.Background(), storyboardID)
	if releasesErr != nil {
		return nil, releasesErr
	}
	b.Releases = releases

	labels, labelsErr := d.GetStoryboardLabels(context.Background(), storyboardID)
	if labelsErr != nil {
		return nil, labelsErr
	}
	b.Labels = labels

	projectUsers, projectUsersErr := d.GetStoryboardProjectUsers(context.Background(), storyboardID)
	if projectUsersErr != nil {
		return nil, projectUsersErr
	}
	b.ProjectUsers = projectUsers

	workshop, workshopErr := d.GetStoryboardWorkshop(context.Background(), storyboardID, userID)
	if workshopErr != nil {
		return nil, workshopErr
	}
	b.Workshop = workshop

	journey, journeyErr := d.GetStoryboardJourney(context.Background(), storyboardID)
	if journeyErr != nil {
		return nil, journeyErr
	}
	b.Journey = journey
	if err := d.DB.QueryRowContext(context.Background(),
		`SELECT story_template, share_token IS NOT NULL AND share_locked_at IS NULL FROM thunderdome.storyboard WHERE id = $1`, storyboardID,
	).Scan(&b.StoryTemplate, &b.HasPublicLink); err != nil {
		return nil, fmt.Errorf("get storyboard story template error: %v", err)
	}
	// stories a brainstorm hides are blank for everyone but their author. With no viewer the storyboard is for
	// sending to a room, which hides them from each person as it goes.
	if userID != "" {
		b.MaskHiddenStories(userID)
	}

	if joinCode != "" {
		decryptedCode, codeErr := db.Decrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("get storyboard encrypt join_code error: %v", codeErr)
		}
		b.JoinCode = decryptedCode
	}

	if facilitatorCode != "" && isFacilitator {
		decryptedCode, codeErr := db.Decrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("get storyboard decrypt facilitator_code error: %v", codeErr)
		}
		b.FacilitatorCode = decryptedCode
	}

	return b, nil
}

// GetStoryboardsByUser gets a list of storyboards by user ID
func (d *Service) GetStoryboardsByUser(userID string, limit int, offset int) ([]*thunderdome.Storyboard, int, error) {
	var count int
	var storyboards = make([]*thunderdome.Storyboard, 0)

	e := d.DB.QueryRow(`
		WITH user_teams AS (
			SELECT t.id FROM thunderdome.active_team_user tu
			LEFT JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1
		),
		team_storyboards AS (
			SELECT id FROM thunderdome.storyboard WHERE team_id IN (SELECT id FROM user_teams)
		),
		user_storyboards AS (
			SELECT u.storyboard_id AS id FROM thunderdome.storyboard_user u
			WHERE u.user_id = $1 AND u.abandoned = false
		),
		storyboards AS (
			SELECT s.id FROM thunderdome.storyboard s
			WHERE s.id IN (SELECT id FROM user_storyboards UNION SELECT id FROM team_storyboards)
				AND NOT `+db.SessionDisabled("storyboard", "s", "$1")+`
		)
		SELECT COUNT(*) FROM storyboards;
	`, userID).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get storyboards by user count query error: %v", e)
	}

	storyboardRows, storyboardsErr := d.DB.Query(`
		WITH user_teams AS (
			SELECT t.id, t.name FROM thunderdome.active_team_user tu
			LEFT JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1
		),
		team_storyboards AS (
			SELECT id FROM thunderdome.storyboard WHERE team_id IN (SELECT id FROM user_teams)
		),
		user_storyboards AS (
			SELECT u.storyboard_id AS id FROM thunderdome.storyboard_user u
			WHERE u.user_id = $1 AND u.abandoned = false
		),
		storyboards AS (
			SELECT s.id FROM thunderdome.storyboard s
			WHERE s.id IN (SELECT id FROM user_storyboards UNION SELECT id FROM team_storyboards)
				AND NOT `+db.SessionDisabled("storyboard", "s", "$1")+`
		)
		SELECT s.id, s.name, s.owner_id, COALESCE(s.team_id::TEXT, ''), s.created_date, s.updated_date,
		  min(COALESCE(t.name, '')) as team_name
		FROM thunderdome.storyboard s
		LEFT JOIN user_teams t ON t.id = s.team_id
		WHERE s.id IN (SELECT id FROM storyboards)
		GROUP BY s.id ORDER BY s.created_date DESC LIMIT $2 OFFSET $3;
	`, userID, limit, offset)
	if storyboardsErr != nil {
		return nil, count, fmt.Errorf("get storyboards by user query error: %v", storyboardsErr)
	}

	defer storyboardRows.Close()
	for storyboardRows.Next() {
		var b = &thunderdome.Storyboard{
			ID:      "",
			OwnerID: "",
			Name:    "",
			Users:   make([]*thunderdome.StoryboardUser, 0),
		}
		if err := storyboardRows.Scan(
			&b.ID,
			&b.Name,
			&b.OwnerID,
			&b.TeamID,
			&b.CreatedDate,
			&b.UpdatedDate,
			&b.TeamName,
		); err != nil {
			d.Logger.Error("get_storyboards_by_user query scan error", zap.Error(err))
		} else {
			storyboards = append(storyboards, b)
		}
	}

	return storyboards, count, nil
}

// StoryboardReviseColorLegend revises the storyboard color legend by StoryboardID
func (d *Service) StoryboardReviseColorLegend(storyboardID string, userID string, colorLegend string) (*thunderdome.Storyboard, error) {
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.storyboard SET updated_date = NOW(), color_legend = $2 WHERE id = $1;`,
		storyboardID,
		colorLegend,
	); err != nil {
		return nil, fmt.Errorf("storyboard revise color legend query error: %v", err)
	}

	storyboard, err := d.GetStoryboardByID(storyboardID, "")
	if err != nil {
		return nil, fmt.Errorf("storyboard revise color legend get storyboards query error: %v", err)
	}

	return storyboard, nil
}

// DeleteStoryboard removes all storyboard associations and the storyboard itself
func (d *Service) DeleteStoryboard(storyboardID string, userID string) error {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.storyboard WHERE id = $1;`, storyboardID); err != nil {
		return fmt.Errorf("storyboard delete query error: %v", err)
	}

	return nil
}

// GetStoryboards gets a list of storyboards
func (d *Service) GetStoryboards(limit int, offset int) ([]*thunderdome.Storyboard, int, error) {
	var storyboards = make([]*thunderdome.Storyboard, 0)
	var count int

	e := d.DB.QueryRow(
		"SELECT COUNT(*) FROM thunderdome.storyboard;",
	).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get storyboards count query error: %v", e)
	}

	rows, storyboardErr := d.DB.Query(`
		SELECT s.id, s.name, COALESCE(s.team_id::TEXT, ''), s.created_date, s.updated_date
		FROM thunderdome.storyboard s
		GROUP BY s.id ORDER BY s.created_date DESC
		LIMIT $1 OFFSET $2;
	`, limit, offset)
	if storyboardErr != nil {
		return nil, count, fmt.Errorf("get storyboards query error: %v", storyboardErr)
	}

	defer rows.Close()
	for rows.Next() {
		var sb = &thunderdome.Storyboard{
			Users: make([]*thunderdome.StoryboardUser, 0),
		}
		if err := rows.Scan(
			&sb.ID,
			&sb.Name,
			&sb.TeamID,
			&sb.CreatedDate,
			&sb.UpdatedDate,
		); err != nil {
			d.Logger.Error("get storyboards error", zap.Error(err))
		} else {
			storyboards = append(storyboards, sb)
		}
	}

	return storyboards, count, nil
}

// GetActiveStoryboards gets a list of active storyboards
func (d *Service) GetActiveStoryboards(limit int, offset int) ([]*thunderdome.Storyboard, int, error) {
	var storyboards = make([]*thunderdome.Storyboard, 0)
	var count int

	e := d.DB.QueryRow(
		"SELECT COUNT(DISTINCT su.storyboard_id) FROM thunderdome.storyboard_user su WHERE su.active IS TRUE;",
	).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get active storyboards count query error: %v", e)
	}

	rows, err := d.DB.Query(`
		SELECT s.id, s.name, COALESCE(s.team_id::TEXT, ''), s.created_date, s.updated_date
		FROM thunderdome.storyboard_user su
		LEFT JOIN thunderdome.storyboard s ON s.id = su.storyboard_id
		WHERE su.active IS TRUE GROUP BY s.id
		LIMIT $1 OFFSET $2;
	`, limit, offset)
	if err != nil {
		return nil, count, fmt.Errorf("get active storyboards query error: %v", err)
	}

	defer rows.Close()
	for rows.Next() {
		var sb = &thunderdome.Storyboard{
			Users: make([]*thunderdome.StoryboardUser, 0),
		}
		if err := rows.Scan(
			&sb.ID,
			&sb.Name,
			&sb.TeamID,
			&sb.CreatedDate,
			&sb.UpdatedDate,
		); err != nil {
			d.Logger.Error("get active storyboards error", zap.Error(err))
		} else {
			storyboards = append(storyboards, sb)
		}
	}

	return storyboards, count, nil
}

// TouchStoryboard notes that someone changed what is on a storyboard, which its time suggestions and the cleanup of
// old storyboards go by. A change within a minute of the last is left as it is, to spare the row.
func (d *Service) TouchStoryboard(ctx context.Context, storyboardID string) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard SET updated_date = NOW()
		WHERE id = $1 AND updated_date < NOW() - interval '1 minute';`,
		storyboardID,
	); err != nil {
		return fmt.Errorf("touch storyboard error: %w", err)
	}

	return nil
}
