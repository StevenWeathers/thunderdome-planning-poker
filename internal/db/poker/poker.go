package poker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// Service represents the poker database service
type Service struct {
	DB                  *sql.DB
	Logger              *otelzap.Logger
	AESHashKey          string
	HTMLSanitizerPolicy *bluemonday.Policy
	// Storage is where the bytes of images are kept, in the database when nil
	Storage *storage.Store
}

// initialVotingMode returns the mode a new game is stored with and the first phase of an async or affinity game
func initialVotingMode(votingMode string) (mode string, asyncPhase *string, affinityPhase *string) {
	switch votingMode {
	case thunderdome.PokerVotingModeAsync:
		phase := thunderdome.PokerAsyncPhaseSetup
		return votingMode, &phase, nil
	case thunderdome.PokerVotingModeAffinity:
		phase := thunderdome.PokerAffinityPhaseSetup
		return votingMode, nil, &phase
	}

	return thunderdome.PokerVotingModeSync, nil, nil
}

// CreateGame creates a new story pointing session
func (d *Service) CreateGame(ctx context.Context, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error) {
	votingMode, asyncPhase, affinityPhase := initialVotingMode(votingMode)

	var encryptedJoinCode string
	var encryptedLeaderCode string

	if joinCode != "" {
		EncryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("create poker encrypt join_code error: %v", codeErr)
		}
		encryptedJoinCode = EncryptedCode
	}

	if facilitatorCode != "" {
		EncryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("create poker encrypt leader_code error: %v", codeErr)
		}
		encryptedLeaderCode = EncryptedCode
	}

	var b = &thunderdome.Poker{
		Name:                 name,
		Users:                make([]*thunderdome.PokerUser, 0),
		Stories:              make([]*thunderdome.Story, 0),
		VotingLocked:         true,
		PointValuesAllowed:   pointValuesAllowed,
		AutoFinishVoting:     autoFinishVoting,
		PointAverageRounding: pointAverageRounding,
		HideVoterIdentity:    hideVoterIdentity,
		VotingMode:           votingMode,
		AsyncPhase:           asyncPhase,
		AffinityPhase:        affinityPhase,
		Facilitators:         make([]string, 0),
		JoinCode:             joinCode,
		FacilitatorCode:      facilitatorCode,
		EstimationScaleID:    estimationScaleID,
		PokerVoteTimer:       voteTimer,
	}
	b.Facilitators = append(b.Facilitators, facilitatorID)

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		d.Logger.Error("create poker error", zap.Error(err))
		return nil, fmt.Errorf("failed to start transaction: %v", err)
	}

	defer tx.Rollback()

	// Insert into poker table
	err = tx.QueryRowContext(ctx, `
            INSERT INTO thunderdome.poker
            (owner_id, name, estimation_scale_id, point_values_allowed, auto_finish_voting, point_average_rounding,
             hide_voter_identity, join_code, leader_code, voting_mode, async_phase, vote_time_limit_sec, vote_time_auto_end,
             affinity_phase)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
            RETURNING id, created_date, updated_date
        `, facilitatorID, name, estimationScaleID, pointValuesAllowed, autoFinishVoting,
		pointAverageRounding, hideVoterIdentity, encryptedJoinCode, encryptedLeaderCode, votingMode, asyncPhase,
		voteTimer.VoteTimeLimitSec, voteTimer.VoteTimeAutoEnd, affinityPhase,
	).Scan(&b.ID, &b.CreatedDate, &b.UpdatedDate)
	if err != nil {
		d.Logger.Error("create poker error", zap.Error(err))
		return nil, fmt.Errorf("failed to insert into poker table: %v", err)
	}

	// Insert into poker_facilitator table
	_, err = tx.Exec(`
            INSERT INTO thunderdome.poker_facilitator (poker_id, user_id)
            VALUES ($1, $2)
        `, &b.ID, facilitatorID)
	if err != nil {
		d.Logger.Error("create poker error", zap.Error(err))
		return nil, fmt.Errorf("failed to insert into poker_facilitator table: %v", err)
	}

	// Insert into poker_user table
	_, err = tx.Exec(`
            INSERT INTO thunderdome.poker_user (poker_id, user_id)
            VALUES ($1, $2)
        `, &b.ID, facilitatorID)
	if err != nil {
		d.Logger.Error("create poker error", zap.Error(err))
		return nil, fmt.Errorf("failed to insert into poker_user table: %v", err)
	}

	if commitErr := tx.Commit(); commitErr != nil {
		d.Logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return nil, fmt.Errorf("failed to create poker game: %v", commitErr)
	}

	d.insertInitialStories(ctx, b.ID, stories)

	b.Stories = stories

	return b, nil
}

