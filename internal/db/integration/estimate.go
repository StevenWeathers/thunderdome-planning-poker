package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SendEstimates reports whether a game sends its estimates to the tools its stories came from
func (s *Service) SendEstimates(ctx context.Context, pokerID string) (bool, error) {
	var enabled bool
	err := s.DB.QueryRowContext(ctx, `SELECT send_estimates FROM thunderdome.poker WHERE id = $1`, pokerID).Scan(&enabled)
	if err != nil {
		return false, fmt.Errorf("get send estimates: %w", err)
	}

	return enabled, nil
}

// SetSendEstimates turns a game's sending of estimates on or off
func (s *Service) SetSendEstimates(ctx context.Context, pokerID string, enabled bool) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.poker SET send_estimates = $2 WHERE id = $1`, pokerID, enabled)
	if err != nil {
		return fmt.Errorf("set send estimates: %w", err)
	}

	return nil
}

// EstimateSource returns a story's points and the issue it came from, only for a story of the game that has one
func (s *Service) EstimateSource(ctx context.Context, pokerID string, storyID string,
) (string, thunderdome.ExternalRef, error) {
	var points string
	var ref thunderdome.ExternalRef
	err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(ps.points, ''), l.provider, l.base_url, l.container_key, l.external_id, l.external_key, l.url
			FROM thunderdome.poker_story ps
			JOIN thunderdome.external_link l ON l.poker_story_id = ps.id
			WHERE ps.poker_id = $1 AND ps.id = $2`,
		pokerID, storyID,
	).Scan(&points, &ref.Provider, &ref.BaseURL, &ref.ContainerKey, &ref.ExternalID, &ref.ExternalKey, &ref.URL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ref, thunderdome.ErrEstimateStoryNotLinked
	} else if err != nil {
		return "", ref, fmt.Errorf("get estimate source: %w", err)
	}

	return points, ref, nil
}

// GameEstimates returns a game's stories that came from another tool, with what has been sent
func (s *Service) GameEstimates(ctx context.Context, pokerID string) ([]*thunderdome.StoryEstimate, error) {
	stories := make([]*thunderdome.StoryEstimate, 0)
	rows, err := s.DB.QueryContext(ctx,
		`SELECT ps.id, l.provider, l.external_key, l.url, COALESCE(j.state, ''), COALESCE(j.reason, ''),
				COALESCE(j.detail, ''), COALESCE(j.payload->>'value', ''), j.updated_at
			FROM thunderdome.poker_story ps
			JOIN thunderdome.external_link l ON l.poker_story_id = ps.id
			LEFT JOIN thunderdome.integration_job j ON j.poker_story_id = ps.id AND j.kind = $2
			WHERE ps.poker_id = $1
			ORDER BY ps.position`,
		pokerID, thunderdome.JobKindEstimate,
	)
	if err != nil {
		return stories, fmt.Errorf("get game estimates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var e thunderdome.StoryEstimate
		if err := rows.Scan(&e.StoryID, &e.Provider, &e.ExternalKey, &e.URL, &e.State, &e.Reason, &e.Detail,
			&e.Value, &e.UpdatedAt); err != nil {
			return stories, fmt.Errorf("get game estimates scan: %w", err)
		}
		stories = append(stories, &e)
	}
	if err := rows.Err(); err != nil {
		return stories, fmt.Errorf("get game estimates rows: %w", err)
	}

	return stories, nil
}

// EstimateField returns the field chosen for a game's estimates to a container, empty when none has been
func (s *Service) EstimateField(ctx context.Context, pokerID string, ref thunderdome.ExternalRef) (string, error) {
	var fieldID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT field_id FROM thunderdome.poker_estimate_field
			WHERE poker_id = $1 AND provider = $2 AND base_url = $3 AND container_key = $4`,
		pokerID, ref.Provider, ref.BaseURL, ref.ContainerKey,
	).Scan(&fieldID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	} else if err != nil {
		return "", fmt.Errorf("get estimate field: %w", err)
	}

	return fieldID, nil
}

// SetEstimateField chooses the field for a game's estimates to a container
func (s *Service) SetEstimateField(ctx context.Context, pokerID string, ref thunderdome.ExternalRef, fieldID string,
) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.poker_estimate_field (poker_id, provider, base_url, container_key, field_id)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (poker_id, provider, base_url, container_key) DO UPDATE SET field_id = EXCLUDED.field_id`,
		pokerID, ref.Provider, ref.BaseURL, ref.ContainerKey, fieldID)
	if err != nil {
		return fmt.Errorf("set estimate field: %w", err)
	}

	return nil
}

