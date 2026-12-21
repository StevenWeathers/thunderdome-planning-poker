package scim

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

// Store is where the reconciler reads what the identity provider sent and the organization as it is, and makes changes
type Store interface {
	// Lock makes changes to one organization take turns, on every instance
	Lock(ctx context.Context, orgID string) (func(), error)
	// Config is the organization's provisioning, nil while it is off
	Config(ctx context.Context, orgID string) (*thunderdome.OrgSCIMConfig, error)
	Records(ctx context.Context, orgID string) ([]*thunderdome.OrgSCIMUser, error)
	Directory(ctx context.Context, orgID string, records []*thunderdome.OrgSCIMUser) (Directory, error)
	// Save keeps what was done with a record, leaving what the provider sent as it is
	Save(ctx context.Context, record *thunderdome.OrgSCIMUser) error
	Log(ctx context.Context, orgID string, actorID string, event string, userID string, email string, detail string) error

	CreateAccount(ctx context.Context, orgID string, record *thunderdome.OrgSCIMUser) (string, error)
	AddMember(ctx context.Context, orgID string, userID string) error
	// Link records the external ID of a member taken over who has none
	Link(ctx context.Context, orgID string, userID string, externalID string) error
	Invite(ctx context.Context, orgID string, email string) (string, error)
	RevokeInvite(ctx context.Context, orgID string, email string) error
	// SetDisabled disables or enables a member, and returns the users whose connections are to be closed
	SetDisabled(ctx context.Context, orgID string, userID string, disabled bool) ([]string, error)
	// Remove takes a member out of the organization, and returns the users whose connections are to be closed
	Remove(ctx context.Context, orgID string, userID string) ([]string, error)
	SetTitle(ctx context.Context, orgID string, userID string, title string) error
	// SetDepartment adds a member to a department, and takes them out of the one they are moved from, if any
	SetDepartment(ctx context.Context, orgID string, userID string, from string, to string) error
	// SetLead makes leadID the member's primary lead under the role, giving them the role first when they lack it
	SetLead(ctx context.Context, orgID string, userID string, leadID string, roleID string, giveRole bool) error
}

// Reconciler brings organizations in line with what their identity providers sent
type Reconciler struct {
	Store  Store
	Logger *otelzap.Logger
	// SendInvite emails an invitation the reconciler made, nil when the server doesn't send email
	SendInvite func(ctx context.Context, orgID string, inviteID string, email string)
	// Disconnect closes the connections of users whose access ended
	Disconnect func(userIDs []string)

	locks orgLocks
}

// PlannedAction is an action with the names of what its IDs are
type PlannedAction struct {
	Action
	FromName string `json:"fromName"`
	ToName   string `json:"toName"`
} //	@name	scim.PlannedAction

// Preview is what applying the first sync would do
type Preview struct {
	Actions []PlannedAction `json:"actions"`
	// UnmatchedDepartments are department names no department of the organization has
	UnmatchedDepartments []string `json:"unmatchedDepartments"`
	// OverLimit is whether it disables or removes so many members that a later sync like it would wait for approval
	OverLimit bool `json:"overLimit"`
} //	@name	scim.Preview

func activeMembers(d Directory) int {
	var n int
	for _, m := range d.Members {
		if !m.Disabled {
			n++
		}
	}

	return n
}

// Preview returns what applying would do, changing nothing
func (rc *Reconciler) Preview(ctx context.Context, orgID string) (*Preview, error) {
	records, err := rc.Store.Records(ctx, orgID)
	if err != nil {
		return nil, err
	}
	d, err := rc.Store.Directory(ctx, orgID, records)
	if err != nil {
		return nil, err
	}

	byRecord := make(map[string]*thunderdome.OrgSCIMUser, len(records))
	for _, r := range records {
		byRecord[r.ID] = r
	}

	preview := &Preview{Actions: make([]PlannedAction, 0), UnmatchedDepartments: make([]string, 0)}
	var deprovisions int
	for _, a := range Plan(records, d) {
		planned := PlannedAction{Action: a}
		switch a.Kind {
		case ActionDepartment:
			planned.FromName, planned.ToName = d.DepartmentNames[a.From], d.DepartmentNames[a.To]
		case ActionManager:
			planned.FromName, planned.ToName = d.memberName(a.From), d.memberName(a.To)
			// a manager yet to be made an account is named by their own record
			if a.To == "" {
				if r := byRecord[a.RecordID]; r != nil && byRecord[r.ManagerID] != nil {
					planned.ToName = byRecord[r.ManagerID].DisplayName
				}
			}
		case ActionTitle:
			planned.FromName, planned.ToName = a.From, a.To
		}
		if a.Reason == ReasonDepartmentUnmatched && !slices.ContainsFunc(preview.UnmatchedDepartments,
			func(name string) bool { return strings.EqualFold(name, a.To) }) {
			preview.UnmatchedDepartments = append(preview.UnmatchedDepartments, a.To)
		}
		if a.Deprovisions() {
			deprovisions++
		}
		preview.Actions = append(preview.Actions, planned)
	}
	slices.Sort(preview.UnmatchedDepartments)
	preview.OverLimit = Hold(deprovisions, 0, activeMembers(d))

	return preview, nil
}

