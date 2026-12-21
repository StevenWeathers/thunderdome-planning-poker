package orgapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// CredentialDataSvc is what these handlers need of it
type CredentialDataSvc interface {
	OrganizationCredentialList(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) (*thunderdome.OrganizationCredentialList, error)
	OrganizationCredentialSave(ctx context.Context, organizationID string, credential *thunderdome.OrganizationCredential) error
	OrganizationCredentialDelete(ctx context.Context, organizationID string, credentialID string) error
	MemberCredentialAdd(ctx context.Context, organizationID string, actorID string, userID string, globalAdmin bool, input thunderdome.MemberCredentialInput) (string, error)
	MemberCredentialUpdate(ctx context.Context, organizationID string, userID string, recordID string, input thunderdome.MemberCredentialInput) error
	MemberCredentialDelete(ctx context.Context, organizationID string, actorID string, userID string, recordID string, globalAdmin bool) error
	MemberCredentialVerify(ctx context.Context, organizationID string, actorID string, userID string, recordID string, verified bool) error
	OrganizationCredentialsExpiring(ctx context.Context, organizationID string, status string, limit int, offset int) ([]*thunderdome.ExpiringCredential, int, error)
	OrganizationCredentialExport(ctx context.Context, organizationID string) ([]thunderdome.CredentialExportRow, error)
	OrganizationCredentialImport(ctx context.Context, actorID string, organizationID string, rows []thunderdome.CredentialImportRow, preview bool) (*thunderdome.ProfileImportResult, error)
	OrganizationSkillImport(ctx context.Context, organizationID string, rows []thunderdome.SkillImportRow, preview bool) (*thunderdome.ProfileImportResult, error)
}

// SkillDataSvc is what these handlers need of it
type SkillDataSvc interface {
	OrganizationSkillCatalog(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) (*thunderdome.OrganizationSkillCatalog, error)
	OrganizationSkillSettingsSave(ctx context.Context, organizationID string, openCatalog bool) error
	OrganizationSkillCreate(ctx context.Context, organizationID string, userID string, globalAdmin bool, skill *thunderdome.OrganizationSkill) error
	OrganizationSkillUpdate(ctx context.Context, organizationID string, skillID string, name string, category string) error
	OrganizationSkillCategoryRename(ctx context.Context, organizationID string, from string, to string) error
	OrganizationSkillStatusSet(ctx context.Context, organizationID string, skillID string, from string, to string) error
	OrganizationSkillMerge(ctx context.Context, organizationID string, skillID string, intoID string) error
	OrganizationSkillReject(ctx context.Context, organizationID string, actorID string, skillID string) error
	OrganizationSkillStarterAdd(ctx context.Context, organizationID string) error
	OrganizationSkillGet(ctx context.Context, organizationID string, skillID string) (*thunderdome.OrganizationSkill, error)
	OrganizationSkillPeople(ctx context.Context, organizationID string, skillID string, learning bool, limit int, offset int) ([]*thunderdome.SkillPerson, int, error)
	MemberSkillSet(ctx context.Context, organizationID string, userID string, update thunderdome.MemberSkillUpdate) error
	MemberSkillRemove(ctx context.Context, organizationID string, actorID string, userID string, skillID string, globalAdmin bool) error
}

