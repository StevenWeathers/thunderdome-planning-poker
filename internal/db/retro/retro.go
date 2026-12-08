package retro

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/microcosm-cc/bluemonday"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// Service represents the database service for retros
type Service struct {
	DB         *sql.DB
	Logger     *otelzap.Logger
	AESHashKey string
	// cleans the HTML of comments, the rich text policy when left out
	HTMLSanitizerPolicy *bluemonday.Policy
}

var defaultCommentPolicy = sanitize.RichTextPolicy()

// sanitizeComment cleans a comment written in the rich text editor
func (d *Service) sanitizeComment(comment string) string {
	if d.HTMLSanitizerPolicy != nil {
		return d.HTMLSanitizerPolicy.Sanitize(comment)
	}

	return defaultCommentPolicy.Sanitize(comment)
}

func (d *Service) CreateRetro(
	ctx context.Context, ownerID, teamID string, retroName, joinCode,
	facilitatorCode string, maxVotes int, brainstormVisibility string,
	phaseAutoAdvance bool, allowCumulativeVoting bool, hideVotesDuringVoting bool, skipPrimeDirective bool, templateID string,
	flow thunderdome.RetroFlowSettings) (*thunderdome.Retro, error) {
	var encryptedFacilitatorCode string
	var encryptedJoinCode string
	phase := "intro"
	if skipPrimeDirective {
		phase = "brainstorm"
	}
	var retro = &thunderdome.Retro{
		OwnerID:               ownerID,
		TeamID:                teamID,
		Name:                  retroName,
		Phase:                 phase,
		PhaseTimeLimitMin:     flow.PhaseLimits.Brainstorm,
		PhaseTimeLimits:       flow.PhaseLimits,
		PhaseAutoAdvance:      phaseAutoAdvance,
		Users:                 make([]*thunderdome.RetroUser, 0),
		Items:                 make([]*thunderdome.RetroItem, 0),
		ActionItems:           make([]*thunderdome.RetroAction, 0),
		BrainstormVisibility:  brainstormVisibility,
		MaxVotes:              maxVotes,
		TemplateID:            templateID,
		AllowCumulativeVoting: allowCumulativeVoting,
		HideVotesDuringVoting: hideVotesDuringVoting,
		AnonymousItems:        flow.Anonymous(),
		DiscussionPhase:       flow.Discussion(),
	}

	if joinCode != "" {
		encryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("create retro encrypt join code error: %v", codeErr)
		}
		encryptedJoinCode = encryptedCode
	}

	if facilitatorCode != "" {
		encryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("create retro encrypt facilitator code error: %v", codeErr)
		}
		encryptedFacilitatorCode = encryptedCode
	}

	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		d.Logger.Error("create retro error", zap.Error(err))
		return nil, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO thunderdome.retro (
			owner_id, team_id, name, phase, join_code, facilitator_code,
			max_votes, brainstorm_visibility, phase_time_limits, phase_auto_advance,
			allow_cumulative_voting, hide_votes_during_voting, template_id, anonymous_items, discussion_phase
		)
		VALUES ($1, NULLIF($2::text, '')::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_date, updated_date;
	`, ownerID, teamID, retroName, phase, encryptedJoinCode, encryptedFacilitatorCode, maxVotes, brainstormVisibility,
		flow.PhaseLimits, phaseAutoAdvance, allowCumulativeVoting, hideVotesDuringVoting, templateID, flow.Anonymous(),
		flow.Discussion(),
	).Scan(
		&retro.ID, &retro.CreatedDate, &retro.UpdatedDate,
	)

	if err != nil {
		d.Logger.Error("create retro error", zap.Error(err),
			zap.String("owner_id", ownerID), zap.String("name", retroName))
		return nil, fmt.Errorf("failed to insert into retro table: %v", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO thunderdome.retro_facilitator (retro_id, user_id)
		VALUES ($1, $2)
	`, retro.ID, ownerID)

	if err != nil {
		d.Logger.Error("create retro error", zap.Error(err))
		return nil, fmt.Errorf("failed to insert into retro_facilitator table: %v", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO thunderdome.retro_user (retro_id, user_id)
		VALUES ($1, $2)
	`, retro.ID, ownerID)

	if err != nil {
		d.Logger.Error("create retro error", zap.Error(err))
		return nil, fmt.Errorf("failed to insert into retro_user table: %v", err)
	}

	if err = tx.Commit(); err != nil {
		d.Logger.Error("create retro error", zap.Error(err))
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return retro, nil
}

// EditRetro updates the retro by ID
func (d *Service) EditRetro(
	retroID string, retroName string, joinCode string, facilitatorCode string,
	maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, hideVotesDuringVoting bool,
	flow thunderdome.RetroFlowSettings) error {
	var encryptedJoinCode string
	var encryptedFacilitatorCode string

	if joinCode != "" {
		encryptedCode, codeErr := db.Encrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return fmt.Errorf("edit retro encrypt join code error: %v", codeErr)
		}
		encryptedJoinCode = encryptedCode
	}

	if facilitatorCode != "" {
		encryptedCode, codeErr := db.Encrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return fmt.Errorf("edit retro encrypt join facilitator error: %v", codeErr)
		}
		encryptedFacilitatorCode = encryptedCode
	}

	if _, err := d.DB.Exec(`UPDATE thunderdome.retro
    SET name = $2, join_code = $3, facilitator_code = $4, max_votes = $5,
        brainstorm_visibility = $6, phase_auto_advance = $7, hide_votes_during_voting = $8, phase_time_limits = $9,
        allow_cumulative_voting = COALESCE($10, allow_cumulative_voting),
        anonymous_items = COALESCE($11, anonymous_items),
        -- a retro that is discussing keeps the phase it is in
        discussion_phase = CASE WHEN phase = 'discuss' THEN true ELSE COALESCE($12, discussion_phase) END,
        updated_date = NOW()
    WHERE id = $1;`,
		retroID, retroName, encryptedJoinCode, encryptedFacilitatorCode,
		maxVotes, brainstormVisibility, phaseAutoAdvance, hideVotesDuringVoting,
		flow.PhaseLimits, flow.AllowCumulativeVoting, flow.AnonymousItems, flow.DiscussionPhase,
	); err != nil {
		return fmt.Errorf("edit retro query error: %v", err)
	}

	return nil
}

// RetroGetByID gets a retro by ID
func (d *Service) RetroGetByID(retroID string, userID string) (*thunderdome.Retro, error) {
	var b = &thunderdome.Retro{
		ID:           retroID,
		Users:        make([]*thunderdome.RetroUser, 0),
		Items:        make([]*thunderdome.RetroItem, 0),
		Groups:       make([]*thunderdome.RetroGroup, 0),
		ActionItems:  make([]*thunderdome.RetroAction, 0),
		Votes:        make([]*thunderdome.RetroVote, 0),
		Facilitators: make([]string, 0),
		ReadyUsers:   make([]string, 0),
	}

	// get retro
	var joinCode string
	var facilitatorCode string
	var facilitators string
	var readyUsers string
	var template string
	err := d.DB.QueryRow(
		`SELECT
			r.id, r.name, r.owner_id, COALESCE(r.team_id::TEXT, ''), r.phase, r.phase_time_start, r.phase_auto_advance,
			r.phase_time_limits,
			 COALESCE(r.join_code, ''), COALESCE(r.facilitator_code, ''), r.allow_cumulative_voting,
			r.max_votes, r.brainstorm_visibility, r.ready_users, r.created_date, r.updated_date, r.template_id,
			CASE WHEN COUNT(rf) = 0 THEN '[]'::json ELSE array_to_json(array_agg(rf.user_id)) END AS facilitators,
			hide_votes_during_voting, r.anonymous_items, r.discussion_phase, COALESCE(r.focus_group_id::text, ''),
			(SELECT row_to_json(t.*) as template FROM thunderdome.retro_template t WHERE t.id = r.template_id) AS template
		FROM thunderdome.retro r
		LEFT JOIN thunderdome.retro_facilitator rf ON r.id = rf.retro_id
		WHERE r.id = $1
		GROUP BY r.id`,
		retroID,
	).Scan(
		&b.ID,
		&b.Name,
		&b.OwnerID,
		&b.TeamID,
		&b.Phase,
		&b.PhaseTimeStart,
		&b.PhaseAutoAdvance,
		b.LimitsDest(),
		&joinCode,
		&facilitatorCode,
		&b.AllowCumulativeVoting,
		&b.MaxVotes,
		&b.BrainstormVisibility,
		&readyUsers,
		&b.CreatedDate,
		&b.UpdatedDate,
		&b.TemplateID,
		&facilitators,
		&b.HideVotesDuringVoting,
		&b.AnonymousItems,
		&b.DiscussionPhase,
		&b.FocusGroupID,
		&template,
	)
	if err != nil {
		d.Logger.Error("get retro error", zap.Error(err))
		return nil, fmt.Errorf("get retro query error: %v", err)
	}

	facilError := json.Unmarshal([]byte(facilitators), &b.Facilitators)
	if facilError != nil {
		d.Logger.Error("facilitators json error", zap.Error(facilError))
	}
	isFacilitator := db.Contains(b.Facilitators, userID)

	if joinCode != "" {
		decryptedCode, codeErr := db.Decrypt(joinCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("get retro decrypt join code error: %v", codeErr)
		}
		b.JoinCode = decryptedCode
	}

	if facilitatorCode != "" && isFacilitator {
		decryptedCode, codeErr := db.Decrypt(facilitatorCode, d.AESHashKey)
		if codeErr != nil {
			return nil, fmt.Errorf("get retro decrypt join facilitator error: %v", codeErr)
		}
		b.FacilitatorCode = decryptedCode
	}

	readyUsersError := json.Unmarshal([]byte(readyUsers), &b.ReadyUsers)
	if readyUsersError != nil {
		d.Logger.Error("ready users json error", zap.Error(readyUsersError))
	}

	templateError := json.Unmarshal([]byte(template), &b.Template)
	if templateError != nil {
		d.Logger.Error("retro template json error", zap.Error(templateError))
		return nil, fmt.Errorf("get retro template error: %v", templateError)
	}

	b.Items = d.GetRetroItems(retroID)
	b.Groups = d.GetRetroGroups(retroID)
	b.Users = d.RetroGetUsers(retroID)
	b.ActionItems = d.GetRetroActions(retroID)
	b.Votes = d.GetRetroVotes(retroID)
	// a score that can't be read leaves the retro without one, rather than failing to open it
	roti, rotiErr := d.GetRetroRoti(context.Background(), retroID, userID)
	if rotiErr != nil {
		d.Logger.Error("get retro roti error", zap.Error(rotiErr), zap.String("retro_id", retroID))
	}
	b.Roti = roti

	return b, nil
}

// RetroGetByUser gets a list of retros by UserID
func (d *Service) RetroGetByUser(userID string, limit int, offset int) ([]*thunderdome.Retro, int, error) {
	var retros = make([]*thunderdome.Retro, 0)
	var count int

	e := d.DB.QueryRow(`
		WITH user_teams AS (
			SELECT t.id FROM thunderdome.team_user tu
			LEFT JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1
		),
		team_retros AS (
			SELECT id FROM thunderdome.retro WHERE team_id IN (SELECT id FROM user_teams)
		),
		user_retros AS (
			SELECT u.retro_id AS id FROM thunderdome.retro_user u
			WHERE u.user_id = $1 AND u.abandoned = false
		),
		retros AS (
			SELECT id from user_retros UNION SELECT id FROM team_retros
		)
		SELECT COUNT(*) FROM retros;
	`, userID).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get retros by user count query error: %v", e)
	}

	retroRows, retrosErr := d.DB.Query(`
		WITH user_teams AS (
			SELECT t.id, t.name FROM thunderdome.team_user tu
			LEFT JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE tu.user_id = $1
		),
		team_retros AS (
			SELECT id FROM thunderdome.retro WHERE team_id IN (SELECT id FROM user_teams)
		),
		user_retros AS (
			SELECT u.retro_id AS id FROM thunderdome.retro_user u
			WHERE u.user_id = $1 AND u.abandoned = false
		),
		retros AS (
			SELECT id from user_retros UNION SELECT id FROM team_retros
		)
		SELECT r.id, r.name, r.owner_id, COALESCE(r.team_id::TEXT, ''), r.phase, COALESCE((r.phase_time_limits->>'brainstorm')::int, 0), r.phase_auto_advance, r.template_id,
		 r.allow_cumulative_voting, r.created_date, r.updated_date,
		  MIN(COALESCE(t.name, '')) as teamName,
		  hide_votes_during_voting,
		  (SELECT row_to_json(t.*) as template FROM thunderdome.retro_template t WHERE t.id = r.template_id) AS template
		FROM thunderdome.retro r
		LEFT JOIN user_teams t ON t.id = r.team_id
		WHERE r.id IN (SELECT id FROM retros)
		GROUP BY r.id, r.created_date ORDER BY r.created_date DESC LIMIT $2 OFFSET $3;
	`, userID, limit, offset)
	if retrosErr != nil {
		d.Logger.Error("get retros by user error", zap.Error(retrosErr))
		return nil, count, fmt.Errorf("get retro by user query error: %v", retrosErr)
	}

	defer retroRows.Close()
	for retroRows.Next() {
		var b = &thunderdome.Retro{
			Users: make([]*thunderdome.RetroUser, 0),
		}
		var Template string
		if err := retroRows.Scan(
			&b.ID,
			&b.Name,
			&b.OwnerID,
			&b.TeamID,
			&b.Phase,
			&b.PhaseTimeLimitMin,
			&b.PhaseAutoAdvance,
			&b.TemplateID,
			&b.AllowCumulativeVoting,
			&b.CreatedDate,
			&b.UpdatedDate,
			&b.TeamName,
			&b.HideVotesDuringVoting,
			&Template,
		); err != nil {
			d.Logger.Error("get retro by user error", zap.Error(err))
		} else {
			templateError := json.Unmarshal([]byte(Template), &b.Template)
			if templateError != nil {
				d.Logger.Error("retro template json error", zap.Error(templateError))
				return nil, count, fmt.Errorf("get retro by user template error: %v", templateError)
			}

			retros = append(retros, b)
		}
	}

	return retros, count, nil
}

// RetroAdvancePhase sets the phase for the retro
func (d *Service) RetroAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error) {
	return d.advancePhase(retroID, phase, false)
}

// RetroAutoAdvancePhase moves the retro on to the phase after the one before it, for advances several clients
// trigger at once (time ran out, everyone done). Only the first of them takes effect, the rest get
// ErrRetroPhaseAlreadyChanged instead of restarting the phase they were beaten to.
func (d *Service) RetroAutoAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error) {
	if slices.Index(thunderdome.RetroPhases, phase) < 1 {
		return nil, thunderdome.ErrRetroInvalidPhase
	}

	return d.advancePhase(retroID, phase, true)
}

// advancePhase sets the phase. An automatic advance only takes effect when the retro is still in the phase before it,
// and never leaves the discussion, that is for a facilitator to end.
func (d *Service) advancePhase(retroID string, phase string, auto bool) (*thunderdome.Retro, error) {
	var b thunderdome.Retro

	if !thunderdome.IsRetroPhase(phase) {
		return nil, thunderdome.ErrRetroInvalidPhase
	}

	// Start a transaction
	tx, err := d.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback if not committed

	// Get previous retro phase
	var previousPhase string
	var discussion bool
	err = tx.QueryRow(
		`SELECT phase, discussion_phase FROM thunderdome.retro WHERE id = $1 FOR UPDATE;`,
		retroID,
	).Scan(&previousPhase, &discussion)
	if err != nil {
		return nil, fmt.Errorf("failed to get previous retro phase: %w", err)
	}
	if phase == "discuss" && !discussion {
		return nil, thunderdome.ErrRetroInvalidPhase
	}
	if auto {
		if previousPhase != thunderdome.PhaseBefore(phase, discussion) {
			return nil, thunderdome.ErrRetroPhaseAlreadyChanged
		}
		if previousPhase == "discuss" {
			return nil, thunderdome.ErrRetroInvalidPhase
		}
	}

	// Update the retro phase
	err = tx.QueryRow(
		`UPDATE thunderdome.retro
			SET updated_date = NOW(), phase = $2::varchar, phase_time_start = NOW(), ready_users = '[]'::jsonb,
				-- the discussion starts on the group with the most votes unless it is picking up where it left off
				focus_group_id = CASE WHEN $2::varchar = 'discuss' THEN COALESCE(focus_group_id, (
					SELECT g.id FROM thunderdome.retro_group g
					LEFT JOIN thunderdome.retro_group_vote v ON v.group_id = g.id
					WHERE g.retro_id = $1 AND EXISTS (SELECT 1 FROM thunderdome.retro_item i WHERE i.group_id = g.id)
					GROUP BY g.id ORDER BY COALESCE(SUM(v.vote_count), 0) DESC, g.created_date ASC LIMIT 1
				)) ELSE focus_group_id END
			WHERE id = $1 RETURNING name, phase_time_start, hide_votes_during_voting, template_id,
				brainstorm_visibility, anonymous_items, discussion_phase, COALESCE(focus_group_id::text, '');`,
		retroID, phase,
	).Scan(&b.Name, &b.PhaseTimeStart, &b.HideVotesDuringVoting, &b.TemplateID,
		&b.BrainstormVisibility, &b.AnonymousItems, &b.DiscussionPhase, &b.FocusGroupID)
	if err != nil {
		return nil, fmt.Errorf("retro advance phase query error: %v", err)
	}

	// Delete any existing user votes for the retro if advancing to voting phase from grouping phase
	if previousPhase == "group" && phase == "vote" {
		_, err := tx.Exec(`
            DELETE FROM thunderdome.retro_group_vote
            WHERE retro_id = $1;
        `, retroID)

		if err != nil {
			return nil, fmt.Errorf("failed to update vote: %w", err)
		}

		// the groups may have changed since they were last discussed
		_, err = tx.Exec(`UPDATE thunderdome.retro_group SET discussed = false WHERE retro_id = $1;`, retroID)
		if err != nil {
			return nil, fmt.Errorf("failed to reset discussed groups: %w", err)
		}
		_, err = tx.Exec(`UPDATE thunderdome.retro SET focus_group_id = NULL WHERE id = $1;`, retroID)
		if err != nil {
			return nil, fmt.Errorf("failed to reset retro focus: %w", err)
		}
		b.FocusGroupID = ""
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	b.ID = retroID
	b.Items = d.GetRetroItems(retroID)
	b.Groups = d.GetRetroGroups(retroID)
	b.ActionItems = d.GetRetroActions(retroID)
	b.Votes = d.GetRetroVotes(retroID)
	b.Phase = phase

	return &b, nil
}

// RetroExtendPhaseTime gives the current timed phase more time and returns its new phase_time_start
func (d *Service) RetroExtendPhaseTime(ctx context.Context, retroID string, minutes int) (time.Time, error) {
	var phaseTimeStart time.Time

	// clients count down from phase_time_start, so moving it moves the end of the phase.
	// GREATEST keeps time that already ran out from being deducted from the extension.
	err := d.DB.QueryRowContext(ctx, `
		UPDATE thunderdome.retro r
		SET updated_date = NOW(),
			phase_time_start = GREATEST(r.phase_time_start, NOW() - make_interval(mins => l.limit_min))
				+ make_interval(mins => $2)
		FROM (
			SELECT id, CASE phase
				WHEN 'brainstorm' THEN COALESCE((phase_time_limits->>'brainstorm')::int, 0)
				WHEN 'group' THEN COALESCE((phase_time_limits->>'group')::int, 0)
				WHEN 'vote' THEN COALESCE((phase_time_limits->>'vote')::int, 0)
				WHEN 'discuss' THEN COALESCE((phase_time_limits->>'discuss')::int, 0)
				WHEN 'action' THEN COALESCE((phase_time_limits->>'action')::int, 0)
				ELSE 0 END AS limit_min
			FROM thunderdome.retro WHERE id = $1
		) l
		WHERE r.id = l.id AND l.limit_min > 0
		RETURNING r.phase_time_start;`,
		retroID, minutes,
	).Scan(&phaseTimeStart)
	if errors.Is(err, sql.ErrNoRows) {
		return phaseTimeStart, thunderdome.ErrRetroPhaseNotTimed
	}
	if err != nil {
		return phaseTimeStart, fmt.Errorf("extend retro phase time query error: %w", err)
	}

	return phaseTimeStart, nil
}

// GetRetroPhaseGuard reads the retro's phase and whether the user is a facilitator
func (d *Service) GetRetroPhaseGuard(ctx context.Context, retroID string, userID string) (thunderdome.RetroPhaseGuard, error) {
	var g thunderdome.RetroPhaseGuard

	err := d.DB.QueryRowContext(ctx, `
		SELECT r.phase,
			EXISTS (SELECT 1 FROM thunderdome.retro_facilitator f WHERE f.retro_id = r.id AND f.user_id = $2)
		FROM thunderdome.retro r WHERE r.id = $1;`,
		retroID, userID,
	).Scan(&g.Phase, &g.IsFacilitator)
	if err != nil {
		return g, fmt.Errorf("get retro phase guard query error: %w", err)
	}

	return g, nil
}

// RetroDelete removes all retro associations and the retro itself from DB by Id
func (d *Service) RetroDelete(retroID string) error {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro WHERE id = $1;`, retroID); err != nil {
		return fmt.Errorf("delete retro query error: %v", err)
	}

	return nil
}