// TeamCreateGame creates a new story pointing session associated to a team
func (d *Service) TeamCreateGame(ctx context.Context, teamID string, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error) {
	votingMode, asyncPhase, affinityPhase := initialVotingMode(votingMode)

	var encryptedJoinCode string
	var encryptedLeaderCode string

	if joinCode != "" {
		EncryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("team create poker encrypt join_code error: %v", codeErr)
		}
		encryptedJoinCode = EncryptedCode
	}

	if facilitatorCode != "" {
		EncryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("team create poker encrypt leader_code error: %v", codeErr)
		}
		encryptedLeaderCode = EncryptedCode
	}

	var b = &thunderdome.Poker{
		Name:                 name,
		Users:                make([]*thunderdome.PokerUser, 0),
		Stories:              make([]*thunderdome.Story, 0),
		VotingLocked:         true,
		PointValuesAllowed:   pointValuesAllowed,
		AutoFinishVoting:     autoFinishVoting,
		PointAverageRounding: pointAverageRounding,
		HideVoterIdentity:    hideVoterIdentity,
		VotingMode:           votingMode,
		AsyncPhase:           asyncPhase,
		AffinityPhase:        affinityPhase,
		Facilitators:         make([]string, 0),
		JoinCode:             joinCode,
		FacilitatorCode:      facilitatorCode,
		EstimationScaleID:    estimationScaleID,
		TeamID:               teamID,
		PokerVoteTimer:       voteTimer,
	}
	b.Facilitators = append(b.Facilitators, facilitatorID)

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		d.Logger.Error("create poker error", zap.Error(err))
		return nil, fmt.Errorf("failed to start transaction: %v", err)
	}

	// Insert into poker table
	err = tx.QueryRowContext(ctx, `
            INSERT INTO thunderdome.poker
            (owner_id, name, estimation_scale_id, point_values_allowed, auto_finish_voting, point_average_rounding,
             hide_voter_identity, join_code, leader_code, team_id, voting_mode, async_phase, vote_time_limit_sec,
             vote_time_auto_end, affinity_phase)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
            RETURNING id, created_date, updated_date
        `, facilitatorID, name, estimationScaleID, pointValuesAllowed, autoFinishVoting,
		pointAverageRounding, hideVoterIdentity, encryptedJoinCode, encryptedLeaderCode, teamID, votingMode, asyncPhase,
		voteTimer.VoteTimeLimitSec, voteTimer.VoteTimeAutoEnd, affinityPhase,
	).Scan(&b.ID, &b.CreatedDate, &b.UpdatedDate)
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			d.Logger.Error("update drivers: unable to rollback", zap.Error(rollbackErr))
		}
		return nil, fmt.Errorf("failed to insert into poker table: %v", err)
	}

	// Insert into poker_facilitator table
	_, err = tx.Exec(`
            INSERT INTO thunderdome.poker_facilitator (poker_id, user_id)
            VALUES ($1, $2)
        `, &b.ID, facilitatorID)
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			d.Logger.Error("update drivers: unable to rollback", zap.Error(rollbackErr))
		}
		return nil, fmt.Errorf("failed to insert into poker_facilitator table: %v", err)
	}

	// Insert into poker_user table
	_, err = tx.Exec(`
            INSERT INTO thunderdome.poker_user (poker_id, user_id)
            VALUES ($1, $2)
        `, &b.ID, facilitatorID)
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			d.Logger.Error("update drivers: unable to rollback", zap.Error(rollbackErr))
		}
		return nil, fmt.Errorf("failed to insert into poker_user table: %v", err)
	}

	if commitErr := tx.Commit(); commitErr != nil {
		d.Logger.Error("update drivers: unable to commit", zap.Error(commitErr))
		return nil, fmt.Errorf("failed to create poker game: %v", commitErr)
	}

	d.insertInitialStories(ctx, b.ID, stories)

	b.Stories = stories

	return b, nil
}

