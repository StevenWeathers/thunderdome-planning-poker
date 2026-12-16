package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// approvalState is what decides a page's sign off: its settings and what each reviewer decided last
type approvalState struct {
	rule, status       string
	min, tolerance     int
	requested, changed bool
	version            int
	reviewers          []*thunderdome.WikiApprovalReviewer
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// loadApprovalState reads the settings and reviewers of a page, and for each whether what they last decided still
// stands: the page is the version they decided on, or what it says is changed by no more than the tolerance from it.
// It is the text that is compared and not its length, so that other words of the same length are a change.
func loadApprovalState(ctx context.Context, db queryer, pageID string) (*approvalState, error) {
	state := &approvalState{reviewers: make([]*thunderdome.WikiApprovalReviewer, 0)}
	// the text is only read when it is compared
	var html, markdown string
	if err := db.QueryRowContext(ctx,
		`SELECT approval_rule, approval_min, approval_tolerance, approval_requested, approval_status, version,
			CASE WHEN approval_tolerance > 0 THEN body_html ELSE '' END,
			CASE WHEN approval_tolerance > 0 THEN markdown ELSE '' END
		FROM thunderdome.wiki_page WHERE id = $1`, pageID,
	).Scan(&state.rule, &state.min, &state.tolerance, &state.requested, &state.status, &state.version, &html, &markdown); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrWikiPageNotFound
		}

		return nil, fmt.Errorf("get wiki page approval error: %w", err)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT r.user_id, COALESCE(u.name, ''), COALESCE(d.decision, ''), COALESCE(d.version = $2, false),
			COALESCE($3 > 0 AND d.version <> $2 AND v.version IS NOT NULL, false),
			CASE WHEN $3 > 0 AND d.version <> $2 THEN COALESCE(v.body_html, '') ELSE '' END,
			CASE WHEN $3 > 0 AND d.version <> $2 THEN COALESCE(v.markdown, '') ELSE '' END
		FROM thunderdome.wiki_page_approval_reviewer r
		JOIN thunderdome.users u ON u.id = r.user_id
		LEFT JOIN LATERAL (
			SELECT d.decision, d.version FROM thunderdome.wiki_page_approval_decision d
			WHERE d.page_id = r.page_id AND d.user_id = r.user_id ORDER BY d.created_at DESC, d.id DESC LIMIT 1
		) d ON true
		LEFT JOIN thunderdome.wiki_page_version v ON v.page_id = r.page_id AND v.version = d.version
		WHERE r.page_id = $1 ORDER BY lower(u.name), r.user_id`, pageID, state.version, state.tolerance)
	if err != nil {
		return nil, fmt.Errorf("list wiki page reviewers error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		reviewer := &thunderdome.WikiApprovalReviewer{}
		var current, compare bool
		var decidedHTML, decidedMarkdown string
		if err := rows.Scan(&reviewer.UserID, &reviewer.Name, &reviewer.Decision, &current, &compare, &decidedHTML,
			&decidedMarkdown); err != nil {
			return nil, fmt.Errorf("scan wiki page reviewer error: %w", err)
		}
		if compare {
			current = thunderdome.WikiPageTextChange(decidedHTML, decidedMarkdown, html, markdown) <= state.tolerance
		}
		// a decision that no longer stands is shown as one that was made, which the reviewer needs to make again
		reviewer.Stale = reviewer.Decision != "" && !current
		state.reviewers = append(state.reviewers, reviewer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page reviewers error: %w", err)
	}

	return state, nil
}

// evaluate gives the state of the sign off and whether the page shows as changed since it was approved
func (a *approvalState) evaluate() (status string, changed bool) {
	if len(a.reviewers) == 0 {
		return thunderdome.WikiApprovalNone, false
	}
	approved, requested := 0, false
	for _, reviewer := range a.reviewers {
		switch {
		case reviewer.Decision == thunderdome.WikiApprovalApprove && !reviewer.Stale:
			approved++
		case reviewer.Decision == thunderdome.WikiApprovalApprove:
			changed = true
		case reviewer.Decision == thunderdome.WikiApprovalRequestChanges && !reviewer.Stale:
			requested = true
		}
	}
	needed := len(a.reviewers)
	if a.rule == thunderdome.WikiApprovalRuleMin {
		needed = min(a.min, needed)
	}
	switch {
	case !a.requested:
		status = thunderdome.WikiApprovalDraft
	case requested:
		status = thunderdome.WikiApprovalChangesRequested
	case approved >= needed:
		status = thunderdome.WikiApprovalApproved
	default:
		status = thunderdome.WikiApprovalInReview
	}

	return status, changed && status != thunderdome.WikiApprovalApproved
}

// refreshApproval works out a page's sign off again and keeps it, which a save, a decision and a change of reviewers
// or rule may have changed. It gives the status it was, and is.
func (s *Service) refreshApproval(ctx context.Context, pageID string) (before string, after string, err error) {
	state, err := loadApprovalState(ctx, s.DB, pageID)
	if err != nil {
		return "", "", err
	}
	status, changed := state.evaluate()
	if status == state.status && changed == state.changed {
		return state.status, status, nil
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET approval_status = $2, approval_changed = $3 WHERE id = $1`,
		pageID, status, changed,
	); err != nil {
		return "", "", fmt.Errorf("update wiki page approval error: %w", err)
	}

	if status != thunderdome.WikiApprovalApproved {
		if err := s.clearVerificationUnlessApproved(ctx, pageID); err != nil {
			return "", "", err
		}
	}

	return state.status, status, nil
}