// GetRetros gets a list of retros
func (d *Service) GetRetros(limit int, offset int) ([]*thunderdome.Retro, int, error) {
	var retros = make([]*thunderdome.Retro, 0)
	var count int

	err := d.DB.QueryRow(
		"SELECT COUNT(*) FROM thunderdome.retro;",
	).Scan(
		&count,
	)
	if err != nil {
		return nil, count, fmt.Errorf("get retros count query error: %v", err)
	}

	rows, retrosErr := d.DB.Query(`
		SELECT r.id, COALESCE(r.team_id::TEXT, ''), r.name, r.phase, COALESCE((r.phase_time_limits->>'brainstorm')::int, 0), r.phase_auto_advance, r.allow_cumulative_voting,
		 r.created_date, r.updated_date, r.hide_votes_during_voting, r.template_id,
		 (SELECT row_to_json(t.*) as template FROM thunderdome.retro_template t WHERE t.id = r.template_id) AS template
		FROM thunderdome.retro r
		GROUP BY r.id ORDER BY r.created_date DESC
		LIMIT $1 OFFSET $2;
	`, limit, offset)
	if retrosErr != nil {
		return nil, count, fmt.Errorf("get retros query error: %v", retrosErr)
	}

	defer rows.Close()
	for rows.Next() {
		var b = &thunderdome.Retro{
			Users: make([]*thunderdome.RetroUser, 0),
		}
		var template string
		if err := rows.Scan(
			&b.ID,
			&b.TeamID,
			&b.Name,
			&b.Phase,
			&b.PhaseTimeLimitMin,
			&b.PhaseAutoAdvance,
			&b.AllowCumulativeVoting,
			&b.CreatedDate,
			&b.UpdatedDate,
			&b.HideVotesDuringVoting,
			&b.TemplateID,
			&template,
		); err != nil {
			d.Logger.Error("get retros error", zap.Error(err))
		} else {
			templateError := json.Unmarshal([]byte(template), &b.Template)
			if templateError != nil {
				d.Logger.Error("retro template json error", zap.Error(templateError))
				return nil, count, fmt.Errorf("get retro by user template error: %v", templateError)
			}

			retros = append(retros, b)
		}
	}

	return retros, count, nil
}

