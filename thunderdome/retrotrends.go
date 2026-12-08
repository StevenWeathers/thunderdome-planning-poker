package thunderdome

import "time"

const (
	// RetroTrendsDefaultLimit is how many completed retros the trends cover when no limit is given
	RetroTrendsDefaultLimit = 12
	// RetroTrendsMaxLimit is the most completed retros the trends can cover
	RetroTrendsMaxLimit = 50
	// RetroTrendsTopTags is how many recurring tags the trends list
	RetroTrendsTopTags = 10
	// RetroTrendsMinTagRetros is how many retros a tag must appear in to count as recurring
	RetroTrendsMinTagRetros = 2
)

// RetroTrendPoint is what happened in one completed retro of a team
type RetroTrendPoint struct {
	RetroID string    `json:"retroId"`
	Name    string    `json:"name"`
	Date    time.Time `json:"date"`
	// Participants is how many people contributed an item, a vote or a ROTI score
	Participants int `json:"participants"`
	// Joined is how many people joined the retro
	Joined int `json:"joined"`
	// ItemsByColumn counts the items per column type
	ItemsByColumn map[string]int `json:"itemsByColumn"`
	ActionsTotal  int            `json:"actionsTotal"`
	ActionsDone   int            `json:"actionsDone"`
	// RotiAverage is the average ROTI score, 0 when nobody scored
	RotiAverage float64 `json:"rotiAverage"`
	RotiCount   int     `json:"rotiCount"`
}

// RetroTrendTag is a tag used in several retros of a team
type RetroTrendTag struct {
	Tag    string `json:"tag"`
	Retros int    `json:"retros"`
	Items  int    `json:"items"`
}

// RetroTrends are the aggregates over the latest completed retros of a team, oldest first
type RetroTrends struct {
	Retros      []*RetroTrendPoint `json:"retros"`
	Tags        []*RetroTrendTag   `json:"tags"`
	TeamMembers int                `json:"teamMembers"`
}
