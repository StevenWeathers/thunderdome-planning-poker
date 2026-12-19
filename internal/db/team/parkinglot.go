package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// parkingLotSeverityRank is SQL ranking the severities, so that the most severe sort highest
const parkingLotSeverityRank = `CASE p.severity WHEN 'critical' THEN 4 WHEN 'high' THEN 3 WHEN 'medium' THEN 2 ELSE 1 END`

// parkingLotUser is SQL of the columns of a person an item names, which are empty when no one is named
func parkingLotUser(alias string) string {
	return fmt.Sprintf(`COALESCE(%[1]s.id::text, ''), COALESCE(%[1]s.name, ''), COALESCE(%[1]s.email, ''),
		COALESCE(%[1]s.avatar, ''), COALESCE(%[1]s.picture, '')`, alias)
}

const parkingLotSelect = `SELECT p.id, p.team_id, p.title, p.description,
	` + "{reporter}" + `, ` + "{owner}" + `,
	p.severity, p.status, p.resolution, ` + "{resolver}" + `, p.resolved_date,
	p.checkin_id, to_char(c.checkin_date, 'YYYY-MM-DD'), p.work_item_id,
	(COALESCE(p.resolved_date, NOW())::date - p.created_date::date), p.created_date, p.updated_date
	FROM thunderdome.team_parking_lot_item p
	LEFT JOIN thunderdome.users rep ON rep.id = p.reporter_id
	LEFT JOIN thunderdome.users own ON own.id = p.owner_id
	LEFT JOIN thunderdome.users res ON res.id = p.resolved_by
	LEFT JOIN thunderdome.team_checkin c ON c.id = p.checkin_id AND c.team_id = p.team_id`

func parkingLotQuery() string {
	// each person is followed by whether they are disabled here
	person := func(alias string) string {
		return parkingLotUser(alias) + ", " + db.DisabledInTeam("p.team_id", alias+".id")
	}

	return strings.NewReplacer("{reporter}", person("rep"), "{owner}", person("own"),
		"{resolver}", person("res")).Replace(parkingLotSelect)
}

type parkingLotScanner interface {
	Scan(dest ...any) error
}

func scanParkingLotItem(scanner parkingLotScanner) (*thunderdome.ParkingLotItem, error) {
	var item thunderdome.ParkingLotItem
	var reporter, owner, resolver thunderdome.TeamUser
	var resolvedDate, checkinID, checkinDate, workItemID sql.NullString

	if err := scanner.Scan(
		&item.ID, &item.TeamID, &item.Title, &item.Description,
		&reporter.ID, &reporter.Name, &reporter.GravatarHash, &reporter.Avatar, &reporter.PictureURL, &reporter.Disabled,
		&owner.ID, &owner.Name, &owner.GravatarHash, &owner.Avatar, &owner.PictureURL, &owner.Disabled,
		&item.Severity, &item.Status, &item.Resolution,
		&resolver.ID, &resolver.Name, &resolver.GravatarHash, &resolver.Avatar, &resolver.PictureURL, &resolver.Disabled,
		&resolvedDate, &checkinID, &checkinDate, &workItemID,
		&item.DaysParked, &item.CreatedDate, &item.UpdatedDate,
	); err != nil {
		return nil, err
	}

	item.Reporter = namedTeamUser(reporter)
	item.Owner = namedTeamUser(owner)
	item.ResolvedBy = namedTeamUser(resolver)
	item.ResolvedDate = nullableString(resolvedDate)
	item.CheckinID = nullableString(checkinID)
	item.CheckinDate = nullableString(checkinDate)
	item.WorkItemID = nullableString(workItemID)

	return &item, nil
}

// namedTeamUser is the person, or nil when no one was named
func namedTeamUser(user thunderdome.TeamUser) *thunderdome.TeamUser {
	if user.ID == "" {
		return nil
	}
	user.GravatarHash = db.CreateGravatarHash(user.GravatarHash)

	return &user
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	return &value.String
}

