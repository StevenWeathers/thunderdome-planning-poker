package pokerapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// PokerDataSvc is what Planning Poker needs of it
type PokerDataSvc interface {
	// SetAffinityStyle sets how an Affinity Estimation game is sorted
	SetAffinityStyle(ctx context.Context, pokerID string, style string) (*thunderdome.AffinityTurn, error)
	// GetImportedImage returns an image copied into a game
	GetImportedImage(ctx context.Context, pokerID string, imageID string) (*thunderdome.ProjectImage, error)
	// CopyGame creates a game for the user from an existing one, with its stories without points or all of them
	CopyGame(ctx context.Context, sourceID string, userID string, name string, allStories bool) (*thunderdome.Poker, error)
	// GetGamesByUser retrieves a list of Planning Poker games for a user
	GetGamesByUser(userID string, limit int, offset int) ([]*thunderdome.Poker, int, error)
	// GetUserActiveStatus retrieves the active status of a user in a Planning Poker game
	GetUserActiveStatus(pokerID string, userID string) error
	// AddFacilitatorsByEmail adds facilitators to a Planning Poker game by email
	AddFacilitatorsByEmail(ctx context.Context, pokerID string, facilitatorEmails []string) ([]string, error)
	// GetGames retrieves a list of Planning Poker games
	GetGames(limit int, offset int) ([]*thunderdome.Poker, int, error)
	// GetActiveGames retrieves a list of active Planning Poker games
	GetActiveGames(limit int, offset int) ([]*thunderdome.Poker, int, error)
	// GetEstimationScales retrieves a list of estimation scales
	GetEstimationScales(ctx context.Context, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// GetPublicEstimationScales retrieves a list of public estimation scales
	GetPublicEstimationScales(ctx context.Context, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// CreateEstimationScale creates a new estimation scale
	CreateEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// UpdateEstimationScale updates an existing estimation scale
	UpdateEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// DeleteEstimationScale deletes an estimation scale by its ID
	DeleteEstimationScale(ctx context.Context, scaleID string) error
	// GetPublicEstimationScale retrieves a public estimation scale by its ID
	GetPublicEstimationScale(ctx context.Context, id string) (*thunderdome.EstimationScale, error)
	// GetOrganizationEstimationScales retrieves a list of estimation scales for an organization
	GetOrganizationEstimationScales(ctx context.Context, orgID string, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// GetTeamEstimationScales retrieves a list of estimation scales for a team
	GetTeamEstimationScales(ctx context.Context, teamID string, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// DeleteOrganizationEstimationScale deletes an organization's estimation scale by its ID
	DeleteOrganizationEstimationScale(ctx context.Context, orgID string, scaleID string) error
	// DeleteTeamEstimationScale deletes a team's estimation scale by its ID
	DeleteTeamEstimationScale(ctx context.Context, teamID string, scaleID string) error
	// UpdateOrganizationEstimationScale updates an existing organization estimation scale
	UpdateOrganizationEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// UpdateTeamEstimationScale updates an existing team estimation scale
	UpdateTeamEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// GetSettingsByOrganization retrieves poker settings for an organization
	GetSettingsByOrganization(ctx context.Context, orgID string) (*thunderdome.PokerSettings, error)
	// GetSettingsByDepartment retrieves poker settings for a department
	GetSettingsByDepartment(ctx context.Context, deptID string) (*thunderdome.PokerSettings, error)
	// GetSettingsByTeam retrieves poker settings for a team
	GetSettingsByTeam(ctx context.Context, teamID string) (*thunderdome.PokerSettings, error)
	// CreateSettings creates poker settings for an organization or department or team
	CreateSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateOrganizationSettings updates existing organization poker settings
	UpdateOrganizationSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateDepartmentSettings updates existing department poker settings
	UpdateDepartmentSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateTeamSettings updates existing team poker settings
	UpdateTeamSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// DeleteSettings deletes poker settings by its ID
	DeleteSettings(ctx context.Context, id string) error
	// GetSettingsByID retrieves poker settings by its ID
	GetSettingsByID(ctx context.Context, id string) (*thunderdome.PokerSettings, error)
	// CreateGame creates a new Planning Poker game
	CreateGame(ctx context.Context, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// TeamCreateGame creates a new Planning Poker game for a team
	TeamCreateGame(ctx context.Context, teamID string, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// GetGameByID retrieves a Planning Poker game by its ID
	GetGameByID(pokerID string, userID string) (*thunderdome.Poker, error)
	// GetDefaultPublicEstimationScale retrieves the default public estimation scale
	GetDefaultPublicEstimationScale(ctx context.Context) (*thunderdome.EstimationScale, error)
	// GetEstimationScale retrieves an estimation scale by its ID
	GetEstimationScale(ctx context.Context, scaleID string) (*thunderdome.EstimationScale, error)
}

// IntegrationSvc is what Planning Poker needs of it
type IntegrationSvc interface {
	SetAllowWrite(ctx context.Context, actor integration.Actor, connectionID string, allow bool) (thunderdome.Connection, error)
	GameEstimates(ctx context.Context, pokerID string) (thunderdome.GameEstimates, error)
	SetSendEstimates(ctx context.Context, pokerID string, enabled bool) error
	QueueEstimate(ctx context.Context, pokerID string, userID string, storyID string) error
	EstimateFields(ctx context.Context, actor integration.Actor, pokerID string, storyID string) ([]thunderdome.EstimateField, string, error)
	SetEstimateField(ctx context.Context, actor integration.Actor, pokerID string, storyID string, fieldID string) error
}

// ProjectDataSvc is what Planning Poker needs of it
type ProjectDataSvc interface {
	// Project associated Poker Games
	AssociatePoker(ctx context.Context, projectID string, pokerID string) error
}
