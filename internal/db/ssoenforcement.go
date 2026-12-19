package db

import "strings"

// ssoBlockedTemplate is true when an organization requires its SSO of the user, and the session or API key in use
// didn't come through that organization's SSO. An organization requires it of an account whose email is in one of
// its verified domains, or that it has an identity of. Its break-glass admin is exempt while they stay an admin of
// it and keep a password with two-factor authentication, so the organization can't be locked out by its identity
// provider. An account two organizations require SSO of can't satisfy both and is refused, failing closed.
const ssoBlockedTemplate = `EXISTS (
	SELECT 1 FROM thunderdome.org_sso_config sso_c
	WHERE sso_c.enabled AND sso_c.enforced
		AND sso_c.organization_id IS DISTINCT FROM {sso_org}
		AND NOT (
			sso_c.break_glass_user_id = {user_id}
			AND EXISTS (SELECT 1 FROM thunderdome.active_organization_user sso_ou
				WHERE sso_ou.organization_id = sso_c.organization_id AND sso_ou.user_id = {user_id}
					AND sso_ou.role = 'ADMIN')
			AND EXISTS (SELECT 1 FROM thunderdome.auth_credential sso_cr
				WHERE sso_cr.user_id = {user_id} AND sso_cr.mfa_enabled AND sso_cr.password IS NOT NULL)
		)
		AND (
			EXISTS (SELECT 1 FROM thunderdome.org_sso_domain sso_d
				WHERE sso_d.organization_id = sso_c.organization_id AND sso_d.verified_date IS NOT NULL
					AND sso_d.domain = lower(split_part({email}, '@', 2)))
			OR EXISTS (SELECT 1 FROM thunderdome.auth_identity sso_ai
				WHERE sso_ai.user_id = {user_id} AND sso_ai.provider = 'org:' || sso_c.organization_id::text)
		)
)`

// SSOBlockedSQL returns a condition that is true when an organization requires its SSO of the user, and the
// credential in use didn't come through it. Its arguments are SQL expressions for the user's id and email and the
// organization the credential came through the SSO of, which may be NULL. With organization SSO off on the instance
// nothing is required, so it is FALSE.
func SSOBlockedSQL(enabled bool, userID string, email string, ssoOrg string) string {
	if !enabled {
		return "FALSE"
	}

	return strings.NewReplacer("{user_id}", userID, "{email}", email, "{sso_org}", ssoOrg).Replace(ssoBlockedTemplate)
}
