// Package growth stores where people stand against competencies and what they plan to work on
package growth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/competency"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// Service stores ratings and growth plans
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// writer is true of a member of the organization who does more than look on
func writer(user string, org string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_organization_user gw
		WHERE gw.organization_id = ` + org + ` AND gw.user_id = ` + user + ` AND gw.role <> 'VIEWER')`
}

// Organizations lists the organizations the user has a growth plan in
func (s *Service) Organizations(ctx context.Context, userID string) ([]*thunderdome.GrowthOrganization, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id, COALESCE(o.name, ''), `+writer("$1::uuid", "o.id")+`
		FROM thunderdome.organization o
		WHERE `+db.MemberHasFeature(thunderdome.ScopeFeatureGrowth, "$1::uuid", "o.id")+` ORDER BY lower(o.name), o.id`,
		userID)
	if err != nil {
		return nil, fmt.Errorf("list growth organizations error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.GrowthOrganization, 0)
	for rows.Next() {
		o := &thunderdome.GrowthOrganization{}
		if err := rows.Scan(&o.ID, &o.Name, &o.CanWrite); err != nil {
			return nil, fmt.Errorf("scan growth organization error: %w", err)
		}
		found = append(found, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list growth organizations error: %w", err)
	}

	return found, nil
}

// People lists those besides the reader whose growth they can see
func (s *Service) People(ctx context.Context, readerID string, orgID string) ([]*thunderdome.GrowthPerson, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id, u.name FROM thunderdome.active_organization_user m
		JOIN thunderdome.users u ON u.id = m.user_id
		WHERE m.organization_id = $2::uuid AND u.id <> $1::uuid AND `+
		db.GrowthReadable("$2::uuid", "u.id", "$1::uuid")+`
		ORDER BY lower(u.name), u.id`, readerID, orgID)
	if err != nil {
		return nil, fmt.Errorf("list growth people error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.GrowthPerson, 0)
	for rows.Next() {
		p := &thunderdome.GrowthPerson{}
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, fmt.Errorf("scan growth person error: %w", err)
		}
		found = append(found, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list growth people error: %w", err)
	}

	return found, nil
}

type standing struct {
	name                    string
	writes, rates, measured bool
}

type rowQueryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// standing is what the reader may do with the subject's growth, not found where they can't see it. Measured is set
// while competencies are on for both of them.
func (s *Service) standing(ctx context.Context, q rowQueryer, readerID string, orgID string, userID string,
) (standing, error) {
	var found standing
	err := q.QueryRowContext(ctx, `SELECT u.name, `+writer("$1::uuid", "$2::uuid")+`,
			`+db.GrowthRater("$2::uuid", "$3::uuid", "$1::uuid")+`,
			`+db.MemberHasFeature(thunderdome.ScopeFeatureCompetencies, "$1::uuid", "$2::uuid")+`
				AND `+db.MemberHasFeature(thunderdome.ScopeFeatureCompetencies, "$3::uuid", "$2::uuid")+`
		FROM thunderdome.users u
		WHERE u.id = $3::uuid AND `+db.GrowthReadable("$2::uuid", "$3::uuid", "$1::uuid"),
		readerID, orgID, userID).Scan(&found.name, &found.writes, &found.rates, &found.measured)
	if errors.Is(err, sql.ErrNoRows) {
		return found, thunderdome.ErrGrowthNotFound
	}
	if err != nil {
		return found, fmt.Errorf("growth access error: %w", err)
	}

	return found, nil
}

// Profile gets a person's ratings and growth plan as the reader sees them
func (s *Service) Profile(ctx context.Context, readerID string, orgID string, userID string,
) (*thunderdome.GrowthProfile, error) {
	stands, err := s.standing(ctx, s.DB, readerID, orgID, userID)
	if err != nil {
		return nil, err
	}
	own := readerID == userID
	profile := &thunderdome.GrowthProfile{
		UserID: userID, UserName: stands.name, Own: own,
		CanWrite:     stands.writes && (own || stands.rates),
		Competencies: make([]*thunderdome.GrowthCompetency, 0),
		Roles:        make([]*thunderdome.CompetencyRole, 0),
		Skills:       make([]*thunderdome.SkillChoice, 0),
	}
	profile.CanRate = profile.CanWrite && stands.measured

	// ratings are the person's and their raters', a reporting lead whose role writes no reviews sees the plan only
	if stands.measured && (own || stands.rates) {
		if err := s.measure(ctx, readerID, orgID, userID, profile); err != nil {
			return nil, err
		}
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT a.id, a.title, a.note, COALESCE(c.id::text, ''), COALESCE(c.name, ''),
			COALESCE(a.due_date::text, ''), COALESCE((a.done_at AT TIME ZONE 'UTC')::date::text, ''),
			COALESCE(a.created_by = $3::uuid, FALSE), COALESCE(s.id::text, ''), COALESCE(s.name, '')
		FROM thunderdome.growth_action a
		LEFT JOIN (thunderdome.organization_skill s
			JOIN thunderdome.organization o ON o.id = s.organization_id AND o.profiles_enabled)
			ON s.id = a.skill_id AND s.organization_id = a.organization_id
		LEFT JOIN thunderdome.competency c ON c.id = a.competency_id AND $4::boolean
		WHERE a.organization_id = $1::uuid AND a.user_id = $2::uuid
		ORDER BY a.done_at IS NOT NULL, a.done_at DESC, a.due_date NULLS LAST, a.created_at, a.id`,
		orgID, userID, readerID, stands.measured)
	if err != nil {
		return nil, fmt.Errorf("list growth actions error: %w", err)
	}
	defer rows.Close()

	profile.Actions = make([]*thunderdome.GrowthAction, 0)
	for rows.Next() {
		a := &thunderdome.GrowthAction{}
		var added bool
		if err := rows.Scan(&a.ID, &a.Title, &a.Note, &a.CompetencyID, &a.CompetencyName, &a.DueDate, &a.DoneDate,
			&added, &a.SkillID, &a.SkillName); err != nil {
			return nil, fmt.Errorf("scan growth action error: %w", err)
		}
		a.CanDelete = profile.CanWrite && (own || added)
		profile.Actions = append(profile.Actions, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list growth actions error: %w", err)
	}
	_ = rows.Close()
	if err := s.addMentors(ctx, orgID, userID, profile.Actions); err != nil {
		return nil, err
	}
	if profile.CanWrite {
		if profile.Skills, err = db.SkillChoices(ctx, s.DB, orgID); err != nil {
			return nil, err
		}
	}

	return profile, nil
}

// measure fills in the competencies with the person's ratings, and what roles expect
func (s *Service) measure(ctx context.Context, readerID string, orgID string, userID string,
	profile *thunderdome.GrowthProfile,
) error {
	competencies, err := competency.List(ctx, s.DB, orgID)
	if err != nil {
		return err
	}
	byID := make(map[string]*thunderdome.GrowthCompetency, len(competencies))
	for _, c := range competencies {
		rated := &thunderdome.GrowthCompetency{Competency: *c, Ratings: make([]*thunderdome.GrowthRating, 0)}
		byID[c.ID] = rated
		profile.Competencies = append(profile.Competencies, rated)
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT g.competency_id, COALESCE(g.rater_id = g.user_id, FALSE),
			COALESCE(g.rater_id = $3::uuid, FALSE), g.level, COALESCE(u.name, '')
		FROM thunderdome.growth_rating g
		JOIN thunderdome.competency c ON c.id = g.competency_id AND c.organization_id = $1
		LEFT JOIN thunderdome.users u ON u.id = g.rater_id
		WHERE g.user_id = $2 ORDER BY lower(u.name), g.rater_id`, orgID, userID, readerID)
	if err != nil {
		return fmt.Errorf("list growth ratings error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, rater string
		var self, mine bool
		var level int
		if err := rows.Scan(&id, &self, &mine, &level, &rater); err != nil {
			return fmt.Errorf("scan growth rating error: %w", err)
		}
		rated := byID[id]
		// a level since removed says nothing
		if rated == nil || level > len(rated.Levels) {
			continue
		}
		if self {
			rated.Self = level
		} else {
			rated.Ratings = append(rated.Ratings, &thunderdome.GrowthRating{RaterName: rater, Level: level, Mine: mine})
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list growth ratings error: %w", err)
	}

	// the roles marked are the person's, and nothing here is managed
	if profile.Roles, err = competency.Roles(ctx, s.DB, userID, orgID); err != nil {
		return err
	}
	for _, r := range profile.Roles {
		r.CanManage = false
	}

	return nil
}

// Rate keeps the actor's rating of a competency, their own or of someone whose reviews they may write. A level of 0
// takes it back.
func (s *Service) Rate(ctx context.Context, actorID string, orgID string, userID string, competencyID string,
	level int,
) error {
	stands, err := s.planner(ctx, s.DB, actorID, orgID, userID)
	if err != nil {
		return err
	}
	if !stands.measured {
		return thunderdome.ErrGrowthNotFound
	}

	var levels int
	err = s.DB.QueryRowContext(ctx, `SELECT jsonb_array_length(levels) FROM thunderdome.competency
		WHERE organization_id = $1 AND id = $2`, orgID, competencyID).Scan(&levels)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrGrowthNotFound
	}
	if err != nil {
		return fmt.Errorf("rated competency error: %w", err)
	}
	if level < 0 || level > levels {
		return thunderdome.ErrGrowthInvalid
	}

	if level == 0 {
		_, err = s.DB.ExecContext(ctx, `DELETE FROM thunderdome.growth_rating
			WHERE user_id = $1 AND competency_id = $2 AND rater_id = $3`, userID, competencyID, actorID)
	} else {
		_, err = s.DB.ExecContext(ctx, `INSERT INTO thunderdome.growth_rating (user_id, competency_id, rater_id, level)
			VALUES ($1, $2, $3, $4) ON CONFLICT (user_id, competency_id, rater_id)
			DO UPDATE SET level = $4, updated_at = NOW()`, userID, competencyID, actorID, level)
	}
	if err != nil {
		return fmt.Errorf("rate competency error: %w", err)
	}

	return nil
}

// planner is what the actor may do with the person's plan, refused where they only read it
func (s *Service) planner(ctx context.Context, q rowQueryer, actorID string, orgID string, userID string,
) (standing, error) {
	stands, err := s.standing(ctx, q, actorID, orgID, userID)
	if err != nil {
		return stands, err
	}
	if !stands.writes || (actorID != userID && !stands.rates) {
		return stands, thunderdome.ErrGrowthReadOnly
	}

	return stands, nil
}

// AddAction puts something on a person's growth plan
func (s *Service) AddAction(ctx context.Context, actorID string, orgID string, userID string,
	input thunderdome.GrowthActionInput,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("add growth action begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// one at a time for each person, so that the limit holds
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"growth:"+userID); err != nil {
		return fmt.Errorf("add growth action lock error: %w", err)
	}
	stands, err := s.planner(ctx, tx, actorID, orgID, userID)
	if err != nil {
		return err
	}
	if input.SkillID != "" {
		var offered bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.organization_skill s
			JOIN thunderdome.organization o ON o.id = s.organization_id AND o.profiles_enabled
			WHERE s.organization_id = $1 AND s.id = $2 AND `+db.SkillOffered+`)`,
			orgID, input.SkillID).Scan(&offered); err != nil {
			return fmt.Errorf("add growth action skill error: %w", err)
		}
		if !offered {
			return thunderdome.ErrGrowthInvalid
		}
	}
	var count int
	var known bool
	if err := tx.QueryRowContext(ctx, `SELECT count(*),
			$3::text = '' OR EXISTS (SELECT 1 FROM thunderdome.competency c
				WHERE c.organization_id = $1::uuid AND c.id = NULLIF($3::text, '')::uuid)
		FROM thunderdome.growth_action WHERE organization_id = $1::uuid AND user_id = $2::uuid`,
		orgID, userID, input.CompetencyID).Scan(&count, &known); err != nil {
		return fmt.Errorf("add growth action check error: %w", err)
	}
	if count >= thunderdome.GrowthActionsLimit {
		return thunderdome.ErrGrowthFull
	}
	if !known || (input.CompetencyID != "" && !stands.measured) {
		return thunderdome.ErrGrowthInvalid
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.growth_action
			(organization_id, user_id, competency_id, title, note, due_date, created_by, skill_id)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, NULLIF($6, '')::date, $7, NULLIF($8, '')::uuid)`,
		orgID, userID, input.CompetencyID, input.Title, input.Note, input.DueDate, actorID, input.SkillID); err != nil {
		return fmt.Errorf("add growth action error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("add growth action commit error: %w", err)
	}

	return nil
}

// SetActionDone ticks an action off, or opens it again
func (s *Service) SetActionDone(ctx context.Context, actorID string, orgID string, userID string, actionID string,
	done bool,
) error {
	if _, err := s.planner(ctx, s.DB, actorID, orgID, userID); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.growth_action
		SET done_at = CASE WHEN $4 THEN COALESCE(done_at, NOW()) END
		WHERE organization_id = $1 AND user_id = $2 AND id = $3`, orgID, userID, actionID, done)

	return affected("set growth action", result, err)
}

// DeleteAction removes an action, which the person or whoever added it can
func (s *Service) DeleteAction(ctx context.Context, actorID string, orgID string, userID string, actionID string,
) error {
	if _, err := s.planner(ctx, s.DB, actorID, orgID, userID); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.growth_action
		WHERE organization_id = $1 AND user_id = $2 AND id = $3 AND ($4::uuid = $2::uuid OR created_by = $4::uuid)`,
		orgID, userID, actionID, actorID)

	return affected("delete growth action", result, err)
}

func affected(action string, result sql.Result, err error) error {
	if err != nil {
		return fmt.Errorf("%s error: %w", action, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s result error: %w", action, err)
	}
	if count == 0 {
		return thunderdome.ErrGrowthNotFound
	}

	return nil
}
