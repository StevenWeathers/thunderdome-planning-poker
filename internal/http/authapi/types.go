package authapi

import (
	"context"
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AuthDataSvc is what signing in needs of it
type AuthDataSvc interface {
	AuthUser(ctx context.Context, email string, password string) (*thunderdome.User, *thunderdome.Credential, string, error)
	UserResetRequest(ctx context.Context, email string) (resetID string, userName string, resetErr error)
	UserResetPassword(ctx context.Context, resetID string, password string) (userName string, email string, resetErr error)
	UserUpdatePassword(ctx context.Context, userID string, currentPassword string, password string) (name string, email string, err error)
	VerifyUserAccount(ctx context.Context, verifyID string) error
	ResendVerification(ctx context.Context, email string) (*thunderdome.User, string, error)
	AdminVerifyUser(ctx context.Context, userID string) error
	MFASetupGenerate(email string) (string, string, error)
	MFASetupValidate(ctx context.Context, userID string, secret string, passcode string) error
	MFARemove(ctx context.Context, userID string) error
	MFATokenValidate(ctx context.Context, sessionId string, passcode string) error
	CheckMFAPasscode(ctx context.Context, userID string, passcode string) error
	CreateSession(ctx context.Context, userId string, enabled bool) (string, error)
	DeleteSession(ctx context.Context, sessionId string) error
	CreateMagicLink(ctx context.Context, email string, includeGoogle bool) (*thunderdome.MagicLinkRequest, error)
	HasGoogleAccount(ctx context.Context, email string) (bool, error)
	CreateRegistrationMagicLink(ctx context.Context, userID string, email string) (string, error)
	AuthUserMagicLink(ctx context.Context, token string) (*thunderdome.User, *thunderdome.Credential, string, error)
	CreatePasskeyChallenge(ctx context.Context, userID string, sessionData []byte) (string, error)
	ConsumePasskeyChallenge(ctx context.Context, token string, userID string) ([]byte, error)
	UsePasskeyLoginChallenge(ctx context.Context, challenge string) error
	GetUserPasskeys(ctx context.Context, userID string) ([]*thunderdome.Passkey, error)
	HasPasskeyAccount(ctx context.Context, userID string) (bool, error)
	ReauthUser(ctx context.Context, userID string, password string, passcode string) error
	DeleteUserSessionsExcept(ctx context.Context, userID string, keepSessionID string) error
	AddUserPasskey(ctx context.Context, userID string, name string, credentialID []byte, credential []byte) (*thunderdome.Passkey, error)
	DeleteUserPasskey(ctx context.Context, userID string, passkeyID string) error
	AuthUserPasskey(ctx context.Context, userID string, credentialID []byte, credential []byte) (*thunderdome.User, *thunderdome.Credential, string, error)
}

// OrgSSODataSvc is what signing in needs of it
type OrgSSODataSvc interface {
	GetConfig(ctx context.Context, orgID string) (*thunderdome.OrgSSOConfig, error)
	GetProviderConfig(ctx context.Context, orgID string) (*thunderdome.OrgSSOProviderConfig, error)
	SaveConfig(ctx context.Context, orgID string, actorID string, issuerURL string, clientID string, clientSecret string) (*thunderdome.OrgSSOConfig, error)
	DeleteConfig(ctx context.Context, orgID string, actorID string) ([]string, error)
	SetStatus(ctx context.Context, orgID string, actorID string, enabled bool, enforced bool, breakGlassID string, revokeKeys bool) ([]string, error)
	RecordTest(ctx context.Context, orgID string, actorID string, version int) error
	Audit(ctx context.Context, orgID string, userID string, event string, detail map[string]string) error
	ListAudit(ctx context.Context, orgID string, limit int, offset int) ([]*thunderdome.OrgSSOAuditEvent, int, error)
	ListDomains(ctx context.Context, orgID string) ([]*thunderdome.OrgSSODomain, error)
	GetDomain(ctx context.Context, orgID string, domainID string) (*thunderdome.OrgSSODomain, string, error)
	AddDomain(ctx context.Context, orgID string, actorID string, domain string) (*thunderdome.OrgSSODomain, error)
	MarkDomainVerified(ctx context.Context, orgID string, domainID string, actorID string) ([]string, error)
	DeleteDomain(ctx context.Context, orgID string, domainID string, actorID string) error
	RouteEmail(ctx context.Context, email string) (*thunderdome.OrgSSORoute, error)
	LinkOptions(ctx context.Context, userID string) ([]*thunderdome.OrgSSOLinkOption, error)
	EmailHasIdentity(ctx context.Context, email string) (bool, error)
	CreateFlow(ctx context.Context, state string, flow thunderdome.OrgSSOFlow) error
	ConsumeFlow(ctx context.Context, state string) (*thunderdome.OrgSSOFlow, error)
	Login(ctx context.Context, orgID string, version int, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailboxConfirmed bool) (*thunderdome.User, string, bool, error)
	Link(ctx context.Context, orgID string, version int, userID string, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailbox string) error
	CreatePending(ctx context.Context, token string, browserSecret string, p thunderdome.OrgSSOPending) (bool, error)
	ConsumePending(ctx context.Context, token string, browserSecret string) (*thunderdome.OrgSSOPending, error)
	CreateLinkPass(ctx context.Context, token string, userID string, orgID string, mfaPending bool) (bool, error)
	GetLinkPass(ctx context.Context, token string) (*thunderdome.OrgSSOLinkPass, error)
	ClearLinkPassMFA(ctx context.Context, token string) error
	ConsumeLinkPass(ctx context.Context, token string) (*thunderdome.OrgSSOLinkPass, error)
	CountUnlinked(ctx context.Context, orgID string) (int, error)
	ListOverview(ctx context.Context, limit int, offset int) ([]*thunderdome.OrgSSOOverview, int, error)
}

// UserDataSvc is what signing in needs of it
type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
	GetUserByEmail(ctx context.Context, email string) (*thunderdome.User, error)
	CreateUserGuest(ctx context.Context, userName string) (*thunderdome.User, error)
	CreateUserRegistered(ctx context.Context, userName string, email string, userPassword string, activeuserID string) (newUser *thunderdome.User, verifyID string, registerErr error)
}