// UserIsAdmin reports whether the user is a global admin
func (s *Service) UserIsAdmin(ctx context.Context, userID string) (bool, error) {
	var admin bool
	err := s.DB.QueryRowContext(ctx, `SELECT type = 'ADMIN' FROM thunderdome.users WHERE id = $1`, userID).Scan(&admin)
	if err != nil {
		return false, fmt.Errorf("get user type: %w", err)
	}

	return admin, nil
}

// Enqueue records the latest thing to send for a story, replacing any earlier one. A job being run keeps its lease,
// so that two aren't sent at once and the older can't arrive last.
func (s *Service) Enqueue(ctx context.Context, job thunderdome.Job) error {
	payload, err := json.Marshal(job.Payload)
	if err != nil {
		return fmt.Errorf("marshal job payload: %w", err)
	}
	_, err = s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.integration_job AS j
				(kind, poker_story_id, user_id, connection_id, payload, state, reason)
			VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7)
			ON CONFLICT (kind, poker_story_id) DO UPDATE SET
				user_id = EXCLUDED.user_id, connection_id = EXCLUDED.connection_id, payload = EXCLUDED.payload,
				state = CASE WHEN j.state = 'running' AND j.lease_until > NOW() THEN 'running' ELSE EXCLUDED.state END,
				reason = EXCLUDED.reason, detail = '', attempts = 0, generation = j.generation + 1,
				run_after = NOW(), updated_at = NOW()`,
		job.Kind, job.StoryID, job.UserID, job.ConnectionID, string(payload), job.State, job.Reason)
	if err != nil {
		return fmt.Errorf("enqueue job: %w", err)
	}

	return nil
}

// Claim takes the next job that is due, or whose run was abandoned, for the length of the lease. Instances sharing
// the database never claim the same one.
func (s *Service) Claim(ctx context.Context, lease time.Duration) (thunderdome.Job, bool, error) {
	var job thunderdome.Job
	var payload []byte
	err := s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.integration_job SET state = 'running', attempts = attempts + 1,
				lease_until = NOW() + make_interval(secs => $1), updated_at = NOW()
			WHERE id = (
				SELECT id FROM thunderdome.integration_job
				WHERE (state = 'pending' AND run_after <= NOW()) OR (state = 'running' AND lease_until < NOW())
				ORDER BY run_after
				FOR UPDATE SKIP LOCKED
				LIMIT 1
			)
			RETURNING id, kind, COALESCE(poker_story_id::text, ''), user_id, COALESCE(connection_id::text, ''),
				payload, state, attempts, generation`,
		lease.Seconds(),
	).Scan(&job.ID, &job.Kind, &job.StoryID, &job.UserID, &job.ConnectionID, &payload, &job.State, &job.Attempts,
		&job.Generation)
	if errors.Is(err, sql.ErrNoRows) {
		return job, false, nil
	} else if err != nil {
		return job, false, fmt.Errorf("claim job: %w", err)
	}
	if err := json.Unmarshal(payload, &job.Payload); err != nil {
		return job, false, fmt.Errorf("unmarshal job payload: %w", err)
	}

	return job, true, nil
}

// Finish records how a claimed job ended, or runs it again at runAfter when the state is pending. A job asked for
// again while it ran goes back to what that request recorded.
func (s *Service) Finish(ctx context.Context, job thunderdome.Job, state string, reason string, detail string,
	runAfter time.Duration,
) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.integration_job SET
				state = CASE WHEN generation = $2 THEN $3 WHEN reason = '' THEN 'pending' ELSE 'skipped' END,
				reason = CASE WHEN generation = $2 THEN $4 ELSE reason END,
				detail = CASE WHEN generation = $2 THEN $5 ELSE detail END,
				run_after = CASE WHEN generation = $2 THEN NOW() + make_interval(secs => $6) ELSE NOW() END,
				lease_until = NULL, updated_at = NOW()
			WHERE id = $1`,
		job.ID, job.Generation, state, reason, detail, runAfter.Seconds())
	if err != nil {
		return fmt.Errorf("finish job: %w", err)
	}

	return nil
}
