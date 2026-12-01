package thunderdome

import "errors"

const (
	// JobKindStoryImages copies the images of an imported story's description
	JobKindStoryImages = "poker_story_images"

	// StoryImagesMaxPerStory is the most images copied for a story, any others stay links
	StoryImagesMaxPerStory = 20
	// StoryImagesMaxGameBytes is the most the images copied into a game may take up together
	StoryImagesMaxGameBytes = 50 << 20

	// SendReasonStoryChanged is for a story edited or removed while its images were being copied
	SendReasonStoryChanged = "story_changed"
)

var (
	// ErrFetchUnavailable is returned when a tool won't give a file, which asking again won't change
	ErrFetchUnavailable = errors.New("FETCH_UNAVAILABLE")
	// ErrFetchForeign is returned for a file that isn't on the tool's own site, where the tool's token isn't sent
	ErrFetchForeign = errors.New("FETCH_FOREIGN_SITE")
	// ErrFetchTooLarge is returned for a file larger than asked for
	ErrFetchTooLarge = errors.New("FETCH_TOO_LARGE")
)

// StoryImagesPayload is what a job copying a story's images works from
type StoryImagesPayload struct {
	PokerID string `json:"pokerId"`
	// Expected is the description the story was made with, which is only replaced while it still is
	Expected string `json:"expected"`
	// HTML is the description with its images in place. An image's source is where to fetch it, and data-full where
	// to try first.
	HTML string `json:"html"`
}

// StoryImageCopy asks for a story's images to be copied once it is made
type StoryImageCopy struct {
	// UserID is whose connection fetches them
	UserID       string
	ConnectionID string
	HTML         string
}