// refreshApprovalAfterSave is refreshApproval for a page that was just saved, which does nothing for one with no sign
// off. The save is done by then, so a failure is logged rather than returned.
func (s *Service) refreshApprovalAfterSave(ctx context.Context, pageID string) {
	var status string
	if err := s.DB.QueryRowContext(ctx, `SELECT approval_status FROM thunderdome.wiki_page WHERE id = $1`, pageID).Scan(&status); err != nil || status == "" {
		return
	}
	if _, _, err := s.refreshApproval(ctx, pageID); err != nil {
		s.Logger.Ctx(ctx).Error("refresh wiki page approval error", zap.Error(err), zap.String("wiki_page_id", pageID))
	}
}

// GetApproval gets the sign off of a page, which the viewer must be able to read, with every decision made on it
func (s *Service) GetApproval(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiApproval, error) {
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return nil, err
	}
	state, err := loadApprovalState(ctx, s.DB, pageID)
	if err != nil {
		return nil, err
	}
	status, changed := state.evaluate()
	approval := &thunderdome.WikiApproval{
		Status: status, Rule: state.rule, Min: state.min, Tolerance: state.tolerance, Requested: state.requested,
		Changed: changed, Version: state.version, Reviewers: state.reviewers,
		History: make([]*thunderdome.WikiApprovalDecision, 0),
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT d.id, COALESCE(d.user_id::text, ''), COALESCE(u.name, ''), d.version, d.decision, d.comment, d.created_at
		FROM thunderdome.wiki_page_approval_decision d
		LEFT JOIN thunderdome.users u ON u.id = d.user_id
		WHERE d.page_id = $1 ORDER BY d.created_at DESC, d.id DESC LIMIT 200`, pageID)
	if err != nil {
		return nil, fmt.Errorf("list wiki page decisions error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		decision := &thunderdome.WikiApprovalDecision{}
		if err := rows.Scan(&decision.ID, &decision.UserID, &decision.Name, &decision.Version, &decision.Decision,
			&decision.Comment, &decision.At); err != nil {
			return nil, fmt.Errorf("scan wiki page decision error: %w", err)
		}
		approval.History = append(approval.History, decision)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page decisions error: %w", err)
	}
	// the decision that still stands for a reviewer is their last one, unless the page changed too much since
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

// SetApproval chooses who signs a page off and how many of them must, for the page's owner or an admin, so that who
// wrote something isn't the one to say who signs it off. Taking every reviewer away ends the sign off. Reviewers must be able to read the page, and not be guests or disabled.
func (s *Service) SetApproval(ctx context.Context, wikiID string, pageID string, userID string,
	settings thunderdome.WikiApprovalSettings,
) error {
	if err := settings.Normalize(); err != nil {
		return err
	}
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	if err := requireOwnerOrAdmin(ctx, s.DB, wikiID, pageID); err != nil {
		return err
	}
	for _, reviewerID := range settings.ReviewerIDs {
		var valid bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 `+readablePages("$1")+` AND wp.wiki_id = $2 AND wp.id = $3)
				AND EXISTS (SELECT 1 FROM thunderdome.users WHERE id = $1::text::uuid AND type <> 'GUEST' AND disabled IS NOT TRUE)`,
			reviewerID, wikiID, pageID,
		).Scan(&valid); err != nil {
			return fmt.Errorf("check wiki page reviewer error: %w", err)
		}
		if !valid {
			return thunderdome.ErrWikiApprovalInvalid
		}
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin wiki page approval error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET approval_rule = $3, approval_min = $4, approval_tolerance = $5,
			approval_requested = approval_requested AND $6::boolean
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
		wikiID, pageID, settings.Rule, settings.Min, settings.Tolerance, len(settings.ReviewerIDs) > 0)
	if err != nil {
		return fmt.Errorf("set wiki page approval error: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.wiki_page_approval_reviewer WHERE page_id = $1 AND NOT (user_id = ANY($2::text[]::uuid[]))`,
		pageID, settings.ReviewerIDs); err != nil {
		return fmt.Errorf("remove wiki page reviewers error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_approval_reviewer (page_id, user_id)
		SELECT $1, u FROM unnest($2::text[]::uuid[]) AS u ON CONFLICT DO NOTHING`, pageID, settings.ReviewerIDs,
	); err != nil {
		return fmt.Errorf("add wiki page reviewers error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit wiki page approval error: %w", err)
	}

	_, _, err = s.refreshApproval(ctx, pageID)

	return err
}

// RequestApproval asks the page's reviewers to sign it off, those who haven't decided on it as it is now being told.
// It can be done again to ask again, and moves a page that was a draft to being in review.
func (s *Service) RequestApproval(ctx context.Context, wikiID string, pageID string, userID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	state, err := loadApprovalState(ctx, s.DB, pageID)
	if err != nil {
		return err
	}
	if len(state.reviewers) == 0 {
		return thunderdome.ErrWikiApprovalInvalid
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET approval_requested = TRUE WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`,
		wikiID, pageID); err != nil {
		return fmt.Errorf("request wiki page approval error: %w", err)
	}
	if _, _, err := s.refreshApproval(ctx, pageID); err != nil {
		return err
	}

	ctx = context.WithoutCancel(ctx)
	var ask []string
	for _, reviewer := range state.reviewers {
		if reviewer.Decision == "" || reviewer.Stale {
			ask = append(ask, reviewer.UserID)
		}
	}
	s.tellApproval(ctx, thunderdome.NotificationTypeWikiApprovalRequested, pageID, userID, ask, nil)
	s.autoWatch(ctx, pageID, []string{userID})
	s.tellWebhooks(ctx, thunderdome.WebhookEventWikiApprovalRequested, pageID, userID)

	return nil
}

// DecideApproval records what a reviewer decided on the version of the page they read, which must still be the
// page's. The page's owner can't approve it themselves unless they are an admin, though they can ask for changes.
// The page's owner and watchers are told.
func (s *Service) DecideApproval(ctx context.Context, wikiID string, pageID string, userID string,
	input thunderdome.WikiApprovalDecisionInput,
) error {
	if err := input.Normalize(); err != nil {
		return err
	}
	if err := s.requirePage(ctx, wikiID, pageID, false); err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin wiki page decision error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var version int
	var requested, reviewer, own bool
	if err := tx.QueryRowContext(ctx,
		`SELECT p.version, p.approval_requested,
			EXISTS (SELECT 1 FROM thunderdome.wiki_page_approval_reviewer r WHERE r.page_id = p.id AND r.user_id = $3),
			COALESCE(COALESCE(p.owner_id, p.created_by) = $3, false)
		FROM thunderdome.wiki_page p WHERE p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL FOR UPDATE`,
		wikiID, pageID, userID,
	).Scan(&version, &requested, &reviewer, &own); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrWikiPageNotFound
		}

		return fmt.Errorf("get wiki page decision error: %w", err)
	}
	switch {
	case !reviewer:
		return thunderdome.ErrWikiApprovalNotReviewer
	case own && input.Decision == thunderdome.WikiApprovalApprove && accessOf(ctx).on && !accessOf(ctx).viewer.Admin:
		return thunderdome.ErrWikiApprovalOwnPage
	case !requested:
		return thunderdome.ErrWikiApprovalNotRequested
	case version != input.Version:
		return thunderdome.ErrWikiApprovalVersionChanged
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.wiki_page_approval_decision (page_id, user_id, version, decision, comment)
		VALUES ($1, $2, $3, $4, $5)`, pageID, userID, version, input.Decision, input.Comment,
	); err != nil {
		return fmt.Errorf("save wiki page decision error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit wiki page decision error: %w", err)
	}

	if _, _, err := s.refreshApproval(ctx, pageID); err != nil {
		return err
	}

	ctx = context.WithoutCancel(ctx)
	var owner, creator string
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COALESCE(owner_id, created_by)::text, COALESCE(created_by::text, '') FROM thunderdome.wiki_page WHERE id = $1`,
		pageID).Scan(&owner, &creator); err != nil {
		s.Logger.Ctx(ctx).Error("get wiki page owner error", zap.Error(err), zap.String("wiki_page_id", pageID))
	}
	owners := []string{owner, creator}
	data := map[string]string{"decision": input.Decision}
	s.tellApproval(ctx, thunderdome.NotificationTypeWikiApprovalDecided, pageID, userID, owners, data)
	if watchers, err := s.pageWatchers(ctx, pageID, false); err == nil {
		s.tellApproval(ctx, thunderdome.NotificationTypeWikiApprovalDecided, pageID, userID,
			notification.Without(watchers, owners), data)
	}
	s.tellWebhooksOf(ctx, thunderdome.WebhookEventWikiApprovalDecided, pageID, userID,
		map[string]any{"decision": input.Decision, "comment": input.Comment, "version": input.Version})

	return nil
}

// tellApproval notifies people of the sign off of a page. The change is saved by then, so a failure is logged.
func (s *Service) tellApproval(ctx context.Context, kind string, pageID string, actorID string, userIDs []string,
	data map[string]string,
) {
	userIDs = slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(userIDs))), func(id string) bool {
		return id == "" || id == actorID
	})
	if len(userIDs) == 0 {
		return
	}
	notice, err := s.pageNotice(ctx, pageID)
	if err == nil {
		notice.Type, notice.ActorID = kind, actorID
		for key, value := range data {
			notice.Data[key] = value
		}
		// each who decides keeps their own notice
		if kind == thunderdome.NotificationTypeWikiApprovalDecided {
			notice.TargetID = actorID
		}
		err = notification.Notify(ctx, s.DB, notice, userIDs)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify wiki page approval error", zap.Error(err), zap.String("type", kind),
			zap.String("wiki_page_id", pageID))
	}
}
