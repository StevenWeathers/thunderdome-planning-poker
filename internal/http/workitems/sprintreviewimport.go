package workitems

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SprintReviewImporter is what importing needs of the Sprint Review websocket service
type SprintReviewImporter interface {
	CanImport(ctx context.Context, reviewID string, userID string) error
	APIEvent(ctx context.Context, reviewID string, userID string, eventType string, value string) (any, error)
}

type sprintReviewImportRequestBody struct {
	ConnectionID string   `json:"connectionId" validate:"required,uuid"`
	IssueKeys    []string `json:"issueKeys" validate:"required,min=1,max=100,dive,required,max=250"`
} //	@name	http.sprintReviewImportRequestBody

// RegisterSprintReviewImportRoute adds the route of importing issues as the items of a Sprint Review
func (s *Service) RegisterSprintReviewImportRoute(router *http.ServeMux, prefix string, reviews SprintReviewImporter) {
	router.Handle("POST "+prefix+"/api/sprint-reviews/{reviewId}/imports",
		s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleSprintReviewImport(reviews)))))
}

// handleSprintReviewImport copies issues of another tool into a Sprint Review
//
//	@Summary		Import Sprint Review Items
//	@Description	add items from another tool's issues, which are fetched with the facilitator's own connection and
//	@Description	copied once with a link back. API keys can't be used.
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string							true	"the Sprint Review ID"
//	@Param			import		body	sprintReviewImportRequestBody	true	"the connection and issue keys"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Router			/sprint-reviews/{reviewId}/imports [post]
func (s *Service) handleSprintReviewImport(reviews SprintReviewImporter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var body sprintReviewImportRequestBody
		if !s.validIDs(w, r, "reviewId") || !connection.ReadBody(w, r, &body) {
			return
		}
		reviewID := r.PathValue("reviewId")
		actor := connection.Actor(ctx)

		// before the other tool is called
		if err := reviews.CanImport(ctx, reviewID, actor.UserID); err != nil {
			s.Logger.Ctx(ctx).Warn("handleSprintReviewImport refused", zap.Error(err),
				zap.String("sprint_review_id", reviewID), zap.String("session_user_id", actor.UserID))
			if errors.Is(err, thunderdome.ErrSprintReviewCompleted) {
				web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
				return
			}
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
		connection.AllowSlowCall(w)

		conn, issues, err := s.IntegrationSvc.Issues(ctx, actor, body.ConnectionID, body.IssueKeys)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleSprintReviewImport", err)
			return
		}

		value, _ := json.Marshal(thunderdome.SprintReviewAddItems{Items: importedReviewItems(issues)})
		if _, err := reviews.APIEvent(ctx, reviewID, actor.UserID, "item_add", string(value)); err != nil {
			if errors.Is(err, thunderdome.ErrSprintReviewTooManyItems) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleSprintReviewImport error", zap.Error(err),
				zap.String("sprint_review_id", reviewID), zap.String("session_user_id", actor.UserID),
				zap.String("connection_id", conn.ID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// importedReviewItems turns fetched issues into review items, cutting what is longer than an item holds
func importedReviewItems(issues []thunderdome.ExternalIssue) []thunderdome.SprintReviewItemInput {
	cut := func(value string, length int) string {
		if runes := []rune(value); len(runes) > length {
			return string(runes[:length])
		}

		return value
	}
	items := make([]thunderdome.SprintReviewItemInput, 0, len(issues))
	for _, issue := range issues {
		item := thunderdome.SprintReviewItemInput{
			ItemKey: cut(issue.Key, thunderdome.SprintReviewKeyMaxLength),
			Title:   cut(issue.Title, thunderdome.SprintReviewTitleMaxLength),
			Type:    cut(issue.Type, thunderdome.SprintReviewTypeMaxLength),
		}
		// half of an HTML description could be anything, so one too long is left out
		if len([]rune(issue.DescriptionHTML)) <= thunderdome.SprintReviewTextMaxLength {
			item.Description = issue.DescriptionHTML
		}
		if thunderdome.IsSprintReviewItemLink(issue.URL) {
			item.Link = issue.URL
		}
		if item.Title == "" {
			item.Title = item.ItemKey
		}
		items = append(items, item)
	}

	return items
}
