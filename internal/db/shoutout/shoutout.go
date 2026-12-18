// Package shoutout keeps the public praise shared with teams, departments and organizations, and the feed of it.
package shoutout

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the shoutout database service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// audienceRules say who belongs to a team, department or organization, who runs it and whether it takes shoutouts.
// Their conditions name it a, and use {user} for the user asking. Only these are ever put in a statement.
type audienceRules struct {
	table, members, column string
	admin, enabled         string
}

// notHidden is true when the owner column of a hidden feature table doesn't have shoutouts turned off
func notHidden(table string, column string, owner string) string {
	return `NOT EXISTS (SELECT 1 FROM thunderdome.` + table + ` h WHERE h.` + column + ` = ` + owner +
		` AND h.feature = '` + thunderdome.ScopeFeatureShoutouts + `')`
}

const globalAdmin = `EXISTS (SELECT 1 FROM thunderdome.users au WHERE au.id = {user} AND au.type = 'ADMIN')`

func orgAdmin(organizationID string) string {
	return `EXISTS (SELECT 1 FROM thunderdome.organization_user aou WHERE aou.organization_id = ` + organizationID +
		` AND aou.user_id = {user} AND aou.role = 'ADMIN')`
}

// audiences are listed in this order, from the widest to the narrowest
var audienceTypes = []string{thunderdome.ShoutoutOrganization, thunderdome.ShoutoutDepartment, thunderdome.ShoutoutTeam}

// turning shoutouts off takes them from everything under the level that does
var audiences = map[string]audienceRules{
	thunderdome.ShoutoutOrganization: {
		table: "organization", members: "organization_user", column: "organization_id",
		admin:   `(` + globalAdmin + ` OR ` + orgAdmin("a.id") + `)`,
		enabled: notHidden("organization_hidden_feature", "organization_id", "a.id"),
	},
	thunderdome.ShoutoutDepartment: {
		table: "organization_department", members: "department_user", column: "department_id",
		admin: `(` + globalAdmin + ` OR ` + orgAdmin("a.organization_id") + `
			OR EXISTS (SELECT 1 FROM thunderdome.department_user adu
				WHERE adu.department_id = a.id AND adu.user_id = {user} AND adu.role = 'ADMIN'))`,
		enabled: notHidden("department_hidden_feature", "department_id", "a.id") + ` AND ` +
			notHidden("organization_hidden_feature", "organization_id", "a.organization_id"),
	},
	thunderdome.ShoutoutTeam: {
		table: "team", members: "team_user", column: "team_id",
		admin: db.TeamAdminCondition("a.id", "{user}"),
		enabled: notHidden("team_hidden_feature", "team_id", "a.id") + ` AND ` +
			notHidden("department_hidden_feature", "department_id", "a.department_id") + ` AND ` +
			notHidden("organization_hidden_feature", "organization_id", `COALESCE(a.organization_id,
				(SELECT od.organization_id FROM thunderdome.organization_department od WHERE od.id = a.department_id))`),
	},
}

// access is what a user is to an audience
type access struct {
	name          string
	member, admin bool
	// viewer is a member with the read only role, who no admin role above makes more than that
	viewer bool
}

// viewerOnly is true when the membership m is read only
const viewerOnly = `m.role = '` + thunderdome.EntityViewerUserType + `'`

// access looks up what the user is to the audience. One that isn't there, has shoutouts turned off, or that the
// user neither belongs to nor runs is ErrShoutoutAudienceNotFound.
func (s *Service) access(ctx context.Context, userID string, audienceType string, audienceID string) (access, error) {
	result := access{}
	rules, ok := audiences[audienceType]
	if !ok || uuid.Validate(audienceID) != nil {
		return result, thunderdome.ErrShoutoutAudienceNotFound
	}

	query := strings.ReplaceAll(`SELECT COALESCE(a.name, ''),
		EXISTS (SELECT 1 FROM thunderdome.`+rules.members+` m WHERE m.`+rules.column+` = a.id AND m.user_id = {user}),
		`+rules.admin+`,
		EXISTS (SELECT 1 FROM thunderdome.`+rules.members+` m WHERE m.`+rules.column+` = a.id AND m.user_id = {user}
			AND `+viewerOnly+`)
		FROM thunderdome.`+rules.table+` a WHERE a.id = $1 AND `+rules.enabled, "{user}", "$2::uuid")
	err := s.DB.QueryRowContext(ctx, query, audienceID, userID).Scan(&result.name, &result.member, &result.admin, &result.viewer)
	result.viewer = result.viewer && !result.admin
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !result.member && !result.admin) {
		return result, thunderdome.ErrShoutoutAudienceNotFound
	}
	if err != nil {
		return result, fmt.Errorf("shoutout audience query error: %w", err)
	}

	return result, nil
}

