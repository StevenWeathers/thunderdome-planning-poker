package authapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RegisterLdapRoutes adds the route of signing in with LDAP, in place of the app's own accounts
func (s *Service) RegisterLdapRoutes(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/auth/ldap", s.handleLdapLogin())
}

// RegisterHeaderRoutes adds the route of signing in by the headers of a proxy, in place of the app's own accounts
func (s *Service) RegisterHeaderRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/auth", s.handleHeaderLogin())
}

// RegisterAccountRoutes adds the routes of signing up and in with the app's own accounts, and of organizations' single
// sign-on beside them
func (s *Service) RegisterAccountRoutes(router *http.ServeMux, prefix string) {
	if !s.Config.MagicLinkRequired {
		router.Handle("POST "+prefix+"/api/auth", s.handleLogin())
		router.Handle("POST "+prefix+"/api/auth/forgot-password", s.handleForgotPassword())
		router.Handle("PATCH "+prefix+"/api/auth/reset-password", s.handleResetPassword())
		router.Handle("PATCH "+prefix+"/api/auth/update-password", s.Guard.UserOnly(s.handleUpdatePassword()))
	}
	if s.Config.MagicLinkEnabled {
		router.Handle("POST "+prefix+"/api/auth/magic-link", s.handleMagicLinkRequest())
		router.Handle("POST "+prefix+"/api/auth/magic-link/login", s.handleMagicLinkLogin())
	}
	if s.passkeysEnabled() {
		router.Handle("POST "+prefix+"/api/auth/passkey/login/begin", s.handlePasskeyLoginBegin())
		router.Handle("POST "+prefix+"/api/auth/passkey/login/finish", s.handlePasskeyLoginFinish())
		router.Handle("GET "+prefix+"/api/auth/passkeys", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handlePasskeyList()))))
		router.Handle("POST "+prefix+"/api/auth/passkeys/register/begin", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handlePasskeyRegisterBegin()))))
		router.Handle("POST "+prefix+"/api/auth/passkeys/register/finish", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handlePasskeyRegisterFinish()))))
		router.Handle("DELETE "+prefix+"/api/auth/passkeys/{passkeyId}", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handlePasskeyDelete()))))
	}
	router.Handle("PATCH "+prefix+"/api/auth/verify", s.handleAccountVerification())
	if s.Config.RequireVerifiedEmail {
		router.Handle("POST "+prefix+"/api/auth/verify/resend", s.handleVerificationResend())
	}
	router.Handle("POST "+prefix+"/api/auth/register", s.handleUserRegistration())
	if s.Config.OrgSSOEnabled && s.OrgSSODataSvc != nil {
		s.registerOrgSSORoutes(router, prefix)
	}
	router.Handle("GET "+prefix+"/api/auth/invite/team/{inviteId}", s.InviteByCode(thunderdome.InviteKindTeam, true, s.handleGetTeamInviteByID()))
	router.Handle("GET "+prefix+"/api/auth/invite/department/{inviteId}", s.InviteByCode(thunderdome.InviteKindDepartment, true, s.handleGetDepartmentInviteByID()))
	router.Handle("GET "+prefix+"/api/auth/invite/organization/{inviteId}", s.InviteByCode(thunderdome.InviteKindOrganization, true, s.handleGetOrganizationInviteByID()))
}

// RegisterSessionRoutes adds the routes of two factor codes, guests and signing out, however people sign in
func (s *Service) RegisterSessionRoutes(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/auth/mfa", s.handleMFALogin())
	router.Handle("DELETE "+prefix+"/api/auth/mfa", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleMFARemove()))))
	router.Handle("POST "+prefix+"/api/auth/mfa/setup/generate", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleMFASetupGenerate()))))
	router.Handle("POST "+prefix+"/api/auth/mfa/setup/validate", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleMFASetupValidate()))))
	router.Handle("POST "+prefix+"/api/auth/guest", s.handleCreateGuestUser())
	router.Handle("DELETE "+prefix+"/api/auth/logout", s.handleLogout())
}

// RegisterAdminRoutes adds the routes app admins manage accounts and organizations' single sign-on with
func (s *Service) RegisterAdminRoutes(router *http.ServeMux, prefix string) {
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/verify", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminVerifyUser())))
	router.Handle("DELETE "+prefix+"/api/admin/users/{userId}/mfa", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminMFARemove())))
	if s.passkeysEnabled() {
		router.Handle("GET "+prefix+"/api/admin/users/{userId}/passkeys", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminPasskeyList())))
		router.Handle("DELETE "+prefix+"/api/admin/users/{userId}/passkeys/{passkeyId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminPasskeyDelete())))
	}
	// they change how an organization's members sign in, so need a signed in session, not an API key
	router.Handle("GET "+prefix+"/api/admin/organization-sso", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.AdminOnly(s.handleAdminGetOrgSSO()))))
	router.Handle("POST "+prefix+"/api/admin/organizations/{orgId}/sso/unenforce", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.AdminOnly(s.handleAdminOrgSSOUnenforce()))))
	router.Handle("POST "+prefix+"/api/admin/organizations/{orgId}/sso/disable", s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.AdminOnly(s.handleAdminOrgSSODisable()))))
}

// registerOrgSSORoutes serves organizations' single sign-on. Its admin routes need an organization admin's signed in
// session, as they change how the organization's members sign in.
func (s *Service) registerOrgSSORoutes(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/auth/sso/discover", s.handleOrgSSODiscover())
	router.Handle("POST "+prefix+"/api/auth/sso/confirm", s.handleOrgSSOConfirm())
	router.Handle("POST "+prefix+"/api/auth/sso/link-pass/mfa", s.handleOrgSSOLinkPassMFA())
	router.Handle("POST "+prefix+"/api/auth/sso/link-pass/start", s.handleOrgSSOLinkPassStart())
	router.Handle("GET "+prefix+"/oauth/org/{orgId}/login", s.handleOrgSSOLogin())
	router.Handle("GET "+prefix+"/oauth/org/{orgId}/callback", s.handleOrgSSOCallback())

	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.OrgAdminOnly(s.Guard.SubscribedOrgOnly(h))))
	}
	sso := prefix + "/api/organizations/{orgId}/sso"
	router.Handle("GET "+sso, admin(s.handleGetOrgSSO()))
	router.Handle("PUT "+sso, admin(s.handleSaveOrgSSO()))
	router.Handle("DELETE "+sso, admin(s.handleDeleteOrgSSO()))
	router.Handle("PATCH "+sso+"/status", admin(s.handleOrgSSOStatus()))
	router.Handle("POST "+sso+"/test", admin(s.handleOrgSSOTest()))
	router.Handle("GET "+sso+"/audit", admin(s.handleGetOrgSSOAudit()))
	router.Handle("POST "+sso+"/domains", admin(s.handleOrgSSODomainAdd()))
	router.Handle("POST "+sso+"/domains/{domainId}/verify", admin(s.handleOrgSSODomainVerify()))
	router.Handle("DELETE "+sso+"/domains/{domainId}", admin(s.handleOrgSSODomainDelete()))

	router.Handle("GET "+prefix+"/api/users/{userId}/sso",
		s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetUserOrgSSO())))))
	router.Handle("POST "+prefix+"/api/users/{userId}/sso/{orgId}/link",
		s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleOrgSSOLinkStart()))))
}
