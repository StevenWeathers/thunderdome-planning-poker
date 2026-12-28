package admin

import (
	"context"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storageFiles sums the recorded size of every file, wherever its bytes are kept, by kind and by what holds it: an
// organization, department or team, or a user. A game or storyboard of no team is held by the owner of the first project
// it was linked to, and by its creator when it has none. Only sizes are read, never names or contents. A table that
// holds file bytes belongs here as well as in internal/storage/move.go, with its kind in thunderdome.StorageKinds.
const storageFiles = `
	files (kind, organization_id, department_id, team_id, user_id, bytes) AS (
		SELECT '` + thunderdome.StorageProjectImage + `', p.organization_id, p.department_id, p.team_id, NULL::uuid, SUM(f.size)
			FROM thunderdome.project_image f JOIN thunderdome.project p ON p.id = f.project_id
			GROUP BY p.id
		UNION ALL
		SELECT CASE f.kind WHEN 'image' THEN '` + thunderdome.StorageWikiImage + `' ELSE '` + thunderdome.StorageWikiFile + `' END,
				COALESCE(w.organization_id, p.organization_id), COALESCE(w.department_id, p.department_id),
				COALESCE(w.team_id, p.team_id), NULL, SUM(f.size)
			FROM thunderdome.wiki_file f JOIN thunderdome.wiki w ON w.id = f.wiki_id
			LEFT JOIN thunderdome.project p ON p.id = w.project_id
			GROUP BY w.id, p.id, f.kind
		UNION ALL
		SELECT '` + thunderdome.StorageItemAttachment + `', p.organization_id, p.department_id, p.team_id, NULL, SUM(f.size)
			FROM thunderdome.project_item_attachment f JOIN thunderdome.project p ON p.id = f.project_id
			GROUP BY p.id
		UNION ALL
		SELECT '` + thunderdome.StorageRiskAttachment + `', COALESCE(r.organization_id, p.organization_id),
				COALESCE(r.department_id, p.department_id), COALESCE(r.team_id, p.team_id), NULL, SUM(f.size)
			FROM thunderdome.risk_attachment f JOIN thunderdome.risk r ON r.id = f.risk_id
			LEFT JOIN thunderdome.project p ON p.id = r.project_id
			GROUP BY r.organization_id, r.department_id, r.team_id, p.id
		UNION ALL
		SELECT '` + thunderdome.StorageTestAttachment + `', p.organization_id, p.department_id, p.team_id, NULL, SUM(f.size)
			FROM thunderdome.test_case_attachment f JOIN thunderdome.project p ON p.id = f.project_id
			GROUP BY p.id
		UNION ALL
		SELECT '` + thunderdome.StorageStoryAttachment + `', p.organization_id, p.department_id, COALESCE(g.team_id, p.team_id),
				g.owner_id, SUM(f.size)
			FROM thunderdome.storyboard_story_attachment f JOIN thunderdome.storyboard g ON g.id = f.storyboard_id
			LEFT JOIN LATERAL (
				SELECT p.organization_id, p.department_id, p.team_id
				FROM thunderdome.project_storyboard l JOIN thunderdome.project p ON p.id = l.project_id
				WHERE g.team_id IS NULL AND l.storyboard_id = g.id
				ORDER BY l.created_at, p.id LIMIT 1
			) p ON TRUE
			GROUP BY g.id, p.organization_id, p.department_id, p.team_id
		UNION ALL
		SELECT '` + thunderdome.StoragePokerImage + `', p.organization_id, p.department_id, COALESCE(g.team_id, p.team_id),
				g.owner_id, SUM(f.size)
			FROM thunderdome.poker_imported_image f JOIN thunderdome.poker g ON g.id = f.poker_id
			LEFT JOIN LATERAL (
				SELECT p.organization_id, p.department_id, p.team_id
				FROM thunderdome.project_poker l JOIN thunderdome.project p ON p.id = l.project_id
				WHERE g.team_id IS NULL AND l.poker_id = g.id
				ORDER BY l.created_at, p.id LIMIT 1
			) p ON TRUE
			GROUP BY g.id, p.organization_id, p.department_id, p.team_id
		UNION ALL
		SELECT '` + thunderdome.StorageEntityLogo + `', COALESCE(f.organization_id, p.organization_id),
				COALESCE(f.department_id, p.department_id), COALESCE(f.team_id, p.team_id), NULL, f.size
			FROM thunderdome.entity_logo f LEFT JOIN thunderdome.project p ON p.id = f.project_id
		UNION ALL
		SELECT '` + thunderdome.StorageUserAvatar + `', NULL, NULL, NULL, f.user_id, f.size
			FROM thunderdome.user_avatar f
	)`

// storageOwned attributes each of the files to one owner. A team or department of an organization is part of it.
const storageOwned = `
	placed AS (
		SELECT f.kind, f.bytes, f.team_id, f.user_id,
			COALESCE(f.organization_id, t.organization_id, d.organization_id) AS organization_id
		FROM files f
		LEFT JOIN thunderdome.team t ON t.id = f.team_id
		LEFT JOIN thunderdome.organization_department d ON d.id = COALESCE(f.department_id, t.department_id)
	), owned AS (
		SELECT kind, bytes,
			CASE
				WHEN organization_id IS NOT NULL THEN '` + thunderdome.StorageOwnerOrganization + `'
				WHEN team_id IS NOT NULL THEN '` + thunderdome.StorageOwnerTeam + `'
				ELSE '` + thunderdome.StorageOwnerUser + `'
			END AS owner_type,
			COALESCE(organization_id, team_id, user_id) AS owner_id
		FROM placed
	)`

// the table that names each type of owner
var storageOwnerTables = map[string]string{
	thunderdome.StorageOwnerOrganization: "thunderdome.organization",
	thunderdome.StorageOwnerTeam:         "thunderdome.team",
	thunderdome.StorageOwnerUser:         "thunderdome.users",
}

// StorageTotals gets how many bytes each kind of file takes up across the instance
func (d *Service) StorageTotals(ctx context.Context) (*thunderdome.StorageTotals, error) {
	totals := &thunderdome.StorageTotals{ByKind: make(map[string]int64, len(thunderdome.StorageKinds))}
	for _, kind := range thunderdome.StorageKinds {
		totals.ByKind[kind] = 0
	}

	rows, err := d.DB.QueryContext(ctx, `WITH `+storageFiles+` SELECT kind, SUM(bytes)::bigint FROM files GROUP BY kind`)
	if err != nil {
		return nil, fmt.Errorf("get storage totals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var bytes int64
		if err := rows.Scan(&kind, &bytes); err != nil {
			return nil, fmt.Errorf("scan storage totals: %w", err)
		}
		totals.ByKind[kind] = bytes
		totals.TotalBytes += bytes
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storage totals: %w", err)
	}

	return totals, nil
}

// what owners can be sorted by. The query takes its ORDER BY from here rather than from what was asked for, so nothing
// of a request is ever part of it.
var storageOwnerSorts = func() map[string]string {
	sorts := map[string]string{
		thunderdome.StorageSortName:  "lower(o.name)",
		thunderdome.StorageSortTotal: "u.total",
	}
	for _, kind := range thunderdome.StorageKinds {
		sorts[kind] = "u." + kind
	}

	return sorts
}()

// StorageOwners gets a page of the organizations, teams or users that keep files, sorted by name, by all they use or by
// what they use of one kind, and how many there are
func (d *Service) StorageOwners(ctx context.Context, ownerType string, sort string, desc bool, limit int, offset int,
) ([]*thunderdome.StorageOwner, int, error) {
	table, ok := storageOwnerTables[ownerType]
	if !ok {
		return nil, 0, fmt.Errorf("unknown storage owner type %q", ownerType)
	}

	order, ok := storageOwnerSorts[sort]
	if !ok {
		return nil, 0, fmt.Errorf("unknown storage sort %q", sort)
	}
	if desc {
		order += " DESC"
	}

	var count int
	if err := d.DB.QueryRowContext(ctx,
		`WITH `+storageFiles+`, `+storageOwned+`
		SELECT COUNT(DISTINCT owner_id) FROM owned WHERE owner_type = $1`, ownerType,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count storage owners: %w", err)
	}

	sums := make([]string, 0, len(thunderdome.StorageKinds))
	columns := make([]string, 0, len(thunderdome.StorageKinds))
	for _, kind := range thunderdome.StorageKinds {
		sums = append(sums, `COALESCE(SUM(bytes) FILTER (WHERE kind = '`+kind+`'), 0)::bigint AS `+kind)
		columns = append(columns, "u."+kind)
	}

	rows, err := d.DB.QueryContext(ctx,
		`WITH `+storageFiles+`, `+storageOwned+`, used AS (
			SELECT owner_id, SUM(bytes)::bigint AS total, `+strings.Join(sums, ", ")+`
			FROM owned WHERE owner_type = $1 GROUP BY owner_id
		)
		SELECT o.id, COALESCE(o.name, ''), u.total, `+strings.Join(columns, ", ")+`
		FROM used u JOIN `+table+` o ON o.id = u.owner_id
		ORDER BY `+order+`, o.id LIMIT $2 OFFSET $3`,
		ownerType, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list storage owners: %w", err)
	}
	defer rows.Close()

	owners := make([]*thunderdome.StorageOwner, 0)
	for rows.Next() {
		owner := &thunderdome.StorageOwner{ByKind: make(map[string]int64, len(thunderdome.StorageKinds))}
		byKind := make([]int64, len(thunderdome.StorageKinds))
		dest := []any{&owner.ID, &owner.Name, &owner.TotalBytes}
		for i := range byKind {
			dest = append(dest, &byKind[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, 0, fmt.Errorf("scan storage owner: %w", err)
		}
		for i, kind := range thunderdome.StorageKinds {
			owner.ByKind[kind] = byKind[i]
		}
		owners = append(owners, owner)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list storage owners: %w", err)
	}

	return owners, count, nil
}

// storageLimited is what counts towards each limit: the images of a project (its work items' and its wiki's) or of the
// wiki of an organization, department or team, and the attachments of a project (its work items' and its wiki's files)
const storageLimited = `
	held (type, id, measure, bytes) AS (
		SELECT 'project', project_id, '` + thunderdome.StorageMeasureImages + `', size FROM thunderdome.project_image
		UNION ALL
		SELECT 'project', project_id, '` + thunderdome.StorageMeasureAttachments + `', size FROM thunderdome.project_item_attachment
		UNION ALL
		SELECT 'project', project_id, '` + thunderdome.StorageMeasureAttachments + `', size FROM thunderdome.test_case_attachment
		UNION ALL
		SELECT CASE
					WHEN r.project_id IS NOT NULL THEN 'project'
					WHEN r.organization_id IS NOT NULL THEN 'organization'
					WHEN r.department_id IS NOT NULL THEN 'department'
					ELSE 'team'
				END,
				COALESCE(r.project_id, r.organization_id, r.department_id, r.team_id),
				'` + thunderdome.StorageMeasureAttachments + `', a.size
			FROM thunderdome.risk_attachment a JOIN thunderdome.risk r ON r.id = a.risk_id
		UNION ALL
		SELECT CASE
					WHEN w.project_id IS NOT NULL THEN 'project'
					WHEN w.organization_id IS NOT NULL THEN 'organization'
					WHEN w.department_id IS NOT NULL THEN 'department'
					ELSE 'team'
				END,
				COALESCE(w.project_id, w.organization_id, w.department_id, w.team_id),
				CASE f.kind WHEN 'image' THEN '` + thunderdome.StorageMeasureImages + `'
					ELSE '` + thunderdome.StorageMeasureAttachments + `' END,
				f.size
			FROM thunderdome.wiki_file f JOIN thunderdome.wiki w ON w.id = f.wiki_id
			WHERE w.project_id IS NOT NULL OR f.kind = 'image'
	), used AS (
		SELECT type, id, measure, SUM(bytes)::bigint AS bytes FROM held GROUP BY type, id, measure
	)`

// StorageLimitUse gets a page of how much of the limits projects and wiki owners have used, the fullest first, and how
// many there are. Who is subscribed is decided as it is for uploads.
func (d *Service) StorageLimitUse(ctx context.Context, limits thunderdome.StorageLimits, limit int, offset int,
) ([]*thunderdome.StorageLimitUse, int, int, error) {
	// the fullest are listed, and how many are near a limit counted, from the same CTEs
	limited := `WITH ` + storageLimited + `, named AS (
			SELECT u.type, u.id, u.measure, u.bytes,
				COALESCE(p.name, o.name, d.name, t.name, '') AS name,
				d.organization_id,
				p.team_id AS project_team_id, t.id AS team_id,
				CASE u.type
					WHEN 'project' THEN COALESCE(p.organization_id, pt.organization_id, pd.organization_id)
					WHEN 'organization' THEN o.id
					WHEN 'department' THEN d.organization_id
					ELSE CASE WHEN t.department_id IS NOT NULL THEN td.organization_id ELSE t.organization_id END
				END AS covering_organization_id
			FROM used u
			LEFT JOIN thunderdome.project p ON u.type = 'project' AND p.id = u.id
			LEFT JOIN thunderdome.team pt ON pt.id = p.team_id
			LEFT JOIN thunderdome.organization_department pd ON pd.id = COALESCE(p.department_id, pt.department_id)
			LEFT JOIN thunderdome.organization o ON u.type = 'organization' AND o.id = u.id
			LEFT JOIN thunderdome.organization_department d ON u.type = 'department' AND d.id = u.id
			LEFT JOIN thunderdome.team t ON u.type = 'team' AND t.id = u.id
			LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
		), limited AS (
			SELECT n.*,
				CASE
					WHEN n.measure = '` + thunderdome.StorageMeasureAttachments + `' THEN $1::bigint
					WHEN NOT $2::boolean OR EXISTS (
						SELECT 1 FROM thunderdome.subscription s
						WHERE (s.team_id = COALESCE(n.project_team_id, n.team_id)
								OR s.organization_id = n.covering_organization_id)
							AND s.active = TRUE AND s.expires > CURRENT_TIMESTAMP
					) THEN $3::bigint
					ELSE $4::bigint
				END AS max_bytes
			FROM named n
		)
		`
	args := []any{limits.AttachmentsBytes, limits.SubscriptionsEnabled, limits.ImagesBytes, limits.ImagesFreeBytes,
		thunderdome.StorageNearLimitPercent}

	var count, near int
	if err := d.DB.QueryRowContext(ctx, limited+
		`SELECT COUNT(*), COUNT(DISTINCT (type, id)) FILTER (WHERE bytes * 100 >= max_bytes * $5::bigint) FROM limited`,
		args...,
	).Scan(&count, &near); err != nil {
		return nil, 0, 0, fmt.Errorf("count storage limit use: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx, limited+
		`SELECT type, id, name, COALESCE(organization_id::text, ''), measure, bytes, max_bytes,
			(bytes * 100 / max_bytes)::int, bytes * 100 >= max_bytes * $5::bigint
		FROM limited
		ORDER BY bytes::numeric / max_bytes DESC, bytes DESC, id, measure LIMIT $6 OFFSET $7`,
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("list storage limit use: %w", err)
	}
	defer rows.Close()

	use := make([]*thunderdome.StorageLimitUse, 0)
	for rows.Next() {
		u := &thunderdome.StorageLimitUse{}
		if err := rows.Scan(&u.Type, &u.ID, &u.Name, &u.OrganizationID, &u.Measure, &u.UsedBytes, &u.LimitBytes,
			&u.Percent, &u.NearLimit); err != nil {
			return nil, 0, 0, fmt.Errorf("scan storage limit use: %w", err)
		}
		use = append(use, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, fmt.Errorf("list storage limit use: %w", err)
	}

	return use, count, near, nil
}
