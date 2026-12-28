// Package sessionlink keeps the wiki pages, diagrams and sketchboards linked to retros, storyboards and the
// stories of storyboards and Planning Poker games. A link grants no access: what is told of it follows who can open it.
package sessionlink

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the session link data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// kind is how one kind of thing that can be linked is found. It is queried with its owner as `r` and, when that is a
// project, `project`. The names are only ever taken from here, never from a request.
type kind struct {
	name string
	// column is that of session_link which holds it
	column string
	from   string
	id     string
	title  string
	path   string
	// feature is what organizations, departments and teams hide it by, and projectFeature what projects turn off
	feature        string
	projectFeature string
	// live is the condition that it isn't in the trash, and open that the user, an SQL expression, can open it once
	// they can see its owner
	live string
	open func(user string) string
	// onItem is the condition that it is on the work item `i`, as the item's page has it, for a viewer it is open to
	onItem func(openTo string) string
}

const ownerJoins = ` LEFT JOIN thunderdome.project ON project.id = r.project_id
	LEFT JOIN thunderdome.team ot ON ot.id = r.team_id
	LEFT JOIN thunderdome.organization_department od ON od.id = r.department_id
	LEFT JOIN thunderdome.organization oo ON oo.id = r.organization_id`

const ownerName = `COALESCE(project.name, ot.name, od.name, oo.name, '')`

var kinds = []kind{
	{
		name: thunderdome.SessionLinkWikiPage, column: "wiki_page_id",
		// the path is written for a wiki `w`, which is the owner here
		from: `thunderdome.wiki_page wp JOIN thunderdome.wiki r ON r.id = wp.wiki_id
			JOIN thunderdome.wiki w ON w.id = r.id` + ownerJoins,
		id: "wp.id", title: "wp.title", path: `(` + catalog.WikiOwnerPath + `) || '/wiki/' || wp.id`,
		feature: thunderdome.ScopeFeatureWiki, projectFeature: thunderdome.ProjectFeatureWiki,
		live: "wp.deleted_at IS NULL",
		open: func(user string) string { return access.Can("wp", false, user, "FALSE") },
		// a page that only links to the item is found by searching it, so only when the viewer can read it
		onItem: func(openTo string) string {
			return `(EXISTS (SELECT 1 FROM thunderdome.wiki_page_item_link l WHERE l.page_id = wp.id AND l.item_id = i.id)
				OR (` + openTo + ` AND wp.body_html ~ ('href="[^"]*/projects/' || i.project_id || '/items/' || i.id
					|| '["#?/]')))`
		},
	},
	{
		name: thunderdome.SessionLinkDiagram, column: "diagram_id",
		from: "thunderdome.diagram r" + ownerJoins,
		id:   "r.id", title: "r.name",
		path: `CASE WHEN r.project_id IS NULL THEN '' ELSE '/projects/' || r.project_id END || '/diagrams/' || r.id`,

		feature: thunderdome.ScopeFeatureDiagrams, projectFeature: thunderdome.ProjectFeatureDiagrams,
		live: "TRUE",
		onItem: func(string) string {
			return `r.project_id = i.project_id AND (EXISTS (SELECT 1 FROM thunderdome.diagram_item_link l
				WHERE l.diagram_id = r.id AND l.item_id = i.id)
				OR r.data->'nodes' @> jsonb_build_array(jsonb_build_object('link',
					jsonb_build_object('type', 'workItem', 'id', i.id::text))))`
		},
	},
	{
		name: thunderdome.SessionLinkSketchboard, column: "sketchboard_id",
		from: "thunderdome.sketchboard r" + ownerJoins,
		id:   "r.id", title: "r.name", path: `'/sketchboards/' || r.id`,
		feature: thunderdome.ScopeFeatureSketchboards, projectFeature: thunderdome.ProjectFeatureSketchboards,
		live: "TRUE",
		onItem: func(string) string {
			return `r.project_id = i.project_id AND (EXISTS (SELECT 1 FROM thunderdome.sketchboard_item_link l
				WHERE l.sketchboard_id = r.id AND l.item_id = i.id)
				OR EXISTS (SELECT 1 FROM thunderdome.sketchboard_element e WHERE e.sketchboard_id = r.id
					AND e.data->>'link' = '/projects/' || i.project_id || '/items/' || i.id))`
		},
	},
}