// sanitizeStory strips unsafe HTML from the story fields that the UI renders as raw HTML
func (d *Service) sanitizeStory(story *thunderdome.Story) {
	story.Description = d.HTMLSanitizerPolicy.Sanitize(story.Description)
	story.AcceptanceCriteria = d.HTMLSanitizerPolicy.Sanitize(story.AcceptanceCriteria)
}

// insertInitialStories adds the stories submitted along with a new Planning Poker game
func (d *Service) insertInitialStories(ctx context.Context, pokerID string, stories []*thunderdome.Story) {
	for _, story := range stories {
		d.sanitizeStory(story)
		story.Votes = make([]*thunderdome.Vote, 0)
		priority := story.Priority
		// default priority should be 99 for sort order purposes
		if priority == 0 {
			priority = 99
		}

		e := d.DB.QueryRowContext(ctx,
			`INSERT INTO thunderdome.poker_story (poker_id, name, type, reference_id, link, description, acceptance_criteria, priority, position)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, (
					  coalesce(
						(select max(position) from thunderdome.poker_story where poker_id = $1),
						-1
					  ) + 1
					)) RETURNING id`,
			pokerID,
			story.Name,
			story.Type,
			story.ReferenceID,
			story.Link,
			story.Description,
			story.AcceptanceCriteria,
			priority,
		).Scan(&story.ID)
		if e != nil {
			d.Logger.Error("insert stories error", zap.Error(e))
			continue
		}
		d.recordStoryImages(ctx, story.ID, story.Description, story.AcceptanceCriteria)
	}
}

// UpdateGame updates the game by ID
func (d *Service) UpdateGame(pokerID string, name string, pointValuesAllowed []string, autoFinishVoting bool, pointAverageRounding string, hideVoterIdentity bool, joinCode string, facilitatorCode string, teamID string, voteTimer thunderdome.PokerVoteTimer) error {
	var encryptedJoinCode string
	var encryptedLeaderCode string

	if joinCode != "" {
		EncryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return fmt.Errorf("update poker encrypt join_code error: %v", codeErr)
		}
		encryptedJoinCode = EncryptedCode
	}

	if facilitatorCode != "" {
		EncryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return fmt.Errorf("update poker encrypt leader_code error: %v", codeErr)
		}
		encryptedLeaderCode = EncryptedCode
	}

	if _, err := d.DB.Exec(`
		UPDATE thunderdome.poker
		SET name = $2, point_values_allowed = $3, auto_finish_voting = $4, point_average_rounding = $5,
		 hide_voter_identity = $6, join_code = $7, leader_code = $8, updated_date = NOW(), team_id = NULLIF($9, '')::uuid,
			 vote_time_limit_sec = $10, vote_time_auto_end = $11
		WHERE id = $1`,
		pokerID, name, pointValuesAllowed, autoFinishVoting, pointAverageRounding,
		hideVoterIdentity, encryptedJoinCode, encryptedLeaderCode, teamID,
		voteTimer.VoteTimeLimitSec, voteTimer.VoteTimeAutoEnd,
	); err != nil {
		return fmt.Errorf("update poker query error: %v", err)
	}

	return nil
}

