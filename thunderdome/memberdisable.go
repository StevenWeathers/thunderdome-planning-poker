package thunderdome

import "errors"

// errors of disabling and enabling members, ErrMemberDisabled is also what adding or inviting a disabled person gives
var (
	ErrMemberNotFound         = errors.New("MEMBER_NOT_FOUND")
	ErrMemberDisableSelf      = errors.New("MEMBER_DISABLE_SELF")
	ErrMemberDisableLastAdmin = errors.New("MEMBER_DISABLE_LAST_ADMIN")
)