// there is the condition that it is out of the trash, its project, if it has one, has it turned on, and whoever it
// belongs to hasn't hidden its kind
func (k kind) there() string {
	return k.live + ` AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
		WHERE f.project_id = r.project_id AND f.feature = '` + k.projectFeature + `')` + k.ownerShows()
}

// ownerShows is the condition that neither the team, department nor organization it is of, itself or through its
// project, hides its kind
func (k kind) ownerShows() string {
	const team = `COALESCE(r.team_id, project.team_id)`
	const department = `COALESCE(r.department_id, project.department_id,
		(SELECT t.department_id FROM thunderdome.team t WHERE t.id = ` + team + `))`
	const organization = `COALESCE(r.organization_id, project.organization_id,
		(SELECT t.organization_id FROM thunderdome.team t WHERE t.id = ` + team + `),
		(SELECT d.organization_id FROM thunderdome.organization_department d WHERE d.id = ` + department + `))`
	hidden := func(level string, id string) string {
		return ` AND NOT EXISTS (SELECT 1 FROM thunderdome.` + level + `_hidden_feature h
			WHERE h.` + level + `_id = ` + id + ` AND h.feature = '` + k.feature + `')`
	}

	return hidden("team", team) + hidden("department", department) + hidden("organization", organization)
}

// openTo is the condition that the viewer, a parameter that is empty for a global admin, can open it
func (k kind) openTo(viewer string) string {
	user := "NULLIF(" + viewer + "::text, '')::uuid"
	condition := notification.OwnerReader(user)
	if k.open != nil {
		condition = "(" + condition + ") AND " + k.open(user)
	}

	return "(" + viewer + "::text = '' OR (" + condition + "))"
}

// sessionKind is where one kind of session and what it has linked are kept
type sessionKind struct {
	// column is that of session_link which holds it
	column string
	// link is the column of wiki_page_session_link for the pages that link to the session
	link string
	// table is what the links are on, and projects the table of the projects the session is of
	table    string
	projects string
	// open selects whether the user, $2, is in the session or it has no join code
	open string
	// find selects the team of the session, empty for none, by the IDs given
	find string
	// items is the join of the work items `m` a story is of, by the ID links are kept by as $1
	items string
}

var sessionKinds = map[thunderdome.SessionType]sessionKind{
	thunderdome.SessionTypeRetro: {
		column: "retro_id", link: "retro_id", table: "thunderdome.retro", projects: "thunderdome.project_retro",
		open: joinedBy("retro"),
		find: `SELECT COALESCE(team_id::text, '') FROM thunderdome.retro WHERE id = $1`,
	},
	thunderdome.SessionTypeStoryboard: {
		column: "storyboard_id", link: "storyboard_id", table: "thunderdome.storyboard", projects: "thunderdome.project_storyboard",
		open: joinedBy("storyboard"),
		find: `SELECT COALESCE(team_id::text, '') FROM thunderdome.storyboard WHERE id = $1`,
	},
	thunderdome.SessionTypePoker: {
		column: "poker_story_id", link: "poker_id", table: "thunderdome.poker_story", projects: "thunderdome.project_poker",
		items: "thunderdome.poker_story_item m ON m.story_id = $1",
		open:  joinedBy("poker"),
		find: `SELECT COALESCE(p.team_id::text, '') FROM thunderdome.poker p
			JOIN thunderdome.poker_story ps ON ps.poker_id = p.id WHERE p.id = $1 AND ps.id = $2`,
	},
}

