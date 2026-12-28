package retroapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RetroDataSvc is what the retro handlers need of the data service
type RetroDataSvc interface {
	CreateRetro(ctx context.Context, ownerID, teamID string, retroName, joinCode, facilitatorCode string, maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, allowCumulativeVoting bool, hideVotesDuringVoting bool, skipPrimeDirective bool, templateID string, flow thunderdome.RetroFlowSettings) (*thunderdome.Retro, error)
	RetroGetByID(retroID string, userID string) (*thunderdome.Retro, error)
	RetroGetByUser(userID string, limit int, offset int) ([]*thunderdome.Retro, int, error)
	GetRetroMentionable(ctx context.Context, retroID string) ([]*thunderdome.RetroMentionable, error)
	GetRetroUserActiveStatus(retroID string, userID string) error
	GetRetros(limit int, offset int) ([]*thunderdome.Retro, int, error)
	GetActiveRetros(limit int, offset int) ([]*thunderdome.Retro, int, error)
	GetTeamRetroTrends(ctx context.Context, teamID string, limit int) (thunderdome.RetroTrends, error)
	GetTeamRetroFollowThrough(ctx context.Context, teamID string, query thunderdome.RetroFollowThroughQuery) (thunderdome.RetroFollowThrough, error)
	RetroConfirmFacilitator(retroID string, userID string) error
	GetUserRetroActions(userID string, teamID string, limit int, offset int, completed bool) ([]*thunderdome.RetroAction, int, error)
	RetroActionCommentAdd(retroID string, actionID string, userID string, comment string, parentID string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentEdit(retroID string, actionID string, commentID string, userID string, comment string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentDelete(retroID string, actionID string, commentID string, userID string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentReactionAdd(retroID string, actionID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentReactionDelete(retroID string, actionID string, commentID string, reactionID string, userID string) ([]*thunderdome.RetroAction, error)

	GetSettingsByOrganization(ctx context.Context, orgID string) (*thunderdome.RetroSettings, error)
	GetSettingsByDepartment(ctx context.Context, deptID string) (*thunderdome.RetroSettings, error)
	GetSettingsByTeam(ctx context.Context, teamID string) (*thunderdome.RetroSettings, error)
	CreateSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateOrganizationSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateDepartmentSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateTeamSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	DeleteSettings(ctx context.Context, id string) error
	GetSettingsByID(ctx context.Context, id string) (*thunderdome.RetroSettings, error)
}

// RetroTemplateDataSvc is what the retro handlers need of the data service
type RetroTemplateDataSvc interface {
	// GetPublicTemplates retrieves all public retro templates
	GetPublicTemplates(ctx context.Context) ([]*thunderdome.RetroTemplate, error)
	// GetTemplatesByOrganization retrieves all templates for a specific organization
	GetTemplatesByOrganization(ctx context.Context, organizationID string) ([]*thunderdome.RetroTemplate, error)
	// GetTemplatesByTeam retrieves all templates for a specific team
	GetTemplatesByTeam(ctx context.Context, teamID string) ([]*thunderdome.RetroTemplate, error)
	// GetTemplateByID retrieves a specific template by its ID
	GetTemplateByID(ctx context.Context, templateID string) (*thunderdome.RetroTemplate, error)
	// CreateTemplate creates a new retro template
	CreateTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// UpdateTemplate updates an existing retro template
	UpdateTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// DeleteTemplate deletes a retro template by its ID
	DeleteTemplate(ctx context.Context, templateID string) error
	// ListTemplates retrieves a paginated list of templates
	ListTemplates(ctx context.Context, limit int, offset int) ([]*thunderdome.RetroTemplate, int, error)
	// GetDefaultPublicTemplate retrieves the default public template
	GetDefaultPublicTemplate(ctx context.Context) (*thunderdome.RetroTemplate, error)
	// UpdateTeamTemplate updates an existing team retro template
	UpdateTeamTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// UpdateOrganizationTemplate updates an existing organization retro template
	UpdateOrganizationTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// DeleteOrganizationTemplate deletes an organization retro template by its ID
	DeleteOrganizationTemplate(ctx context.Context, orgID string, templateID string) error
	// DeleteTeamTemplate deletes a team retro template by its ID
	DeleteTeamTemplate(ctx context.Context, teamID string, templateID string) error
}

// RetroTagDataSvc is what the retro handlers need of the data service
type RetroTagDataSvc interface {
	GetRetroTags(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.RetroTag, error)
	CreateRetroTag(ctx context.Context, tag *thunderdome.RetroTag) error
	UpdateRetroTag(ctx context.Context, tag *thunderdome.RetroTag) error
	DeleteRetroTag(ctx context.Context, organizationID string, teamID string, tagID string) error
}

// ProjectDataSvc is what the retro handlers need of the data service
type ProjectDataSvc interface {
	// Project associated Retros
	AssociateRetro(ctx context.Context, projectID string, retroID string) error
	ListSprintChoices(ctx context.Context, viewerID string, teamID string, projectID string) ([]*thunderdome.SprintChoice, error)
	GetSprintChoice(ctx context.Context, sprintID string) (*thunderdome.SprintChoice, error)
	GetRetroSprint(ctx context.Context, retroID string) (*thunderdome.SprintChoice, bool, error)
	SetRetroSprint(ctx context.Context, retroID string, projectID string, sprintID string) error
}

// TeamDataSvc is what the retro handlers need of the data service
type TeamDataSvc interface {
	TeamUserRoleByUserID(ctx context.Context, userID string, teamID string) (string, error)
}