// GetGameByID gets a game by ID
func (d *Service) GetGameByID(pokerID string, userID string) (*thunderdome.Poker, error) {
	var b = &thunderdome.Poker{
		ID:           pokerID,
		Users:        make([]*thunderdome.PokerUser, 0),
		Stories:      make([]*thunderdome.Story, 0),
		VotingLocked: true,
		Facilitators: make([]string, 0),
	}

	// get game
	var facilitators string
	var joinCode string
	var facilitatorCode string
	var estimationScaleJSON []byte
	var vArray pgtype.Array[string]
	m := pgtype.NewMap()
	var turn thunderdome.AffinityTurn
	e := d.DB.QueryRow(
		`
		SELECT b.id, b.name, b.voting_locked, COALESCE(b.active_story_id::text, ''), b.auto_finish_voting,
		b.point_average_rounding, b.hide_voter_identity, COALESCE(b.join_code, ''), COALESCE(b.leader_code, ''),
		b.estimation_scale_id, b.point_values_allowed, COALESCE(b.team_id::text, ''), b.created_date, b.updated_date,
		CASE WHEN COUNT(bl) = 0 THEN '[]'::json ELSE array_to_json(array_agg(bl.user_id)) END AS leaders,
		COALESCE(
			json_build_object(
				'id', es.id,
				'name', es.name,
				'description', es.description,
				'scale_type', es.scale_type,
				'values', es.values,
				'created_by', es.created_by,
				'created_at', es.created_at,
				'updated_at', es.updated_at,
				'is_public', es.is_public,
				'organization_id', es.organization_id,
				'team_id', es.team_id,
				'default_scale', es.default_scale
			)::jsonb,
			'{}'::jsonb
		) AS estimation_scale, end_time, end_reason, b.voting_mode, b.async_phase, b.voting_deadline,
		b.vote_time_limit_sec, b.vote_time_auto_end, b.affinity_phase,
		b.affinity_confirmed_date IS NOT NULL, b.affinity_style, COALESCE(b.affinity_turn_user::text, ''),
		(SELECT COALESCE(bool_and(u.user_id = ANY(b.affinity_passed)), false) FROM thunderdome.poker_user u
			WHERE u.poker_id = b.id AND u.active AND NOT u.abandoned AND NOT u.spectator), b.affinity_turn_seq
		FROM thunderdome.poker b
		LEFT JOIN thunderdome.poker_facilitator bl ON b.id = bl.poker_id
		LEFT JOIN thunderdome.estimation_scale es ON b.estimation_scale_id = es.id
		WHERE b.id = $1
		GROUP BY b.id, es.id`,
		pokerID,
	).Scan(
		&b.ID,
		&b.Name,
		&b.VotingLocked,
		&b.ActiveStoryID,
		&b.AutoFinishVoting,
		&b.PointAverageRounding,
		&b.HideVoterIdentity,
		&joinCode,
		&facilitatorCode,
		&b.EstimationScaleID,
		m.SQLScanner(&vArray),
		&b.TeamID,
		&b.CreatedDate,
		&b.UpdatedDate,
		&facilitators,
		&estimationScaleJSON,
		&b.EndTime,
		&b.EndReason,
		&b.VotingMode,
		&b.AsyncPhase,
		&b.VotingDeadline,
		&b.VoteTimeLimitSec,
		&b.VoteTimeAutoEnd,
		&b.AffinityPhase,
		&b.AffinityConfirmed,
		&turn.Style,
		&turn.UserID,
		&turn.AllPassed,
		&turn.Seq,
	)
	if e != nil {
		return nil, fmt.Errorf("get poker query error: %v", e)
	}

	b.PointValuesAllowed = vArray.Elements
	if b.VotingMode == thunderdome.PokerVotingModeAffinity {
		b.AffinityTurn = &turn
	}

	_ = json.Unmarshal([]byte(facilitators), &b.Facilitators)

	// Unmarshal the estimation scale JSON into the EstimationScale field
	if len(estimationScaleJSON) > 0 {
		var estimationScale thunderdome.EstimationScale
		if err := json.Unmarshal(estimationScaleJSON, &estimationScale); err != nil {
			return nil, fmt.Errorf("error unmarshaling estimation scale: %v", err)
		}
		b.EstimationScale = &estimationScale
	}

	isFacilitator := db.Contains(b.Facilitators, userID)

	if joinCode != "" {
		decryptedCode, codeErr := db.Decrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("get poker decode join_code error: %v", codeErr)
		}
		b.JoinCode = decryptedCode
	}

	if facilitatorCode != "" && isFacilitator {
		decryptedCode, codeErr := db.Decrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("get poker decode leader_code error: %v", codeErr)
		}
		b.FacilitatorCode = decryptedCode
	}

	b.Users = d.GetUsers(pokerID)
	b.Stories = d.GetStories(pokerID, userID)

	return b, nil
}

