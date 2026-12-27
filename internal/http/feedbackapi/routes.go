package feedbackapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {

}

// RegisterPublicRoutes adds the routes of feedback portals, used without signing in
func (s *Service) RegisterPublicRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/shared/feedback/{slug}", s.handleGetPublicFeedbackPortal())
	router.Handle("GET "+prefix+"/api/shared/feedback/{slug}/posts", s.handleGetPublicFeedbackPosts())
	router.Handle("POST "+prefix+"/api/shared/feedback/{slug}/posts", s.handlePublicFeedbackPostCreate())
	router.Handle("PUT "+prefix+"/api/shared/feedback/{slug}/posts/{postId}/vote", s.handlePublicFeedbackVote(true))
	router.Handle("DELETE "+prefix+"/api/shared/feedback/{slug}/posts/{postId}/vote", s.handlePublicFeedbackVote(false))
	router.Handle("GET "+prefix+"/api/shared/feedback/{slug}/release-notes", s.handleGetPublicReleaseNotesList())
	router.Handle("GET "+prefix+"/api/shared/feedback/{slug}/release-notes/{releaseId}", s.handleGetPublicReleaseNotes())
	router.Handle("GET "+prefix+"/api/shared/feedback/{slug}/images/{imageId}",
		web.WithImageNotice(s.handleGetPublicReleaseNotesImage()))
	router.Handle("POST "+prefix+"/api/shared/feedback-unsubscribe", s.handleFeedbackUnsubscribe())
}

// RegisterProjectRoutes adds the routes of a project's feedback, wrapped as the other project routes are
func (s *Service) RegisterProjectRoutes(router *http.ServeMux, prefix string,
	projectAdmin func(http.HandlerFunc) http.HandlerFunc,
) {
	// the admins of a project set up and moderate its feedback portal, those who read the project see how much a
	// work item was asked for
	router.Handle("GET "+prefix+"/api/projects/{projectId}/feedback/portal", s.Guard.UserOnly(s.Guard.ProjectAdminOnly(s.handleGetFeedbackPortalSettings())))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/portal", projectAdmin(s.handleSaveFeedbackPortal()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/feedback/categories", projectAdmin(s.handleFeedbackCategoryCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/categories/{categoryId}", projectAdmin(s.handleFeedbackCategoryUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/feedback/categories/{categoryId}", projectAdmin(s.handleFeedbackCategoryDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/feedback/posts", s.Guard.UserOnly(s.Guard.ProjectAdminOnly(s.handleGetFeedbackPosts())))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}", projectAdmin(s.handleFeedbackPostUpdate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}/link", projectAdmin(s.handleFeedbackPostLink()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}/work-item", projectAdmin(s.handleFeedbackPostWorkItem()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}/merge", projectAdmin(s.handleFeedbackPostMerge()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}", projectAdmin(s.handleFeedbackPostDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/feedback", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleGetItemFeedback())))
}
