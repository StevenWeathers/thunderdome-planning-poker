package thunderdome

import (
	"errors"
	"time"
)

// ErrMagicLinkInvalid is returned for a login link that is unknown, expired, used or no longer matches an account
var ErrMagicLinkInvalid = errors.New("INVALID_MAGIC_LINK")

// ErrEmailNotVerified is returned when signing in with a password or passkey while the instance requires a verified
// email address and the account's is not, and the account is not one that existed before that was required
var ErrEmailNotVerified = errors.New("EMAIL_NOT_VERIFIED")

// ErrUserNotFound is returned when an action names a user that doesn't exist, or one of a type it doesn't apply to
var ErrUserNotFound = errors.New("USER_NOT_FOUND")

var (
	// ErrPasswordIncorrect is returned when the current password given to change it is wrong
	ErrPasswordIncorrect = errors.New("INVALID_CURRENT_PASSWORD")
	// ErrPasswordNotSet is returned when changing a password the account doesn't have, which Forgot Password sets
	ErrPasswordNotSet = errors.New("PASSWORD_NOT_SET")
)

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

const (
	// MaxUserPasskeys is how many passkeys a user may register
	MaxUserPasskeys = 20
	// MaxPasskeyNameLength is the longest name a user may give a passkey
	MaxPasskeyNameLength = 64
	// PasskeyChallengeTTL is how long a passkey login or registration has to finish once started
	PasskeyChallengeTTL = 5 * time.Minute
)

var (
	// ErrPasskeyInvalid is returned when a passkey ceremony is unknown, expired, used or fails verification
	ErrPasskeyInvalid = errors.New("INVALID_PASSKEY")
	// ErrPasskeyLimit is returned when a user already has the most passkeys they can register
	ErrPasskeyLimit = errors.New("PASSKEY_LIMIT_REACHED")
	// ErrPasskeyExists is returned when the authenticator's passkey is already registered
	ErrPasskeyExists = errors.New("PASSKEY_ALREADY_REGISTERED")
	// ErrReauthFailed is returned when the password or authenticator code given for a sensitive change is wrong
	ErrReauthFailed = errors.New("REAUTH_FAILED")
	// ErrReauthNeedsPassword is returned when a sensitive change needs a password the account hasn't set
	ErrReauthNeedsPassword = errors.New("REAUTH_PASSWORD_NOT_SET")
	// ErrPasskeyNotFound is returned when the user has no such passkey
	ErrPasskeyNotFound = errors.New("PASSKEY_NOT_FOUND")
)

// Passkey is a WebAuthn credential a user logs in with in place of a password
type Passkey struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	CreatedDate  time.Time  `json:"createdDate"`
	LastUsedDate *time.Time `json:"lastUsedDate"`
	// CredentialID and Credential are the authenticator's id and the WebAuthn record of its public key, kept private
	CredentialID []byte `json:"-"`
	Credential   []byte `json:"-"`
}
