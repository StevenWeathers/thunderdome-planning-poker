package thunderdome

import (
	"errors"
	"time"
)

// ErrMagicLinkInvalid is returned for a login link that is unknown, expired, used or no longer matches an account
var ErrMagicLinkInvalid = errors.New("INVALID_MAGIC_LINK")

const (
	// MFAMaxAttempts is how many wrong passcodes, since the last correct one, lock a user out
	MFAMaxAttempts = 5
	// MFAPendingSessionMinutes is how long a user has to enter their passcode after the first login step
	MFAPendingSessionMinutes = 5
)

// MFALockoutMinutes returns how long each successive lockout lasts, the last one repeating until the user
// enters a correct passcode
func MFALockoutMinutes() []int32 {
	return []int32{15, 60, 4 * 60, 24 * 60}
}

// ErrMFAAttemptsExceeded is returned once a user has entered too many wrong passcodes
var ErrMFAAttemptsExceeded = errors.New("MFA_ATTEMPTS_EXCEEDED")

// MFALockoutError is the ErrMFAAttemptsExceeded of the attempt that started a lockout, so that the user is
// told once per lockout
type MFALockoutError struct {
	UserName string
	Email    string
	// Minutes is how long the lockout lasts
	Minutes int
}

func (e *MFALockoutError) Error() string { return ErrMFAAttemptsExceeded.Error() }

// Unwrap lets errors.Is match ErrMFAAttemptsExceeded
func (e *MFALockoutError) Unwrap() error { return ErrMFAAttemptsExceeded }

// MagicLinkRequest is the email to send in response to a login link request
type MagicLinkRequest struct {
	Email    string
	UserName string
	// Token is empty when no account uses the email
	Token string
}

type AuthProviderConfig struct {
	ProviderName           string   `mapstructure:"provider_name"`
	ProviderURL            string   `mapstructure:"provider_url"`
	ClientID               string   `mapstructure:"client_id"`
	ClientSecret           string   `mapstructure:"client_secret"`
	RequestedScopes        []string `mapstructure:"requestedScopes"`
	RequestedIDTokenClaims []string `mapstructure:"requestedIDTokenClaims"`
}

type Credential struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	Password    string    `json:"-"`
	Verified    bool      `json:"verified"`
	MFAEnabled  bool      `json:"mfa_enabled"`
	CreatedDate time.Time `json:"created_date"`
	UpdatedDate time.Time `json:"updated_date"`
}

type Identity struct {
	UserID      string    `json:"user_id"`
	Provider    string    `json:"provider"`
	Sub         string    `json:"-"`
	Email       string    `json:"email"`
	Verified    bool      `json:"verified"`
	CreatedDate time.Time `json:"created_date"`
	UpdatedDate time.Time `json:"updated_date"`
}

// ErrOauthEmailNotVerified is returned when a login would link to an existing account by an email address
// the identity provider hasn't verified, while verification is required
var ErrOauthEmailNotVerified = errors.New("OAUTH_EMAIL_NOT_VERIFIED")
