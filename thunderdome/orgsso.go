package thunderdome

import (
	"errors"
	"net/netip"
	"strings"
	"time"
)

var (
	// ErrOrgSSOUnavailable is returned when organization SSO can't be used on this instance or organization
	ErrOrgSSOUnavailable = errors.New("ORG_SSO_UNAVAILABLE")
	// ErrOrgSSONotFound is returned when the organization has no SSO configuration
	ErrOrgSSONotFound = errors.New("ORG_SSO_NOT_FOUND")
	// ErrOrgSSOIssuerInvalid is returned for an issuer that isn't an HTTPS address, or whose discovery fails
	ErrOrgSSOIssuerInvalid = errors.New("ORG_SSO_ISSUER_INVALID")
	// ErrOrgSSOSecretRequired is returned when creating a configuration without a client secret
	ErrOrgSSOSecretRequired = errors.New("ORG_SSO_SECRET_REQUIRED")
	// ErrOrgSSODisableFirst is returned for a change that needs SSO turned off first
	ErrOrgSSODisableFirst = errors.New("ORG_SSO_DISABLE_FIRST")
	// ErrOrgSSONotTested is returned when turning SSO on before a test login passed with the current configuration
	ErrOrgSSONotTested = errors.New("ORG_SSO_NOT_TESTED")
	// ErrOrgSSONotEnabled is returned when requiring SSO while it is off
	ErrOrgSSONotEnabled = errors.New("ORG_SSO_NOT_ENABLED")
	// ErrOrgSSOBreakGlassInvalid is returned when the break-glass account isn't an organization admin with a password
	// and two-factor authentication
	ErrOrgSSOBreakGlassInvalid = errors.New("ORG_SSO_BREAK_GLASS_INVALID")

	// ErrOrgSSODomainInvalid is returned for a domain that isn't a valid host name
	ErrOrgSSODomainInvalid = errors.New("ORG_SSO_DOMAIN_INVALID")
	// ErrOrgSSODomainPublic is returned for a domain of a public mail service, which no organization may claim
	ErrOrgSSODomainPublic = errors.New("ORG_SSO_DOMAIN_PUBLIC")
	// ErrOrgSSODomainClaimed is returned when another organization has verified the domain
	ErrOrgSSODomainClaimed = errors.New("ORG_SSO_DOMAIN_CLAIMED")
	// ErrOrgSSODomainExists is returned when the organization already added the domain
	ErrOrgSSODomainExists = errors.New("ORG_SSO_DOMAIN_EXISTS")
	// ErrOrgSSODomainNotFound is returned when the organization has no such domain
	ErrOrgSSODomainNotFound = errors.New("ORG_SSO_DOMAIN_NOT_FOUND")
	// ErrOrgSSODomainLimit is returned when the organization has as many domains as it may
	ErrOrgSSODomainLimit = errors.New("ORG_SSO_DOMAIN_LIMIT")
	// ErrOrgSSODomainNotVerified is returned when the domain's DNS doesn't have the verification record
	ErrOrgSSODomainNotVerified = errors.New("ORG_SSO_DOMAIN_NOT_VERIFIED")

	// ErrSSORequired is returned when signing in another way to an account whose organization requires its SSO
	ErrSSORequired = errors.New("SSO_REQUIRED")
	// ErrOrgSSOAccountExists is returned when an SSO login asserts the email of an account it isn't linked to.
	// Accounts are never joined by email: the owner links it from their own signed in session.
	ErrOrgSSOAccountExists = errors.New("SSO_ACCOUNT_EXISTS")
	// ErrOrgSSOIdentityTaken is returned when linking an identity that another account already uses, or a second
	// identity of the same organization
	ErrOrgSSOIdentityTaken = errors.New("SSO_IDENTITY_TAKEN")
	// ErrOrgSSOLinkPassInvalid is returned for a link pass that is unknown, expired, used, or still awaiting its
	// two-factor passcode
	ErrOrgSSOLinkPassInvalid = errors.New("SSO_LINK_PASS_INVALID")
	// ErrOrgSSOEmailMismatch is returned when linking an identity whose email isn't the account's
	ErrOrgSSOEmailMismatch = errors.New("SSO_EMAIL_MISMATCH")
	// ErrOrgSSODomainNotAllowed is returned when an SSO login asserts an email outside the organization's verified
	// domains, which it may not provision or link
	ErrOrgSSODomainNotAllowed = errors.New("SSO_DOMAIN_NOT_ALLOWED")
	// ErrOrgSSOFlowInvalid is returned for an SSO sign in that is unknown, expired, used or doesn't match the browser
	ErrOrgSSOFlowInvalid = errors.New("SSO_FLOW_INVALID")
	// ErrOrgSSOEmailUnconfirmed is returned when an account would be made or linked for an email the identity provider
	// didn't verify, until its owner opens the link emailed to it
	ErrOrgSSOEmailUnconfirmed = errors.New("SSO_EMAIL_UNCONFIRMED")
	// ErrOrgSSOAccountEmailUnconfirmed is returned when linking an identity whose email isn't the account's, as after
	// a domain was renamed, until the account's owner opens the link emailed to the account's own address
	ErrOrgSSOAccountEmailUnconfirmed = errors.New("SSO_ACCOUNT_EMAIL_UNCONFIRMED")
	// ErrOrgSSOConfirmationInvalid is returned for an emailed SSO confirmation that is unknown, expired, used or was
	// opened in another browser
	ErrOrgSSOConfirmationInvalid = errors.New("SSO_CONFIRMATION_INVALID")
)