// GetGamesByUser gets a list of games by UserID
func (d *Service) GetGamesByUser(userID string, limit int, offset int) ([]*thunderdome.Poker, int, error) {
	var count int
	var games = make([]*thunderdome.Poker, 0)

	e := d.DB.QueryRow(`
		WITH user_teams AS (
			SELECT t.id FROM thunderdome.active_team_user tu
			LEFT JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1
		),
		team_games AS (
			SELECT id FROM thunderdome.poker WHERE team_id IN (SELECT id FROM user_teams)
		),
		user_games AS (
			SELECT u.poker_id AS id FROM thunderdome.poker_user u
			WHERE u.user_id = $1 AND u.abandoned = false
		),
		games AS (
			SELECT s.id FROM thunderdome.poker s
			WHERE s.id IN (SELECT id FROM user_games UNION SELECT id FROM team_games)
				AND NOT `+db.SessionDisabled("poker", "s", "$1")+`
		)
		SELECT COUNT(*) FROM games;
	`, userID).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get poker by user count query error: %v", e)
	}

	gameRows, gamesErr := d.DB.Query(`
		WITH user_teams AS (
			SELECT t.id, t.name FROM thunderdome.active_team_user tu
			LEFT JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1
		),
		team_games AS (
			SELECT id FROM thunderdome.poker WHERE team_id IN (SELECT id FROM user_teams)
		),
		user_games AS (
			SELECT u.poker_id AS id FROM thunderdome.poker_user u
			WHERE u.user_id = $1 AND u.abandoned = false
		),
		games AS (
			SELECT s.id FROM thunderdome.poker s
			WHERE s.id IN (SELECT id FROM user_games UNION SELECT id FROM team_games)
				AND NOT `+db.SessionDisabled("poker", "s", "$1")+`
		),
		stories AS (
			SELECT poker_id, points FROM thunderdome.poker_story WHERE poker_id IN (SELECT poker_id FROM games)
		),
		facilitators AS (
			SELECT poker_id, user_id FROM thunderdome.poker_facilitator WHERE poker_id IN (SELECT poker_id FROM games)
		)
		SELECT p.id, p.name, p.voting_locked, COALESCE(p.active_story_id::text, ''), p.point_values_allowed, p.auto_finish_voting,
		  p.point_average_rounding, p.created_date, p.updated_date,
		  (SELECT CASE WHEN COUNT(s) = 0 THEN '[]'::json ELSE array_to_json(array_agg(row_to_json(s))) END
		  FROM thunderdome.poker_story s WHERE p.id = s.poker_id) AS stories,
		  (SELECT CASE WHEN COUNT(bl) = 0 THEN '[]'::json ELSE array_to_json(array_agg(bl.user_id)) END FROM
		  thunderdome.poker_facilitator bl WHERE bl.poker_id = p.id) AS facilitators,
		  min(COALESCE(t.name, '')) as team_name, COALESCE(p.team_id::TEXT, ''), p.estimation_scale_id,
		  COALESCE(
			json_build_object(
				'id', es.id,
				'name', es.name,
				'description', es.description,
				'scale_type', es.scale_type,
				'values', es.values,
				'created_by', es.created_by,
				'created_at', es.created_at,
				'updated_at', es.updated_at,
				'is_public', es.is_public,
				'organization_id', es.organization_id,
				'team_id', es.team_id,
				'default_scale', es.default_scale
			)::jsonb,
			'{}'::jsonb
		) AS estimation_scale, p.end_time, p.end_reason, p.voting_mode,
		  COALESCE(p.join_code, '') = '' OR EXISTS (
			SELECT 1 FROM thunderdome.poker_user pu WHERE pu.poker_id = p.id AND pu.user_id = $1
		  ) OR EXISTS (
			SELECT 1 FROM thunderdome.poker_facilitator pf WHERE pf.poker_id = p.id AND pf.user_id = $1
		  ) AS can_view_stories, p.vote_time_limit_sec, p.vote_time_auto_end
		FROM thunderdome.poker p
		LEFT JOIN user_teams t ON t.id = p.team_id
		LEFT JOIN thunderdome.estimation_scale es ON p.estimation_scale_id = es.id
		WHERE p.id IN (SELECT id FROM games)
		GROUP BY p.id, p.created_date, es.id
		ORDER BY p.created_date DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if gamesErr != nil {
		d.Logger.Error("get poker by user query error", zap.Error(gamesErr))
		return nil, count, fmt.Errorf("get poker by user query error: %v", gamesErr)
	}

	defer gameRows.Close()
	for gameRows.Next() {
		var stories string
		var estimationScale string
		var vArray pgtype.Array[string]
		m := pgtype.NewMap()
		var facilitators string
		var canViewStories bool
		var b = &thunderdome.Poker{
			Users:              make([]*thunderdome.PokerUser, 0),
			Stories:            make([]*thunderdome.Story, 0),
			VotingLocked:       true,
			PointValuesAllowed: make([]string, 0),
			AutoFinishVoting:   true,
			Facilitators:       make([]string, 0),
		}
		if err := gameRows.Scan(
			&b.ID,
			&b.Name,
			&b.VotingLocked,
			&b.ActiveStoryID,
			m.SQLScanner(&vArray),
			&b.AutoFinishVoting,
			&b.PointAverageRounding,
			&b.CreatedDate,
			&b.UpdatedDate,
			&stories,
			&facilitators,
			&b.TeamName,
			&b.TeamID,
			&b.EstimationScaleID,
			&estimationScale,
			&b.EndTime,
			&b.EndReason,
			&b.VotingMode,
			&canViewStories,
			&b.VoteTimeLimitSec,
			&b.VoteTimeAutoEnd,
		); err != nil {
			d.Logger.Error("error getting poker by user", zap.Error(err))
		} else {
			_ = json.Unmarshal([]byte(stories), &b.Stories)
			redactListedStories(b.Stories, canViewStories)
			_ = json.Unmarshal([]byte(facilitators), &b.Facilitators)
			_ = json.Unmarshal([]byte(estimationScale), &b.EstimationScale)
			b.PointValuesAllowed = vArray.Elements

			games = append(games, b)
		}
	}

	return games, count, nil
}

// DeleteGame removes all game associations and the game itself by PokerID
func (d *Service) DeleteGame(pokerID string) error {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.poker WHERE id = $1;`, pokerID); err != nil {
		return fmt.Errorf("poker delete query error: %v", err)
	}

	return nil
}

