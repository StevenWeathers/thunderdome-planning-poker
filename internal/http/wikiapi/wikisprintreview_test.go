package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type pageSprintReviewStub struct {
	review      *thunderdome.SprintReview
	facilitator bool
}

func (s *pageSprintReviewStub) Get(context.Context, string, string) (*thunderdome.SprintReview, error) {
	return s.review, nil
}

func (s *pageSprintReviewStub) ActionRights(context.Context, string, string) (bool, bool, error) {
	return s.facilitator, true, nil
}

func TestHandlePublishSprintReviewWikiPage(t *testing.T) {
	const teamID = "55555555-5555-5555-5555-555555555555"
	member := "MEMBER"
	onTeam := thunderdome.UserTeamRoleInfo{AssociationLevel: "TEAM", TeamRole: &member}
	completed := time.Now()

	tests := []struct {
		name        string
		facilitator bool
		review      func(*thunderdome.SprintReview)
		code        int
	}{
		{"a facilitator publishes", true, nil, http.StatusOK},
		{"not someone who isn't facilitating", false, nil, http.StatusForbidden},
		{"not before it is completed", true, func(r *thunderdome.SprintReview) { r.CompletedAt = nil },
			http.StatusBadRequest},
		{"not without a team", true, func(r *thunderdome.SprintReview) { r.TeamID = "" }, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			review := &thunderdome.SprintReview{
				ID: childID, TeamID: teamID, CompletedAt: &completed, Notes: "<p><strong>Ship</strong> it</p>",
				Items: []*thunderdome.SprintReviewItem{
					{ID: "1", ItemKey: "A-1", Title: "Login", PresenterName: "Ana", Status: "shown"},
					{ID: "2", Title: "Search", Status: "skipped"},
				},
				Feedback: []*thunderdome.SprintReviewFeedback{
					{ID: "f1", ItemID: "1", UserName: "Bo", Content: "<p>&lt;script&gt;x&lt;/script&gt;</p>"},
					{ID: "f2", UserName: "Cy", Content: "<p>Good</p>"},
				},
				Actions: []*thunderdome.RetroAction{{Content: "Speed up"}},
				Users:   []*thunderdome.SprintReviewUser{{Name: "Bo"}, {Name: "Ana"}},
			}
			if tt.review != nil {
				tt.review(review)
			}
			validate = validator.New()
			stub := &wikiStub{wikiID: "w1"}
			s := &Service{
				WikiDataSvc: stub, SprintReviewDataSvc: &pageSprintReviewStub{review, tt.facilitator},
				TeamDataSvc: &retroWikiTeamStub{roles: onTeam}, Logger: otelzap.New(zap.NewNop()),
			}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"title":"Sprint 4",
				"presenterLabel":"Presenter","skippedLabel":"Skipped","feedbackLabel":"Feedback","notesLabel":"Notes",
				"actionItemsLabel":"Action Items","attendeesLabel":"Attendees"}`))
			req.SetPathValue("reviewId", childID)
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			rec := httptest.NewRecorder()
			s.handlePublishSprintReviewWikiPage()(rec, req.WithContext(ctx))

			assert.Equal(t, tt.code, rec.Code)
			if tt.code != http.StatusOK {
				assert.Zero(t, stub.calls)
				return
			}
			assert.Equal(t, "<h2>A-1 Login (Presenter: Ana)</h2><ul><li>Bo: &lt;script&gt;x&lt;/script&gt;</li></ul>"+
				"<h2>Skipped</h2><ul><li>Search</li></ul><h2>Feedback</h2><ul><li>Cy: Good</li></ul>"+
				"<h2>Notes</h2><ul><li>Ship it</li></ul><h2>Action Items</h2><ul><li>☐ Speed up</li></ul>"+
				"<h2>Attendees</h2><ul><li>Ana</li><li>Bo</li></ul>", stub.input.BodyHTML)
		})
	}
}