// storyboardStory is one story of a storyboard, apart from the storyboard as a whole
var storyboardStory = sessionKind{
	column: "storyboard_story_id", link: "storyboard_id", table: "thunderdome.storyboard_story",
	projects: "thunderdome.project_storyboard", items: "thunderdome.session_work_item m ON m.storyboard_story_id = $1",
	find: `SELECT COALESCE(b.team_id::text, '') FROM thunderdome.storyboard b
		JOIN thunderdome.storyboard_story story ON story.storyboard_id = b.id WHERE b.id = $1 AND story.id = $2`,
}

// joinedBy is the query of whether the user, $2, is in the session, $1, of a kind, or it has no join code
func joinedBy(kind string) string {
	return `SELECT COALESCE(s.join_code, '') = '' OR COALESCE(s.owner_id = $2, FALSE)
		OR EXISTS (SELECT 1 FROM thunderdome.` + kind + `_user j WHERE j.` + kind + `_id = s.id AND j.user_id = $2)
		OR EXISTS (SELECT 1 FROM thunderdome.` + kind + `_facilitator f WHERE f.` + kind + `_id = s.id AND f.user_id = $2)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = s.team_id AND tu.user_id = $2)
		OR ` + db.TeamAdminCondition("s.team_id", "$2") + `
		FROM thunderdome.` + kind + ` s WHERE s.id = $1`
}

// CanRead reports whether the user may open the session: they are in it, or it has no join code
func (s *Service) CanRead(ctx context.Context, asked thunderdome.LinkSession, userID string) (bool, error) {
	of, ok := sessionKinds[asked.Type]
	if !ok {
		return false, fmt.Errorf("unknown session type %q", asked.Type)
	}
	var allowed bool
	err := s.DB.QueryRowContext(ctx, of.open, asked.ID, userID).Scan(&allowed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, thunderdome.ErrSessionLinkNotFound
	}
	if err != nil {
		return false, fmt.Errorf("confirm session reader error: %w", err)
	}

	return allowed, nil
}

// wholeGame is what a game has apart from its stories, which is only the wiki pages that link to it
var wholeGame = sessionKind{
	link: "poker_id", find: `SELECT COALESCE(team_id::text, '') FROM thunderdome.poker WHERE id = $1`,
}

// session is what is known of the session asked about
type session struct {
	sessionKind
	// target is the ID that links are kept by
	target string
	teamID string
	// kinds are those the viewer may be told of: the instance's, less what the session's team has hidden
	kinds []kind
}