// GetGames gets a list of games
func (d *Service) GetGames(limit int, offset int) ([]*thunderdome.Poker, int, error) {
	var games = make([]*thunderdome.Poker, 0)
	var count int

	e := d.DB.QueryRow(
		"SELECT COUNT(*) FROM thunderdome.poker;",
	).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get poker games count query error: %v", e)
	}

	rows, gamesErr := d.DB.Query(`
		SELECT b.id, b.name, b.voting_locked, b.active_story_id, b.point_values_allowed,
		 b.auto_finish_voting, b.point_average_rounding, b.created_date, b.updated_date, COALESCE(b.team_id::TEXT, ''),
		CASE WHEN COUNT(bl) = 0 THEN '[]'::json ELSE array_to_json(array_agg(bl.user_id)) END AS leaders, 
		b.end_time, b.end_reason, b.vote_time_limit_sec, b.vote_time_auto_end
		FROM thunderdome.poker b
		LEFT JOIN thunderdome.poker_facilitator bl ON b.id = bl.poker_id
		GROUP BY b.id, b.created_date ORDER BY b.created_date DESC
		LIMIT $1 OFFSET $2;
	`, limit, offset)
	if gamesErr != nil {
		return nil, count, fmt.Errorf("get poker games query error: %v", gamesErr)
	}

	defer rows.Close()
	for rows.Next() {
		var vArray pgtype.Array[string]
		m := pgtype.NewMap()
		var facilitators string
		var activeStoryID sql.NullString
		var b = &thunderdome.Poker{
			Users:              make([]*thunderdome.PokerUser, 0),
			Stories:            make([]*thunderdome.Story, 0),
			VotingLocked:       true,
			PointValuesAllowed: make([]string, 0),
			AutoFinishVoting:   true,
			Facilitators:       make([]string, 0),
		}
		if err := rows.Scan(
			&b.ID,
			&b.Name,
			&b.VotingLocked,
			&activeStoryID,
			m.SQLScanner(&vArray),
			&b.AutoFinishVoting,
			&b.PointAverageRounding,
			&b.CreatedDate,
			&b.UpdatedDate,
			&b.TeamID,
			&facilitators,
			&b.EndTime,
			&b.EndReason,
			&b.VoteTimeLimitSec,
			&b.VoteTimeAutoEnd,
		); err != nil {
			d.Logger.Error("get poker games query error", zap.Error(err))
		} else {
			b.PointValuesAllowed = vArray.Elements
			_ = json.Unmarshal([]byte(facilitators), &b.Facilitators)
			b.ActiveStoryID = activeStoryID.String
			games = append(games, b)
		}
	}

	return games, count, nil
}