// memberAccess is access for what only those taking part in an audience may do: give praise in it
func (s *Service) memberAccess(ctx context.Context, userID string, audienceType string, audienceID string) (access, error) {
	result, err := s.access(ctx, userID, audienceType, audienceID)
	if err == nil && !result.member {
		err = thunderdome.ErrShoutoutAudienceNotFound
	} else if err == nil && result.viewer {
		err = thunderdome.ErrShoutoutNotAllowed
	}

	return result, err
}

// ShoutoutAudiences lists what the user belongs to and can share shoutouts with
func (s *Service) ShoutoutAudiences(ctx context.Context, userID string) ([]*thunderdome.ShoutoutAudience, error) {
	parts := make([]string, 0, len(audienceTypes))
	for rank, audienceType := range audienceTypes {
		rules := audiences[audienceType]
		parts = append(parts, fmt.Sprintf(`SELECT %d AS rank, '%s' AS type, a.id, COALESCE(a.name, '') AS name,
			NOT (COALESCE(%s, FALSE) AND NOT %s) AS can_post
			FROM thunderdome.%s a
			JOIN thunderdome.%s m ON m.%s = a.id AND m.user_id = $1
			WHERE %s`, rank, audienceType, viewerOnly, strings.ReplaceAll(rules.admin, "{user}", "$1::uuid"),
			rules.table, rules.members, rules.column, rules.enabled))
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT type, id, name, can_post FROM (`+strings.Join(parts, " UNION ALL ")+`) listed
		ORDER BY rank, lower(name), id`, userID)
	if err != nil {
		return nil, fmt.Errorf("shoutout audiences query error: %w", err)
	}
	defer rows.Close()

	result := make([]*thunderdome.ShoutoutAudience, 0)
	for rows.Next() {
		audience := &thunderdome.ShoutoutAudience{}
		if err := rows.Scan(&audience.Type, &audience.ID, &audience.Name, &audience.CanPost); err != nil {
			return nil, fmt.Errorf("shoutout audiences scan error: %w", err)
		}
		result = append(result, audience)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("shoutout audiences rows error: %w", err)
	}

	return result, nil
}

const userColumns = `u.id, COALESCE(u.name, ''), COALESCE(u.avatar, ''), COALESCE(u.email, ''), COALESCE(u.picture, '')`

// userFields are where userColumns are scanned to, the email is only ever given out hashed
func userFields(user *thunderdome.ShoutoutUser) []any {
	return []any{&user.ID, &user.Name, &user.Avatar, &user.GravatarHash, &user.PictureURL}
}

// ShoutoutPeople lists who the user can praise in an audience, everyone else in it
func (s *Service) ShoutoutPeople(ctx context.Context, userID string, audienceType string, audienceID string,
) ([]*thunderdome.ShoutoutUser, error) {
	if _, err := s.memberAccess(ctx, userID, audienceType, audienceID); err != nil {
		return nil, err
	}
	rules := audiences[audienceType]

	rows, err := s.DB.QueryContext(ctx, `SELECT `+userColumns+`
		FROM thunderdome.`+rules.members+` m
		JOIN thunderdome.users u ON u.id = m.user_id
		WHERE m.`+rules.column+` = $1 AND m.user_id <> $2
		ORDER BY lower(u.name), u.id`, audienceID, userID)
	if err != nil {
		return nil, fmt.Errorf("shoutout people query error: %w", err)
	}
	defer rows.Close()

	people := make([]*thunderdome.ShoutoutUser, 0)
	for rows.Next() {
		person := &thunderdome.ShoutoutUser{}
		if err := rows.Scan(userFields(person)...); err != nil {
			return nil, fmt.Errorf("shoutout people scan error: %w", err)
		}
		person.GravatarHash = db.CreateGravatarHash(person.GravatarHash)
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("shoutout people rows error: %w", err)
	}

	return people, nil
}

// ShoutoutCreate praises others in an audience the user belongs to, returning the shoutout's ID
func (s *Service) ShoutoutCreate(ctx context.Context, userID string, audienceType string, audienceID string,
	recipientIDs []string, message string,
) (string, error) {
	message = strings.TrimSpace(message)
	recipients := slices.Clone(recipientIDs)
	for i := range recipients {
		recipients[i] = strings.ToLower(recipients[i])
	}
	slices.Sort(recipients)
	recipients = slices.Compact(recipients)
	if message == "" || utf8.RuneCountInString(message) > thunderdome.ShoutoutMessageMaxLength ||
		len(recipients) == 0 || len(recipients) > thunderdome.ShoutoutMaxRecipients {
		return "", thunderdome.ErrShoutoutInvalid
	}

	if _, err := s.memberAccess(ctx, userID, audienceType, audienceID); err != nil {
		return "", err
	}
	rules := audiences[audienceType]

	for _, id := range recipients {
		if uuid.Validate(id) != nil || id == strings.ToLower(userID) {
			return "", thunderdome.ErrShoutoutRecipientInvalid
		}
	}
	var members int
	if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM thunderdome.`+rules.members+`
		WHERE `+rules.column+` = $1 AND user_id = ANY($2::text[]::uuid[])`, audienceID, recipients).Scan(&members); err != nil {
		return "", fmt.Errorf("shoutout recipients query error: %w", err)
	}
	if members != len(recipients) {
		return "", thunderdome.ErrShoutoutRecipientInvalid
	}

	var id string
	if err := s.DB.QueryRowContext(ctx, `WITH created AS (
			INSERT INTO thunderdome.shoutout (`+rules.column+`, author_id, message) VALUES ($1, $2, $3) RETURNING id
		), praised AS (
			INSERT INTO thunderdome.shoutout_recipient (shoutout_id, user_id)
			SELECT created.id, unnest($4::text[]::uuid[]) FROM created
		)
		SELECT id FROM created`, audienceID, userID, message, recipients).Scan(&id); err != nil {
		return "", fmt.Errorf("shoutout create query error: %w", err)
	}

	return id, nil
}