func (s *Service) session(ctx context.Context, asked thunderdome.LinkSession, instanceKinds []string,
) (*session, error) {
	of, ok := sessionKinds[asked.Type]
	if !ok {
		return nil, fmt.Errorf("unknown session type %q", asked.Type)
	}
	found := &session{sessionKind: of, target: asked.ID}
	args := []any{asked.ID}
	if asked.Type == thunderdome.SessionTypeStoryboard && asked.StoryID != "" {
		found.sessionKind = storyboardStory
		found.target = asked.StoryID
		args = append(args, asked.StoryID)
	}
	if asked.Type == thunderdome.SessionTypePoker {
		if asked.StoryID == "" {
			found.sessionKind = wholeGame
		} else {
			found.target = asked.StoryID
			args = append(args, asked.StoryID)
		}
	}

	err := s.DB.QueryRowContext(ctx, found.find, args...).Scan(&found.teamID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSessionLinkNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find link session error: %w", err)
	}

	for _, k := range kinds {
		if !slices.Contains(instanceKinds, k.name) {
			continue
		}
		var hidden bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.team a WHERE a.id = NULLIF($1, '')::uuid
				AND NOT (`+db.FeatureAudiences(k.feature)[2].Enabled+`))`, found.teamID,
		).Scan(&hidden); err != nil {
			return nil, fmt.Errorf("find hidden link kind error: %w", err)
		}
		if !hidden {
			found.kinds = append(found.kinds, k)
		}
	}

	return found, nil
}

// List gets what is linked to a session, as the viewer may be told of it. A story also has what is on its work
// item. Retros, storyboards and games also have the wiki pages that link to them. Neither has an ID, as they
// can't be unlinked here. Those in the trash, and kinds that are
// turned off, are left out.
func (s *Service) List(ctx context.Context, asked thunderdome.LinkSession, viewer thunderdome.SessionLinkViewer,
) (*thunderdome.SessionLinkList, error) {
	on, err := s.session(ctx, asked, viewer.Kinds)
	if err != nil {
		return nil, err
	}
	list := &thunderdome.SessionLinkList{Links: make([]*thunderdome.SessionLink, 0)}
	if len(on.kinds) == 0 {
		return list, nil
	}

	selects := listSelects(asked, on)
	if len(selects) == 0 {
		return list, nil
	}
	rows, err := s.DB.QueryContext(ctx, // those of the work item follow the linked ones
		`SELECT * FROM (`+strings.Join(selects, " UNION ALL ")+`) found(link, kind, target, title, owner, path, open, added)
		ORDER BY added NULLS LAST, lower(title), target`,
		on.target, viewer.UserID)
	if err != nil {
		return nil, fmt.Errorf("list session links error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		link := &thunderdome.SessionLink{}
		var open bool
		var created sql.NullTime
		if err := rows.Scan(&link.ID, &link.Kind, &link.TargetID, &link.Title,
			&link.OwnerName, &link.Path, &open, &created); err != nil {
			return nil, fmt.Errorf("scan session link error: %w", err)
		}
		if !open {
			list.Restricted++
			continue
		}
		list.Links = append(list.Links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list session links error: %w", err)
	}

	return list, nil
}

// listSelects are the queries of what is listed for a session, by the ID links are kept by as $1 and the viewer
// as $2. Each gives the link's ID, its kind, the target's ID, title, owner and path, whether the viewer can open
// it, and when it was linked.
func listSelects(asked thunderdome.LinkSession, on *session) []string {
	selects := make([]string, 0, 2*len(on.kinds))
	for _, k := range on.kinds {
		shown := `'` + k.name + `', ` + k.id + `, ` + k.title + ` AS title, ` + ownerName + `, ` + k.path + `, ` +
			k.openTo("$2")
		// what is found some other way, unless it is also linked
		found := func(joins string, condition string) {
			if on.column != "" {
				condition += ` AND NOT EXISTS (SELECT 1 FROM thunderdome.session_link a
					WHERE a.` + on.column + ` = $1 AND a.` + k.column + ` = ` + k.id + `)`
			}
			selects = append(selects, `SELECT '', `+shown+`, NULL FROM `+k.from+joins+` WHERE `+condition+` AND `+k.there())
		}

		if on.column != "" {
			selects = append(selects, `SELECT a.id::text, `+shown+`, a.created_at AS added
				FROM `+k.from+` JOIN thunderdome.session_link a ON a.`+k.column+` = `+k.id+`
				WHERE a.`+on.column+` = $1 AND `+k.there())
		}
		switch {
		case on.items != "":
			found(` JOIN `+on.items+`
				JOIN thunderdome.project_item i ON i.id = m.item_id`, k.onItem(k.openTo("$2")))
		case k.name == thunderdome.SessionLinkWikiPage:
			found(` JOIN thunderdome.wiki_page_session_link l ON l.page_id = wp.id`, `l.`+on.link+` = $1`)
		}
	}

	return selects
}

// StoryCounts gets how many links each story of a storyboard lists to the viewer, those they can't open
// included, by the story's ID. Stories without any, and those hidden from the user, are left out. userID is the
// person asking, whose own hidden stories they see, while the viewer's is empty for a global admin.
func (s *Service) StoryCounts(ctx context.Context, storyboardID string, userID string,
	viewer thunderdome.SessionLinkViewer,
) (map[string]int, error) {
	on, err := s.session(ctx, thunderdome.LinkSession{Type: thunderdome.SessionTypeStoryboard, ID: storyboardID},
		viewer.Kinds)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int)
	if len(on.kinds) == 0 {
		return counts, nil
	}

	const shown = `story.storyboard_id = $1 AND story.archived_at IS NULL
		AND (NOT story.hidden OR story.author_id = NULLIF($3, '')::uuid)`
	selects := make([]string, 0, 2*len(on.kinds))
	for _, k := range on.kinds {
		selected := `SELECT story.id::text, '` + k.name + `', ` + k.id + ` FROM ` + k.from
		selects = append(selects, selected+`
			JOIN thunderdome.session_link a ON a.`+k.column+` = `+k.id+`
			JOIN thunderdome.storyboard_story story ON story.id = a.storyboard_story_id
			WHERE `+shown+` AND `+k.there())

		ofItem := selected + `
			JOIN thunderdome.storyboard_story story ON ` + shown + `
			JOIN thunderdome.session_work_item m ON m.storyboard_story_id = story.id
			JOIN thunderdome.project_item i ON i.id = m.item_id
			WHERE ` + k.onItem(k.openTo("$2")) + ` AND ` + k.there()
		// only pages that are on or link to some work item are worth asking of for each of the board's
		if k.name == thunderdome.SessionLinkWikiPage {
			ofItem += ` AND wp.id IN (SELECT id FROM linking)`
		}
		selects = append(selects, ofItem)
	}

	rows, err := s.DB.QueryContext(ctx,
		`WITH items AS (
			SELECT m.item_id FROM thunderdome.session_work_item m
			JOIN thunderdome.storyboard_story story ON story.id = m.storyboard_story_id
			WHERE `+shown+`
		), linking AS MATERIALIZED (
			SELECT page_id AS id FROM thunderdome.wiki_page_item_link WHERE item_id IN (SELECT item_id FROM items)
			UNION
			SELECT id FROM thunderdome.wiki_page
			WHERE EXISTS (SELECT 1 FROM items) AND deleted_at IS NULL AND body_html LIKE '%/items/%'
		)
		SELECT story, COUNT(*) FROM (`+strings.Join(selects, " UNION ")+`) found(story, kind, target)
		WHERE $2::text IS NOT NULL GROUP BY story`,
		storyboardID, viewer.UserID, userID)
	if err != nil {
		return nil, fmt.Errorf("count story links error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var storyID string
		var count int
		if err := rows.Scan(&storyID, &count); err != nil {
			return nil, fmt.Errorf("scan story link count error: %w", err)
		}
		counts[storyID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("count story links error: %w", err)
	}

	return counts, nil
}

// Targets gets what the viewer can open and could link to the session, whose title has the search in it: those of the
// session's team and projects first
func (s *Service) Targets(ctx context.Context, asked thunderdome.LinkSession,
	viewer thunderdome.SessionLinkViewer, search string,
) ([]*thunderdome.SessionLinkTarget, error) {
	on, err := s.session(ctx, asked, viewer.Kinds)
	if err != nil {
		return nil, err
	}
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(search)) + "%"
	targets := make([]*thunderdome.SessionLinkTarget, 0)
	for _, k := range on.kinds {
		near := `COALESCE(r.team_id = NULLIF($4, '')::uuid
			OR r.project_id IN (SELECT sp.project_id FROM ` + on.projects + ` sp WHERE sp.` + on.link + ` = $5)
			OR r.project_id IN (SELECT project.id FROM thunderdome.project
				WHERE ` + project.TeamProjects("NULLIF($4, '')::uuid") + `), FALSE)`
		found, err := s.targets(ctx, k.name,
			`SELECT `+k.id+`, `+k.title+`, `+ownerName+`, `+near+` AS near
			FROM `+k.from+`
			WHERE `+k.there()+` AND (project.id IS NULL OR `+project.Active+`)
				AND `+k.title+` ILIKE $2 AND `+k.openTo("$1")+`
				AND NOT EXISTS (SELECT 1 FROM thunderdome.session_link a
					WHERE a.`+k.column+` = `+k.id+` AND a.`+on.column+` = $3)
			ORDER BY near DESC, lower(`+k.title+`), `+k.id+` LIMIT `+fmt.Sprint(thunderdome.SessionLinkTargetsMax),
			viewer.UserID, pattern, on.target, on.teamID, asked.ID)
		if err != nil {
			return nil, err
		}
		targets = append(targets, found...)
	}

	slices.SortStableFunc(targets, func(a, b *thunderdome.SessionLinkTarget) int {
		if a.Near != b.Near {
			if a.Near {
				return -1
			}
			return 1
		}

		return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})

	return targets[:min(len(targets), thunderdome.SessionLinkTargetsMax)], nil
}

// targets reads the targets of one kind that a query finds
func (s *Service) targets(ctx context.Context, kindName string, query string, args ...any,
) ([]*thunderdome.SessionLinkTarget, error) {
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list link targets error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.SessionLinkTarget, 0)
	for rows.Next() {
		target := &thunderdome.SessionLinkTarget{Kind: kindName}
		if err := rows.Scan(&target.ID, &target.Title, &target.OwnerName, &target.Near); err != nil {
			return nil, fmt.Errorf("scan link target error: %w", err)
		}
		found = append(found, target)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list link targets error: %w", err)
	}

	return found, nil
}

// Link puts what the viewer can open on the session. Linking it again changes nothing.
func (s *Service) Link(ctx context.Context, asked thunderdome.LinkSession, userID string,
	viewer thunderdome.SessionLinkViewer, kindName string, targetID string,
) error {
	on, err := s.session(ctx, asked, viewer.Kinds)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(on.kinds, func(k kind) bool { return k.name == kindName })
	if index < 0 {
		return thunderdome.ErrSessionLinkTarget
	}
	k := on.kinds[index]

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("link to session begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// holds the count while this one is added
	var locked string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM `+on.table+` WHERE id = $1 FOR NO KEY UPDATE`, on.target).Scan(&locked); err != nil {
		return fmt.Errorf("lock link session error: %w", err)
	}

	var open, linked bool
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM `+k.from+` WHERE `+k.id+` = $1 AND `+k.there()+` AND `+k.openTo("$3")+`),
			EXISTS (SELECT 1 FROM thunderdome.session_link WHERE `+on.column+` = $2 AND `+k.column+` = $1),
			(SELECT COUNT(*) FROM thunderdome.session_link WHERE `+on.column+` = $2)`,
		targetID, on.target, viewer.UserID,
	).Scan(&open, &linked, &count); err != nil {
		return fmt.Errorf("check link error: %w", err)
	}
	switch {
	case !open:
		return thunderdome.ErrSessionLinkTarget
	case linked:
		return nil
	case count >= thunderdome.SessionLinksMax:
		return thunderdome.ErrSessionLinkLimit
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.session_link (`+on.column+`, `+k.column+`, created_by)
		VALUES ($1, $2, NULLIF($3, '')::uuid)`, on.target, targetID, userID,
	); err != nil {
		return fmt.Errorf("link to session error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("link to session commit error: %w", err)
	}

	return nil
}

// Unlink takes a link off the session
func (s *Service) Unlink(ctx context.Context, asked thunderdome.LinkSession, linkID string) error {
	on, err := s.session(ctx, asked, nil)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.session_link WHERE `+on.column+` = $1 AND id = $2`, on.target, linkID)
	if err != nil {
		return fmt.Errorf("unlink from session error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("unlink from session error: %w", err)
	} else if count == 0 {
		return thunderdome.ErrSessionLinkNotFound
	}

	return nil
}