// GetActiveGames gets a list of active games
func (d *Service) GetActiveGames(limit int, offset int) ([]*thunderdome.Poker, int, error) {
	var games = make([]*thunderdome.Poker, 0)
	var count int

	e := d.DB.QueryRow(
		"SELECT COUNT(DISTINCT pu.poker_id) FROM thunderdome.poker_user pu WHERE pu.active IS TRUE;",
	).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get active poker games count query error: %v", e)
	}

	rows, gamesErr := d.DB.Query(`
		SELECT b.id, b.name, b.voting_locked, b.active_story_id, b.point_values_allowed, b.auto_finish_voting,
		 b.point_average_rounding, b.created_date, b.updated_date, COALESCE(b.team_id::TEXT, ''),
		CASE WHEN COUNT(bl) = 0 THEN '[]'::json ELSE array_to_json(array_agg(bl.user_id)) END AS leaders,
		b.vote_time_limit_sec, b.vote_time_auto_end
		FROM thunderdome.poker_user bu
		LEFT JOIN thunderdome.poker b ON b.id = bu.poker_id
		LEFT JOIN thunderdome.poker_facilitator bl ON b.id = bl.poker_id
		WHERE bu.active IS TRUE GROUP BY b.id
		LIMIT $1 OFFSET $2;
	`, limit, offset)
	if gamesErr != nil {
		return nil, count, fmt.Errorf("get active poker games query error: %v", gamesErr)
	}

	defer rows.Close()
	for rows.Next() {
		var vArray pgtype.Array[string]
		m := pgtype.NewMap()
		var facilitators string
		var activeStoryID sql.NullString
		var b = &thunderdome.Poker{
			Users:              make([]*thunderdome.PokerUser, 0),
			Stories:            make([]*thunderdome.Story, 0),
			VotingLocked:       true,
			PointValuesAllowed: make([]string, 0),
			AutoFinishVoting:   true,
			Facilitators:       make([]string, 0),
		}
		if err := rows.Scan(
			&b.ID,
			&b.Name,
			&b.VotingLocked,
			&activeStoryID,
			m.SQLScanner(&vArray),
			&b.AutoFinishVoting,
			&b.PointAverageRounding,
			&b.CreatedDate,
			&b.UpdatedDate,
			&b.TeamID,
			&facilitators,
			&b.VoteTimeLimitSec,
			&b.VoteTimeAutoEnd,
		); err != nil {
			d.Logger.Error("get active poker games query error", zap.Error(err))
		} else {
			b.PointValuesAllowed = vArray.Elements
			_ = json.Unmarshal([]byte(facilitators), &b.Facilitators)
			b.ActiveStoryID = activeStoryID.String
			games = append(games, b)
		}
	}

	return games, count, nil
}