// OrganizationDataSvc is what these handlers need of it
type OrganizationDataSvc interface {
	OrganizationListByUser(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserOrganization
	OrganizationCreate(ctx context.Context, userID string, orgName string, color string) (*thunderdome.Organization, error)
	OrganizationUpdate(ctx context.Context, orgID string, orgName string, color string) (*thunderdome.Organization, error)
	OrganizationUserList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.OrganizationUser
	OrganizationSetUserDisabled(ctx context.Context, actorID string, orgID string, userID string, disabled bool) error
	DepartmentSetUserDisabled(ctx context.Context, actorID string, departmentID string, userID string, disabled bool) error
	OrganizationUpdateUser(ctx context.Context, orgID string, userID string, Role string, title *string, notes *string) (string, error)
	OrganizationRemoveUser(ctx context.Context, organizationID string, userID string) error
	OrganizationInviteUser(ctx context.Context, orgID string, Email string, Role string) (string, error)
	OrganizationGetUserInvites(ctx context.Context, orgID string) ([]thunderdome.OrganizationUserInvite, error)
	OrganizationRenewUserInvite(ctx context.Context, orgID string, inviteID string) (thunderdome.OrganizationUserInvite, error)
	OrganizationTeamList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.Team
	OrganizationTeamListByUser(ctx context.Context, orgID string, userID string, limit int, offset int) []*thunderdome.Team
	OrganizationTeamCreate(ctx context.Context, orgID string, teamName string, color string) (*thunderdome.Team, error)
	OrganizationDelete(ctx context.Context, orgID string) error
	GetOrganizationMetrics(ctx context.Context, organizationID string) (*thunderdome.OrganizationMetrics, error)
	OrganizationPlace(ctx context.Context, organizationID string, userID string) (*thunderdome.OrganizationPlace, error)
	OrganizationSetup(ctx context.Context, organizationID string) (*thunderdome.OrganizationSetup, error)
	OrganizationSetupDismiss(ctx context.Context, organizationID string) error
	OrganizationAttention(ctx context.Context, organizationID string) (*thunderdome.OrganizationAttention, error)
	OrganizationDepartmentList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.Department
	OrganizationDepartmentListByUser(ctx context.Context, orgID string, userID string, limit int, offset int) []*thunderdome.Department
	DepartmentCreate(ctx context.Context, orgID string, orgName string, color string) (*thunderdome.Department, error)
	DepartmentUpdate(ctx context.Context, deptID string, deptName string, color string) (*thunderdome.Department, error)
	DepartmentTeamList(ctx context.Context, departmentID string, limit int, offset int) []*thunderdome.Team
	DepartmentTeamListByUser(ctx context.Context, departmentID string, userID string, limit int, offset int) []*thunderdome.Team
	DepartmentTeamCreate(ctx context.Context, departmentID string, teamName string, color string) (*thunderdome.Team, error)
	DepartmentUserList(ctx context.Context, departmentID string, limit int, offset int) []*thunderdome.DepartmentUser
	DepartmentUpdateUser(ctx context.Context, departmentID string, userID string, Role string, title *string, notes *string) (string, error)
	DepartmentRemoveUser(ctx context.Context, departmentID string, userID string) error
	DepartmentDelete(ctx context.Context, departmentID string) error
	DepartmentInviteUser(ctx context.Context, deptID string, email string, role string) (string, error)
	DepartmentGetUserInvites(ctx context.Context, deptID string) ([]thunderdome.DepartmentUserInvite, error)
	DepartmentRenewUserInvite(ctx context.Context, deptID string, inviteID string) (thunderdome.DepartmentUserInvite, error)
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)

	DepartmentUserRole(ctx context.Context, userID string, orgID string, departmentID string) (string, string, error)
	OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error)
	OrganizationAddUser(ctx context.Context, orgID string, userID string, Role string) (string, error)
	OrganizationDeleteUserInvite(ctx context.Context, orgID string, inviteID string) error
	DepartmentGetByID(ctx context.Context, departmentID string) (*thunderdome.Department, error)
	DepartmentAddUser(ctx context.Context, departmentID string, userID string, Role string) (string, error)
	DepartmentDeleteUserInvite(ctx context.Context, departmentID string, inviteID string) error
}

