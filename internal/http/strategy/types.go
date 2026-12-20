package strategy

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GoalReader reads personal goals, each as far as the reader may see it
type GoalReader interface {
	GoalOrganizations(ctx context.Context, userID string) ([]*thunderdome.GoalOrganization, error)
	Goals(ctx context.Context, readerID string, orgID string, userID string) ([]*thunderdome.Goal, error)
	Goal(ctx context.Context, readerID string, orgID string, goalID string) (*thunderdome.GoalDetail, error)
	ReviewGoals(ctx context.Context, userID string, pairingID string) ([]*thunderdome.Goal, error)
	GoalObjectives(ctx context.Context, userID string, orgID string) ([]*thunderdome.GoalObjective, error)
}

// GoalWriter changes personal goals, which only their owners may
type GoalWriter interface {
	CreateGoal(ctx context.Context, userID string, orgID string, input thunderdome.GoalInput, mayLink bool) (string, error)
	UpdateGoal(ctx context.Context, userID string, orgID string, goalID string, input thunderdome.GoalInput, mayLink bool) error
	DeleteGoal(ctx context.Context, userID string, orgID string, goalID string) error
	CheckInGoal(ctx context.Context, userID string, orgID string, goalID string, checkIn thunderdome.ObjectiveCheckIn) error
}

// GoalKeyResultWriter changes the key results of personal goals
type GoalKeyResultWriter interface {
	SaveGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string,
		input thunderdome.KeyResultInput) error
	DeleteGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string) error
}

// GoalDataSvc is all that the goal handlers need
type GoalDataSvc interface {
	GoalReader
	GoalWriter
	GoalKeyResultWriter
}

// ObjectiveReader reads objectives
type ObjectiveReader interface {
	ListObjectives(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, filter thunderdome.ObjectiveFilter) ([]*thunderdome.Objective, error)
	ListParentOptions(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer) ([]*thunderdome.Objective, error)
	GetObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string) (*thunderdome.ObjectiveDetail, error)
	ListItemObjectives(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.Objective, error)
}

// ObjectiveWriter changes objectives and checks in to them
type ObjectiveWriter interface {
	CreateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, input thunderdome.ObjectiveInput) (*thunderdome.Objective, error)
	UpdateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, input thunderdome.ObjectiveInput) (*thunderdome.Objective, error)
	DeleteObjective(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string) error
	CheckIn(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, checkIn thunderdome.ObjectiveCheckIn) (*thunderdome.ObjectiveUpdate, error)
}

// KeyResultWriter changes the key results of objectives
type KeyResultWriter interface {
	AddKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, input thunderdome.KeyResultInput) (*thunderdome.ObjectiveKeyResult, error)
	UpdateKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string, input thunderdome.KeyResultInput) (*thunderdome.ObjectiveKeyResult, error)
	DeleteKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string) error
}

// KeyResultLinker links key results to what they count
type KeyResultLinker interface {
	ListCandidates(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, keyResultID string, text string) ([]thunderdome.ObjectiveRelated, error)
	AddRelated(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, keyResultID string, targetID string) error
	RemoveRelated(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string, targetID string) error
}

// ObjectiveDataSvc is all that the objective handlers need
type ObjectiveDataSvc interface {
	ObjectiveReader
	ObjectiveWriter
	KeyResultWriter
	KeyResultLinker
}

// InitiativeReader reads initiatives and the planning board
type InitiativeReader interface {
	ListItemInitiatives(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.Initiative, error)
	ListInitiatives(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, filter thunderdome.InitiativeFilter) ([]*thunderdome.Initiative, error)
	GetInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string) (*thunderdome.InitiativeDetail, error)
	GetInitiativePlan(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, periodFrom string, periodTo string) (*thunderdome.InitiativePlan, error)
}

// InitiativeWriter changes initiatives
type InitiativeWriter interface {
	CreateInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, input thunderdome.InitiativeInput) (*thunderdome.Initiative, error)
	UpdateInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, input thunderdome.InitiativeInput) (*thunderdome.Initiative, error)
	DeleteInitiative(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string) error
}

// InitiativeGrouper groups work under initiatives
type InitiativeGrouper interface {
	ListInitiativeCandidates(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, text string) ([]thunderdome.InitiativeItem, error)
	AddInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string) error
	PlaceInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string) error
	RemoveInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string, itemID string) error
}

// InitiativePlacer places initiatives on the planning board
type InitiativePlacer interface {
	PlaceInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, teamID string) error
	RemoveInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string, teamID string) error
}

// InitiativeDataSvc is all that the initiative handlers need
type InitiativeDataSvc interface {
	InitiativeReader
	InitiativeWriter
	InitiativeGrouper
	InitiativePlacer
}
