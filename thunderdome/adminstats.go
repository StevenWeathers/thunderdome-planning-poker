package thunderdome

import "errors"

// ErrAdminStatsAreaNotFound is returned for an area of statistics there is none of
var ErrAdminStatsAreaNotFound = errors.New("ADMIN_STATS_AREA_NOT_FOUND")

// The areas application statistics are read in
const (
	AdminStatsAreaUsers         = "users"
	AdminStatsAreaOrganizations = "organizations"
	AdminStatsAreaPoker         = "poker"
	AdminStatsAreaRetros        = "retros"
	AdminStatsAreaSprintReviews = "sprint-reviews"
	AdminStatsAreaStoryboards   = "storyboards"
	AdminStatsAreaProjects      = "projects"
	AdminStatsAreaIntegrations  = "integrations"
)

// AdminStatsAreas are every area of application statistics
var AdminStatsAreas = []string{
	AdminStatsAreaUsers, AdminStatsAreaOrganizations, AdminStatsAreaPoker, AdminStatsAreaRetros,
	AdminStatsAreaSprintReviews, AdminStatsAreaStoryboards, AdminStatsAreaProjects, AdminStatsAreaIntegrations,
}

// AdminStatsArea is the statistics of one area of the application, counts only
type AdminStatsArea struct {
	// Counts are keyed by the names the fields of ApplicationStats have
	Counts map[string]int64 `json:"counts"`
	// Breakdowns are counts split by a key, such as work items by built-in type
	Breakdowns map[string]map[string]int64 `json:"breakdowns"`
}

// ActiveSessions is how many sessions of a feature have someone connected, and how many people that is
type ActiveSessions struct {
	Sessions int `json:"sessions"`
	// Users counts a person once however many of the feature's sessions they are in
	Users int `json:"users"`
}

// ActiveNow is what is being used at this moment
type ActiveNow struct {
	Poker        ActiveSessions `json:"poker"`
	Retro        ActiveSessions `json:"retro"`
	SprintReview ActiveSessions `json:"sprintReview"`
	Storyboard   ActiveSessions `json:"storyboard"`
}

// AdminStatsOverview is the headline statistics of the application
type AdminStatsOverview struct {
	RegisteredUserCount     int       `json:"registeredUserCount"`
	UnregisteredUserCount   int       `json:"unregisteredUserCount"`
	OrganizationCount       int       `json:"organizationCount"`
	TeamCount               int       `json:"teamCount"`
	ProjectCount            int       `json:"projectCount"`
	ActiveSubscriptionCount int       `json:"activeSubscriptionCount"`
	OpenSupportTicketCount  int       `json:"openSupportTicketCount"`
	Active                  ActiveNow `json:"active"`
}
