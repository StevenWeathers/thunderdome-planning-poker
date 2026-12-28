package notification

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Execer runs a statement, on the database or within a transaction
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Notice is a notification to be given to people, about something within its reference
type Notice struct {
	// Type is one of the retro, storyboard, check-in or work item notification types, which decides who may be told
	Type string
	// ReferenceID names the retro, storyboard, team or work item the notice is about
	ReferenceID string
	// TargetID names what within the reference it is about, such as the story a comment is on, so each keeps its own
	// notice. Empty when it is about the reference as a whole.
	TargetID string
	// ActorID is who did what the notice is about, who is never told of it
	ActorID string
	// Data is what the notice says, along with the actor
	Data map[string]string
}

// audience is the condition that a user may be told of a notice: users is the SQL alias of their thunderdome.users row,
// userID an SQL expression of their ID and ref an SQL expression of the notice's reference ID. Notices are only given
// to, listed for and emailed to those it allows, so it is decided in one place for each kind of notice.
type audience func(users string, userID string, ref string) string

// retroAudience is everyone who joined the retro or is on its team, and admins
func retroAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.retro rt WHERE rt.id = ` + ref + ` AND (` + users + `.type = 'ADMIN'
		OR rt.owner_id = ` + userID + `
		OR EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = rt.id AND ru.user_id = ` + userID + `)
		OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = rt.team_id AND tu.user_id = ` + userID + `))
		AND NOT ` + db.SessionDisabled("retro", "rt", userID) + `)`
}

// storyboardAudience is everyone who can open the storyboard: anyone when it has no join code, otherwise those who
// joined it, and admins
func storyboardAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.storyboard sb WHERE sb.id = ` + ref + ` AND (` + users + `.type = 'ADMIN'
		OR COALESCE(sb.join_code, '') = ''
		OR EXISTS (SELECT 1 FROM thunderdome.storyboard_user su WHERE su.storyboard_id = sb.id AND su.user_id = ` + userID + `))
		AND NOT ` + db.SessionDisabled("storyboard", "sb", userID) + `)`
}

// sprintReviewAudience is everyone who can open the review: anyone when it has no join code, otherwise those who
// joined it, its owner and admins
func sprintReviewAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.sprint_review sr WHERE sr.id = ` + ref + ` AND (` + users + `.type = 'ADMIN'
		OR sr.join_code = ''
		OR sr.owner_id = ` + userID + `
		OR EXISTS (SELECT 1 FROM thunderdome.sprint_review_user sru WHERE sru.sprint_review_id = sr.id AND sru.user_id = ` + userID + `))
		AND NOT ` + db.SessionDisabled("sprint_review", "sr", userID) + `)`
}

// checkinAudience is the members of the team
func checkinAudience(_ string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = ` + ref + ` AND tu.user_id = ` + userID + `)`
}

// itemAudience is everyone who can open the work item's project, and admins, unless the project is archived
func itemAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.project_item i JOIN thunderdome.project ON project.id = i.project_id
		WHERE i.id = ` + ref + ` AND ` + project.Active + ` AND (` + users + `.type = 'ADMIN' OR ` + project.VisibleTo(userID) + `))`
}

// projectAudience is everyone who can open the project, and admins, unless the project is archived
func projectAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = ` + ref + ` AND ` + project.Active + ` AND (` + users + `.type = 'ADMIN' OR ` + project.VisibleTo(userID) + `))`
}

// testRunAudience is everyone who can open the test run's project, and admins, unless it is archived
func testRunAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.test_run tr JOIN thunderdome.project ON project.id = tr.project_id
		WHERE tr.id = ` + ref + ` AND ` + project.Active + ` AND (` + users + `.type = 'ADMIN' OR ` + project.VisibleTo(userID) + `))`
}

// diagramAudience is everyone who works in what owns the diagram, and admins, unless its project is archived
func diagramAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.diagram r WHERE r.id = ` + ref + `
		AND (r.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.Active + `))
		AND (` + users + `.type = 'ADMIN' OR ` + OwnerReader(userID) + `))`
}

// sketchboardAudience is everyone who works in what owns the board, and admins, unless its project is archived
func sketchboardAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.sketchboard r WHERE r.id = ` + ref + `
		AND (r.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.Active + `))
		AND (` + users + `.type = 'ADMIN' OR ` + OwnerReader(userID) + `))`
}

// riskAudience is everyone who can read the risk where it is registered, and admins, unless its project is archived
func riskAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.risk r WHERE r.id = ` + ref + `
		AND (r.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.Active + `))
		AND (` + users + `.type = 'ADMIN' OR ` + OwnerReader(userID) + `))`
}

// wikiAudience is everyone who can read the page's wiki, and admins, unless the page is in the trash or its project
// is archived, and who can read the page, which may be restricted
func wikiAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.wiki_page wp JOIN thunderdome.wiki r ON r.id = wp.wiki_id
		WHERE wp.id = ` + ref + ` AND wp.deleted_at IS NULL
		AND (r.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.Active + `))
		AND (` + users + `.type = 'ADMIN' OR ` + OwnerReader(userID) + `)
		AND (` + users + `.type = 'ADMIN' OR ` + access.Can("wp", false, userID, "FALSE") + `))`
}

// wikiQuestionAudience is everyone who can read the question's wiki, and admins, unless its project is archived, and who
// can read the page it is about, which may be restricted. A page in the trash is no longer what it is about.
func wikiQuestionAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.wiki_question wq JOIN thunderdome.wiki r ON r.id = wq.wiki_id
		LEFT JOIN thunderdome.wiki_page wp ON wp.id = wq.page_id AND wp.deleted_at IS NULL
		WHERE wq.id = ` + ref + `
		AND (r.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.Active + `))
		AND (` + users + `.type = 'ADMIN' OR ` + OwnerReader(userID) + `)
		AND (wp.id IS NULL OR ` + users + `.type = 'ADMIN' OR ` + access.Can("wp", false, userID, "FALSE") + `))`
}

// wikiTrashAudience is wikiAudience for a page that was deleted: those who could read it, as it is in the trash
func wikiTrashAudience(users string, userID string, ref string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.wiki_page wp JOIN thunderdome.wiki r ON r.id = wp.wiki_id
		WHERE wp.id = ` + ref + `
		AND (r.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project WHERE project.id = r.project_id AND ` + project.Active + `))
		AND (` + users + `.type = 'ADMIN' OR ` + OwnerReader(userID) + `)
		AND (` + users + `.type = 'ADMIN' OR ` + access.Can("wp", false, userID, "FALSE") + `))`
}

