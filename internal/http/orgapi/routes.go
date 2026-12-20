package orgapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {
	s.registerTeamPathRoutes(router, prefix)
	orgPath := prefix + "/api/organizations/{orgId}"
	profilePath := orgPath + "/users/{userId}/profile"
	router.Handle("GET "+prefix+"/api/users/{userId}/directory-profile", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleDirectoryProfileGet()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/directory-profile", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleDirectoryProfileSave()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/organizations", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetOrganizationsByUser())))
	router.Handle("POST "+prefix+"/api/users/{userId}/organizations", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleCreateOrganization())))
	router.Handle("GET "+prefix+"/api/users/{userId}/teams", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetTeamsByUser())))
	router.Handle("POST "+prefix+"/api/users/{userId}/teams", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleCreateTeam())))
	router.Handle("GET "+prefix+"/api/users/{userId}/teams-non-org", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetTeamsByUserNonOrg())))
	// org
	router.Handle("GET "+prefix+"/api/organizations/{orgId}", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleDeleteOrganization())))
	router.Handle("GET "+orgPath+"/people/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleExportOrganizationPeople())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/metrics", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleOrganizationMetrics())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/your-place", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationPlace())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/needs-attention", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleGetOrganizationAttention())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/setup-checklist", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleGetOrganizationSetup())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/setup-checklist", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleDismissOrganizationSetup())))
	// org departments(s)
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationDepartments())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleCreateDepartment())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleDepartmentUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleDeleteDepartment())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleGetDepartmentUserInvites())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentInviteUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites/{inviteId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDeleteDepartmentUserInvite())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites/{inviteId}/resend", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleResendDepartmentUserInvite())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentUsers())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentAddUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentUpdateUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentRemoveUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentUserDisabled(true))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentUserDisabled(false))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentTeams())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleCreateDepartmentTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleDepartmentTeamByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleTeamUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDeleteTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleGetTeamUserInvites()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamInviteUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites/{inviteId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleDeleteTeamUserInvite()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites/{inviteId}/resend", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleResendTeamUserInvite()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamUsers())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleDepartmentTeamAddUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUpdateUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUserDisabled(true)))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUserDisabled(false)))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkin-timezone", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamCheckinTimezoneUpdate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/metrics", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamMetrics())))
	// org teams
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationTeams())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleCreateOrganizationTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetOrganizationTeamByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleTeamUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleDeleteTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleGetTeamUserInvites()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamInviteUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites/{inviteId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleDeleteTeamUserInvite()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites/{inviteId}/resend", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleResendTeamUserInvite()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamUsers())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleOrganizationTeamAddUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUpdateUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUserDisabled(true)))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUserDisabled(false)))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkin-timezone", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamCheckinTimezoneUpdate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/metrics", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamMetrics())))
	// member titles
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/user-titles", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetUserTitles())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/user-titles", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleUserTitleCreate())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/user-titles/{titleId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleUserTitleUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/user-titles/{titleId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleUserTitleDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/user-titles", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetUserTitles())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/user-titles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetUserTitles())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/user-titles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetUserTitles())))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/user-titles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetUserTitles())))
	// organization roles
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/roles", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationRoles()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/roles", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationRoleCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/roles/order", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationRoleReorder()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/roles/{roleId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationRoleUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/roles/{roleId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationRoleDelete()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/user-roles", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationUserRoles()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}/roles", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationUserRolesSet()))))
	// reporting lines
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/structure", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationStructure())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/structure", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleSetOrganizationStructure())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/structure-log", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationStructureLog()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/reporting-links", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationReporting()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/reporting-links", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingAdd()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}/primary", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingPrimary()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingEnd()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}/review-history", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingReviewHistory()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}/review-history", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingReviewHistory()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/reporting-links/import", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingImport()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/reporting-links/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationReportingExport()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/reporting-links/suggestions", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleGetOrganizationReportingSuggestions()))))
	// department roles
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.OrgStructureEnabled(s.handleGetDepartmentRoles()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentRoleCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles/{roleId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentRoleUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles/{roleId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentRoleDelete()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/user-roles", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.OrgStructureEnabled(s.handleGetDepartmentUserRoles()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}/roles", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentUserRolesSet()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.OrgStructureEnabled(s.handleGetDepartmentReporting()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentReportingAdd()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links/{linkId}/primary", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentReportingPrimary()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links/{linkId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleDepartmentReportingEnd()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/roles/merge", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleOrganizationRoleMerge()))))
	// contact details, kept when roles and reporting lines are switched off
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/contact-fields", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetContactFields())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/contact-fields", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleContactFieldCreate())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/contact-fields/order", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleContactFieldReorder())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/contact-fields/{fieldId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleContactFieldUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/contact-fields/{fieldId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleContactFieldDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/users/{userId}/contacts", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetMemberContacts())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}/contacts", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleSetMemberContacts())))
	router.Handle("GET "+orgPath+"/profile-settings", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetProfileSettings())))
	router.Handle("PUT "+orgPath+"/profile-settings", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleSetProfileSettings())))
	router.Handle("GET "+orgPath+"/profile-completion", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleGetProfileCompletion()))))
	// the skill catalog is behind the same switch as profiles
	router.Handle("GET "+orgPath+"/skills", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetOrganizationSkills())))))
	router.Handle("POST "+orgPath+"/skills", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleCreateOrganizationSkill())))))
	// certifications and training are behind the same switch
	router.Handle("GET "+orgPath+"/credentials", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetOrganizationCredentials())))))
	router.Handle("POST "+orgPath+"/credentials", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleCreateOrganizationCredential()))))
	router.Handle("PUT "+orgPath+"/credentials/{credentialId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleUpdateOrganizationCredential()))))
	router.Handle("DELETE "+orgPath+"/credentials/{credentialId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleDeleteOrganizationCredential()))))
	router.Handle("POST "+profilePath+"/credentials", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleAddMemberCredential())))))
	router.Handle("PUT "+profilePath+"/credentials/{recordId}", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleUpdateMemberCredential())))))
	router.Handle("DELETE "+profilePath+"/credentials/{recordId}", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleDeleteMemberCredential())))))
	router.Handle("PUT "+profilePath+"/credentials/{recordId}/verification", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleVerifyMemberCredential()))))
	router.Handle("POST "+orgPath+"/skills/import", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleImportOrganizationSkills()))))
	router.Handle("GET "+orgPath+"/skills/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleExportOrganizationSkills()))))
	router.Handle("GET "+orgPath+"/certification-records/expiring", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleGetExpiringCredentials()))))
	router.Handle("POST "+orgPath+"/certification-records/import", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleImportCredentialRecords()))))
	router.Handle("GET "+orgPath+"/certification-records/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleExportCredentialRecords()))))
	router.Handle("PUT "+orgPath+"/skill-settings", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleSetSkillSettings()))))
	router.Handle("GET "+orgPath+"/skills/{skillId}", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetOrganizationSkill())))))
	router.Handle("GET "+orgPath+"/skills/{skillId}/people", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetOrganizationSkillPeople())))))
	router.Handle("PUT "+orgPath+"/skill-categories", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleRenameSkillCategory()))))
	router.Handle("POST "+orgPath+"/skills/starter", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleAddStarterSkills()))))
	router.Handle("PUT "+orgPath+"/skills/{skillId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleUpdateOrganizationSkill()))))
	router.Handle("DELETE "+orgPath+"/skills/{skillId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleRejectOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/approve", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleApproveOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/retire", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleRetireOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/restore", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleRestoreOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/merge", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleMergeOrganizationSkill()))))
	router.Handle("GET "+profilePath, s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetMemberProfile())))))
	router.Handle("PUT "+profilePath, s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleSaveMemberProfile())))))
	router.Handle("POST "+profilePath+"/copy-account", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleCopyAccountProfile())))))
	router.Handle("PUT "+profilePath+"/start-date", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleSetProfileStartDate()))))
	router.Handle("POST "+profilePath+"/skills", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleSetMemberSkill())))))
	router.Handle("DELETE "+profilePath+"/skills/{skillId}", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleRemoveMemberSkill())))))
	router.Handle("DELETE "+profilePath+"/{section}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.orgProfilesEnabled(s.handleRemoveProfileSection()))))
	// org chart
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/tree", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/tree/path", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTreePath()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/tree", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/tree/path", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTreePath()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/directory/tree", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/directory/tree/path", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTreePath()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/directory/tree", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/directory/tree/path", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.OrgStructureEnabled(s.handleGetOrganizationTreePath()))))
	// the skills matrix, exported by organization admins only
	router.Handle("GET "+prefix+"/api/organizations/{orgId}"+"/directory/matrix", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}"+"/directory/matrix/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleExportSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}"+"/directory/matrix", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}"+"/directory/matrix/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleExportSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}"+"/directory/matrix", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}"+"/directory/matrix/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleExportSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}"+"/directory/matrix", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}"+"/directory/matrix/export", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.Guard.RegisteredUserOnly(s.orgProfilesEnabled(s.handleExportSkillMatrix())))))
	// people directory
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetDirectory())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/skills", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetDirectorySkills())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/filters", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetDirectoryFilters())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDirectory())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/skills", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDirectorySkills())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/filters", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDirectoryFilters())))
	// org users
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/users", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationUsers())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationUpdateUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/users/{userId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationRemoveUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationUserDisabled(true))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationUserDisabled(false))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/invites", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleGetOrganizationUserInvites())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/invites", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationInviteUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/invites/{inviteId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleDeleteOrganizationUserInvite())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/invites/{inviteId}/resend", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleResendOrganizationUserInvite())))
	// teams(s)
	router.Handle("GET "+prefix+"/api/teams/{teamId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamByUser())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUpdate()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleDeleteTeam()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/invites", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleGetTeamUserInvites()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/invites", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamInviteUser()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/invites/{inviteId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleDeleteTeamUserInvite()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/invites/{inviteId}/resend", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleResendTeamUserInvite()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/users", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamUsers())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/users/{userId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUpdateUser()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/users/{userId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveUser()))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUserDisabled(true)))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/users/{userId}/disabled", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamUserDisabled(false)))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkin-timezone", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamCheckinTimezoneUpdate()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/metrics", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamMetrics())))
	router.Handle("GET "+prefix+"/api/users/{userId}/onboarding", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetUserOnboardings()))))
}

