// Package scim brings an organization's members in line with what its identity provider sends over SCIM
package scim

import (
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Kinds of change a plan makes
const (
	ActionCreate       = "create"
	ActionAdd          = "add"
	ActionLink         = "link"
	ActionInvite       = "invite"
	ActionRevokeInvite = "revokeInvite"
	ActionEnable       = "enable"
	ActionDisable      = "disable"
	ActionDelete       = "delete"
	ActionTitle        = "title"
	ActionDepartment   = "department"
	ActionManager      = "manager"
	ActionSkip         = "skip"
)

// Reasons a change is left out
const (
	ReasonNoEmail             = "no_email"
	ReasonRemovedByAdmin      = "removed_by_admin"
	ReasonLastAdmin           = "last_admin"
	ReasonBreakGlass          = "break_glass"
	ReasonDepartmentUnmatched = "department_unmatched"
	ReasonStructureOff        = "structure_off"
	ReasonManagerUnavailable  = "manager_unavailable"
	ReasonNoReportingRole     = "no_reporting_role"
	ReasonMemberUnmatched     = "member_unmatched"
)

// newMember stands for the account a plan is yet to make
const newMember = "new:"

// Member is a member of the organization as the plan sees them
type Member struct {
	UserID        string
	Name          string
	Email         string
	ExternalID    string
	Role          string
	Title         string
	Disabled      bool
	DepartmentIDs []string
	// LeadID is who their primary reporting line goes to
	LeadID string
}

// Directory is what of the organization a plan is made against
type Directory struct {
	Members map[string]*Member
	// Accounts maps the email of an account to its ID, members or not
	Accounts map[string]string
	// Domains are the organization's verified email domains
	Domains map[string]bool
	// Departments maps a department's name, in lower case, to its ID, and DepartmentNames the other way
	Departments      map[string]string
	DepartmentNames  map[string]string
	BreakGlassUserID string
	StructureEnabled bool
	// ReportingRole is the role given to a manager who holds no reporting role
	ReportingRole string
	// LeadRoles maps a member to a reporting role they hold
	LeadRoles map[string]string
}

// Action is one change to make, or one left out and why. From and To are what a change replaces and sets: titles, or
// the IDs of departments and leads.
type Action struct {
	Kind     string `json:"kind"`
	RecordID string `json:"scimId"`
	UserID   string `json:"userId"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	From     string `json:"from"`
	To       string `json:"to"`
	// RoleID is the reporting role the new lead leads under, and GivesRole whether they have to be given it
	RoleID    string `json:"roleId"`
	GivesRole bool   `json:"givesRole"`
	Reason    string `json:"reason"`
} //	@name	scim.Action

// deprovisioned is whether the identity provider deactivated or deleted the user
func deprovisioned(r *thunderdome.OrgSCIMUser) bool {
	return !r.Active || r.Deleted != nil
}

// Deprovisions is whether the action takes a member's access away, which too many of at once waits for approval
func (a Action) Deprovisions() bool {
	return a.Kind == ActionDisable || a.Kind == ActionDelete
}

// Hold is whether a batch of members to disable or remove waits for approval, given how many already were in the
// window and how many active members there are now
func Hold(batch int, earlier int, activeMembers int) bool {
	total := batch + earlier

	return total >= thunderdome.SCIMHoldMinimum && total*100 > (activeMembers+earlier)*thunderdome.SCIMHoldPercent
}

// Plan returns what would bring the organization in line with the records
func Plan(records []*thunderdome.OrgSCIMUser, d Directory) []Action {
	p := planner{
		d: d, members: make(map[string]Member, len(d.Members)), claimed: map[string]bool{},
		byRecord: map[string]string{}, actions: make([]Action, 0),
	}
	for id, m := range d.Members {
		p.members[id] = *m
		if m.Role == thunderdome.AdminUserType && !m.Disabled {
			p.admins++
		}
	}
	for _, r := range records {
		if r.UserID != "" {
			p.claimed[r.UserID] = true
		}
	}

	// who is a member comes first, as a manager may be added by the same plan
	for _, r := range records {
		p.membership(r)
	}
	for _, r := range records {
		p.attributes(r)
	}

	return p.actions
}

type planner struct {
	d       Directory
	members map[string]Member
	claimed map[string]bool
	// byRecord is the member each record ends up as
	byRecord map[string]string
	admins   int
	actions  []Action
}

func (p *planner) add(r *thunderdome.OrgSCIMUser, a Action) {
	a.RecordID, a.Email = r.ID, r.Email
	a.Name = r.DisplayName
	if a.Name == "" {
		a.Name = r.UserName
	}
	p.actions = append(p.actions, a)
}

// invited is whether an invitation went to the address the provider now sends
func invited(r *thunderdome.OrgSCIMUser) bool {
	return r.Invited != nil && strings.EqualFold(r.InvitedEmail, r.Email)
}

// isMember is whether the account or the address is already a member's
func (p *planner) isMember(account string, email string) bool {
	if _, ok := p.members[account]; ok {
		return true
	}
	for _, m := range p.members {
		if strings.EqualFold(m.Email, email) {
			return true
		}
	}

	return false
}

// match returns the member who is to be taken over as the record's
func (p *planner) match(r *thunderdome.OrgSCIMUser) (string, bool) {
	email := strings.ToLower(r.Email)
	byEmail := email != "" && (p.d.Domains[thunderdome.EmailDomain(email)] || invited(r))
	var emailMatch string
	for id, m := range p.members {
		if p.claimed[id] {
			continue
		}
		if r.ExternalID != "" && strings.EqualFold(m.ExternalID, r.ExternalID) {
			return id, true
		}
		if byEmail && strings.EqualFold(m.Email, email) {
			emailMatch = id
		}
	}

	return emailMatch, emailMatch != ""
}

func (p *planner) membership(r *thunderdome.OrgSCIMUser) {
	if r.Removed != nil {
		return
	}

	id := r.UserID
	if id != "" {
		if _, ok := p.members[id]; !ok {
			if !deprovisioned(r) {
				p.add(r, Action{Kind: ActionSkip, UserID: id, Reason: ReasonRemovedByAdmin})
			}
			return
		}
	} else if matched, ok := p.match(r); ok {
		id = matched
		p.claimed[id] = true
		p.add(r, Action{Kind: ActionLink, UserID: id})
	} else {
		p.join(r)
		return
	}

	m := p.members[id]
	p.byRecord[r.ID] = id

	if !deprovisioned(r) {
		if m.Disabled && r.Disabled {
			p.add(r, Action{Kind: ActionEnable, UserID: id})
			m.Disabled = false
			p.members[id] = m
		}
		return
	}

	// nothing is left to do once disabled, and, when deleted, once its removal is scheduled
	if m.Disabled && (r.Deleted == nil || r.RemoveAfter != nil) {
		return
	}
	if id == p.d.BreakGlassUserID {
		p.add(r, Action{Kind: ActionSkip, UserID: id, Reason: ReasonBreakGlass})
		return
	}
	if m.Role == thunderdome.AdminUserType && !m.Disabled {
		if p.admins <= 1 {
			p.add(r, Action{Kind: ActionSkip, UserID: id, Reason: ReasonLastAdmin})
			return
		}
		p.admins--
	}

	kind := ActionDisable
	if r.Deleted != nil {
		kind = ActionDelete
	}
	p.add(r, Action{Kind: kind, UserID: id})
	m.Disabled = true
	p.members[id] = m
}

// join plans for a record that is no member's
func (p *planner) join(r *thunderdome.OrgSCIMUser) {
	email := strings.ToLower(r.Email)
	switch {
	case deprovisioned(r):
		if r.Invited != nil {
			p.add(r, Action{Kind: ActionRevokeInvite})
		}
		return
	case email == "":
		p.add(r, Action{Kind: ActionSkip, Reason: ReasonNoEmail})
		return
	}

	account := p.d.Accounts[email]
	verified := p.d.Domains[thunderdome.EmailDomain(email)]
	var action Action
	switch {
	// a member the record may not take over is left alone, as an invitation would give nothing to accept
	case p.isMember(account, email):
		p.add(r, Action{Kind: ActionSkip, Reason: ReasonMemberUnmatched})
		return
	// the account made for this record is the organization's to add back
	case account != "" && account == r.CreatedUserID:
		action = Action{Kind: ActionAdd, UserID: account}
	case account == "" && verified:
		action = Action{Kind: ActionCreate}
	default:
		// whose account it is stays unsaid, the admin only learns that an invitation goes out
		if !invited(r) {
			p.add(r, Action{Kind: ActionInvite})
		}
		return
	}
	p.add(r, action)

	id := action.UserID
	if id == "" {
		id = newMember + r.ID
	}
	p.members[id] = Member{UserID: id, Email: email, Role: thunderdome.EntityViewerUserType}
	p.byRecord[r.ID] = id
}

func (p *planner) attributes(r *thunderdome.OrgSCIMUser) {
	id, ok := p.byRecord[r.ID]
	if !ok || deprovisioned(r) {
		return
	}
	m := p.members[id]
	userID := id
	if strings.HasPrefix(id, newMember) {
		userID = ""
	}

	if r.Title != "" && r.Title != m.Title {
		p.add(r, Action{Kind: ActionTitle, UserID: userID, From: m.Title, To: r.Title})
	}

	if name := strings.TrimSpace(r.Department); name != "" {
		departmentID, found := p.d.Departments[strings.ToLower(name)]
		switch {
		case !found:
			p.add(r, Action{Kind: ActionSkip, UserID: userID, To: name, Reason: ReasonDepartmentUnmatched})
		case !slices.Contains(m.DepartmentIDs, departmentID) || r.SyncedDepartmentID != departmentID:
			a := Action{Kind: ActionDepartment, UserID: userID, To: departmentID}
			if r.SyncedDepartmentID != departmentID && slices.Contains(m.DepartmentIDs, r.SyncedDepartmentID) {
				a.From = r.SyncedDepartmentID
			}
			p.add(r, a)
		}
	}

	p.manager(r, id, userID, m)
}

func (p *planner) manager(r *thunderdome.OrgSCIMUser, id string, userID string, m Member) {
	if r.ManagerID == "" {
		return
	}
	skip := func(reason string) {
		p.add(r, Action{Kind: ActionSkip, UserID: userID, Reason: reason})
	}
	if !p.d.StructureEnabled {
		skip(ReasonStructureOff)
		return
	}
	leadID, ok := p.byRecord[r.ManagerID]
	if !ok || leadID == id || p.members[leadID].Disabled {
		skip(ReasonManagerUnavailable)
		return
	}
	if leadID == m.LeadID {
		return
	}

	a := Action{Kind: ActionManager, UserID: userID, From: m.LeadID, To: leadID, RoleID: p.d.LeadRoles[leadID]}
	if a.RoleID == "" {
		if p.d.ReportingRole == "" {
			skip(ReasonNoReportingRole)
			return
		}
		a.RoleID, a.GivesRole = p.d.ReportingRole, true
	}
	if strings.HasPrefix(leadID, newMember) {
		a.To = ""
	}
	p.add(r, a)
}
