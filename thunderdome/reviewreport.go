package thunderdome

// ReviewCompletion is how far a cycle's reviews have got, saying nothing of what is in them
type ReviewCompletion struct {
	Types []*ReviewCompletionType `json:"types"`
	// Waiting are those with reviews still to write, upward reviews aside as who has written one isn't told
	Waiting []*ReviewCompletionWaiting `json:"waiting"`
}

// ReviewCompletionType is the progress of one kind of review. Of upward reviews only Total and Submitted are told.
type ReviewCompletionType struct {
	Type       string `json:"type" enums:"self,reporting,peer,upward"`
	Total      int    `json:"total"`
	Submitted  int    `json:"submitted"`
	InProgress int    `json:"inProgress"`
	NotStarted int    `json:"notStarted"`
	Overdue    int    `json:"overdue"`
}

// ReviewCompletionWaiting is someone with reviews still to write
type ReviewCompletionWaiting struct {
	ReviewPerson
	Count   int `json:"count"`
	Overdue int `json:"overdue"`
}

// ReviewRatingMinimum is the fewest people a group of ratings is shown for
const ReviewRatingMinimum = 3

// ReviewRatings is how the ratings of a cycle spread, for its HR reviewers
type ReviewRatings struct {
	CycleName string                `json:"cycleName"`
	Minimum   int                   `json:"minimum"`
	Groups    []*ReviewRatingSpread `json:"groups"`
}

// ReviewRatingSpread is how one question was rated in one kind of review
type ReviewRatingSpread struct {
	QuestionID string `json:"questionId"`
	Heading    string `json:"heading"`
	Type       string `json:"type" enums:"self,reporting,peer,upward"`
	// Withheld is set where too few people were rated to show anything of it
	Withheld bool `json:"withheld"`
	// People is how many were rated, and Counts how many ratings chose each of Labels, lowest first
	People int      `json:"people"`
	Labels []string `json:"labels"`
	Counts []int    `json:"counts"`
}
