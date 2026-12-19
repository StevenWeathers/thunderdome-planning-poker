// Package access builds the SQL that says who may open and change the wiki pages that are restricted, for the
// queries of the wiki and of what tells people of its pages
package access

// OwnerAdmin is the condition that the user, named by an SQL expression, administers the owner of the wiki `r`
func OwnerAdmin(user string) string {
	return `(EXISTS (SELECT 1 FROM thunderdome.active_project_user pu
			WHERE pu.project_id = r.project_id AND pu.role = 'ADMIN' AND pu.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu
			WHERE tu.team_id = r.team_id AND tu.role = 'ADMIN' AND tu.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.team t
			LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
			WHERE t.id = r.team_id AND (
				EXISTS (SELECT 1 FROM thunderdome.active_department_user du
					WHERE du.department_id = t.department_id AND du.role = 'ADMIN' AND du.user_id = ` + user + `)
				OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
					WHERE ou.organization_id = COALESCE(t.organization_id, od.organization_id) AND ou.role = 'ADMIN'
						AND ou.user_id = ` + user + `)))
		OR EXISTS (SELECT 1 FROM thunderdome.active_department_user du
			WHERE du.department_id = r.department_id AND du.role = 'ADMIN' AND du.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.organization_department od
			JOIN thunderdome.active_organization_user ou ON ou.organization_id = od.organization_id AND ou.role = 'ADMIN'
			WHERE od.id = r.department_id AND ou.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_organization_user ou
			WHERE ou.organization_id = r.organization_id AND ou.role = 'ADMIN' AND ou.user_id = ` + user + `))`
}

// Can is the condition on the page named by an SQL expression, that the user, named by one, can read it, or change it
// when edit, where admin is an SQL expression that says whether they are known to administer its wiki's owner. A page
// is held to every restriction of the pages above it, so the user must be let in at each, by being its owner, an admin
// or one of the people it names. A user that is null is a global admin. The condition names no table but the page's,
// whose alias must not be rp, rs, r, ru, anc, a0, a1 or w0.
func Can(page string, edit bool, user string, admin string) string {
	letIn := func(extra string) string {
		return `NOT (` + admin + ` OR COALESCE(rp.owner_id, rp.created_by) = ` + user + ` OR EXISTS (
				SELECT 1 FROM thunderdome.wiki_page_restriction_user ru
				WHERE ru.page_id = rs.page_id AND ru.user_id = ` + user + extra + `))`
	}
	denied := `(rs.read_restricted AND ` + letIn("") + `)`
	if edit {
		denied += ` OR (rs.edit_restricted AND ` + letIn(" AND ru.can_edit") + `)`
	}

	return `(` + user + ` IS NULL OR NOT EXISTS (SELECT 1 FROM thunderdome.wiki_page_restriction w0 WHERE w0.wiki_id = ` + page + `.wiki_id)
		OR NOT EXISTS (
			WITH RECURSIVE anc(id, parent_id) AS (
				SELECT a0.id, a0.parent_id FROM thunderdome.wiki_page a0 WHERE a0.id = ` + page + `.id
				UNION ALL SELECT a1.id, a1.parent_id FROM thunderdome.wiki_page a1 JOIN anc ON a1.id = anc.parent_id)
			SELECT 1 FROM anc
			JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = anc.id
			JOIN thunderdome.wiki_page rp ON rp.id = rs.page_id
			JOIN thunderdome.wiki r ON r.id = rp.wiki_id
			WHERE (` + denied + `) AND NOT ` + OwnerAdmin(user) + `))`
}

// Public is the condition on the page named by an SQL expression, that nothing restricts who can read it, which a
// public link needs as it is for those who aren't known at all
func Public(page string) string {
	return `NOT EXISTS (
		WITH RECURSIVE anc(id, parent_id) AS (
			SELECT a0.id, a0.parent_id FROM thunderdome.wiki_page a0 WHERE a0.id = ` + page + `.id
			UNION ALL SELECT a1.id, a1.parent_id FROM thunderdome.wiki_page a1 JOIN anc ON a1.id = anc.parent_id)
		SELECT 1 FROM anc JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = anc.id AND rs.read_restricted)`
}

// Restricted is the condition on the page named by an SQL expression, that it or a page above it limits who can read
// or change it
func Restricted(page string) string {
	return `EXISTS (
		WITH RECURSIVE anc(id, parent_id) AS (
			SELECT a0.id, a0.parent_id FROM thunderdome.wiki_page a0 WHERE a0.id = ` + page + `.id
			UNION ALL SELECT a1.id, a1.parent_id FROM thunderdome.wiki_page a1 JOIN anc ON a1.id = anc.parent_id)
		SELECT 1 FROM anc JOIN thunderdome.wiki_page_restriction rs ON rs.page_id = anc.id
		WHERE rs.read_restricted OR rs.edit_restricted)`
}
