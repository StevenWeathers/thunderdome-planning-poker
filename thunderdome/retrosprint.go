package thunderdome

import "time"

// SprintChoice is a sprint a retro can be linked to, told with the project it is of
type SprintChoice struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName"`
	// TeamID is the sprint's team, or else its project's, empty when neither has one
	TeamID      string     `json:"teamId,omitempty"`
	State       string     `json:"state"`
	StartDate   string     `json:"startDate"`
	EndDate     string     `json:"endDate"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}
