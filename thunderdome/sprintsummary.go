package thunderdome

// SprintSummaryStaleDays is how long an item in progress goes without its status changing before the check-in page
// lists it. It is a working week, so that a weekend alone lists nothing.
const SprintSummaryStaleDays = 5

// TeamSprintSummary is an active sprint of a team as its check-in page shows it
type TeamSprintSummary struct {
	ProjectName string  `json:"projectName"`
	Sprint      *Sprint `json:"sprint"`
	// Items are the unfinished ones that need attention: blocked, then flagged, then the longest without moving
	Items []*SprintAttentionItem `json:"items"`
}

// SprintAttentionItem is a work item of a sprint and why it needs attention
type SprintAttentionItem struct {
	Item       LinkedItem `json:"item"`
	Flagged    bool       `json:"flagged"`
	FlagReason string     `json:"flagReason"`
	// Blocked says an unfinished item blocks this one, which may be one the viewer can't open
	Blocked bool `json:"blocked"`
	// StaleDays is how long it has been in progress without its status changing, zero when not long enough to tell of
	StaleDays int `json:"staleDays"`
}