// GetActiveRetros gets a list of active retros
func (d *Service) GetActiveRetros(limit int, offset int) ([]*thunderdome.Retro, int, error) {
	var retros = make([]*thunderdome.Retro, 0)
	var count int

	err := d.DB.QueryRow(
		"SELECT COUNT(DISTINCT ru.retro_id) FROM thunderdome.retro_user ru WHERE ru.active IS TRUE;",
	).Scan(
		&count,
	)
	if err != nil {
		return nil, count, fmt.Errorf("get active retros count query error: %v", err)
	}

	rows, retrosErr := d.DB.Query(`
		SELECT r.id, COALESCE(r.team_id::TEXT, ''), r.name, r.phase, COALESCE((r.phase_time_limits->>'brainstorm')::int, 0), r.phase_auto_advance,
		 r.allow_cumulative_voting, r.hide_votes_during_voting,
		r.created_date, r.updated_date,
		r.template_id, (SELECT row_to_json(t.*) as template FROM thunderdome.retro_template t WHERE t.id = r.template_id) AS template
		FROM thunderdome.retro_user ru
		LEFT JOIN thunderdome.retro r ON r.id = ru.retro_id
		WHERE ru.active IS TRUE GROUP BY r.id
		LIMIT $1 OFFSET $2;
	`, limit, offset)
	if retrosErr != nil {
		return nil, count, fmt.Errorf("get active retros query error: %v", retrosErr)
	}

	defer rows.Close()
	for rows.Next() {
		var b = &thunderdome.Retro{
			Users: make([]*thunderdome.RetroUser, 0),
		}
		var template string
		if err := rows.Scan(
			&b.ID,
			&b.TeamID,
			&b.Name,
			&b.Phase,
			&b.PhaseTimeLimitMin,
			&b.PhaseAutoAdvance,
			&b.AllowCumulativeVoting,
			&b.HideVotesDuringVoting,
			&b.CreatedDate,
			&b.UpdatedDate,
			&b.TemplateID,
			&template,
		); err != nil {
			d.Logger.Error("get active retros error", zap.Error(err))
		} else {
			templateError := json.Unmarshal([]byte(template), &b.Template)
			if templateError != nil {
				d.Logger.Error("retro template json error", zap.Error(templateError))
				return nil, count, fmt.Errorf("get retro by user template error: %v", templateError)
			}

			retros = append(retros, b)
		}
	}

	return retros, count, nil
}

// GetRetroView reads the phase and the settings that decide how much of the retro's items a person may see
func (d *Service) GetRetroView(ctx context.Context, retroID string) (thunderdome.RetroView, error) {
	var v thunderdome.RetroView

	err := d.DB.QueryRowContext(ctx, `
		SELECT phase, brainstorm_visibility, anonymous_items FROM thunderdome.retro WHERE id = $1;`,
		retroID,
	).Scan(&v.Phase, &v.BrainstormVisibility, &v.AnonymousItems)
	if err != nil {
		return v, fmt.Errorf("get retro view query error: %w", err)
	}

	return v, nil
}
