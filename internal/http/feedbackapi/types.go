package feedbackapi

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// FeedbackDataSvc is what these handlers need of it
type FeedbackDataSvc interface {
	GetFeedbackPortal(ctx context.Context, projectID string) (*thunderdome.FeedbackPortal, error)
	SaveFeedbackPortal(ctx context.Context, projectID string, input thunderdome.FeedbackPortalInput) (*thunderdome.FeedbackPortal, error)
	CreateFeedbackCategory(ctx context.Context, projectID string, input thunderdome.FeedbackCategoryInput) (*thunderdome.FeedbackCategory, error)
	UpdateFeedbackCategory(ctx context.Context, projectID string, categoryID string, input thunderdome.FeedbackCategoryInput) (*thunderdome.FeedbackCategory, error)
	DeleteFeedbackCategory(ctx context.Context, projectID string, categoryID string) error
	ListFeedbackPosts(ctx context.Context, projectID string, filter thunderdome.FeedbackPostFilter) ([]*thunderdome.FeedbackPost, error)
	UpdateFeedbackPost(ctx context.Context, projectID string, postID string, patch thunderdome.FeedbackPostPatch) (*thunderdome.FeedbackPost, error)
	LinkFeedbackPost(ctx context.Context, projectID string, postID string, input thunderdome.FeedbackLinkInput) (*thunderdome.FeedbackPost, error)
	GetFeedbackPost(ctx context.Context, projectID string, postID string) (*thunderdome.FeedbackPost, error)
	SyncFeedbackStatuses(ctx context.Context) error
	MergeFeedbackPost(ctx context.Context, projectID string, postID string, intoID string) (*thunderdome.FeedbackPost, error)
	DeleteFeedbackPost(ctx context.Context, projectID string, postID string) error
	GetItemFeedbackSummary(ctx context.Context, projectID string, itemID string) (*thunderdome.FeedbackItemSummary, error)
	FeedbackPortalProject(ctx context.Context, slug string) (string, error)
	FeedbackPortalRequiresLogin(ctx context.Context, projectID string) (bool, error)
	GetPublicFeedbackPortal(ctx context.Context, projectID string) (*thunderdome.FeedbackPublicPortal, error)
	ListPublicFeedbackPosts(ctx context.Context, projectID string, query thunderdome.FeedbackPublicQuery) (*thunderdome.FeedbackPublicPage, error)
	CreateFeedbackPost(ctx context.Context, projectID string, input thunderdome.FeedbackPostInput, voter thunderdome.FeedbackVoter) (*thunderdome.FeedbackSubmission, error)
	VoteFeedbackPost(ctx context.Context, projectID string, postID string, voter thunderdome.FeedbackVoter) (*thunderdome.FeedbackPublicPost, error)
	RemoveFeedbackVote(ctx context.Context, projectID string, postID string, voterKey string) (*thunderdome.FeedbackPublicPost, error)
	UnsubscribeFeedback(ctx context.Context, token string) error
	ListPublicReleaseNotes(ctx context.Context, projectID string, limit int, offset int) (*thunderdome.FeedbackReleaseNotesPage, error)
	GetPublicReleaseNotes(ctx context.Context, projectID string, releaseID string) (*thunderdome.FeedbackReleaseNotes, error)
	PublicReleaseNotesImage(ctx context.Context, projectID string, imageID string) (bool, error)
	RecordFeedbackBlocked(ctx context.Context, projectID string, reason string) error
}

// Cookie is what these handlers need of it
type Cookie interface {
	ValidateSessionCookie(w http.ResponseWriter, r *http.Request) (string, error)
}

// AuthDataSvc is what these handlers need of it
type AuthDataSvc interface {
	GetSessionUserByID(ctx context.Context, sessionId string) (*thunderdome.User, error)
}

// WorkItemDataSvc is what these handlers need of it
type WorkItemDataSvc interface {
	CreateItemForFeedbackPost(ctx context.Context, projectID string, postID string, userID string, input thunderdome.ItemInput) (string, error)
	GetItem(ctx context.Context, projectID string, itemID string) (*thunderdome.Item, error)
	GetImage(ctx context.Context, projectID string, imageID string) (*thunderdome.ProjectImage, error)
}
