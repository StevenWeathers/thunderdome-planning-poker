package thunderdome

import (
	"errors"
	"time"
)

const (
	// PrivateFeedbackMessageMaxLength is how long a piece of feedback can be, in characters
	PrivateFeedbackMessageMaxLength = 2000
	// PrivateFeedbackPromptMaxLength is how long what is asked about can be, in characters
	PrivateFeedbackPromptMaxLength = 500
	// PrivateFeedbackRequestMaxPeople is how many colleagues can be asked at once
	PrivateFeedbackRequestMaxPeople = 10

	// PrivateFeedbackReceived and PrivateFeedbackSent are the two sides a user's feedback is listed by
	PrivateFeedbackReceived = "received"
	PrivateFeedbackSent     = "sent"
)

var (
	// ErrPrivateFeedbackInvalid is returned for a message or request that is empty or too long
	ErrPrivateFeedbackInvalid = errors.New("PRIVATE_FEEDBACK_INVALID")
	// ErrPrivateFeedbackRecipientInvalid is returned for someone who can't be sent or asked for feedback
	ErrPrivateFeedbackRecipientInvalid = errors.New("PRIVATE_FEEDBACK_RECIPIENT_INVALID")
	// ErrPrivateFeedbackNotFound is returned for feedback or a request that isn't there for the user
	ErrPrivateFeedbackNotFound = errors.New("PRIVATE_FEEDBACK_NOT_FOUND")
	// ErrPrivateFeedbackAlreadyRead is returned when withdrawing feedback that has been read
	ErrPrivateFeedbackAlreadyRead = errors.New("PRIVATE_FEEDBACK_ALREADY_READ")
)

// PrivateFeedbackUser is who feedback or a request is from or to
type PrivateFeedbackUser struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
	// CanAsk is set in the list of people, false for those who couldn't answer a request, being only viewers
	CanAsk bool `json:"canAsk,omitempty"`
}

// PrivateFeedback is a private note from one user to another
type PrivateFeedback struct {
	ID string `json:"id"`
	// Author is nil once their account is deleted
	Author    *PrivateFeedbackUser `json:"author"`
	Recipient *PrivateFeedbackUser `json:"recipient"`
	// Message is empty until the recipient has opened it, when they are the one asking
	Message string `json:"message"`
	// Requested is true when the recipient asked for it, Prompt being what they asked about, if anything
	Requested   bool      `json:"requested"`
	Prompt      string    `json:"prompt"`
	Read        bool      `json:"read"`
	CreatedDate time.Time `json:"createdDate"`
}

// PrivateFeedbackRequest is an unanswered request for feedback about the one asking
type PrivateFeedbackRequest struct {
	ID          string               `json:"id"`
	Requester   *PrivateFeedbackUser `json:"requester"`
	Responder   *PrivateFeedbackUser `json:"responder"`
	Message     string               `json:"message"`
	CreatedDate time.Time            `json:"createdDate"`
	// CanAnswer is false when the one asked can no longer send to the one asking
	CanAnswer bool `json:"canAnswer"`
}

// PrivateFeedbackRequests are those a user has been sent and has sent, that are still waiting
type PrivateFeedbackRequests struct {
	Incoming []*PrivateFeedbackRequest `json:"incoming"`
	Outgoing []*PrivateFeedbackRequest `json:"outgoing"`
}