const (
	// OrgSSOFlowTTL is how long a sign in at the identity provider has to come back
	OrgSSOFlowTTL = 10 * time.Minute
	// OrgSSOConfirmationTTL is how long an emailed SSO confirmation link lasts
	OrgSSOConfirmationTTL = 30 * time.Minute
	// OrgSSOProviderCacheTTL is how long an identity provider's discovery is used before it is fetched again
	OrgSSOProviderCacheTTL = 10 * time.Minute
	// OrgSSODomainRecheckInterval is how often verified domains are checked to still have their DNS record
	OrgSSODomainRecheckInterval = 24 * time.Hour
	// OrgSSODomainReleaseAfter is how long a verified domain may fail its check before its claim is released, so a
	// domain that changed hands can be claimed by its new owner
	OrgSSODomainReleaseAfter = 30 * 24 * time.Hour

	// MaxOrgSSODomains is how many domains an organization may add
	MaxOrgSSODomains = 20
	// MaxOrgSSOIssuerURLLength is the longest issuer address accepted
	MaxOrgSSOIssuerURLLength = 2048
	// MaxOrgSSOClientIDLength is the longest client ID accepted
	MaxOrgSSOClientIDLength = 512
	// MaxOrgSSOClientSecretLength is the longest client secret accepted
	MaxOrgSSOClientSecretLength = 2048
	// MaxOrgSSOAuditPage is the most audit events returned at once
	MaxOrgSSOAuditPage = 100

	// OrgSSODNSRecordPrefix names the TXT record that proves control of a domain, under the domain itself
	OrgSSODNSRecordPrefix = "_thunderdome-challenge"
	// OrgSSODNSValuePrefix starts the value of the TXT record, followed by the domain's token
	OrgSSODNSValuePrefix = "thunderdome-domain-verification="
)

// Organization SSO sign in purposes, each with its own fixed place to return to
const (
	OrgSSOPurposeLogin = "login"
	OrgSSOPurposeLink  = "link"
	OrgSSOPurposeTest  = "test"
	// OrgSSOPurposeLinkLogin links an account that SSO is required for, from a link pass, then signs it in
	OrgSSOPurposeLinkLogin = "link_login"
)

