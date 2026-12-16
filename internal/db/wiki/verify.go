package wiki

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// verificationStatus is the SQL that says whether a page is unverified, verified, expiring or expired, for the pages
// called alias. A verification that ends today is still one.
func verificationStatus(alias string) string {
	return fmt.Sprintf(`CASE WHEN %[1]s.verified_at IS NULL THEN 'unverified'
		WHEN %[1]s.verified_until IS NULL THEN 'verified'
		WHEN %[1]s.verified_until < CURRENT_DATE THEN 'expired'
		WHEN %[1]s.verified_until <= CURRENT_DATE + %[2]d THEN 'expiring'
		ELSE 'verified' END`, alias, thunderdome.WikiVerifySoonDays)
}

// clearVerificationColumns takes a page's verification away, and what the owner was told about it
const clearVerificationColumns = `verified_by = NULL, verified_at = NULL, verified_until = NULL, verified_version = NULL,
	verify_soon_notified_for = NULL, verify_expired_notified_for = NULL`

// SetPageVerification marks a page as checked by someone and found right, for the number of days given and for as long
// as it stands when that is 0. A wiki that asks for sign off first refuses a page that isn't approved.
func (s *Service) SetPageVerification(ctx context.Context, wikiID string, pageID string, userID string, days int,
) error {
	if days < 0 || days > thunderdome.WikiVerifyMaxDays {
		return thunderdome.ErrWikiVerifyInvalid
	}
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page p SET verified_by = NULLIF($3, '')::uuid, verified_at = CURRENT_TIMESTAMP,
			verified_until = CASE WHEN $4 > 0 THEN CURRENT_DATE + $4 END,
			verified_version = p.version,
			verify_soon_notified_for = NULL, verify_expired_notified_for = NULL
		FROM thunderdome.wiki w
		WHERE w.id = p.wiki_id AND p.wiki_id = $1 AND p.id = $2 AND p.deleted_at IS NULL
			AND (NOT w.verify_requires_approval OR p.approval_status = $5)`,
		wikiID, pageID, userID, days, thunderdome.WikiApprovalApproved)
	if err != nil {
		return fmt.Errorf("verify wiki page error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("verify wiki page error: %w", err)
	} else if count == 0 {
		if err := s.pageExists(ctx, wikiID, pageID); err != nil {
			return err
		}

		return thunderdome.ErrWikiVerifyNeedsApproval
	}

	return nil
}

// ClearPageVerification takes a page's verification away
func (s *Service) ClearPageVerification(ctx context.Context, wikiID string, pageID string) error {
	if err := s.requirePage(ctx, wikiID, pageID, true); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET `+clearVerificationColumns+`
		WHERE wiki_id = $1 AND id = $2 AND deleted_at IS NULL`, wikiID, pageID)
	if err != nil {
		return fmt.Errorf("clear wiki page verification error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}

	return nil
}

// clearVerificationAfterSave takes the verification away from a page whose text a save has changed by more than its
// wiki allows, from the version that was verified. It is the text that is compared and not its length, so that other
// words of the same length are a change. The save is done by then, so a failure is logged rather than returned.
func (s *Service) clearVerificationAfterSave(ctx context.Context, pageID string) {
	err := func() error {
		var allowed int
		var known bool
		var html, markdown, verifiedHTML, verifiedMarkdown string
		err := s.DB.QueryRowContext(ctx,
			`SELECT w.verify_clear_chars, v.version IS NOT NULL, p.body_html, p.markdown,
				COALESCE(v.body_html, ''), COALESCE(v.markdown, '')
			FROM thunderdome.wiki_page p
			JOIN thunderdome.wiki w ON w.id = p.wiki_id
			LEFT JOIN thunderdome.wiki_page_version v ON v.page_id = p.id AND v.version = p.verified_version
			WHERE p.id = $1 AND p.verified_at IS NOT NULL AND w.verify_clear_chars IS NOT NULL
				AND p.version IS DISTINCT FROM p.verified_version`, pageID,
		).Scan(&allowed, &known, &html, &markdown, &verifiedHTML, &verifiedMarkdown)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// 0 is any save, and a version that can't be compared with is taken as changed
		if allowed > 0 && known && thunderdome.WikiPageTextChange(verifiedHTML, verifiedMarkdown, html, markdown) <= allowed {
			return nil
		}
		_, err = s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET `+clearVerificationColumns+` WHERE id = $1`, pageID)

		return err
	}()
	if err != nil {
		s.Logger.Ctx(ctx).Error("clear wiki page verification error", zap.Error(err),
			zap.String("wiki_page_id", pageID))
	}
}

// clearVerificationUnlessApproved takes the verification away from a page whose sign off has been lost, in a wiki that
// has a page count as verified only while it is approved
func (s *Service) clearVerificationUnlessApproved(ctx context.Context, pageID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page p SET `+clearVerificationColumns+`
		FROM thunderdome.wiki w
		WHERE w.id = p.wiki_id AND p.id = $1 AND p.verified_at IS NOT NULL AND w.verify_requires_approval
			AND p.approval_status <> $2`, pageID, thunderdome.WikiApprovalApproved,
	); err != nil {
		return fmt.Errorf("clear wiki page verification error: %w", err)
	}

	return nil
}

// GetVerifySettings gets the settings of a wiki's verifications, which are the defaults for a wiki not made yet
func (s *Service) GetVerifySettings(ctx context.Context, wikiID string) (*thunderdome.WikiVerifySettings, error) {
	settings := &thunderdome.WikiVerifySettings{}
	if wikiID == "" {
		return settings, nil
	}
	var clear sql.NullInt64
	if err := s.DB.QueryRowContext(ctx,
		`SELECT verify_clear_chars, verify_requires_approval FROM thunderdome.wiki WHERE id = $1`, wikiID,
	).Scan(&clear, &settings.RequiresApproval); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return settings, nil
		}

		return nil, fmt.Errorf("get wiki verification settings error: %w", err)
	}
	if clear.Valid {
		chars := int(clear.Int64)
		settings.ClearChars = &chars
	}

	return settings, nil
}