// wikiNoticeAudience is the audience of a wiki notice whose type is the SQL expression typ: a deleted page's is that
// of the trash, and every other the page's
func wikiNoticeAudience(typ string, users string, userID string, ref string) string {
	return `(CASE WHEN ` + typ + ` = '` + thunderdome.NotificationTypeWikiPageDeleted + `' THEN ` +
		wikiTrashAudience(users, userID, ref) + ` ELSE ` + wikiAudience(users, userID, ref) + ` END)`
}

// audienceOf gets who may be told of a notice of the type
func audienceOf(notificationType string) (audience, error) {
	switch {
	case slices.Contains(thunderdome.RetroNotificationTypes, notificationType):
		return retroAudience, nil
	case slices.Contains(thunderdome.StoryboardNotificationTypes, notificationType):
		return storyboardAudience, nil
	case slices.Contains(thunderdome.SprintReviewNotificationTypes, notificationType):
		return sprintReviewAudience, nil
	case slices.Contains(thunderdome.TeamNotificationTypes, notificationType):
		return checkinAudience, nil
	case slices.Contains(thunderdome.ItemNotificationTypes, notificationType):
		return itemAudience, nil
	case slices.Contains(thunderdome.DiagramNotificationTypes, notificationType):
		return diagramAudience, nil
	case slices.Contains(thunderdome.SketchboardNotificationTypes, notificationType):
		return sketchboardAudience, nil
	case slices.Contains(thunderdome.RiskNotificationTypes, notificationType):
		return riskAudience, nil
	case notificationType == thunderdome.NotificationTypeTestCaseAssigned:
		return testRunAudience, nil
	case slices.Contains(thunderdome.ProjectNotificationTypes, notificationType):
		return projectAudience, nil
	case notificationType == thunderdome.NotificationTypeWikiPageDeleted:
		return wikiTrashAudience, nil
	case slices.Contains(thunderdome.WikiNotificationTypes, notificationType):
		return wikiAudience, nil
	case slices.Contains(thunderdome.WikiQuestionNotificationTypes, notificationType):
		return wikiQuestionAudience, nil
	default:
		return nil, fmt.Errorf("no audience for notification type %q", notificationType)
	}
}

// Notify gives the notice to the users that may be told of it, never to its actor or a guest. A newer notice of a type
// replaces the last one about the same reference and target, and is emailed again when the user verified an email
// and chose to be emailed of it. db is the database or the transaction the notice goes along with.
func Notify(ctx context.Context, db Execer, notice Notice, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	audience, err := audienceOf(notice.Type)
	if err != nil {
		return err
	}
	data := map[string]string{"actorId": notice.ActorID}
	for key, value := range notice.Data {
		data[key] = value
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encode notification error: %w", err)
	}

	if _, err := db.ExecContext(ctx,
		// what is emailed is decided here, by who verified an email and what they chose, and sent by the email sender
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, target_id, data, email_pending)
		SELECT u.id, $3::text, $1::uuid, COALESCE(NULLIF($7, '')::uuid, '00000000-0000-0000-0000-000000000000'), $4::jsonb,
			$6::text <> '' AND COALESCE(u.email, '') <> '' AND u.verified AND u.disabled IS NOT TRUE AND COALESCE((
				SELECT CASE $6::text WHEN 'assigned' THEN p.assigned WHEN 'mentioned' THEN p.mentioned
					WHEN 'replies' THEN p.replies WHEN 'wiki' THEN p.wiki ELSE p.watched END
				FROM thunderdome.user_item_email_preference p WHERE p.user_id = u.id), true)
		FROM thunderdome.users u
		WHERE u.id = ANY($5::text[]::uuid[]) AND u.id IS DISTINCT FROM NULLIF($2, '')::uuid AND u.type <> 'GUEST'
			AND `+audience("u", "u.id", "$1::uuid")+`
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL,
			email_pending = EXCLUDED.email_pending, email_attempts = 0, email_last_attempt_date = NULL,
			email_last_error = ''`,
		notice.ReferenceID, notice.ActorID, notice.Type, string(encoded), userIDs,
		thunderdome.ItemEmailGroup(notice.Type), notice.TargetID,
	); err != nil {
		return fmt.Errorf("notify %s error: %w", notice.Type, err)
	}

	return nil
}

// Mentioned gets the IDs of the people mentioned in sanitized HTML, each once and lower case, up to max of them
func Mentioned(html string, max int) []string {
	return sanitize.MentionedUserIDs(html, max)
}

// NewlyMentioned gets the people the HTML mentions that it didn't before it was edited
func NewlyMentioned(html string, before string, max int) []string {
	return Without(Mentioned(html, max), Mentioned(before, max))
}

// Without gets the IDs that are in none of the others
func Without(ids []string, others ...[]string) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if !slices.ContainsFunc(others, func(other []string) bool { return slices.Contains(other, id) }) {
			result = append(result, id)
		}
	}

	return result
}