// Organization SSO audit events
const (
	OrgSSOEventConfigCreated      = "config_created"
	OrgSSOEventConfigUpdated      = "config_updated"
	OrgSSOEventSecretRotated      = "secret_rotated"
	OrgSSOEventConfigDeleted      = "config_deleted"
	OrgSSOEventEnabled            = "enabled"
	OrgSSOEventDisabled           = "disabled"
	OrgSSOEventEnforced           = "enforced"
	OrgSSOEventUnenforced         = "unenforced"
	OrgSSOEventTestSucceeded      = "test_succeeded"
	OrgSSOEventTestFailed         = "test_failed"
	OrgSSOEventDomainAdded        = "domain_added"
	OrgSSOEventDomainVerified     = "domain_verified"
	OrgSSOEventDomainVerifyFailed = "domain_verify_failed"
	OrgSSOEventDomainFailing      = "domain_failing"
	OrgSSOEventDomainRecovered    = "domain_recovered"
	OrgSSOEventDomainReleased     = "domain_released"
	OrgSSOEventDomainRemoved      = "domain_removed"
	OrgSSOEventLogin              = "login"
	OrgSSOEventLoginRejected      = "login_rejected"
	OrgSSOEventUserProvisioned    = "user_provisioned"
	OrgSSOEventIdentityLinked     = "identity_linked"
	OrgSSOEventIdentityMoved      = "identity_moved"
	OrgSSOEventIssuerChanged      = "issuer_changed"
	OrgSSOEventLinkPassIssued     = "link_pass_issued"
	OrgSSOEventKeysRevoked        = "api_keys_revoked"
	OrgSSOEventConfirmationSent   = "confirmation_sent"
	OrgSSOEventSessionsRevoked    = "sessions_revoked"
	OrgSSOEventSubscriptionLapsed = "subscription_lapsed"
	// OrgSSOEventAdminAction records an instance admin stopping an organization's SSO or its requirement, with the
	// action in its detail, next to the usual disabled or unenforced event
	OrgSSOEventAdminAction = "admin_action"
)

// Organization SSO domain states
const (
	OrgSSODomainPending  = "pending"
	OrgSSODomainVerified = "verified"
	OrgSSODomainFailing  = "failing"
)

// OrgSSOIdentityProvider is the auth identity provider of an organization's SSO. Identities are scoped to the
// organization, so one organization's identity provider can never assert another's users.
func OrgSSOIdentityProvider(orgID string) string {
	return "org:" + orgID
}