// feedEntries names the entries of the feed for the user $1: shoutouts of the organizations $2, departments $3 and
// teams $4, and the kudos of the teams $5. A shoutout everyone praised has hidden is left to them, its author and,
// when $6 says the user is moderating its audience, those who run it.
const feedEntries = `WITH entry AS (
		SELECT s.id, '` + thunderdome.ShoutoutKindShoutout + `' AS kind,
			CASE WHEN s.team_id IS NOT NULL THEN '` + thunderdome.ShoutoutTeam + `'
				WHEN s.department_id IS NOT NULL THEN '` + thunderdome.ShoutoutDepartment + `'
				ELSE '` + thunderdome.ShoutoutOrganization + `' END AS audience_type,
			COALESCE(s.team_id, s.department_id, s.organization_id) AS audience_id,
			s.author_id, s.message, s.created_date
		FROM thunderdome.shoutout s
		WHERE (s.organization_id = ANY($2::text[]::uuid[]) OR s.department_id = ANY($3::text[]::uuid[])
				OR s.team_id = ANY($4::text[]::uuid[]))
			AND EXISTS (SELECT 1 FROM thunderdome.shoutout_recipient r WHERE r.shoutout_id = s.id
				AND (r.hidden_date IS NULL OR r.user_id = $1 OR s.author_id = $1 OR $6::boolean))
		UNION ALL
		SELECT k.id, '` + thunderdome.ShoutoutKindKudo + `', '` + thunderdome.ShoutoutTeam + `', k.team_id,
			k.user_id, COALESCE(k.comment, ''), k.created_date
		FROM thunderdome.team_kudos k
		WHERE k.team_id = ANY($5::text[]::uuid[])
	)`

