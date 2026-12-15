package thunderdome

// WikiMaxReportPages is the most rows a properties report in a page shows
const WikiMaxReportPages = 100

// The review states a properties report can ask for, none of them being any
const (
	WikiReportOverdue = "overdue"
	// WikiReportDue is a review date today or within the next 30 days
	WikiReportDue  = "due"
	WikiReportNone = "none"
	// WikiReportMe is the owner of a report asking for the pages of the person who reads it
	WikiReportMe = "me"
)

// WikiReportQuery says which pages of a wiki a properties report in a page lists. Names are matched ignoring case.
type WikiReportQuery struct {
	// Label is a wiki label's name
	Label string
	// Review is overdue, due or none, empty for any
	Review string
	// Owner is me for the pages of the reader, empty for any
	Owner string
	// UserID is the reader, whom an owner of me names
	UserID string
	// Limit is capped at WikiMaxReportPages
	Limit int
}

// WikiReportRow is a page as a properties report shows it
type WikiReportRow struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	// OwnerName is empty when the page's owner has no account
	OwnerName string `json:"ownerName"`
	// ReviewBy is the day the page is to be reviewed by, empty for none
	ReviewBy      string   `json:"reviewBy"`
	ReviewOverdue bool     `json:"reviewOverdue"`
	Labels        []string `json:"labels"`
}
