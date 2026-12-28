package sessionlink

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// takingPart is the condition that the viewer, $2, takes part in the session `e` of a kind, or is a global admin
func takingPart(kind string) string {
	return `($2::text = '' OR ` + TakesPart(kind, "NULLIF($2::text, '')::uuid") + `)`
}

// TakesPart is the condition that the user, an SQL expression, has joined the session `e` of a kind, belongs to its
// team, or administers above it. A join link they haven't used doesn't count.
func TakesPart(kind string, user string) string {
	return `(NOT ` + db.SessionDisabled(kind, "e", user) + ` AND (e.owner_id = ` + user + `
		OR EXISTS (SELECT 1 FROM thunderdome.` + kind + `_user j WHERE j.` + kind + `_id = e.id AND j.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.` + kind + `_facilitator f
			WHERE f.` + kind + `_id = e.id AND f.user_id = ` + user + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = e.team_id AND tu.user_id = ` + user + `)
		OR COALESCE(` + db.TeamAdminCondition("e.team_id", user) + `, FALSE)))`
}

// Uses gets the sessions that something the viewer can open is linked to, of those the viewer takes part in. The
// others are left out without a count.
func (s *Service) Uses(ctx context.Context, viewer thunderdome.SessionLinkViewer, kindName string, targetID string,
) ([]*thunderdome.SessionLinkUse, error) {
	index := slices.IndexFunc(kinds, func(k kind) bool { return k.name == kindName })
	if index < 0 || !slices.Contains(viewer.Kinds, kindName) {
		return nil, thunderdome.ErrSessionLinkNotFound
	}
	k := kinds[index]

	var open bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM `+k.from+` WHERE `+k.id+` = $1 AND `+k.there()+` AND `+k.openTo("$2")+`)`,
		targetID, viewer.UserID,
	).Scan(&open); err != nil {
		return nil, fmt.Errorf("check link uses target error: %w", err)
	}
	if !open {
		return nil, thunderdome.ErrSessionLinkNotFound
	}

	selects := []string{
		`SELECT '` + string(thunderdome.SessionTypeRetro) + `', e.id, e.name, '' AS story, '' AS story_name,
			'/retro/' || e.id
		FROM thunderdome.session_link a JOIN thunderdome.retro e ON e.id = a.retro_id
		WHERE a.` + k.column + ` = $1 AND ` + takingPart("retro"),
		`SELECT '` + string(thunderdome.SessionTypeStoryboard) + `', e.id, e.name, '', '', '/storyboard/' || e.id
		FROM thunderdome.session_link a JOIN thunderdome.storyboard e ON e.id = a.storyboard_id
		WHERE a.` + k.column + ` = $1 AND ` + takingPart("storyboard"),
		`SELECT '` + string(thunderdome.SessionTypeStoryboard) + `', e.id, e.name, story.id::text,
			COALESCE(story.name, ''), '/storyboard/' || e.id || '?story=' || story.id
		FROM thunderdome.session_link a
		JOIN thunderdome.storyboard_story story ON story.id = a.storyboard_story_id
		JOIN thunderdome.storyboard e ON e.id = story.storyboard_id
		WHERE a.` + k.column + ` = $1 AND story.archived_at IS NULL
			AND (NOT story.hidden OR story.author_id = NULLIF($2::text, '')::uuid) AND ` + takingPart("storyboard"),
		`SELECT '` + string(thunderdome.SessionTypePoker) + `', e.id, e.name, ps.id::text,
			COALESCE(ps.name, ''), '/battle/' || e.id
		FROM thunderdome.session_link a
		JOIN thunderdome.poker_story ps ON ps.id = a.poker_story_id
		JOIN thunderdome.poker e ON e.id = ps.poker_id
		WHERE a.` + k.column + ` = $1 AND ` + takingPart("poker"),
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT * FROM (`+strings.Join(selects, " UNION ALL ")+`) used(type, id, name, story, story_name, path)
		ORDER BY lower(name), id, lower(story_name), story LIMIT `+fmt.Sprint(thunderdome.SessionLinkUsesMax),
		targetID, viewer.UserID)
	if err != nil {
		return nil, fmt.Errorf("list link uses error: %w", err)
	}
	defer rows.Close()

	uses := make([]*thunderdome.SessionLinkUse, 0)
	for rows.Next() {
		use := &thunderdome.SessionLinkUse{}
		if err := rows.Scan(&use.Type, &use.ID, &use.Name, &use.StoryID, &use.StoryName, &use.Path); err != nil {
			return nil, fmt.Errorf("scan link use error: %w", err)
		}
		uses = append(uses, use)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list link uses error: %w", err)
	}

	return uses, nil
}
