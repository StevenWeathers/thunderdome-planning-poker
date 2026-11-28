package thunderdome

import (
	"errors"
	"time"
)

// ErrMagicLinkInvalid is returned for a login link that is unknown, expired, used or no longer matches an account
var ErrMagicLinkInvalid = errors.New("INVALID_MAGIC_LINK")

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
