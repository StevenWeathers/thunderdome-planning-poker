package thunderdome

// RetroCommentMaxMentions is the most people one retro comment notifies by mentioning
const RetroCommentMaxMentions = 50

// RetroMentionable is a person who can be mentioned in a retro comment
type RetroMentionable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