// OrgSSOConfig is an organization's SSO configuration as its admins see it, the client secret is never returned
type OrgSSOConfig struct {
	OrganizationID  string     `json:"organizationId"`
	IssuerURL       string     `json:"issuerUrl"`
	ClientID        string     `json:"clientId"`
	ClientSecretSet bool       `json:"clientSecretSet"`
	Enabled         bool       `json:"enabled"`
	Enforced        bool       `json:"enforced"`
	BreakGlassID    *string    `json:"breakGlassUserId"`
	Tested          bool       `json:"tested"`
	TestedAt        *time.Time `json:"testedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	// Version changes with every change to the configuration, so cached providers and passed tests are of one
	Version int `json:"-"`
}

// OrgSSOProviderConfig is what signing in through an organization's identity provider needs, kept server side
type OrgSSOProviderConfig struct {
	OrganizationID string
	IssuerURL      string
	ClientID       string
	ClientSecret   string
	Enabled        bool
	Version        int
}

// OrgSSODomain is an email domain an organization claims for its SSO
type OrgSSODomain struct {
	ID     string `json:"id"`
	Domain string `json:"domain"`
	// RecordName and RecordValue are the DNS TXT record that proves control of the domain
	RecordName    string     `json:"recordName"`
	RecordValue   string     `json:"recordValue"`
	Status        string     `json:"status"`
	VerifiedAt    *time.Time `json:"verifiedAt"`
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	FailingSince  *time.Time `json:"failingSince"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// OrgSSODomainCheck is a verified domain due to be checked again
type OrgSSODomainCheck struct {
	ID             string
	OrganizationID string
	Domain         string
	Token          string
	FailingSince   *time.Time
}

// OrgSSOAuditEvent is something that happened to an organization's SSO
type OrgSSOAuditEvent struct {
	ID        string            `json:"id"`
	UserID    *string           `json:"userId"`
	UserName  string            `json:"userName"`
	Event     string            `json:"event"`
	Detail    map[string]string `json:"detail"`
	CreatedAt time.Time         `json:"createdAt"`
}

// OrgSSOFlow is a sign in started at an organization's identity provider, kept server side until it returns
type OrgSSOFlow struct {
	OrganizationID string
	Purpose        string
	// UserID is who started a link or test, empty for a login
	UserID        string
	ConfigVersion int
	Nonce         string
	CodeVerifier  string
}

// OrgSSOAssertion is who the identity provider said signed in, from a verified ID token
type OrgSSOAssertion struct {
	Issuer        string
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
}

// OrgSSOPending is an SSO sign in waiting for the owner of a mailbox to open the link emailed to it
type OrgSSOPending struct {
	OrganizationID string
	Purpose        string
	// UserID is who started linking, empty for a login
	UserID        string
	ConfigVersion int
	Assertion     OrgSSOAssertion
	// Mailbox is the address the link was emailed to: the asserted email, or the account's own when linking an
	// identity of another email
	Mailbox string
}

// OrgSSOLinkPass lets an account whose password was right, but that its organization's SSO is required for, start
// linking to that SSO and nothing else
type OrgSSOLinkPass struct {
	UserID         string
	OrganizationID string
	// MFAPending is whether the account's two-factor passcode is still needed before linking can start
	MFAPending bool
}

// SSORequiredError is ErrSSORequired for an account whose password was right, so it may be offered a link pass
type SSORequiredError struct {
	UserID      string
	Email       string
	MFARequired bool
}

func (e *SSORequiredError) Error() string { return ErrSSORequired.Error() }

// Is makes errors.Is(err, ErrSSORequired) hold
func (e *SSORequiredError) Is(target error) bool { return target == ErrSSORequired }

// OrgSSORoute is the SSO an email address signs in with
type OrgSSORoute struct {
	OrganizationID string `json:"organizationId"`
	// Required is whether the organization requires its SSO for the address
	Required bool `json:"required"`
}

// OrgSSOOverview is an organization with SSO set up as an instance admin sees it, without its secret
type OrgSSOOverview struct {
	OrganizationID   string `json:"organizationId"`
	OrganizationName string `json:"organizationName"`
	IssuerURL        string `json:"issuerUrl"`
	Enabled          bool   `json:"enabled"`
	Enforced         bool   `json:"enforced"`
	Tested           bool   `json:"tested"`
	// BreakGlassName is who can still sign in with a password while it is required, empty when no one is set
	BreakGlassName string `json:"breakGlassName"`
	// Subscribed is whether the organization may use SSO, which on the hosted service needs a subscription
	Subscribed bool `json:"subscribed"`
	// DomainsVerified are passing their checks, DomainsFailing lost their DNS record, DomainsPending aren't verified yet
	DomainsVerified int `json:"domainsVerified"`
	DomainsFailing  int `json:"domainsFailing"`
	DomainsPending  int `json:"domainsPending"`
	// LinkedAccounts have an identity of the SSO, UnlinkedAccounts are in its verified domains and don't
	LinkedAccounts   int       `json:"linkedAccounts"`
	UnlinkedAccounts int       `json:"unlinkedAccounts"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// OrgSSOLinkOption is an organization whose SSO a user may link their account to, or already has
type OrgSSOLinkOption struct {
	OrganizationID   string `json:"organizationId"`
	OrganizationName string `json:"organizationName"`
	Linked           bool   `json:"linked"`
}

// publicMailDomains are the domains of mail services anyone can sign up to, which no organization may claim
var publicMailDomains = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "outlook.com": true, "hotmail.com": true, "hotmail.co.uk": true,
	"live.com": true, "msn.com": true, "passport.com": true, "yahoo.com": true, "yahoo.co.uk": true, "ymail.com": true,
	"rocketmail.com": true, "aol.com": true, "aim.com": true, "icloud.com": true, "me.com": true, "mac.com": true,
	"proton.me": true, "protonmail.com": true, "protonmail.ch": true, "pm.me": true, "gmx.com": true, "gmx.net": true,
	"gmx.de": true, "web.de": true, "mail.com": true, "email.com": true, "zoho.com": true, "zohomail.com": true,
	"yandex.com": true, "yandex.ru": true, "mail.ru": true, "inbox.ru": true, "list.ru": true, "bk.ru": true,
	"fastmail.com": true, "fastmail.fm": true, "hey.com": true, "tutanota.com": true, "tuta.io": true,
	"tutamail.com": true, "qq.com": true, "163.com": true, "126.com": true, "yeah.net": true, "sina.com": true,
	"naver.com": true, "daum.net": true, "hanmail.net": true, "rediffmail.com": true, "libero.it": true,
	"orange.fr": true, "free.fr": true, "laposte.net": true, "t-online.de": true, "freenet.de": true,
	"seznam.cz": true, "wp.pl": true, "o2.pl": true, "interia.pl": true, "uol.com.br": true, "bol.com.br": true,
	"terra.com.br": true, "comcast.net": true, "verizon.net": true, "att.net": true, "sbcglobal.net": true,
	"cox.net": true, "charter.net": true, "earthlink.net": true, "btinternet.com": true, "sky.com": true,
	"virginmedia.com": true, "duck.com": true, "mailbox.org": true, "posteo.de": true, "posteo.net": true,
	"disroot.org": true, "riseup.net": true, "skiff.com": true, "startmail.com": true, "hushmail.com": true,
	"inbox.com": true, "lycos.com": true, "excite.com": true, "juno.com": true, "netzero.net": true,
	"mailinator.com": true, "guerrillamail.com": true, "10minutemail.com": true, "temp-mail.org": true,
}

// IsPublicMailDomain reports whether the domain is of a mail service anyone can sign up to
func IsPublicMailDomain(domain string) bool {
	return publicMailDomains[strings.ToLower(domain)]
}

// NormalizeOrgSSODomain returns the domain as it is stored and matched, lower case without a trailing dot, or an
// error for one that isn't a host name an organization may claim. Internationalized names must be given in their
// ASCII (punycode) form, so one domain has one spelling.
func NormalizeOrgSSODomain(domain string) (string, error) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	if d == "" || len(d) > 253 {
		return "", ErrOrgSSODomainInvalid
	}
	if _, err := netip.ParseAddr(d); err == nil {
		return "", ErrOrgSSODomainInvalid
	}

	labels := strings.Split(d, ".")
	if len(labels) < 2 {
		return "", ErrOrgSSODomainInvalid
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", ErrOrgSSODomainInvalid
		}
		for _, c := range label {
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
				return "", ErrOrgSSODomainInvalid
			}
		}
	}
	// a top level domain is never all digits, which also rules out what is left of IPv4 look alikes
	if strings.Trim(labels[len(labels)-1], "0123456789") == "" {
		return "", ErrOrgSSODomainInvalid
	}

	if IsPublicMailDomain(d) {
		return "", ErrOrgSSODomainPublic
	}

	return d, nil
}

// EmailDomain returns the lower case domain of an email address, empty when it has none
func EmailDomain(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 0 || at == len(email)-1 {
		return ""
	}

	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(email[at+1:])), ".")
}
