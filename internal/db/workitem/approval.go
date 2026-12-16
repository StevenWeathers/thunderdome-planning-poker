package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// approvalState is what decides a requirement's sign off: its settings and what each reviewer decided last
type approvalState struct {
	rule, status       string
	min, tolerance     int
	requested, changed bool
	enabled            bool
	isRequirement      bool
	version            int
	reviewers          []*thunderdome.ItemApprovalReviewer
}

// contentLength is what a requirement's size is told by, the characters of its title and description
const contentLength = `length(i.title) + length(COALESCE(i.description, ''))`

// loadApprovalState reads the settings and reviewers of an item, and for each whether what they last decided still
// stands: the requirement is the version they decided on, or is changed by no more than the tolerance from it.
func loadApprovalState(ctx context.Context, q querier, projectID string, itemID string) (*approvalState, error) {
	state := &approvalState{reviewers: make([]*thunderdome.ItemApprovalReviewer, 0)}
	var length int
	if err := q.QueryRowContext(ctx,
		`SELECT i.approval_rule, i.approval_min, i.approval_tolerance, i.approval_requested, i.approval_status,
			i.approval_version, i.approval_changed, `+contentLength+`, p.requirement_approval, t.is_requirement
		FROM thunderdome.project_item i
		JOIN thunderdome.project p ON p.id = i.project_id
		JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE i.project_id = $1 AND i.id = $2`, projectID, itemID,
	).Scan(&state.rule, &state.min, &state.tolerance, &state.requested, &state.status, &state.version,
		&state.changed, &length, &state.enabled, &state.isRequirement); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrItemNotFound
		}

		return nil, fmt.Errorf("get item approval error: %w", err)
	}

	rows, err := q.QueryContext(ctx,
		`SELECT r.user_id, COALESCE(u.name, ''), COALESCE(d.decision, ''),
			COALESCE(d.version = $2 OR ($3 > 0 AND abs($4 - d.content_length) <= $3), false)
		FROM thunderdome.project_item_approval_reviewer r
		JOIN thunderdome.users u ON u.id = r.user_id
		LEFT JOIN LATERAL (
			SELECT d.decision, d.version, d.content_length FROM thunderdome.project_item_approval_decision d
			WHERE d.item_id = r.item_id AND d.user_id = r.user_id ORDER BY d.created_at DESC, d.id DESC LIMIT 1
		) d ON true
		WHERE r.item_id = $1 ORDER BY lower(u.name), r.user_id`, itemID, state.version, state.tolerance, length)
	if err != nil {
		return nil, fmt.Errorf("list item reviewers error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		reviewer := &thunderdome.ItemApprovalReviewer{}
		var current bool
		if err := rows.Scan(&reviewer.UserID, &reviewer.Name, &reviewer.Decision, &current); err != nil {
			return nil, fmt.Errorf("scan item reviewer error: %w", err)
		}
		// a decision that no longer stands is shown as one that was made, which the reviewer needs to make again
		reviewer.Stale = reviewer.Decision != "" && !current
		state.reviewers = append(state.reviewers, reviewer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item reviewers error: %w", err)
	}

	return state, nil
}

// evaluate gives the state of the sign off and whether the requirement shows as changed since it was approved
func (a *approvalState) evaluate() (status string, changed bool) {
	if len(a.reviewers) == 0 {
		return thunderdome.ItemApprovalNone, false
	}
	approved, requested := 0, false
	for _, reviewer := range a.reviewers {
		switch {
		case reviewer.Decision == thunderdome.ItemApprovalApprove && !reviewer.Stale:
			approved++
		case reviewer.Decision == thunderdome.ItemApprovalApprove:
			changed = true
		case reviewer.Decision == thunderdome.ItemApprovalRequestChanges && !reviewer.Stale:
			requested = true
		}
	}
	needed := len(a.reviewers)
	if a.rule == thunderdome.ItemApprovalRuleMin {
		needed = min(a.min, needed)
	}
	switch {
	case !a.requested:
		status = thunderdome.ItemApprovalDraft
	case requested:
		status = thunderdome.ItemApprovalChangesRequested
	case approved >= needed:
		status = thunderdome.ItemApprovalApproved
	default:
		status = thunderdome.ItemApprovalInReview
	}

	return status, changed && status != thunderdome.ItemApprovalApproved
}

// refreshApproval works out an item's sign off again and keeps it, which a save, a decision and a change of
// reviewers or rule may have changed
func refreshApproval(ctx context.Context, tx *sql.Tx, projectID string, itemID string) error {
	state, err := loadApprovalState(ctx, tx, projectID, itemID)
	if err != nil {
		return err
	}
	status, changed := state.evaluate()
	if status == state.status && changed == state.changed {
		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET approval_status = $2, approval_changed = $3 WHERE id = $1`,
		itemID, status, changed,
	); err != nil {
		return fmt.Errorf("update item approval error: %w", err)
	}

	return nil
}

// refreshApprovalAfterSave is refreshApproval for an item whose title or description was just saved, which counts
// the change as a new version a decision has to be made on again. It does nothing for one with no sign off.
func refreshApprovalAfterSave(ctx context.Context, tx *sql.Tx, projectID string, itemID string,
	before itemContent,
) error {
	var title, description string
	if err := tx.QueryRowContext(ctx,
		`SELECT title, COALESCE(description, '') FROM thunderdome.project_item WHERE id = $1`, itemID,
	).Scan(&title, &description); err != nil {
		return fmt.Errorf("read item content error: %w", err)
	}
	if title == before.title && description == before.description {
		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_item SET approval_version = approval_version + 1 WHERE id = $1`, itemID,
	); err != nil {
		return fmt.Errorf("update item approval version error: %w", err)
	}

	return refreshApproval(ctx, tx, projectID, itemID)
}

// itemContent is what a decision on a requirement is on
type itemContent struct{ title, description string }

func readItemContent(ctx context.Context, q querier, itemID string) (itemContent, error) {
	var content itemContent
	if err := q.QueryRowContext(ctx,
		`SELECT title, COALESCE(description, '') FROM thunderdome.project_item WHERE id = $1`, itemID,
	).Scan(&content.title, &content.description); err != nil {
		return content, fmt.Errorf("read item content error: %w", err)
	}

	return content, nil
}

// GetItemApproval gets the sign off of an item, with every decision made on it
func (s *Service) GetItemApproval(ctx context.Context, projectID string, itemID string) (*thunderdome.ItemApproval, error) {
	state, err := loadApprovalState(ctx, s.DB, projectID, itemID)
	if err != nil {
		return nil, err
	}
	status, changed := state.evaluate()
	approval := &thunderdome.ItemApproval{
		Enabled: state.enabled && state.isRequirement, Status: status, Rule: state.rule, Min: state.min,
		Tolerance: state.tolerance, Requested: state.requested, Changed: changed, Version: state.version,
		Reviewers: state.reviewers, History: make([]*thunderdome.ItemApprovalDecision, 0),
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT d.id, COALESCE(d.user_id::text, ''), COALESCE(u.name, ''), d.version, d.decision, d.comment, d.created_at
		FROM thunderdome.project_item_approval_decision d
		LEFT JOIN thunderdome.users u ON u.id = d.user_id
		WHERE d.item_id = $1 ORDER BY d.created_at DESC, d.id DESC LIMIT 200`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item decisions error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		decision := &thunderdome.ItemApprovalDecision{}
		if err := rows.Scan(&decision.ID, &decision.UserID, &decision.Name, &decision.Version, &decision.Decision,
			&decision.Comment, &decision.At); err != nil {
			return nil, fmt.Errorf("scan item decision error: %w", err)
		}
		approval.History = append(approval.History, decision)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list item decisions error: %w", err)
	}
	// the decision that still stands for a reviewer is their last one, unless the requirement changed too much since
	counted := make(map[string]bool, len(approval.Reviewers))
	for _, decision := range approval.History {
		for _, reviewer := range approval.Reviewers {
			if reviewer.UserID == decision.UserID && !counted[decision.UserID] {
				counted[decision.UserID] = true
				decision.Current = !reviewer.Stale
			}
		}
	}

	return approval, nil
}

// requireApprovalAvailable makes sure sign off can be asked of an item: it is a requirement of a project that
// turned it on
func requireApprovalAvailable(ctx context.Context, tx *sql.Tx, projectID string, itemID string) (*approvalState, error) {
	if err := ensureActive(ctx, tx, projectID, itemID); err != nil {
		return nil, err
	}
	state, err := loadApprovalState(ctx, tx, projectID, itemID)
	if err != nil {
		return nil, err
	}
	if !state.enabled || !state.isRequirement {
		return nil, thunderdome.ErrItemApprovalUnavailable
	}

	return state, nil
}

// SetItemApproval chooses who signs a requirement off and how many of them must. Taking every reviewer away ends
// the sign off. Reviewers must be able to open the project, and not be guests or disabled.
func (s *Service) SetItemApproval(ctx context.Context, projectID string, itemID string, userID string,
	settings thunderdome.ItemApprovalSettings,
) error {
	if err := settings.Normalize(); err != nil {
		return err
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := requireApprovalAvailable(ctx, tx, projectID, itemID); err != nil {
			return err
		}
		if len(settings.ReviewerIDs) > 0 {
			people, err := assignableUsers(ctx, tx, projectID, settings.ReviewerIDs)
			if err != nil {
				return err
			}
			var valid int
			if err := tx.QueryRowContext(ctx,
				`SELECT count(*) FROM thunderdome.users WHERE id = ANY($1::text[]::uuid[]) AND type <> 'GUEST'
					AND disabled IS NOT TRUE`, settings.ReviewerIDs,
			).Scan(&valid); err != nil {
				return fmt.Errorf("check item reviewers error: %w", err)
			}
			if len(people) != len(settings.ReviewerIDs) || valid != len(settings.ReviewerIDs) {
				return thunderdome.ErrItemApprovalInvalid
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET approval_rule = $3, approval_min = $4, approval_tolerance = $5,
				approval_requested = approval_requested AND $6::boolean
			WHERE project_id = $1 AND id = $2`,
			projectID, itemID, settings.Rule, settings.Min, settings.Tolerance, len(settings.ReviewerIDs) > 0,
		); err != nil {
			return fmt.Errorf("set item approval error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.project_item_approval_reviewer
			WHERE item_id = $1 AND NOT (user_id = ANY($2::text[]::uuid[]))`, itemID, settings.ReviewerIDs,
		); err != nil {
			return fmt.Errorf("remove item reviewers error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_approval_reviewer (item_id, user_id)
			SELECT $1, u FROM unnest($2::text[]::uuid[]) AS u ON CONFLICT DO NOTHING`, itemID, settings.ReviewerIDs,
		); err != nil {
			return fmt.Errorf("add item reviewers error: %w", err)
		}

		return refreshApproval(ctx, tx, projectID, itemID)
	})
}

