package config

import (
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	defaultHTTPDomain        = "thunderdome.dev"
	defaultHTTPCookieHashkey = "strongest-avenger"
	defaultConfigAESHashkey  = "therevengers"
	defaultDBUser            = "thor"
	defaultDBPass            = "odinson"
	defaultAuthMethod        = "normal"
)

// defaultHTTPTrustedProxies are loopback and private addresses, where a reverse proxy on the same host or network
// usually is. A client reaching the app directly from the internet can't come from one, so can't fake its address.
var defaultHTTPTrustedProxies = []string{
	"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1/128", "fc00::/7",
}

type ValidationIssue struct {
	Key     string
	Message string
}

func (i ValidationIssue) Error() string {
	return fmt.Sprintf("%s: %s", i.Key, i.Message)
}

// UsesDefaultAESHashKey reports whether stored secrets are encrypted with the public default key
func (c Config) UsesDefaultAESHashKey() bool {
	return c.Config.AesHashkey == defaultConfigAESHashkey
}

// UsesDefaultCookieHashKey reports whether cookies are signed with the public default key
func (c Config) UsesDefaultCookieHashKey() bool {
	return c.Http.CookieHashkey == defaultHTTPCookieHashkey
}

// Validate returns config issues that should be resolved before running in a non-development environment.
func (c Config) Validate() []ValidationIssue {
	issues := make([]ValidationIssue, 0)

	issues = appendIfInvalid(issues, "http.domain", c.Http.Domain == "", "must be configured")
	issues = appendIfInvalid(issues, "http.domain", c.Http.Domain == defaultHTTPDomain, "must not use the default value")
	issues = appendIfInvalid(issues, "http.cookie_hashkey", c.Http.CookieHashkey == "", "must be configured")
	issues = appendIfInvalid(issues, "http.cookie_hashkey", c.Http.CookieHashkey == defaultHTTPCookieHashkey, "must not use the default value")
	issues = appendIfInvalid(issues, "config.aes_hashkey", c.Config.AesHashkey == "", "must be configured")
	issues = appendIfInvalid(issues, "config.aes_hashkey", c.Config.AesHashkey == defaultConfigAESHashkey, "must not use the default value")
	issues = appendIfInvalid(issues, "db.user", c.Db.User == "", "must be configured")
	issues = appendIfInvalid(issues, "db.user", c.Db.User == defaultDBUser, "should not use the default value")
	issues = appendIfInvalid(issues, "db.pass", c.Db.Pass == "", "must be configured")
	issues = appendIfInvalid(issues, "db.pass", c.Db.Pass == defaultDBPass, "must not use the default value")
	if _, err := c.TrustedProxyPrefixes(); err != nil {
		issues = append(issues, ValidationIssue{Key: "http.trusted_proxies", Message: err.Error()})
	}
	if _, err := c.OrgSSOAllowedPrefixes(); err != nil {
		issues = append(issues, ValidationIssue{Key: "auth.org_sso.allowed_private_networks", Message: err.Error()})
	}
	if _, err := c.WikiEmbedPolicy(); err != nil {
		issues = append(issues, ValidationIssue{Key: "feature.wiki_embed_services", Message: err.Error()})
	}

	switch strings.ToLower(strings.TrimSpace(c.Auth.Method)) {
	case "", defaultAuthMethod:
	case "header":
		issues = appendIfInvalid(issues, "auth.header.usernameHeader", strings.TrimSpace(c.Auth.Header.UsernameHeader) == "", "must be configured when auth.method=header")
		issues = appendIfInvalid(issues, "auth.header.emailHeader", strings.TrimSpace(c.Auth.Header.EmailHeader) == "", "must be configured when auth.method=header")
	case "ldap":
		issues = appendIfInvalid(issues, "auth.ldap.url", strings.TrimSpace(c.Auth.Ldap.Url) == "", "must be configured when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.bindname", strings.TrimSpace(c.Auth.Ldap.Bindname) == "", "must be configured when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.bindpass", strings.TrimSpace(c.Auth.Ldap.Bindpass) == "", "must be configured when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.basedn", strings.TrimSpace(c.Auth.Ldap.Basedn) == "", "must be configured when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.filter", strings.TrimSpace(c.Auth.Ldap.Filter) == "", "must be configured when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.filter", !strings.Contains(c.Auth.Ldap.Filter, "%s"), "must include %s when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.mail_attr", strings.TrimSpace(c.Auth.Ldap.MailAttr) == "", "must be configured when auth.method=ldap")
		issues = appendIfInvalid(issues, "auth.ldap.cn_attr", strings.TrimSpace(c.Auth.Ldap.CnAttr) == "", "must be configured when auth.method=ldap")
	case "oidc":
		issues = appendIfInvalid(issues, "auth.oidc.provider_name", strings.TrimSpace(c.Auth.OIDC.ProviderName) == "", "must be configured when auth.method=oidc")
		issues = appendIfInvalid(issues, "auth.oidc.provider_url", strings.TrimSpace(c.Auth.OIDC.ProviderURL) == "", "must be configured when auth.method=oidc")
		issues = appendIfInvalid(issues, "auth.oidc.client_id", strings.TrimSpace(c.Auth.OIDC.ClientID) == "", "must be configured when auth.method=oidc")
		issues = appendIfInvalid(issues, "auth.oidc.client_secret", strings.TrimSpace(c.Auth.OIDC.ClientSecret) == "", "must be configured when auth.method=oidc")
	default:
		issues = append(issues, ValidationIssue{Key: "auth.method", Message: "must be one of normal, header, ldap, oidc"})
	}

	// magic links are enabled by default, so only requiring them can be a misconfiguration
	if c.Auth.MagicLink.Required {
		method := strings.ToLower(strings.TrimSpace(c.Auth.Method))
		issues = appendIfInvalid(issues, "auth.magic_link.required", method != "" && method != defaultAuthMethod, "is only supported when auth.method=normal")
		issues = appendIfInvalid(issues, "auth.magic_link.required", !c.Auth.MagicLink.Enabled, "has no effect unless auth.magic_link.enabled=true")
		issues = appendIfInvalid(issues, "smtp.enabled", !c.Smtp.Enabled, "must be true when auth.magic_link.required=true")
	}

	if c.Auth.EmailVerification.Required {
		method := strings.ToLower(strings.TrimSpace(c.Auth.Method))
		issues = appendIfInvalid(issues, "auth.email_verification.required", method != "" && method != defaultAuthMethod, "is only supported when auth.method=normal")
		issues = appendIfInvalid(issues, "smtp.enabled", !c.Smtp.Enabled, "must be true when auth.email_verification.required=true")
		issues = appendIfInvalid(issues, "auth.email_verification.required",
			c.MagicLinkEnabled() && c.Auth.MagicLink.Required, "has no effect when auth.magic_link.required=true, opening the emailed link verifies the email")
	}

	if c.Auth.Google.Enabled {
		issues = appendIfInvalid(issues, "auth.google.client_id", strings.TrimSpace(c.Auth.Google.ClientID) == "", "must be configured when auth.google.enabled=true")
		issues = appendIfInvalid(issues, "auth.google.client_secret", strings.TrimSpace(c.Auth.Google.ClientSecret) == "", "must be configured when auth.google.enabled=true")
	}

	if c.Config.SubscriptionsEnabled {
		issues = appendIfInvalid(issues, "subscription.account_secret", strings.TrimSpace(c.Subscription.AccountSecret) == "", "must be configured when config.subscriptions_enabled=true")
		issues = appendIfInvalid(issues, "subscription.webhook_secret", strings.TrimSpace(c.Subscription.WebhookSecret) == "", "must be configured when config.subscriptions_enabled=true")
	}

	return issues
}

