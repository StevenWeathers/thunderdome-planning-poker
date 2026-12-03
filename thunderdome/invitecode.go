package thunderdome

// Invite kinds an emailed invite code can open
const (
	InviteKindTeam         = "TEAM"
	InviteKindOrganization = "ORGANIZATION"
	InviteKindDepartment   = "DEPARTMENT"
	InviteKindProject      = "PROJECT"
)

// InviteCodeLength is the length of an emailed invite code: 32 random bytes in hex. An invite ID is a UUID, which
// can't be mistaken for one.
const InviteCodeLength = 64

// QueuedInvite is an invite queued to have its link sent again
type QueuedInvite struct {
	Kind     string
	InviteID string
}