// RequestItemApproval asks a requirement's reviewers to sign it off, those who haven't decided on it as it is now
// being told. It can be done again to ask again, and moves a draft to being in review.
func (s *Service) RequestItemApproval(ctx context.Context, projectID string, itemID string, userID string) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := requireApprovalAvailable(ctx, tx, projectID, itemID)
		if err != nil {
			return err
		}
		if len(state.reviewers) == 0 {
			return thunderdome.ErrItemApprovalInvalid
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET approval_requested = TRUE WHERE id = $1`, itemID,
		); err != nil {
			return fmt.Errorf("request item approval error: %w", err)
		}
		if err := refreshApproval(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var ask []string
		for _, reviewer := range state.reviewers {
			if reviewer.Decision == "" || reviewer.Stale {
				ask = append(ask, reviewer.UserID)
			}
		}
		if err := watch(ctx, tx, itemID, []string{userID}, false); err != nil {
			return err
		}
		if err := watch(ctx, tx, itemID, ask, true); err != nil {
			return err
		}
		if err := notify(ctx, tx, itemID, userID, thunderdome.NotificationTypeItemApprovalRequested,
			notification.Without(ask, []string{userID}), nil); err != nil {
			return err
		}

		return queueItemWebhook(ctx, tx, itemID, userID, approvalEvent(thunderdome.WebhookEventItemApprovalRequested),
			nil, nil)
	})
}

// approvalEvent picks an event for the endpoints that chose it
func approvalEvent(event string) func([]string) string {
	return func(events []string) string {
		if slices.Contains(events, event) {
			return event
		}

		return ""
	}
}

// DecideItemApproval records what a reviewer decided on the version of the requirement they read, which must still
// be its. The requirement's reporter and creator, and its watchers, are told.
func (s *Service) DecideItemApproval(ctx context.Context, projectID string, itemID string, userID string,
	input thunderdome.ItemApprovalDecisionInput,
) error {
	if err := input.Normalize(); err != nil {
		return err
	}

	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		state, err := requireApprovalAvailable(ctx, tx, projectID, itemID)
		if err != nil {
			return err
		}
		isReviewer := slices.ContainsFunc(state.reviewers, func(r *thunderdome.ItemApprovalReviewer) bool {
			return r.UserID == userID
		})
		switch {
		case !isReviewer:
			return thunderdome.ErrItemApprovalNotReviewer
		case !state.requested:
			return thunderdome.ErrItemApprovalNotRequested
		case state.version != input.Version:
			return thunderdome.ErrItemApprovalVersionChanged
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_item_approval_decision (item_id, user_id, version, content_length, decision, comment)
			SELECT i.id, $2, i.approval_version, `+contentLength+`, $3, $4
			FROM thunderdome.project_item i WHERE i.id = $1`, itemID, userID, input.Decision, input.Comment,
		); err != nil {
			return fmt.Errorf("save item decision error: %w", err)
		}
		if err := refreshApproval(ctx, tx, projectID, itemID); err != nil {
			return err
		}

		var reporter, creator sql.NullString
		if err := tx.QueryRowContext(ctx,
			`SELECT reporter_id, created_by FROM thunderdome.project_item WHERE id = $1`, itemID,
		).Scan(&reporter, &creator); err != nil {
			return fmt.Errorf("get item author error: %w", err)
		}
		authors := make([]string, 0, 2)
		for _, id := range []sql.NullString{reporter, creator} {
			if id.Valid && !slices.Contains(authors, id.String) {
				authors = append(authors, id.String)
			}
		}
		watching, err := watchers(ctx, tx, itemID)
		if err != nil {
			return err
		}
		data := map[string]string{"decision": input.Decision}
		if err := notify(ctx, tx, itemID, userID, thunderdome.NotificationTypeItemApprovalDecided,
			slices.Concat(authors, notification.Without(watching, authors)), data); err != nil {
			return err
		}

		return queueItemWebhook(ctx, tx, itemID, userID, approvalEvent(thunderdome.WebhookEventItemApprovalDecided),
			nil, map[string]any{"approval": map[string]any{
				"decision": input.Decision, "comment": input.Comment, "version": input.Version,
			}})
	})
}

// GetRequirementApproval says whether a project asks for sign off of its requirements
func (s *Service) GetRequirementApproval(ctx context.Context, projectID string) (bool, error) {
	var enabled bool
	err := s.DB.QueryRowContext(ctx,
		`SELECT requirement_approval FROM thunderdome.project WHERE id = $1`, projectID,
	).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return false, fmt.Errorf("get requirement approval error: %w", err)
	}

	return enabled, nil
}

// SetRequirementApproval turns on or off that a project asks for sign off of its requirements. Turning it off keeps
// what was decided, and the requirements show it again when it is turned on.
func (s *Service) SetRequirementApproval(ctx context.Context, projectID string, enabled bool) error {
	return s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project SET requirement_approval = $2 WHERE id = $1`, projectID, enabled,
		); err != nil {
			return fmt.Errorf("set requirement approval error: %w", err)
		}

		return nil
	})
}