// CheckStartup returns an error for a configuration the server must not run with. Unlike the issues from
// Validate, which are advice, these would leave it unusable or less secure than the operator asked for.
func (c Config) CheckStartup() error {
	if err := c.checkStorage(); err != nil {
		return err
	}
	if err := c.checkWsBus(); err != nil {
		return err
	}
	if err := c.checkInviteResend(); err != nil {
		return err
	}
	if err := c.checkAttachments(); err != nil {
		return err
	}

	if err := c.checkEmailVerification(); err != nil {
		return err
	}

	// links aren't used with other auth methods, so their settings don't matter there
	if c.Auth.Method != defaultAuthMethod || !c.Auth.MagicLink.Required {
		return nil
	}

	if !c.Auth.MagicLink.Enabled {
		return ValidationIssue{
			Key:     "auth.magic_link.enabled",
			Message: "must be true when auth.magic_link.required=true, password login would stay available",
		}
	}
	if !c.Smtp.Enabled {
		return ValidationIssue{
			Key:     "smtp.enabled",
			Message: "must be true when auth.magic_link.required=true, nobody could log in without the emailed link",
		}
	}

	return nil
}

// checkEmailVerification returns an error for requiring verified emails where it can't work: only normal
// authentication has passwords to gate, and nobody could verify without email
func (c Config) checkEmailVerification() error {
	if !c.Auth.EmailVerification.Required {
		return nil
	}
	if method := strings.ToLower(strings.TrimSpace(c.Auth.Method)); method != "" && method != defaultAuthMethod {
		return ValidationIssue{
			Key:     "auth.email_verification.required",
			Message: "is only supported when auth.method=normal, other methods vouch for email addresses themselves",
		}
	}
	if !c.Smtp.Enabled {
		return ValidationIssue{
			Key:     "smtp.enabled",
			Message: "must be true when auth.email_verification.required=true, nobody could verify their email",
		}
	}

	return nil
}