// ParkingLotList gets a team's parking lot items: the open ones, most severe then oldest first, or its history of
// resolved and dropped ones, latest first, a page of it with how many there are
func (d *CheckinService) ParkingLotList(
	ctx context.Context, teamID string, history bool, limit int, offset int,
) ([]*thunderdome.ParkingLotItem, int, error) {
	items := make([]*thunderdome.ParkingLotItem, 0)

	filter, order := "p.status = 'open'", parkingLotSeverityRank+" DESC, p.created_date ASC, p.id"
	if history {
		filter, order = "p.status <> 'open'", "p.resolved_date DESC NULLS LAST, p.created_date DESC, p.id"
	}

	var total int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM thunderdome.team_parking_lot_item p WHERE p.team_id = $1 AND `+filter,
		teamID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("parking lot count query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		parkingLotQuery()+` WHERE p.team_id = $1 AND `+filter+` ORDER BY `+order+` LIMIT $2 OFFSET $3`,
		teamID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("parking lot list query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		item, scanErr := scanParkingLotItem(rows)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("parking lot list scan error: %w", scanErr)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("parking lot list rows error: %w", err)
	}

	return items, total, nil
}

// ParkingLotGet gets a team's parking lot item
func (d *CheckinService) ParkingLotGet(ctx context.Context, teamID string, itemID string) (*thunderdome.ParkingLotItem, error) {
	item, err := scanParkingLotItem(d.DB.QueryRowContext(ctx,
		parkingLotQuery()+` WHERE p.team_id = $1 AND p.id = $2`, teamID, itemID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrParkingLotItemNotFound
		}

		return nil, fmt.Errorf("parking lot get query error: %w", err)
	}

	return item, nil
}

// ParkingLotSummary says how many items are open in a team's parking lot and how severe the worst is
func (d *CheckinService) ParkingLotSummary(ctx context.Context, teamID string) (*thunderdome.ParkingLotSummary, error) {
	summary := &thunderdome.ParkingLotSummary{}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT count(*), COALESCE((SELECT p.severity FROM thunderdome.team_parking_lot_item p
			WHERE p.team_id = $1 AND p.status = 'open' ORDER BY `+parkingLotSeverityRank+` DESC LIMIT 1), '')
		FROM thunderdome.team_parking_lot_item WHERE team_id = $1 AND status = 'open'`,
		teamID,
	).Scan(&summary.OpenCount, &summary.HighestSeverity); err != nil {
		return nil, fmt.Errorf("parking lot summary query error: %w", err)
	}

	return summary, nil
}

// validParkingLotInput trims and checks what is said of an item, and sanitizes its description
func (d *CheckinService) validParkingLotInput(in thunderdome.ParkingLotItemInput) (thunderdome.ParkingLotItemInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > thunderdome.ParkingLotTitleMax {
		return in, thunderdome.ErrParkingLotItemInvalid
	}
	if in.Severity == "" {
		in.Severity = thunderdome.ParkingLotSeverityMedium
	}
	if !thunderdome.ValidParkingLotSeverity(in.Severity) {
		return in, thunderdome.ErrParkingLotItemInvalid
	}
	in.Description = d.HTMLSanitizerPolicy.Sanitize(strings.TrimSpace(in.Description))

	return in, nil
}

// requireParkingLotLinks confirms the owner is on the team, the check-in is the team's and the work item is in a
// project the person can open
func (d *CheckinService) requireParkingLotLinks(
	ctx context.Context, teamID string, userID string, in thunderdome.ParkingLotItemInput,
) error {
	if in.OwnerID != "" {
		var isMember bool
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.active_team_user WHERE team_id = $1 AND user_id = $2)`,
			teamID, in.OwnerID,
		).Scan(&isMember); err != nil {
			return fmt.Errorf("parking lot owner query error: %w", err)
		}
		if !isMember {
			return thunderdome.ErrParkingLotItemInvalid
		}
	}
	if in.CheckinID != "" {
		var inTeam bool
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.team_checkin WHERE id = $1 AND team_id = $2)`,
			in.CheckinID, teamID,
		).Scan(&inTeam); err != nil {
			return fmt.Errorf("parking lot checkin query error: %w", err)
		}
		if !inTeam {
			return thunderdome.ErrParkingLotItemInvalid
		}
	}
	if workItemID := deref(in.WorkItemID); workItemID != "" {
		var open bool
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_item i
				JOIN thunderdome.project ON project.id = i.project_id
				WHERE i.id = $1 AND `+project.OpenTo("$2")+` AND `+project.Active+`)`,
			workItemID, userID,
		).Scan(&open); err != nil {
			return fmt.Errorf("parking lot work item query error: %w", err)
		}
		if !open {
			return thunderdome.ErrParkingLotItemInvalid
		}
	}

	return nil
}

// ParkingLotCreate parks an item for a member of the team, who is its reporter
func (d *CheckinService) ParkingLotCreate(
	ctx context.Context, teamID string, userID string, in thunderdome.ParkingLotItemInput,
) (*thunderdome.ParkingLotItem, error) {
	if err := d.requireTeamUser(ctx, teamID, userID, "parking lot create get team user error"); err != nil {
		return nil, err
	}
	in, err := d.validParkingLotInput(in)
	if err != nil {
		return nil, err
	}
	if err = d.requireParkingLotLinks(ctx, teamID, userID, in); err != nil {
		return nil, err
	}

	var itemID string
	if err = d.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.team_parking_lot_item
			(team_id, title, description, reporter_id, owner_id, severity, checkin_id, work_item_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6, NULLIF($7, '')::uuid, NULLIF($8, '')::uuid)
		RETURNING id`,
		teamID, in.Title, in.Description, userID, in.OwnerID, in.Severity, in.CheckinID, deref(in.WorkItemID),
	).Scan(&itemID); err != nil {
		return nil, fmt.Errorf("parking lot create query error: %w", err)
	}

	d.notifyParkingLotOwner(ctx, teamID, itemID, userID, in.OwnerID, in.Title)

	return d.ParkingLotGet(ctx, teamID, itemID)
}

