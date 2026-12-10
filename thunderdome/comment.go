package thunderdome

const (
	// CommentMaxLength is the longest a retro, storyboard or check-in comment may be, in characters of sanitized HTML
	CommentMaxLength = 20000
	// CommentMaxMentions is the most people one retro, storyboard or check-in comment notifies by mentioning
	CommentMaxMentions = 50
	// CommentReactionMaxLength is the longest a reaction may be, in characters, so that an emoji built of several
	// still fits
	CommentReactionMaxLength = 32
)