// EmailVerificationRequired reports whether password users must verify their email to sign in. It is off when magic
// links are required, as password login is then off and opening a link already verifies the email.
func (c Config) EmailVerificationRequired() bool {
	required := c.MagicLinkEnabled() && c.Auth.MagicLink.Required

	return c.Auth.Method == defaultAuthMethod && c.Auth.EmailVerification.Required && !required
}

// MagicLinkEnabled reports whether login by emailed link is offered. It needs normal authentication, and
// without SMTP is only offered when required, so that requiring links never falls back to passwords.
func (c Config) MagicLinkEnabled() bool {
	return c.Auth.Method == defaultAuthMethod && c.Auth.MagicLink.Enabled && (c.Smtp.Enabled || c.Auth.MagicLink.Required)
}

// TrustedProxyPrefixes parses http.trusted_proxies, where a bare address is a range of one. It returns the entries
// that parse, along with an error naming any that don't.
func (c Config) TrustedProxyPrefixes() ([]netip.Prefix, error) {
	return parsePrefixes(c.Http.TrustedProxies)
}

// parsePrefixes parses addresses and CIDR ranges, where a bare address is a range of one. It returns the entries that
// parse, along with an error naming any that don't.
func parsePrefixes(entries []string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(entries))
	invalid := make([]string, 0)
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if prefix, err := netip.ParsePrefix(entry); err == nil {
			prefixes = append(prefixes, prefix.Masked())
		} else if addr, err := netip.ParseAddr(entry); err == nil {
			prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
		} else {
			invalid = append(invalid, entry)
		}
	}
	if len(invalid) > 0 {
		return prefixes, fmt.Errorf("not an address or CIDR range: %s", strings.Join(invalid, ", "))
	}

	return prefixes, nil
}

// OrgSSOEnabled reports whether organizations may sign their members in through their own identity provider. It
// needs normal authentication and organizations, and an AES key that isn't the public default, as client secrets
// sealed with that could be read by anyone with the database.
func (c Config) OrgSSOEnabled() bool {
	return len(c.OrgSSOUnavailableReasons()) == 0
}

// OrgSSOUnavailableReasons says why organizations can't sign their members in through their own identity provider,
// as codes for the instance admin: disabled, auth_method, organizations and aes_key. It is empty when they can.
func (c Config) OrgSSOUnavailableReasons() []string {
	reasons := make([]string, 0)
	if !c.Auth.OrgSSO.Enabled {
		reasons = append(reasons, "disabled")
	}
	if c.Auth.Method != defaultAuthMethod {
		reasons = append(reasons, "auth_method")
	}
	if !c.Config.OrganizationsEnabled {
		reasons = append(reasons, "organizations")
	}
	if c.Config.AesHashkey == "" || c.UsesDefaultAESHashKey() {
		reasons = append(reasons, "aes_key")
	}

	return reasons
}

// OrgSSOAllowedPrefixes parses auth.org_sso.allowed_private_networks, where a bare address is a range of one. It returns
// the entries that parse, along with an error naming any that don't.
func (c Config) OrgSSOAllowedPrefixes() ([]netip.Prefix, error) {
	return parsePrefixes(c.Auth.OrgSSO.AllowedPrivateNetworks)
}

// WikiEmbedPolicy is what wiki pages may embed: nothing when wikis or embeds are off, otherwise the services
// feature.wiki_embed_services names, or every known one when it names none
func (c Config) WikiEmbedPolicy() (*embed.Policy, error) {
	if !c.Feature.Wiki || !c.Feature.WikiEmbeds {
		return &embed.Policy{}, nil
	}

	return embed.New(c.Feature.WikiEmbedServices)
}

// PasskeyEnabled reports whether login with a passkey is offered. It needs normal authentication, and is off when
// magic links are required, as a passkey would log in without the proof of the email address those exist to get.
func (c Config) PasskeyEnabled() bool {
	required := c.MagicLinkEnabled() && c.Auth.MagicLink.Required

	return c.Auth.Method == defaultAuthMethod && c.Auth.Passkey.Enabled && !required
}

// PasskeyRPID is the domain passkeys are bound to
func (c Config) PasskeyRPID() string {
	if c.Auth.Passkey.RPID != "" {
		return c.Auth.Passkey.RPID
	}

	return c.Http.Domain
}