// parkingLotCurrent is what an item had before it was changed
type parkingLotCurrent struct {
	ownerID    string
	workItemID string
}

// allowedParkingLotChange loads what the item has, when the person may change it: they are its reporter, its owner or
// a team admin
func (d *CheckinService) allowedParkingLotChange(
	ctx context.Context, teamID string, userID string, itemID string,
) (parkingLotCurrent, error) {
	var current parkingLotCurrent
	var allowed bool
	err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(p.owner_id::text, ''), COALESCE(p.work_item_id::text, ''), (`+
			db.AuthorOrTeamAdminCondition("p.reporter_id", "p.team_id", "$3")+` OR p.owner_id = $3)
		FROM thunderdome.team_parking_lot_item p WHERE p.id = $1 AND p.team_id = $2`,
		itemID, teamID, userID,
	).Scan(&current.ownerID, &current.workItemID, &allowed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return current, thunderdome.ErrParkingLotItemNotFound
		}

		return current, fmt.Errorf("parking lot load query error: %w", err)
	}
	if !allowed {
		return current, thunderdome.ErrParkingLotItemNotAllowed
	}

	return current, nil
}

// ParkingLotUpdate changes an item for its reporter, its owner or a team admin. The owner is told when it is
// assigned to them.
func (d *CheckinService) ParkingLotUpdate(
	ctx context.Context, teamID string, userID string, itemID string, in thunderdome.ParkingLotItemInput,
) (*thunderdome.ParkingLotItem, error) {
	current, err := d.allowedParkingLotChange(ctx, teamID, userID, itemID)
	if err != nil {
		return nil, err
	}
	in, err = d.validParkingLotInput(in)
	if err != nil {
		return nil, err
	}
	// the check-in can't change, and the work item is only checked when it does, as the person may not be able to
	// open the one it has
	check := in
	check.CheckinID = ""
	if in.WorkItemID == nil || strings.EqualFold(*in.WorkItemID, current.workItemID) {
		check.WorkItemID = nil
	}
	if err = d.requireParkingLotLinks(ctx, teamID, userID, check); err != nil {
		return nil, err
	}

	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.team_parking_lot_item
		SET title = $3, description = $4, owner_id = NULLIF($5, '')::uuid, severity = $6,
			work_item_id = CASE WHEN $8 THEN NULLIF($7, '')::uuid ELSE work_item_id END,
			updated_date = NOW()
		WHERE id = $1 AND team_id = $2`,
		itemID, teamID, in.Title, in.Description, in.OwnerID, in.Severity, deref(in.WorkItemID), in.WorkItemID != nil,
	)
	if err != nil {
		return nil, fmt.Errorf("parking lot update query error: %w", err)
	}
	if err = requireRow(result, thunderdome.ErrParkingLotItemNotFound.Error()); err != nil {
		return nil, thunderdome.ErrParkingLotItemNotFound
	}

	if !strings.EqualFold(in.OwnerID, current.ownerID) {
		d.notifyParkingLotOwner(ctx, teamID, itemID, userID, in.OwnerID, in.Title)
	}

	return d.ParkingLotGet(ctx, teamID, itemID)
}