// SetVerifySettings changes the settings of a wiki's verifications, which apply to pages from then on
func (s *Service) SetVerifySettings(ctx context.Context, wikiID string, settings thunderdome.WikiVerifySettings,
) error {
	if err := settings.Normalize(); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki SET verify_clear_chars = $2, verify_requires_approval = $3 WHERE id = $1`,
		wikiID, settings.ClearChars, settings.RequiresApproval)
	if err != nil {
		return fmt.Errorf("set wiki verification settings error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrWikiPageNotFound, err)
	}

	return nil
}

// VerifyReport lists the pages of the wiki that the reader can see which are unverified, expired or soon to expire,
// those that have expired first. A status limits it to that kind, and a label, by name and whatever the case, to the
// pages that have it.
func (s *Service) VerifyReport(ctx context.Context, wikiID string, status string, label string,
) ([]*thunderdome.WikiVerifyReportRow, error) {
	rows := make([]*thunderdome.WikiVerifyReportRow, 0)
	if wikiID == "" {
		return rows, nil
	}
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case "", thunderdome.WikiVerifyReportUnverified, thunderdome.WikiVerifyReportExpired,
		thunderdome.WikiVerifyReportExpiring:
	default:
		return nil, thunderdome.ErrWikiVerifyInvalid
	}

	args := []any{wikiID}
	conditions := []string{"p.wiki_id = $1", "p.deleted_at IS NULL"}
	if label = strings.TrimSpace(label); label != "" {
		args = append(args, label)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (SELECT 1 FROM thunderdome.wiki_page_label pl
			JOIN thunderdome.wiki_label l ON l.id = pl.label_id
			WHERE pl.page_id = p.id AND lower(l.name) = lower($%d))`, len(args)))
	}
	visible, visibleArgs := accessOf(ctx).can("p", false, len(args)+1)
	conditions = append(conditions, visible)
	args = append(args, visibleArgs...)
	args = append(args, status, thunderdome.WikiMaxVerifyReportPages)

	// no status is any that is not verified
	statusCondition := fmt.Sprintf("(($%[1]d::text = '' AND status <> 'verified') OR status = $%[1]d::text)", len(args)-1)
	found, err := s.DB.QueryContext(ctx,
		`SELECT id, title, icon, owner_name, status, valid_until, verified_by_name, age, labels FROM (
			SELECT p.id, p.title, p.icon, COALESCE(ou.name, '') AS owner_name, `+verificationStatus("p")+` AS status,
				COALESCE(to_char(p.verified_until, 'YYYY-MM-DD'), '') AS valid_until, COALESCE(vu.name, '') AS verified_by_name,
				GREATEST(0, CURRENT_DATE - COALESCE(p.verified_at, p.updated_at)::date) AS age,
				COALESCE((SELECT string_agg(l.name, '`+assigneeSeparator+`' ORDER BY lower(l.name), l.id)
					FROM thunderdome.wiki_page_label pl JOIN thunderdome.wiki_label l ON l.id = pl.label_id
					WHERE pl.page_id = p.id), '') AS labels, p.verified_until, p.updated_at
			FROM thunderdome.wiki_page p
			LEFT JOIN thunderdome.users ou ON ou.id = COALESCE(p.owner_id, p.created_by)
			LEFT JOIN thunderdome.users vu ON vu.id = p.verified_by
			WHERE `+strings.Join(conditions, " AND ")+`) r
		WHERE `+statusCondition+`
		ORDER BY CASE status WHEN 'expired' THEN 0 WHEN 'expiring' THEN 1 ELSE 2 END, verified_until, updated_at, id
		LIMIT $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("get wiki verification report error: %w", err)
	}
	defer found.Close()

	for found.Next() {
		row := &thunderdome.WikiVerifyReportRow{}
		var labels string
		if err := found.Scan(&row.ID, &row.Title, &row.Icon, &row.OwnerName, &row.Status, &row.VerifiedUntil,
			&row.VerifiedByName, &row.AgeDays, &labels); err != nil {
			return nil, fmt.Errorf("scan wiki verification report page error: %w", err)
		}
		row.Labels = make([]string, 0)
		if labels != "" {
			row.Labels = strings.Split(labels, assigneeSeparator)
		}
		rows = append(rows, row)
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("get wiki verification report rows error: %w", err)
	}

	return rows, nil
}

// NotifyVerifications tells the owner of each page whose verification is about to end, or has, once for each end
// date. It gives the number of pages told of, and leaves one it failed on to the next run.
func (s *Service) NotifyVerifications(ctx context.Context) (int, error) {
	total := 0
	for _, kind := range []struct{ condition, marker, notice string }{
		{
			// a verification that ended before it was told of as ending is only told of as ended
			fmt.Sprintf("p.verified_until >= CURRENT_DATE AND p.verified_until <= CURRENT_DATE + %d",
				thunderdome.WikiVerifySoonDays),
			"verify_soon_notified_for", thunderdome.NotificationTypeWikiPageVerifyExpiring,
		},
		{"p.verified_until < CURRENT_DATE", "verify_expired_notified_for", thunderdome.NotificationTypeWikiPageVerifyExpired},
	} {
		told, err := s.notifyVerifications(ctx, kind.condition, kind.marker, kind.notice)
		total += told
		if err != nil {
			return total, err
		}
	}

	return total, nil
}

func (s *Service) notifyVerifications(ctx context.Context, condition string, marker string, kind string) (int, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT p.id, COALESCE(p.owner_id, p.created_by)::text FROM thunderdome.wiki_page p
		WHERE p.verified_at IS NOT NULL AND p.verified_until IS NOT NULL AND p.deleted_at IS NULL AND `+condition+`
			AND p.`+marker+` IS DISTINCT FROM p.verified_until
		ORDER BY p.verified_until, p.id LIMIT 500`)
	if err != nil {
		return 0, fmt.Errorf("list wiki pages with verification ending error: %w", err)
	}
	type due struct{ pageID, ownerID string }
	var pages []due
	for rows.Next() {
		var page due
		var owner sql.NullString
		if err := rows.Scan(&page.pageID, &owner); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("scan wiki page with verification ending error: %w", err)
		}
		page.ownerID = owner.String
		pages = append(pages, page)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return 0, fmt.Errorf("list wiki pages with verification ending error: %w", err)
	}

	told := 0
	for _, page := range pages {
		if ctx.Err() != nil {
			return told, ctx.Err()
		}
		if page.ownerID != "" {
			notice, err := s.pageNotice(ctx, page.pageID)
			if err == nil {
				notice.Type = kind
				err = notification.Notify(ctx, s.DB, notice, []string{page.ownerID})
			}
			if err != nil {
				s.Logger.Ctx(ctx).Error("notify wiki page verification error", zap.Error(err),
					zap.String("wiki_page_id", page.pageID))
				continue
			}
			told++
		}
		if _, err := s.DB.ExecContext(ctx,
			`UPDATE thunderdome.wiki_page SET `+marker+` = verified_until WHERE id = $1`, page.pageID,
		); err != nil {
			return told, fmt.Errorf("mark wiki page verification notified error: %w", err)
		}
	}

	return told, nil
}