func (d Directory) memberName(userID string) string {
	if m := d.Members[userID]; m != nil {
		return m.Name
	}

	return ""
}

// Reconcile applies what the provider sent for the records of ids, and those they manage, to an organization whose
// first sync was approved. All records are applied when no ids are given.
func (rc *Reconciler) Reconcile(ctx context.Context, orgID string, ids ...string) error {
	return rc.locked(ctx, orgID, func(cfg *thunderdome.OrgSCIMConfig, records []*thunderdome.OrgSCIMUser) error {
		if cfg.Applied == nil {
			return nil
		}
		selected := func(r *thunderdome.OrgSCIMUser) bool {
			return len(ids) == 0 || slices.Contains(ids, r.ID) || slices.Contains(ids, r.ManagerID)
		}

		return rc.apply(ctx, orgID, records, run{selected: selected})
	})
}

// Apply makes every change of the preview, which an admin approved. apply marks the first sync approved.
func (rc *Reconciler) Apply(ctx context.Context, orgID string, actorID string, apply func(context.Context) error) error {
	return rc.locked(ctx, orgID, func(cfg *thunderdome.OrgSCIMConfig, records []*thunderdome.OrgSCIMUser) error {
		// applying again would let through what now waits for approval
		if cfg.Applied != nil {
			return thunderdome.ErrSCIMAlreadyApplied
		}
		if err := apply(ctx); err != nil {
			return err
		}
		if err := rc.Store.Log(ctx, orgID, actorID, thunderdome.SCIMEventApplied, "", "", ""); err != nil {
			return err
		}

		return rc.apply(ctx, orgID, records, run{approved: true, actorID: actorID,
			selected: func(*thunderdome.OrgSCIMUser) bool { return true }})
	})
}

// Approve makes the changes held for an admin's approval, of the users they saw
func (rc *Reconciler) Approve(ctx context.Context, orgID string, actorID string, ids []string) error {
	return rc.locked(ctx, orgID, func(_ *thunderdome.OrgSCIMConfig, records []*thunderdome.OrgSCIMUser) error {
		if err := rc.Store.Log(ctx, orgID, actorID, thunderdome.SCIMEventApproved, "", "", ""); err != nil {
			return err
		}

		return rc.apply(ctx, orgID, records, run{approved: true, actorID: actorID,
			selected: func(r *thunderdome.OrgSCIMUser) bool { return slices.Contains(ids, r.ID) }})
	})
}

// RemoveDeleted removes the members whose deletion by the provider is now old enough
func (rc *Reconciler) RemoveDeleted(ctx context.Context, orgID string, now time.Time) error {
	return rc.locked(ctx, orgID, func(cfg *thunderdome.OrgSCIMConfig, records []*thunderdome.OrgSCIMUser) error {
		if cfg.Applied == nil {
			return nil
		}
		for _, r := range records {
			if r.Deleted == nil || r.Removed != nil || r.RemoveAfter == nil || r.RemoveAfter.After(now) || r.UserID == "" {
				continue
			}
			// read again for each, as an admin removed changes who the last one is
			d, err := rc.Store.Directory(ctx, orgID, records)
			if err != nil {
				return err
			}
			if m := d.Members[r.UserID]; m != nil {
				if r.UserID == d.BreakGlassUserID || (m.Role == thunderdome.AdminUserType && !m.Disabled && admins(d) <= 1) {
					continue
				}
				disconnect, err := rc.Store.Remove(ctx, orgID, r.UserID)
				if err != nil {
					rc.Logger.Ctx(ctx).Error("scim remove member error", zap.Error(err),
						zap.String("organization_id", orgID), zap.String("entity_user_id", r.UserID))
					continue
				}
				rc.disconnect(disconnect)
				if err := rc.Store.Log(ctx, orgID, "", thunderdome.SCIMEventUserRemoved, r.UserID, r.Email, ""); err != nil {
					return err
				}
			}
			r.Removed = &now
			if err := rc.Store.Save(ctx, r); err != nil {
				return err
			}
		}

		return nil
	})
}