// ParkingLotSetStatus resolves or drops an item, with a note, or opens it again, for its reporter, its owner or a
// team admin. Who did it and when are kept.
func (d *CheckinService) ParkingLotSetStatus(
	ctx context.Context, teamID string, userID string, itemID string, status string, resolution string,
) (*thunderdome.ParkingLotItem, error) {
	switch status {
	case thunderdome.ParkingLotStatusOpen, thunderdome.ParkingLotStatusResolved, thunderdome.ParkingLotStatusDropped:
	default:
		return nil, thunderdome.ErrParkingLotItemInvalid
	}
	resolution = strings.TrimSpace(resolution)
	if utf8.RuneCountInString(resolution) > thunderdome.ParkingLotResolutionMax {
		return nil, thunderdome.ErrParkingLotItemInvalid
	}
	if status == thunderdome.ParkingLotStatusOpen {
		resolution = ""
	}
	if _, err := d.allowedParkingLotChange(ctx, teamID, userID, itemID); err != nil {
		return nil, err
	}

	result, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.team_parking_lot_item
		SET status = $3, resolution = $4,
			resolved_by = CASE WHEN $3 = 'open' THEN NULL ELSE $5::uuid END,
			resolved_date = CASE WHEN $3 = 'open' THEN NULL ELSE NOW() END,
			updated_date = NOW()
		WHERE id = $1 AND team_id = $2`,
		itemID, teamID, status, resolution, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("parking lot status query error: %w", err)
	}
	if err = requireRow(result, thunderdome.ErrParkingLotItemNotFound.Error()); err != nil {
		return nil, thunderdome.ErrParkingLotItemNotFound
	}

	return d.ParkingLotGet(ctx, teamID, itemID)
}

// ParkingLotDelete deletes an item for a team admin
func (d *CheckinService) ParkingLotDelete(ctx context.Context, teamID string, userID string, itemID string) error {
	result, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team_parking_lot_item p
		WHERE p.id = $1 AND p.team_id = $2 AND `+db.TeamAdminCondition("p.team_id", "$3"),
		itemID, teamID, userID,
	)
	if err != nil {
		return fmt.Errorf("parking lot delete query error: %w", err)
	}
	writeErr := d.requireOwnedWrite(ctx, result,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.team_parking_lot_item WHERE id = $1 AND team_id = $2);`,
		itemID, teamID, thunderdome.ErrParkingLotItemNotFound.Error(), thunderdome.ErrParkingLotItemNotAllowed.Error())
	switch {
	case writeErr == nil:
		return nil
	case writeErr.Error() == thunderdome.ErrParkingLotItemNotFound.Error():
		return thunderdome.ErrParkingLotItemNotFound
	case writeErr.Error() == thunderdome.ErrParkingLotItemNotAllowed.Error():
		return thunderdome.ErrParkingLotItemNotAllowed
	}

	return writeErr
}

// notifyParkingLotOwner tells a person an item was assigned to them, unless they did it themselves. A failure is
// logged and not returned, as the item is already saved.
func (d *CheckinService) notifyParkingLotOwner(
	ctx context.Context, teamID string, itemID string, actorID string, ownerID string, title string,
) {
	if ownerID == "" || ownerID == actorID {
		return
	}

	var departmentID, organizationID string
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COALESCE(department_id::text, ''), COALESCE(organization_id::text, '')
		FROM thunderdome.team WHERE id = $1`, teamID,
	).Scan(&departmentID, &organizationID); err != nil {
		d.Logger.Ctx(ctx).Error("parking lot notice team query error", zap.Error(err), zap.String("team_id", teamID))
		return
	}

	if err := notification.Notify(ctx, d.DB, notification.Notice{
		Type: thunderdome.NotificationTypeCheckinParkingAssigned, ReferenceID: teamID, TargetID: itemID, ActorID: actorID,
		Data: map[string]string{
			"teamId": teamID, "departmentId": departmentID, "organizationId": organizationID, "title": title,
		},
	}, []string{ownerID}); err != nil {
		d.Logger.Ctx(ctx).Error("notify parking lot owner error", zap.Error(err), zap.String("team_id", teamID),
			zap.String("item_id", itemID))
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