// registerTeamPathRoutes adds the routes a team has under each of its paths, and those of onboarding checklists
func (s *Service) registerTeamPathRoutes(router *http.ServeMux, prefix string) {
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		router.Handle("GET "+prefix+teamPath+"/directory", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetDirectory())))
		router.Handle("GET "+prefix+teamPath+"/directory/skills", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetDirectorySkills())))
		router.Handle("GET "+prefix+teamPath+"/directory/filters", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetDirectoryFilters())))
	}
	// onboarding checklists. Templates belong to an organization, department or team and their admins change them,
	// those started for a member of a team are followed by the member, their buddy and the team's admins.
	onboardingTemplateRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
		write func(http.HandlerFunc) http.HandlerFunc,
	) {
		router.Handle("GET "+path, read(s.handleGetOnboardingTemplates(pathName)))
		router.Handle("POST "+path, write(s.handleOnboardingTemplateCreate(pathName)))
		router.Handle("PUT "+path+"/{templateId}", write(s.handleOnboardingTemplateUpdate(pathName)))
		router.Handle("DELETE "+path+"/{templateId}", write(s.handleOnboardingTemplateDelete(pathName)))
	}
	onboardingTemplateRoutes(prefix+"/api/organizations/{orgId}/onboarding/templates", "orgId",
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgUserOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) })
	onboardingTemplateRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/onboarding/templates",
		"departmentId",
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentUserOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) })
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		onboardingTemplateRoutes(prefix+teamPath+"/onboarding/templates", "teamId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.TeamUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
			})
		path := prefix + teamPath + "/onboarding"
		router.Handle("GET "+path, s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetOnboardings())))
		router.Handle("POST "+path, s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleOnboardingStart()))))
		router.Handle("PUT "+path+"/{onboardingId}/steps/{stepId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleOnboardingStepDone())))
		router.Handle("DELETE "+path+"/{onboardingId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleOnboardingDelete()))))
	}
}