// TeamDataSvc is what these handlers need of it
type TeamDataSvc interface {
	TeamListByUser(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserTeam
	TeamListByUserNonOrg(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserTeam
	TeamCreate(ctx context.Context, userID string, teamName string, color string) (*thunderdome.Team, error)
	TeamUpdate(ctx context.Context, teamID string, teamName string, color string) (*thunderdome.Team, error)
	TeamUpdateCheckinTimezone(ctx context.Context, teamID string, timezone string) error
	TeamUserList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.TeamUser, int, error)
	TeamUpdateUser(ctx context.Context, teamID string, userID string, role string, title *string, notes *string) (string, error)
	TeamSetUserDisabled(ctx context.Context, actorID string, teamID string, userID string, disabled bool) error
	TeamRemoveUser(ctx context.Context, teamID string, userID string) error
	TeamInviteUser(ctx context.Context, teamID string, Email string, role string) (string, error)
	TeamGetUserInvites(ctx context.Context, teamId string) ([]thunderdome.TeamUserInvite, error)
	TeamRenewUserInvite(ctx context.Context, teamID string, inviteID string) (thunderdome.TeamUserInvite, error)
	TeamPokerList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.Poker, int)
	TeamRemovePoker(ctx context.Context, teamID string, pokerID string) error
	TeamDelete(ctx context.Context, teamID string) error
	TeamRetroList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.Retro, int)
	TeamRemoveRetro(ctx context.Context, teamID string, retroID string) error
	TeamStoryboardList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.Storyboard, int)
	TeamRemoveStoryboard(ctx context.Context, teamID string, storyboardID string) error
	GetTeamMetrics(ctx context.Context, teamID string) (*thunderdome.TeamMetrics, error)
	TeamAddUser(ctx context.Context, teamID string, userID string, role string) (string, error)
	TeamDeleteUserInvite(ctx context.Context, teamID string, inviteID string) error
	TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error)
}

// EmailSvc is what these handlers need of it
type EmailSvc interface {
	SendTeamInvite(TeamName string, userEmail string, code string) error
	SendOrganizationInvite(organizationName string, userEmail string, code string) error
	SendDepartmentInvite(organizationName string, departmentName string, userEmail string, code string) error
}

// DirectoryDataSvc is what these handlers need of it
type DirectoryDataSvc interface {
	OrganizationPeopleExport(ctx context.Context, organizationID string) (*thunderdome.OrganizationPeople, error)
	DirectoryProfileGet(ctx context.Context, userID string) (*thunderdome.DirectoryProfile, error)
	DirectoryProfileSave(ctx context.Context, userID string, profile *thunderdome.DirectoryProfile) error
	DirectoryPage(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.DirectoryFilter) ([]*thunderdome.DirectoryEntry, int, error)
	DirectorySkills(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.DirectorySkillFilter) ([]*thunderdome.DirectorySkill, int, error)
	DirectorySkillMatrix(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.SkillMatrixFilter) (*thunderdome.SkillMatrix, error)
	DirectoryFilterOptions(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool) (*thunderdome.DirectoryFilterOptions, error)
	OrganizationTreeBranch(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, parent string, offset int) (*thunderdome.OrganizationTreeBranch, error)
	OrganizationTreePath(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, userID string) ([]string, error)
	DirectoryProfileContext(ctx context.Context, userID string) (*thunderdome.DirectoryProfileContext, error)
	OrganizationProfileSettings(ctx context.Context, organizationID string, viewerID string) (*thunderdome.OrganizationProfileSettings, error)
	OrganizationProfileSettingsSave(ctx context.Context, organizationID string, enabled bool, reviewMonths int) error
	OrganizationProfileCompletion(ctx context.Context, organizationID string) (*thunderdome.OrganizationProfileCompletion, error)
	MemberProfileGet(ctx context.Context, organizationID string, userID string, viewerID string, globalAdmin bool) (*thunderdome.MemberProfile, error)
	MemberProfileSave(ctx context.Context, organizationID string, userID string, update thunderdome.MemberProfileUpdate) error
	MemberProfileCopyAccount(ctx context.Context, organizationID string, userID string) error
	MemberProfileStartDateSet(ctx context.Context, organizationID string, userID string, date string) error
	MemberProfileSectionRemove(ctx context.Context, organizationID string, actorID string, userID string, section string) error
}

// EntityLogoDataSvc is what these handlers need of it
type EntityLogoDataSvc interface {
	SetLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string, logo thunderdome.EntityLogo) (int64, error)
	GetLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string) (*thunderdome.EntityLogo, error)
	DeleteLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string) error
}

// InviteCodeDataSvc is what these handlers need of it
type InviteCodeDataSvc interface {
	InviteCodeIssue(ctx context.Context, kind string, inviteID string) (string, error)
	InviteSendQueue(ctx context.Context, kind string, inviteID string, reason string) error
	InviteSendGone(ctx context.Context, kind string, inviteID string) error
	InviteCodeResolve(ctx context.Context, kind string, code string) (string, error)
	InviteCodeVerifyEmail(ctx context.Context, userID string, email string) error
}

