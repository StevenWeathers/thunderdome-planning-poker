package storyboardapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// StoryboardDataSvc is what storyboards need of it
type StoryboardDataSvc interface {
	GetStoryboardShare(ctx context.Context, storyboardID string) (string, *thunderdome.ShareLock, error)
	CreateStoryboardShare(ctx context.Context, storyboardID string) (token string, replaced bool, err error)
	DeleteStoryboardShare(ctx context.Context, storyboardID string) (bool, error)
	GetSharedStoryboard(ctx context.Context, token string) (*thunderdome.SharedStoryboard, error)
	CreateStoryboard(ctx context.Context, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error)
	TeamCreateStoryboard(ctx context.Context, TeamID string, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error)
	GetStoryboardEstimationScales(ctx context.Context, storyboardID string, subscriptionsEnabled bool) ([]*thunderdome.EstimationScale, error)
	ConfirmStoryboardEstimationScale(ctx context.Context, teamID string, organizationID string, scaleID string, subscriptionsEnabled bool) error
	GetStoryboardByID(storyboardID string, userID string) (*thunderdome.Storyboard, error)
	GetStoryboardsByUser(userID string, limit int, offset int) ([]*thunderdome.Storyboard, int, error)
	ConfirmStoryboardFacilitator(storyboardID string, userID string) error
	GetStoryboards(limit int, offset int) ([]*thunderdome.Storyboard, int, error)
	GetActiveStoryboards(limit int, offset int) ([]*thunderdome.Storyboard, int, error)
	GetStoryboardUserActiveStatus(storyboardID string, userID string) error
	DeleteStoryboard(storyboardID string, userID string) error
	AddStoriesToGame(ctx context.Context, storyboardID string, pokerID string, storyIDs []string, link string) (int, error)
	GetStoryboardEvents(ctx context.Context, storyboardID string, viewerID string, limit int, offset int) ([]*thunderdome.StoryboardEvent, error)
	GetStoryboardMentionable(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardMentionable, error)
	ImportStoryboardRows(ctx context.Context, storyboardID string, userID string, rows []thunderdome.StoryboardImportRow, dryRun bool) (*thunderdome.StoryboardImportResult, error)
	DuplicateStoryboard(ctx context.Context, sourceID string, ownerID string, name string, teamID string) (*thunderdome.Storyboard, error)
	GetStoryboardTransferTargets(ctx context.Context, userID string) ([]*thunderdome.StoryboardTransferTarget, error)
	TransferStoryboardStories(ctx context.Context, sourceID string, targetID string, goalID string, columnID string, storyIDs []string, move bool, userID string) (*thunderdome.StoryboardTransferResult, error)
	GetStoryboardArchive(ctx context.Context, storyboardID string, viewerID string) ([]*thunderdome.StoryboardArchivedStory, error)
	CreateStoryboardSnapshot(ctx context.Context, storyboardID string, userID string, name string) (*thunderdome.StoryboardSnapshot, error)
	GetStoryboardSnapshots(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardSnapshot, error)
	DeleteStoryboardSnapshot(ctx context.Context, storyboardID string, snapshotID string) error
	RestoreStoryboardSnapshot(ctx context.Context, storyboardID string, snapshotID string) (string, error)
	StoryHiddenFrom(ctx context.Context, storyboardID string, storyID string, userID string) (bool, error)
	GetStoryboardOwnership(ctx context.Context, storyboardID string) (string, string, error)
	ListStoryAttachments(ctx context.Context, storyboardID string, storyID string) ([]*thunderdome.ItemAttachment, int64, error)
	CreateStoryAttachment(ctx context.Context, storyboardID string, storyID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	GetStoryAttachment(ctx context.Context, storyboardID string, storyID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteStoryAttachment(ctx context.Context, storyboardID string, storyID string, attachmentID string, userID string, isFacilitator bool) error
}

// PokerDataSvc is what storyboards need of it
type PokerDataSvc interface {
	// CreateGame creates a new Planning Poker game
	CreateGame(ctx context.Context, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// TeamCreateGame creates a new Planning Poker game for a team
	TeamCreateGame(ctx context.Context, teamID string, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// GetGameByID retrieves a Planning Poker game by its ID
	GetGameByID(pokerID string, userID string) (*thunderdome.Poker, error)
	// DeleteGame deletes a Planning Poker game
	DeleteGame(pokerID string) error
	// GetDefaultPublicEstimationScale retrieves the default public estimation scale
	GetDefaultPublicEstimationScale(ctx context.Context) (*thunderdome.EstimationScale, error)
	// GetEstimationScale retrieves an estimation scale by its ID
	GetEstimationScale(ctx context.Context, scaleID string) (*thunderdome.EstimationScale, error)
}

// StoryboardTemplateDataSvc is what storyboards need of it
type StoryboardTemplateDataSvc interface {
	GetStoryboardTemplates(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.StoryboardTemplate, error)
	GetAvailableStoryboardTemplates(ctx context.Context, teamID string, subscriptionsEnabled bool) ([]*thunderdome.StoryboardTemplate, error)
	CreateStoryboardTemplateFromStoryboard(ctx context.Context, storyboardID string, template *thunderdome.StoryboardTemplate) error
	DeleteStoryboardTemplate(ctx context.Context, organizationID string, teamID string, templateID string) error
	ApplyStoryboardTemplate(ctx context.Context, storyboardID string, teamID string, templateID string, subscriptionsEnabled bool, useLegend bool) error
}

// ColorLegendTemplateDataSvc is what storyboards need of it
type ColorLegendTemplateDataSvc interface {
	GetColorLegendTemplatesByOrganization(ctx context.Context, organizationID string) ([]*thunderdome.ColorLegendTemplate, error)
	GetColorLegendTemplatesByTeam(ctx context.Context, teamID string) ([]*thunderdome.ColorLegendTemplate, error)
	CreateColorLegendTemplate(ctx context.Context, template *thunderdome.ColorLegendTemplate) (*thunderdome.ColorLegendTemplate, error)
	UpdateOrganizationColorLegendTemplate(ctx context.Context, template *thunderdome.ColorLegendTemplate) (*thunderdome.ColorLegendTemplate, error)
	UpdateTeamColorLegendTemplate(ctx context.Context, template *thunderdome.ColorLegendTemplate) (*thunderdome.ColorLegendTemplate, error)
	DeleteOrganizationColorLegendTemplate(ctx context.Context, organizationID string, templateID string) error
	DeleteTeamColorLegendTemplate(ctx context.Context, teamID string, templateID string) error
}

// TeamDataSvc is what storyboards need of it
type TeamDataSvc interface {
	TeamUserRoleByUserID(ctx context.Context, userID string, teamID string) (string, error)
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
}

// ProjectDataSvc is what storyboards need of it
type ProjectDataSvc interface {
	// Project associated Storyboards
	AssociateStoryboard(ctx context.Context, projectID string, storyboardID string) error

	// Project associated Poker Games
	AssociatePoker(ctx context.Context, projectID string, pokerID string) error
}

// SubscriptionDataSvc is what storyboards need of it
type SubscriptionDataSvc interface {
	CheckActiveSubscriber(ctx context.Context, userID string) error
}