func admins(d Directory) int {
	var n int
	for _, m := range d.Members {
		if m.Role == thunderdome.AdminUserType && !m.Disabled {
			n++
		}
	}

	return n
}

// locked runs fn with the organization's records while no other change is being applied to it, unless it is off
func (rc *Reconciler) locked(ctx context.Context, orgID string,
	fn func(*thunderdome.OrgSCIMConfig, []*thunderdome.OrgSCIMUser) error) error {
	defer rc.locks.lock(orgID)()
	unlock, err := rc.Store.Lock(ctx, orgID)
	if err != nil {
		return err
	}
	defer unlock()

	cfg, err := rc.Store.Config(ctx, orgID)
	if err != nil {
		return err
	}
	if cfg == nil {
		return thunderdome.ErrSCIMNotOn
	}
	records, err := rc.Store.Records(ctx, orgID)
	if err != nil {
		return err
	}

	return fn(cfg, records)
}

type run struct {
	selected func(*thunderdome.OrgSCIMUser) bool
	// approved changes were seen by an admin, so none are held
	approved bool
	actorID  string
}

func isMembership(kind string) bool {
	switch kind {
	case ActionCreate, ActionAdd, ActionLink, ActionInvite, ActionRevokeInvite, ActionEnable, ActionDisable, ActionDelete:
		return true
	}

	return false
}

// apply makes the changes to the selected records: first who is a member, then, with them in place, what is theirs
func (rc *Reconciler) apply(ctx context.Context, orgID string, records []*thunderdome.OrgSCIMUser, run run) error {
	now := time.Now()
	byRecord := make(map[string]*thunderdome.OrgSCIMUser, len(records))
	before := make(map[string]thunderdome.OrgSCIMUser, len(records))
	issues := map[string]string{}
	for _, r := range records {
		byRecord[r.ID] = r
		before[r.ID] = *r
		if !deprovisioned(r) {
			r.Held = false
		}
	}

	d, err := rc.Store.Directory(ctx, orgID, records)
	if err != nil {
		return err
	}
	plan := Plan(records, d)

	var batch, held, earlier int
	for _, r := range records {
		if r.Deprovisioned != nil && r.Deprovisioned.After(now.Add(-thunderdome.SCIMHoldWindow)) {
			earlier++
		}
		if r.Held {
			held++
		}
	}
	for _, a := range plan {
		if r := byRecord[a.RecordID]; a.Deprovisions() && run.selected(r) && !r.Held {
			batch++
		}
	}
	holding := !run.approved && Hold(batch+held, earlier, activeMembers(d))

	for _, a := range plan {
		r := byRecord[a.RecordID]
		if !isMembership(a.Kind) || !run.selected(r) {
			continue
		}
		if a.Deprovisions() && !run.approved && (holding || r.Held) {
			if !r.Held {
				r.Held = true
				if err := rc.Store.Log(ctx, orgID, "", thunderdome.SCIMEventHeld, a.UserID, a.Email, a.Kind); err != nil {
					return err
				}
			}
			continue
		}
		if err := rc.member(ctx, orgID, r, a, d, run, now); err != nil {
			issues[r.ID] = rc.issue(ctx, orgID, a, err)
		}
	}

	// what is theirs is planned again, against the members there are now
	d, err = rc.Store.Directory(ctx, orgID, records)
	if err != nil {
		return err
	}
	for _, a := range Plan(records, d) {
		r := byRecord[a.RecordID]
		if isMembership(a.Kind) || !run.selected(r) {
			continue
		}
		if a.Kind == ActionSkip {
			if issues[r.ID] == "" {
				issues[r.ID] = a.Reason
			}
			continue
		}
		if err := rc.attribute(ctx, orgID, r, a, run); err != nil {
			issues[r.ID] = rc.issue(ctx, orgID, a, err)
		}
	}

	for _, r := range records {
		if run.selected(r) || r.Held != before[r.ID].Held {
			r.Issue = issues[r.ID]
		}
		if *r == before[r.ID] {
			continue
		}
		if r.Issue != "" && r.Issue != before[r.ID].Issue {
			if err := rc.Store.Log(ctx, orgID, "", thunderdome.SCIMEventIssue, r.UserID, r.Email, r.Issue); err != nil {
				return err
			}
		}
		if err := rc.Store.Save(ctx, r); err != nil {
			return err
		}
	}

	return nil
}