// OrganizationRoleDataSvc is what these handlers need of it
type OrganizationRoleDataSvc interface {
	OrganizationRoleList(ctx context.Context, organizationID string, filter ...thunderdome.OrganizationRoleFilter) ([]*thunderdome.OrganizationRole, error)
	OrganizationRoleMerge(ctx context.Context, actorID string, role *thunderdome.OrganizationRole, preview bool) (*thunderdome.OrganizationRoleMergeResult, error)
	DepartmentUserRoleSet(ctx context.Context, actorID string, organizationID string, departmentID string, userID string, roleIDs []string) error
	OrganizationRoleCreate(ctx context.Context, actorID string, role *thunderdome.OrganizationRole) error
	OrganizationRoleUpdate(ctx context.Context, actorID string, role *thunderdome.OrganizationRole) error
	OrganizationRoleDelete(ctx context.Context, actorID string, organizationID string, roleID string, replacementRoleID string, scope ...string) error
	OrganizationRoleReorder(ctx context.Context, actorID string, organizationID string, roleIDs []string) error
	OrganizationStructureSettings(ctx context.Context, organizationID string) (*thunderdome.OrganizationStructureSettings, error)
	OrganizationStructureSet(ctx context.Context, actorID string, organizationID string, settings thunderdome.OrganizationStructureSettings) error
	OrganizationReportingImport(ctx context.Context, actorID string, organizationID string, rows []thunderdome.OrganizationReportingRow, preview bool) (*thunderdome.OrganizationImportResult, error)
	OrganizationReportingExport(ctx context.Context, organizationID string) ([]string, []thunderdome.OrganizationReportingRow, error)
	OrganizationContactFieldList(ctx context.Context, organizationID string) ([]*thunderdome.ContactField, error)
	OrganizationContactFieldSave(ctx context.Context, field *thunderdome.ContactField) error
	OrganizationContactFieldDelete(ctx context.Context, organizationID string, fieldID string) error
	OrganizationContactFieldReorder(ctx context.Context, organizationID string, fieldIDs []string) error
	OrganizationMemberContacts(ctx context.Context, organizationID string, userID string, admin bool) (*thunderdome.MemberContacts, error)
	OrganizationMemberContactsSave(ctx context.Context, actorID string, organizationID string, userID string, admin bool, update thunderdome.MemberContactUpdate) error
	OrganizationReportingSuggestions(ctx context.Context, organizationID string) ([]*thunderdome.OrganizationReportingSuggestion, error)
	OrganizationStructureLog(ctx context.Context, organizationID string, viewerID string, admin bool) ([]*thunderdome.OrganizationStructureLogEntry, error)
	OrganizationReportingList(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) ([]*thunderdome.OrganizationReportingLink, error)
	OrganizationReportingAdd(ctx context.Context, actorID string, organizationID string, userIDs []string, leadID string, roleID string, primary bool, scope ...string) error
	OrganizationReportingSetPrimary(ctx context.Context, actorID string, organizationID string, linkID string, scope ...string) error
	OrganizationReportingSetReviewHistory(ctx context.Context, actorID string, organizationID string, linkID string, granted bool) error
	OrganizationReportingEnd(ctx context.Context, actorID string, organizationID string, linkID string, scope ...string) error
	OrganizationUserRoleList(ctx context.Context, organizationID string, scope ...string) ([]*thunderdome.OrganizationUserRole, error)
	OrganizationUserRoleSet(ctx context.Context, actorID string, organizationID string, userID string, roleIDs []string, primaryRoleID string, fillTitle bool) error
}

