package wiki

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ReportPages lists the pages of the wiki that a properties report in a page asks for, by what each page has: a label,
// a review that is overdue, due within 30 days or not set, and its owner
func (s *Service) ReportPages(ctx context.Context, wikiID string, query thunderdome.WikiReportQuery,
) ([]*thunderdome.WikiReportRow, error) {
	rows := make([]*thunderdome.WikiReportRow, 0)
	if wikiID == "" {
		return rows, nil
	}

	conditions := []string{"p.wiki_id = $1", "p.deleted_at IS NULL"}
	args := []any{wikiID}
	if label := strings.TrimSpace(query.Label); label != "" {
		args = append(args, label)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (SELECT 1 FROM thunderdome.wiki_page_label pl
			JOIN thunderdome.wiki_label l ON l.id = pl.label_id
			WHERE pl.page_id = p.id AND lower(l.name) = lower($%d))`, len(args)))
	}
	switch strings.ToLower(strings.TrimSpace(query.Review)) {
	case thunderdome.WikiReportOverdue:
		conditions = append(conditions, "p.review_by < CURRENT_DATE")
	case thunderdome.WikiReportDue:
		conditions = append(conditions, "p.review_by >= CURRENT_DATE AND p.review_by < CURRENT_DATE + 30")
	case thunderdome.WikiReportNone:
		conditions = append(conditions, "p.review_by IS NULL")
	}
	if strings.EqualFold(strings.TrimSpace(query.Owner), thunderdome.WikiReportMe) {
		// a reader with no account, such as a global admin, owns no pages
		args = append(args, query.UserID)
		conditions = append(conditions, fmt.Sprintf("COALESCE(p.owner_id, p.created_by)::text = $%d", len(args)))
	}

	visible, visibleArgs := accessOf(ctx).can("p", false, len(args)+1)
	conditions = append(conditions, visible)
	args = append(args, visibleArgs...)

	limit := query.Limit
	if limit <= 0 || limit > thunderdome.WikiMaxReportPages {
		limit = thunderdome.WikiMaxReportPages
	}
	args = append(args, limit)
	found, err := s.DB.QueryContext(ctx,
		`SELECT p.id, p.title, p.icon, COALESCE(ou.name, ''), COALESCE(to_char(p.review_by, 'YYYY-MM-DD'), ''),
			COALESCE(p.review_by < CURRENT_DATE, false),
			COALESCE((SELECT string_agg(l.name, '`+assigneeSeparator+`' ORDER BY lower(l.name), l.id)
				FROM thunderdome.wiki_page_label pl JOIN thunderdome.wiki_label l ON l.id = pl.label_id
				WHERE pl.page_id = p.id), '')
		FROM thunderdome.wiki_page p
		LEFT JOIN thunderdome.users ou ON ou.id = COALESCE(p.owner_id, p.created_by)
		WHERE `+strings.Join(conditions, " AND ")+
			fmt.Sprintf(" ORDER BY p.review_by NULLS LAST, lower(p.title), p.id LIMIT $%d", len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("get wiki report pages error: %w", err)
	}
	defer found.Close()

	for found.Next() {
		row := &thunderdome.WikiReportRow{}
		var labels string
		if err := found.Scan(&row.ID, &row.Title, &row.Icon, &row.OwnerName, &row.ReviewBy, &row.ReviewOverdue,
			&labels); err != nil {
			return nil, fmt.Errorf("scan wiki report page error: %w", err)
		}
		row.Labels = make([]string, 0)
		if labels != "" {
			row.Labels = strings.Split(labels, assigneeSeparator)
		}
		rows = append(rows, row)
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("get wiki report pages rows error: %w", err)
	}

	return rows, nil
}