// OrganizationDataSvc is what signing in needs of it
type OrganizationDataSvc interface {
	OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error)
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
	OrganizationUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.OrganizationUserInvite, error)
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)
	DepartmentUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.DepartmentUserInvite, error)
}

// TeamDataSvc is what signing in needs of it
type TeamDataSvc interface {
	TeamUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.TeamUserInvite, error)
}

// SubscriptionDataSvc is what signing in needs of it
type SubscriptionDataSvc interface {
	CheckActiveSubscriber(ctx context.Context, userID string) error
}

// EmailService is what signing in needs of it
type EmailService interface {
	SendWelcome(userName string, userEmail string, verifyID string) error
	SendEmailVerification(userName string, userEmail string, verifyID string) error
	SendForgotPassword(userName string, userEmail string, resetID string) error
	SendPasswordReset(userName string, userEmail string) error
	SendPasswordUpdate(userName string, userEmail string) error
	SendPasskeyAdded(userName string, userEmail string, passkeyName string, addedAt time.Time) error
	SendPasskeyCloneWarning(userName string, userEmail string, passkeyName string) error
	SendMagicLink(userName string, userEmail string, token string) error
	SendOrgSSOConfirmation(userName string, userEmail string, organizationName string, token string) error
	SendOrgSSOLinkConfirmation(userName string, userEmail string, organizationName string, identityEmail string, token string) error
	SendMagicLinkNoAccount(userEmail string, allowRegistration bool) error
	SendRegistrationLink(userName string, userEmail string, token string) error
	SendMFALockout(userName string, userEmail string, minutes int, passwordLogin bool, magicLinkLogin bool) error
	SendMFARemoved(userName string, userEmail string, when time.Time) error
	SendAdminMFARemoved(userName string, userEmail string, when time.Time) error
}

// CookieManager is what signing in needs of it
type CookieManager interface {
	CreateUserCookie(w http.ResponseWriter, userID string) error
	CreateSessionCookie(w http.ResponseWriter, sessionID string) error
	CreateUserUICookie(w http.ResponseWriter, userUiCookie thunderdome.UserUICookie) error
	ClearUserCookies(w http.ResponseWriter)
	ValidateUserCookie(w http.ResponseWriter, r *http.Request) (string, error)
	ValidateSessionCookie(w http.ResponseWriter, r *http.Request) (string, error)
	CreateCookie(w http.ResponseWriter, cookieName string, value string, maxAge int) error
	GetCookie(w http.ResponseWriter, r *http.Request, cookieName string) (string, error)
	DeleteCookie(w http.ResponseWriter, cookieName string)
	CreateAuthStateCookie(w http.ResponseWriter, state string) error
	ValidateAuthStateCookie(w http.ResponseWriter, r *http.Request, state string) error
}