// issue is the code of why a change couldn't be made
func (rc *Reconciler) issue(ctx context.Context, orgID string, a Action, err error) string {
	for _, known := range []error{
		thunderdome.ErrMemberDisabled, thunderdome.ErrMemberDisableLastAdmin, thunderdome.ErrOrganizationReportingLoop,
		thunderdome.ErrOrganizationNotInDepartment, thunderdome.ErrOrganizationMemberNotFound,
		thunderdome.ErrOrganizationRoleNotFound,
	} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	rc.Logger.Ctx(ctx).Error("scim change error", zap.Error(err), zap.String("organization_id", orgID),
		zap.String("scim_user_id", a.RecordID), zap.String("action", a.Kind))

	return "failed"
}

// member makes a change to who is a member
func (rc *Reconciler) member(ctx context.Context, orgID string, r *thunderdome.OrgSCIMUser, a Action, d Directory,
	run run, now time.Time) error {
	log := func(event string) error {
		return rc.Store.Log(ctx, orgID, run.actorID, event, r.UserID, r.Email, "")
	}

	switch a.Kind {
	case ActionCreate:
		userID, err := rc.Store.CreateAccount(ctx, orgID, r)
		if err != nil {
			return err
		}
		r.UserID, r.CreatedUserID = userID, userID
		return log(thunderdome.SCIMEventUserCreated)
	case ActionAdd:
		if err := rc.Store.AddMember(ctx, orgID, a.UserID); err != nil {
			return err
		}
		r.UserID = a.UserID
		return log(thunderdome.SCIMEventUserAdded)
	case ActionLink:
		if err := rc.Store.Link(ctx, orgID, a.UserID, r.ExternalID); err != nil {
			return err
		}
		r.UserID = a.UserID
		return log(thunderdome.SCIMEventUserLinked)
	case ActionInvite:
		inviteID, err := rc.Store.Invite(ctx, orgID, r.Email)
		if err != nil {
			return err
		}
		r.Invited = &now
		if rc.SendInvite != nil {
			rc.SendInvite(ctx, orgID, inviteID, r.Email)
		}
		return log(thunderdome.SCIMEventUserInvited)
	case ActionRevokeInvite:
		if err := rc.Store.RevokeInvite(ctx, orgID, r.Email); err != nil {
			return err
		}
		r.Invited = nil
		return log(thunderdome.SCIMEventInviteRevoked)
	case ActionEnable:
		if _, err := rc.Store.SetDisabled(ctx, orgID, a.UserID, false); err != nil {
			return err
		}
		r.Disabled = false
		return log(thunderdome.SCIMEventUserEnabled)
	}

	// disabling, for a deactivated or deleted user
	wasDisabled := d.Members[a.UserID] != nil && d.Members[a.UserID].Disabled
	disconnect, err := rc.Store.SetDisabled(ctx, orgID, a.UserID, true)
	if err != nil {
		return err
	}
	rc.disconnect(disconnect)
	if !wasDisabled {
		r.Disabled = true
		if err := log(thunderdome.SCIMEventUserDisabled); err != nil {
			return err
		}
	}
	r.Held = false
	if !run.approved {
		r.Deprovisioned = &now
	}
	if a.Kind != ActionDelete {
		return nil
	}
	removeAfter := r.Deleted.Add(thunderdome.SCIMDeleteGrace)
	r.RemoveAfter = &removeAfter

	return log(thunderdome.SCIMEventDeleteScheduled)
}

// attribute sets what is a member's: their title, department or primary lead
func (rc *Reconciler) attribute(ctx context.Context, orgID string, r *thunderdome.OrgSCIMUser, a Action, run run) error {
	var event string
	switch a.Kind {
	case ActionTitle:
		if err := rc.Store.SetTitle(ctx, orgID, a.UserID, a.To); err != nil {
			return err
		}
		event = thunderdome.SCIMEventTitle
	case ActionDepartment:
		if err := rc.Store.SetDepartment(ctx, orgID, a.UserID, a.From, a.To); err != nil {
			return err
		}
		r.SyncedDepartmentID = a.To
		event = thunderdome.SCIMEventDepartment
	case ActionManager:
		if a.To == "" {
			return nil
		}
		if err := rc.Store.SetLead(ctx, orgID, a.UserID, a.To, a.RoleID, a.GivesRole); err != nil {
			return err
		}
		event = thunderdome.SCIMEventManager
	default:
		return nil
	}

	return rc.Store.Log(ctx, orgID, run.actorID, event, a.UserID, r.Email, "")
}

func (rc *Reconciler) disconnect(userIDs []string) {
	if rc.Disconnect != nil && len(userIDs) > 0 {
		rc.Disconnect(userIDs)
	}
}