// PasskeyOrigins are the addresses a passkey ceremony may come from
func (c Config) PasskeyOrigins() []string {
	if len(c.Auth.Passkey.Origins) > 0 {
		return c.Auth.Passkey.Origins
	}
	if c.Http.SecureProtocol {
		return []string{"https://" + c.Http.Domain}
	}

	// without HTTPS the app is run locally, where it is reached on the port it listens on
	origins := []string{"http://" + c.Http.Domain}
	if c.Http.Port != "" {
		origins = append(origins, "http://"+c.Http.Domain+":"+c.Http.Port)
	}

	return origins
}

func appendIfInvalid(issues []ValidationIssue, key string, invalid bool, message string) []ValidationIssue {
	if invalid {
		issues = append(issues, ValidationIssue{Key: key, Message: message})
	}

	return issues
}

// checkStorage returns an error for a place to keep files that is chosen and not set up
func (c Config) checkStorage() error {
	switch c.Storage.Backend {
	case "", "database":
		return nil
	case "filesystem":
		if c.Storage.Filesystem.Path == "" {
			return ValidationIssue{Key: "storage.filesystem.path", Message: "must be set when storage.backend=filesystem"}
		}
	case "s3":
		for key, value := range map[string]string{
			"storage.s3.bucket": c.Storage.S3.Bucket, "storage.s3.access_key": c.Storage.S3.AccessKey,
			"storage.s3.secret_key": c.Storage.S3.SecretKey,
		} {
			if value == "" {
				return ValidationIssue{Key: key, Message: "must be set when storage.backend=s3"}
			}
		}
	default:
		return ValidationIssue{Key: "storage.backend", Message: "must be database, filesystem or s3"}
	}

	return nil
}

// checkAttachments returns an error for limits on attached files that can't work. Zero is the default.
func (c Config) checkAttachments() error {
	file, project := c.Config.AttachmentMaxMB, c.Config.ProjectAttachmentsMaxMB
	if file < 0 || file > thunderdome.ItemAttachmentCeilingBytes>>20 {
		return ValidationIssue{
			Key:     "config.attachment_max_mb",
			Message: fmt.Sprintf("must be between 1 and %d", thunderdome.ItemAttachmentCeilingBytes>>20),
		}
	}
	if project < 0 || (file > 0 && project > 0 && project < file) {
		return ValidationIssue{
			Key:     "config.project_attachments_max_mb",
			Message: "must be at least config.attachment_max_mb",
		}
	}

	return nil
}

// AttachmentLimits are the largest file and the most a project may attach, in bytes, with the defaults for what isn't set
func (c Config) AttachmentLimits() (file int64, project int64) {
	file, project = thunderdome.ItemAttachmentDefaultMaxBytes, thunderdome.ProjectAttachmentsDefaultMaxBytes
	if c.Config.AttachmentMaxMB > 0 {
		file = int64(c.Config.AttachmentMaxMB) << 20
	}
	if c.Config.ProjectAttachmentsMaxMB > 0 {
		project = int64(c.Config.ProjectAttachmentsMaxMB) << 20
	}

	return file, project
}

// Defaults for emailing queued invites again
const (
	defaultInviteResendMaxAttempts  = 5
	defaultInviteResendRetryMinutes = 15
	defaultInviteResendBatchSize    = 10
)

// checkInviteResend returns an error for limits on emailing queued invites again that can't work. Zero is the default.
func (c Config) checkInviteResend() error {
	limits := []struct {
		key   string
		value int
		max   int
	}{
		{"config.invite_resend_max_attempts", c.Config.InviteResendMaxAttempts, 20},
		{"config.invite_resend_retry_minutes", c.Config.InviteResendRetryMinutes, 24 * 60},
		{"config.invite_resend_batch_size", c.Config.InviteResendBatchSize, 500},
	}
	for _, limit := range limits {
		if limit.value < 0 || limit.value > limit.max {
			return ValidationIssue{Key: limit.key, Message: fmt.Sprintf("must be between 1 and %d", limit.max)}
		}
	}

	return nil
}

// InviteResendLimits are how many times emailing a queued invite is tried, how long a failed try waits per try made
// before the next, and how many are emailed a minute, with the defaults for what isn't set
func (c Config) InviteResendLimits() (maxAttempts int, retryDelay time.Duration, batchSize int) {
	maxAttempts, retryMinutes, batchSize := defaultInviteResendMaxAttempts, defaultInviteResendRetryMinutes,
		defaultInviteResendBatchSize
	if c.Config.InviteResendMaxAttempts > 0 {
		maxAttempts = c.Config.InviteResendMaxAttempts
	}
	if c.Config.InviteResendRetryMinutes > 0 {
		retryMinutes = c.Config.InviteResendRetryMinutes
	}
	if c.Config.InviteResendBatchSize > 0 {
		batchSize = c.Config.InviteResendBatchSize
	}

	return maxAttempts, time.Duration(retryMinutes) * time.Minute, batchSize
}