// ShoutoutFeed lists the newest entries first, with how many there are. Without an audience it is everything of the
// user's own audiences. Naming one also lets those who run it look in, though never at its team's kudos.
func (s *Service) ShoutoutFeed(ctx context.Context, userID string, audienceType string, audienceID string,
	limit int, offset int,
) ([]*thunderdome.Shoutout, int, error) {
	names := make(map[string]string)
	seen := make(map[string]access)
	ids := map[string][]string{}
	kudoTeams := []string{}
	moderating := false

	if audienceType == "" && audienceID == "" {
		mine, err := s.ShoutoutAudiences(ctx, userID)
		if err != nil {
			return nil, 0, err
		}
		for _, audience := range mine {
			names[audience.ID] = audience.Name
			ids[audience.Type] = append(ids[audience.Type], audience.ID)
		}
		kudoTeams = ids[thunderdome.ShoutoutTeam]
	} else {
		found, err := s.access(ctx, userID, audienceType, audienceID)
		if err != nil {
			return nil, 0, err
		}
		audienceID = strings.ToLower(audienceID)
		names[audienceID] = found.name
		seen[audienceID] = found
		moderating = found.admin
		ids[audienceType] = []string{audienceID}
		if audienceType == thunderdome.ShoutoutTeam && found.member {
			kudoTeams = []string{audienceID}
		}
	}

	args := []any{userID, ids[thunderdome.ShoutoutOrganization], ids[thunderdome.ShoutoutDepartment],
		ids[thunderdome.ShoutoutTeam], kudoTeams, moderating}
	var count int
	if err := s.DB.QueryRowContext(ctx, feedEntries+` SELECT count(*) FROM entry`, args...).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("shoutout feed count query error: %w", err)
	}

	entries, err := s.entries(ctx, names, append(args, limit, offset))
	if err != nil {
		return nil, 0, err
	}
	if err := s.addRecipients(ctx, userID, entries); err != nil {
		return nil, 0, err
	}
	if err := s.addReactions(ctx, entries); err != nil {
		return nil, 0, err
	}

	for _, entry := range entries {
		if entry.Kind != thunderdome.ShoutoutKindShoutout {
			continue
		}
		found, ok := seen[entry.Audience.ID]
		if !ok {
			if found, err = s.access(ctx, userID, entry.Audience.Type, entry.Audience.ID); err != nil {
				return nil, 0, err
			}
			seen[entry.Audience.ID] = found
		}
		entry.CanReact = !found.viewer
		isAuthor := entry.Author != nil && strings.EqualFold(entry.Author.ID, userID)
		entry.CanDelete = !found.viewer && (isAuthor || found.admin)
	}

	return entries, count, nil
}