func (d *Service) EndGame(ctx context.Context, pokerID string, endReason string) (string, time.Time, error) {
	row := d.DB.QueryRowContext(ctx, `
		-- a reopened affinity game keeps what was last confirmed, so put its cards back where they were then
		WITH restored AS (
			UPDATE thunderdome.poker_story s SET affinity_column = s.affinity_confirmed_column
			FROM thunderdome.poker p
			WHERE p.id = $1 AND s.poker_id = p.id AND p.affinity_confirmed_date IS NOT NULL
				AND p.affinity_phase <> $3
		)
		UPDATE thunderdome.poker
		SET end_time = NOW(), end_reason = $2, updated_date = NOW(),
			affinity_phase = CASE WHEN affinity_confirmed_date IS NULL THEN affinity_phase ELSE $3 END
		WHERE id = $1 RETURNING end_reason, end_time`,
		pokerID, endReason, thunderdome.PokerAffinityPhaseConfirmed,
	)

	var reason string
	var endTime time.Time
	if err := row.Scan(&reason, &endTime); err != nil {
		return "", time.Time{}, fmt.Errorf("end poker game scan error: %v", err)
	}

	return reason, endTime, nil
}

// ConfirmTeamChange returns an error unless the user may move the game to the team, or out of any team when teamID
// is empty. Both the current and the new team require membership; keeping the team unchanged is always allowed.
func (d *Service) ConfirmTeamChange(pokerID string, userID string, teamID string) error {
	member := func(team string) string {
		return `(EXISTS (SELECT 1 FROM thunderdome.active_team_user mtu WHERE mtu.team_id = ` + team + ` AND mtu.user_id = $2
			AND mtu.role <> 'VIEWER')
			OR ` + db.TeamAdminCondition(team, "$2") + `)`
	}

	var allowed bool
	if err := d.DB.QueryRow(`
		SELECT COALESCE(p.team_id::text, '') = $3 OR (
			($3 = '' OR `+member("NULLIF($3, '')::uuid")+`)
			AND (p.team_id IS NULL OR `+member("p.team_id")+`)
		)
		FROM thunderdome.poker p
		WHERE p.id = $1;`,
		pokerID, userID, teamID,
	).Scan(&allowed); err != nil {
		return fmt.Errorf("confirm poker team change query error: %v", err)
	}
	if !allowed {
		return errors.New("REQUIRES_TEAM_USER")
	}

	return nil
}

// redactListedStories removes what a game list must not reveal: votes always, since they can be hidden, and
// everything but the points when the user has not joined a game that requires a join code
func redactListedStories(stories []*thunderdome.Story, canViewStories bool) {
	for i, story := range stories {
		if !canViewStories {
			stories[i] = &thunderdome.Story{Points: story.Points, Votes: make([]*thunderdome.Vote, 0)}
			continue
		}
		story.Votes = make([]*thunderdome.Vote, 0)
	}
}
