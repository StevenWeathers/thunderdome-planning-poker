package thunderdome

import "time"

const (
	// RetroFollowThroughDefaultLimit is how many completed retros the report covers when no limit is given
	RetroFollowThroughDefaultLimit = 12
	// RetroFollowThroughMaxLimit is the most completed retros the report can cover
	RetroFollowThroughMaxLimit = 50
	// RetroFollowThroughMaxOpen is the most open actions the report lists
	RetroFollowThroughMaxOpen = 200
)

// RetroFollowThroughQuery says what a team's follow through report covers
type RetroFollowThroughQuery struct {
	// Limit is how many completed retros the report covers
	Limit int
	// AssigneeID and RetroID narrow the list of open actions, empty for any
	AssigneeID string
	RetroID    string
	// ExcludeRetroID leaves out the actions of a retro, such as the one being run
	ExcludeRetroID string
	// CountWorkItems counts an action as done when the work item made from it has a status that is done
	CountWorkItems bool
}

// RetroFollowThroughPoint is what became of the actions of one completed retro
type RetroFollowThroughPoint struct {
	RetroID string    `json:"retroId"`
	Name    string    `json:"name"`
	Date    time.Time `json:"date"`
	Created int       `json:"created"`
	// Completed are the actions that are done
	Completed int `json:"completed"`
	// CarriedOver are the open actions of a retro the team has held another after
	CarriedOver int `json:"carriedOver"`
	// Overdue are the open actions past their due date
	Overdue int `json:"overdue"`
}

// RetroFollowThroughSummary adds up the report. Created and Completed cover the retros listed, the others every open
// action of the team.
type RetroFollowThroughSummary struct {
	Created     int `json:"created"`
	Completed   int `json:"completed"`
	Open        int `json:"open"`
	CarriedOver int `json:"carriedOver"`
	Overdue     int `json:"overdue"`
}

// RetroFollowThroughPerson is someone an open action is given to
type RetroFollowThroughPerson struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	// Disabled is set while the person is disabled where the retro belongs
	Disabled bool `json:"disabled,omitempty"`
}

// RetroFollowThroughRetro is a retro that has open actions
type RetroFollowThroughRetro struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// RetroFollowThroughAction is an open action as the report lists it
type RetroFollowThroughAction struct {
	ID        string `json:"id"`
	RetroID   string `json:"retroId"`
	RetroName string `json:"retroName"`
	Content   string `json:"content"`
	// DueDate is a YYYY-MM-DD date, empty when the action has none
	DueDate string `json:"dueDate"`
	Overdue bool   `json:"overdue"`
	// AgeDays is the days since the action was made
	AgeDays     int                         `json:"ageDays"`
	CarriedOver bool                        `json:"carriedOver"`
	Assignees   []*RetroFollowThroughPerson `json:"assignees"`
}

// RetroFollowThrough is how well a team follows through on the actions of its retros
type RetroFollowThrough struct {
	// Retros are the latest completed retros, oldest first
	Retros  []*RetroFollowThroughPoint `json:"retros"`
	Summary RetroFollowThroughSummary  `json:"summary"`
	// Open are the open actions, oldest first, narrowed by the query and at most RetroFollowThroughMaxOpen
	Open      []*RetroFollowThroughAction `json:"open"`
	OpenTotal int                         `json:"openTotal"`
	// People and OpenRetros are what Open can be narrowed to, whatever the query narrowed it to
	People     []*RetroFollowThroughPerson `json:"people"`
	OpenRetros []*RetroFollowThroughRetro  `json:"openRetros"`
}