// entries reads a page of the feed, naming each entry's audience
func (s *Service) entries(ctx context.Context, names map[string]string, args []any) ([]*thunderdome.Shoutout, error) {
	rows, err := s.DB.QueryContext(ctx, feedEntries+`
		SELECT e.id, e.kind, e.audience_type, e.audience_id, e.message, e.created_date, e.author_id IS NOT NULL,
			COALESCE(u.id::text, ''), COALESCE(u.name, ''), COALESCE(u.avatar, ''), COALESCE(u.email, ''),
			COALESCE(u.picture, '')
		FROM entry e
		LEFT JOIN thunderdome.users u ON u.id = e.author_id
		ORDER BY e.created_date DESC, e.id
		LIMIT $7 OFFSET $8`, args...)
	if err != nil {
		return nil, fmt.Errorf("shoutout feed query error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.Shoutout, 0)
	for rows.Next() {
		entry := &thunderdome.Shoutout{
			Recipients: make([]*thunderdome.ShoutoutUser, 0),
			Reactions:  make([]*thunderdome.ShoutoutReaction, 0),
		}
		author := &thunderdome.ShoutoutUser{}
		var hasAuthor bool
		if err := rows.Scan(append([]any{&entry.ID, &entry.Kind, &entry.Audience.Type, &entry.Audience.ID,
			&entry.Message, &entry.CreatedDate, &hasAuthor}, userFields(author)...)...); err != nil {
			return nil, fmt.Errorf("shoutout feed scan error: %w", err)
		}
		if hasAuthor {
			author.GravatarHash = db.CreateGravatarHash(author.GravatarHash)
			entry.Author = author
		}
		entry.Audience.Name = names[entry.Audience.ID]
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("shoutout feed rows error: %w", err)
	}

	return entries, nil
}

func byID(entries []*thunderdome.Shoutout) (map[string]*thunderdome.Shoutout, []string) {
	result := make(map[string]*thunderdome.Shoutout, len(entries))
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		result[entry.ID] = entry
		ids = append(ids, entry.ID)
	}

	return result, ids
}

// addRecipients adds who each entry praises, leaving out those who have hidden their part from the viewer
func (s *Service) addRecipients(ctx context.Context, userID string, entries []*thunderdome.Shoutout) error {
	found, ids := byID(entries)

	rows, err := s.DB.QueryContext(ctx, `SELECT praised.entry_id, praised.hidden, `+userColumns+`
		FROM (
			SELECT shoutout_id AS entry_id, user_id, hidden_date IS NOT NULL AS hidden
			FROM thunderdome.shoutout_recipient
			WHERE shoutout_id = ANY($1::text[]::uuid[]) AND (hidden_date IS NULL OR user_id = $2)
			UNION ALL
			SELECT id, target_user_id, FALSE FROM thunderdome.team_kudos WHERE id = ANY($1::text[]::uuid[])
		) praised
		JOIN thunderdome.users u ON u.id = praised.user_id
		ORDER BY lower(u.name), u.id`, ids, userID)
	if err != nil {
		return fmt.Errorf("shoutout recipients query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var entryID string
		var hidden bool
		person := &thunderdome.ShoutoutUser{}
		if err := rows.Scan(append([]any{&entryID, &hidden}, userFields(person)...)...); err != nil {
			return fmt.Errorf("shoutout recipients scan error: %w", err)
		}
		person.GravatarHash = db.CreateGravatarHash(person.GravatarHash)
		entry := found[entryID]
		entry.Recipients = append(entry.Recipients, person)
		if entry.Kind == thunderdome.ShoutoutKindShoutout && strings.EqualFold(person.ID, userID) {
			entry.IsRecipient = true
			entry.Hidden = hidden
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("shoutout recipients rows error: %w", err)
	}

	return nil
}

func (s *Service) addReactions(ctx context.Context, entries []*thunderdome.Shoutout) error {
	found, ids := byID(entries)

	rows, err := s.DB.QueryContext(ctx, `SELECT shoutout_id, id, user_id, reaction FROM thunderdome.shoutout_reaction
		WHERE shoutout_id = ANY($1::text[]::uuid[]) ORDER BY created_date, id`, ids)
	if err != nil {
		return fmt.Errorf("shoutout reactions query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var entryID string
		reaction := &thunderdome.ShoutoutReaction{}
		if err := rows.Scan(&entryID, &reaction.ID, &reaction.UserID, &reaction.Reaction); err != nil {
			return fmt.Errorf("shoutout reactions scan error: %w", err)
		}
		found[entryID].Reactions = append(found[entryID].Reactions, reaction)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("shoutout reactions rows error: %w", err)
	}

	return nil
}

// shoutoutRow is what decides who may do what to one shoutout
type shoutoutRow struct {
	audienceType, audienceID                             string
	isAuthor, isRecipient, shownRecipient, hasRecipients bool
}

func (s *Service) row(ctx context.Context, userID string, shoutoutID string) (shoutoutRow, error) {
	row := shoutoutRow{}
	if uuid.Validate(shoutoutID) != nil {
		return row, thunderdome.ErrShoutoutNotFound
	}
	var teamID, departmentID, organizationID sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT s.team_id, s.department_id, s.organization_id,
			COALESCE(s.author_id = $2, FALSE),
			COALESCE(bool_or(r.user_id = $2), FALSE),
			COALESCE(bool_or(r.hidden_date IS NULL), FALSE),
			count(r.user_id) > 0
		FROM thunderdome.shoutout s
		LEFT JOIN thunderdome.shoutout_recipient r ON r.shoutout_id = s.id
		WHERE s.id = $1
		GROUP BY s.id`, shoutoutID, userID,
	).Scan(&teamID, &departmentID, &organizationID, &row.isAuthor, &row.isRecipient, &row.shownRecipient, &row.hasRecipients)
	if errors.Is(err, sql.ErrNoRows) {
		return row, thunderdome.ErrShoutoutNotFound
	}
	if err != nil {
		return row, fmt.Errorf("shoutout query error: %w", err)
	}

	switch {
	case teamID.Valid:
		row.audienceType, row.audienceID = thunderdome.ShoutoutTeam, teamID.String
	case departmentID.Valid:
		row.audienceType, row.audienceID = thunderdome.ShoutoutDepartment, departmentID.String
	default:
		row.audienceType, row.audienceID = thunderdome.ShoutoutOrganization, organizationID.String
	}

	return row, nil
}

// visible gets a shoutout the user can see in their feed or that of an audience they run
func (s *Service) visible(ctx context.Context, userID string, shoutoutID string) (shoutoutRow, access, error) {
	row, err := s.row(ctx, userID, shoutoutID)
	if err != nil {
		return row, access{}, err
	}
	// praise whose every recipient is gone, or has hidden it, is left to those who had a part in it
	found, err := s.access(ctx, userID, row.audienceType, row.audienceID)
	shown := row.hasRecipients && (row.shownRecipient || row.isRecipient || row.isAuthor || found.admin)
	if errors.Is(err, thunderdome.ErrShoutoutAudienceNotFound) || (err == nil && !shown) {
		return row, found, thunderdome.ErrShoutoutNotFound
	}

	return row, found, err
}

// ShoutoutDelete removes a shoutout, which its author and those who run its audience may
func (s *Service) ShoutoutDelete(ctx context.Context, userID string, shoutoutID string) error {
	row, err := s.row(ctx, userID, shoutoutID)
	if err != nil {
		return err
	}
	found, err := s.access(ctx, userID, row.audienceType, row.audienceID)
	switch {
	// authors keep the right even once they have left who they shared it with
	case errors.Is(err, thunderdome.ErrShoutoutAudienceNotFound) && row.isAuthor:
	case errors.Is(err, thunderdome.ErrShoutoutAudienceNotFound):
		return thunderdome.ErrShoutoutNotFound
	case err != nil:
		return err
	case found.viewer:
		return thunderdome.ErrShoutoutNotAllowed
	case !row.isAuthor:
		if _, _, err := s.visible(ctx, userID, shoutoutID); err != nil {
			return err
		}
		if !found.admin {
			return thunderdome.ErrShoutoutNotAllowed
		}
	}

	if _, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.shoutout WHERE id = $1`, shoutoutID); err != nil {
		return fmt.Errorf("shoutout delete query error: %w", err)
	}

	return nil
}

// ShoutoutSetHidden hides or shows again the user's part in a shoutout that praises them, which they keep the
// right to even once they have left who it was shared with
func (s *Service) ShoutoutSetHidden(ctx context.Context, userID string, shoutoutID string, hidden bool) error {
	row, err := s.row(ctx, userID, shoutoutID)
	if err != nil {
		return err
	}
	if !row.isRecipient {
		// only say it is there to one who can see it
		if _, _, err := s.visible(ctx, userID, shoutoutID); err != nil {
			return err
		}

		return thunderdome.ErrShoutoutNotAllowed
	}

	if _, err := s.DB.ExecContext(ctx, `UPDATE thunderdome.shoutout_recipient
		SET hidden_date = CASE WHEN $3 THEN COALESCE(hidden_date, CURRENT_TIMESTAMP) END
		WHERE shoutout_id = $1 AND user_id = $2`, shoutoutID, userID, hidden); err != nil {
		return fmt.Errorf("shoutout hide query error: %w", err)
	}

	return nil
}

// participant checks the user can see the shoutout and isn't only watching who it is shared with
func (s *Service) participant(ctx context.Context, userID string, shoutoutID string) error {
	_, found, err := s.visible(ctx, userID, shoutoutID)
	if err == nil && found.viewer {
		return thunderdome.ErrShoutoutNotAllowed
	}

	return err
}

// ShoutoutReact adds the user's reaction to a shoutout, ignoring one they already made
func (s *Service) ShoutoutReact(ctx context.Context, userID string, shoutoutID string, reaction string) error {
	reaction = strings.TrimSpace(reaction)
	if reaction == "" || utf8.RuneCountInString(reaction) > thunderdome.CommentReactionMaxLength {
		return thunderdome.ErrShoutoutInvalid
	}
	if err := s.participant(ctx, userID, shoutoutID); err != nil {
		return err
	}

	if _, err := s.DB.ExecContext(ctx, `INSERT INTO thunderdome.shoutout_reaction (shoutout_id, user_id, reaction)
		VALUES ($1, $2, $3) ON CONFLICT (shoutout_id, user_id, reaction) DO NOTHING`,
		shoutoutID, userID, reaction); err != nil {
		return fmt.Errorf("shoutout react query error: %w", err)
	}

	return nil
}

// ShoutoutUnreact removes the user's own reaction
func (s *Service) ShoutoutUnreact(ctx context.Context, userID string, shoutoutID string, reactionID string) error {
	if uuid.Validate(reactionID) != nil {
		return thunderdome.ErrShoutoutNotFound
	}
	if err := s.participant(ctx, userID, shoutoutID); err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.shoutout_reaction
		WHERE id = $1 AND shoutout_id = $2 AND user_id = $3`, reactionID, shoutoutID, userID)
	if err != nil {
		return fmt.Errorf("shoutout unreact query error: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("shoutout unreact rows error: %w", err)
	}
	if removed == 0 {
		return thunderdome.ErrShoutoutNotFound
	}

	return nil
}