// RegisterTeamPokerRoutes adds the routes of a team's Planning Poker games
func (s *Service) RegisterTeamPokerRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/battles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamPokerGames())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/battles/{battleId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemovePokerGame()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/battles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamPokerGames())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/battles/{battleId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemovePokerGame()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/battles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamPokerGames())))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/battles/{battleId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemovePokerGame()))))
}

// RegisterTeamRetroRoutes adds the routes of a team's retros and their actions
func (s *Service) RegisterTeamRetroRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retros", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamRetros())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retros/{retroId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveRetro()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-actions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamRetroActions())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retros", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamRetros())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-actions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamRetroActions())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retros/{retroId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveRetro()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/retros", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamRetros())))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/retros/{retroId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveRetro()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-actions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamRetroActions())))
}

// RegisterTeamStoryboardRoutes adds the routes of a team's storyboards
func (s *Service) RegisterTeamStoryboardRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboards", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamStoryboards())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboards/{storyboardId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveStoryboard()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboards", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamStoryboards())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboards/{storyboardId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveStoryboard()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/storyboards", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamStoryboards())))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/storyboards/{storyboardId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamRemoveStoryboard()))))
}

// RegisterProjectLogoRoutes adds the routes of a project's logo, wrapped as the other project routes are
func (s *Service) RegisterProjectLogoRoutes(router *http.ServeMux, prefix string,
	projectUser func(http.HandlerFunc) http.HandlerFunc, projectAdmin func(http.HandlerFunc) http.HandlerFunc,
) {
	// a logo already uploaded stays readable and removable when uploads are turned off or the subscription ends
	router.Handle("GET "+prefix+"/api/projects/{projectId}/logo", projectUser(s.handleGetEntityLogoImage(thunderdome.EntityLogoProject)))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/logo", projectAdmin(s.handleEntityLogoDelete(thunderdome.EntityLogoProject)))
	if s.Config.FeatureLogoUploads {
		router.Handle("POST "+prefix+"/api/projects/{projectId}/logo", projectAdmin(s.handleEntityLogoUpload(thunderdome.EntityLogoProject)))
	}
}

// RegisterWebhookRoutes adds the routes of the outbound webhooks telling of an organization's people
func (s *Service) RegisterWebhookRoutes(router *http.ServeMux, prefix string) {
	s.organizationWebhookRoutes(router, prefix+"/api/organizations/{orgId}",
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) })
}
