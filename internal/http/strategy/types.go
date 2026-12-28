package strategy

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GoalDataSvc keeps personal goals
type GoalDataSvc interface {
	// Personal goals: each is its owner's to change, and seen by those they report to and whom they share it with
	GoalOrganizations(ctx context.Context, userID string) ([]*thunderdome.GoalOrganization, error)
	Goals(ctx context.Context, readerID string, orgID string, userID string) ([]*thunderdome.Goal, error)
	Goal(ctx context.Context, readerID string, orgID string, goalID string) (*thunderdome.GoalDetail, error)
	CreateGoal(ctx context.Context, userID string, orgID string, input thunderdome.GoalInput, mayLink bool) (string, error)
	UpdateGoal(ctx context.Context, userID string, orgID string, goalID string, input thunderdome.GoalInput, mayLink bool) error
	DeleteGoal(ctx context.Context, userID string, orgID string, goalID string) error
	CheckInGoal(ctx context.Context, userID string, orgID string, goalID string, checkIn thunderdome.ObjectiveCheckIn) error
	SaveGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string,
		input thunderdome.KeyResultInput) error
	DeleteGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string) error
	GoalObjectives(ctx context.Context, userID string, orgID string) ([]*thunderdome.GoalObjective, error)
	ReviewGoals(ctx context.Context, userID string, pairingID string) ([]*thunderdome.Goal, error)
}

// ObjectiveDataSvc represents the interface for the objectives and key results of teams, departments and organizations
type ObjectiveDataSvc interface {
	ListObjectives(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, filter thunderdome.ObjectiveFilter) ([]*thunderdome.Objective, error)
	ListParentOptions(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer) ([]*thunderdome.Objective, error)
	GetObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string) (*thunderdome.ObjectiveDetail, error)
	CreateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, input thunderdome.ObjectiveInput) (*thunderdome.Objective, error)
	UpdateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, input thunderdome.ObjectiveInput) (*thunderdome.Objective, error)
	DeleteObjective(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string) error
	CheckIn(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, checkIn thunderdome.ObjectiveCheckIn) (*thunderdome.ObjectiveUpdate, error)
	AddKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, input thunderdome.KeyResultInput) (*thunderdome.ObjectiveKeyResult, error)
	UpdateKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string, input thunderdome.KeyResultInput) (*thunderdome.ObjectiveKeyResult, error)
	DeleteKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string) error
	ListCandidates(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, keyResultID string, text string) ([]thunderdome.ObjectiveRelated, error)
	AddRelated(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, keyResultID string, targetID string) error
	RemoveRelated(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string, targetID string) error
	ListItemObjectives(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.Objective, error)
}

// InitiativeDataSvc represents the interface for the initiatives and planning board of teams, departments and
// organizations
type InitiativeDataSvc interface {
	ListItemInitiatives(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.Initiative, error)
	ListInitiatives(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, filter thunderdome.InitiativeFilter) ([]*thunderdome.Initiative, error)
	GetInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string) (*thunderdome.InitiativeDetail, error)
	CreateInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, input thunderdome.InitiativeInput) (*thunderdome.Initiative, error)
	UpdateInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, input thunderdome.InitiativeInput) (*thunderdome.Initiative, error)
	DeleteInitiative(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string) error
	ListInitiativeCandidates(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, text string) ([]thunderdome.InitiativeItem, error)
	AddInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string) error
	PlaceInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string) error
	RemoveInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string, itemID string) error
	PlaceInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, teamID string) error
	ListInitiativeRisks(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string) ([]*thunderdome.RiskRef, error)
	LinkInitiativeRisk(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, riskID string) error
	UnlinkInitiativeRisk(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, riskID string) error
	RemoveInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string, teamID string) error
	GetInitiativePlan(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, periodFrom string, periodTo string) (*thunderdome.InitiativePlan, error)
}