// OnboardingDataSvc is what these handlers need of it
type OnboardingDataSvc interface {
	OnboardingTemplateList(ctx context.Context, owner thunderdome.OnboardingOwner) ([]*thunderdome.OnboardingTemplate, error)
	OnboardingTemplatesForTeam(ctx context.Context, teamID string) ([]*thunderdome.OnboardingTemplate, error)
	OnboardingTemplateCreate(ctx context.Context, owner thunderdome.OnboardingOwner, input thunderdome.OnboardingTemplateInput) (*thunderdome.OnboardingTemplate, error)
	OnboardingTemplateUpdate(ctx context.Context, owner thunderdome.OnboardingOwner, templateID string, input thunderdome.OnboardingTemplateInput) (*thunderdome.OnboardingTemplate, error)
	OnboardingTemplateDelete(ctx context.Context, owner thunderdome.OnboardingOwner, templateID string) error
	OnboardingList(ctx context.Context, teamID string, userID string, all bool) ([]*thunderdome.Onboarding, error)
	OnboardingListForUser(ctx context.Context, userID string) ([]*thunderdome.Onboarding, error)
	OnboardingGet(ctx context.Context, teamID string, onboardingID string) (*thunderdome.Onboarding, error)
	OnboardingStart(ctx context.Context, teamID string, startedBy string, input thunderdome.OnboardingStartInput) (*thunderdome.Onboarding, error)
	OnboardingSetStep(ctx context.Context, teamID string, onboardingID string, stepID string, done bool, userID string) (*thunderdome.Onboarding, error)
	OnboardingSetStepWorkItem(ctx context.Context, onboardingID string, stepID string, projectID string, itemID string) error
	OnboardingDelete(ctx context.Context, teamID string, onboardingID string) error
}

// ProjectDataSvc is what these handlers need of it
type ProjectDataSvc interface {
	// Member-related operations
	IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error)
}

// WorkItemDataSvc is what these handlers need of it
type WorkItemDataSvc interface {
	GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error)
	CreateItem(ctx context.Context, projectID string, userID string, input thunderdome.ItemInput) (*thunderdome.Item, error)
}

// UserDataSvc is what these handlers need of it
type UserDataSvc interface {
	GetUserByEmail(ctx context.Context, email string) (*thunderdome.User, error)
}

// OrgSSODataSvc is what these handlers need of it
type OrgSSODataSvc interface {
	RevokeMemberAccess(ctx context.Context, orgID string, userID string, actorID string) (bool, error)
}

// OrganizationWebhookDataSvc is what these handlers need of it
type OrganizationWebhookDataSvc interface {
	ListOrganizationWebhooks(ctx context.Context, organizationID string) ([]*thunderdome.ProjectWebhook, error)
	CreateOrganizationWebhook(ctx context.Context, organizationID string, userID string, url string, events []string) (*thunderdome.ProjectWebhook, error)
	UpdateOrganizationWebhook(ctx context.Context, organizationID string, webhookID string, url string, events []string, active bool) (*thunderdome.ProjectWebhook, error)
	DeleteOrganizationWebhook(ctx context.Context, organizationID string, webhookID string) error
	RotateOrganizationWebhookSecret(ctx context.Context, organizationID string, webhookID string) (*thunderdome.ProjectWebhook, error)
	PingOrganizationWebhook(ctx context.Context, organizationID string, webhookID string) error
	ListOrganizationWebhookDeliveries(ctx context.Context, organizationID string, webhookID string, limit int, offset int) ([]*thunderdome.WebhookDelivery, int, error)
	RedeliverOrganizationWebhook(ctx context.Context, organizationID string, webhookID string, deliveryID string) error
}

// RetroDataSvc is what these handlers need of it
type RetroDataSvc interface {
	GetTeamRetroActions(teamID string, limit int, offset int, completed bool, excludeRetroID string) ([]*thunderdome.RetroAction, int, error)
}

// UserTitleDataSvc is what these handlers need of it
type UserTitleDataSvc interface {
	UserTitleList(ctx context.Context, organizationID string, departmentID string, teamID string) ([]*thunderdome.UserTitle, error)
	UserTitleCreate(ctx context.Context, title *thunderdome.UserTitle) error
	UserTitleUpdate(ctx context.Context, title *thunderdome.UserTitle) error
	UserTitleDelete(ctx context.Context, organizationID string, titleID string) error
}

// AuthDataSvc is what inviting needs of it
type AuthDataSvc interface {
	HasGoogleAccount(ctx context.Context, email string) (bool, error)
}

// NotificationDataSvc is what these handlers need of it
type NotificationDataSvc interface {
	NotifyAddedToTeam(ctx context.Context, teamID string, userID string) error
}
