package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type stubStoryLinkStoryboardSvc struct {
	StoryboardDataSvc
	paused      bool
	facilitator bool
	hidden      bool
	err         error
}

func (s stubStoryLinkStoryboardSvc) GetStoryboardWorkshop(context.Context, string, string,
) (*thunderdome.StoryboardWorkshop, error) {
	return &thunderdome.StoryboardWorkshop{EditingPaused: s.paused}, s.err
}

func (s stubStoryLinkStoryboardSvc) ConfirmStoryboardFacilitator(string, string) error {
	if s.facilitator {
		return nil
	}

	return errors.New("not a facilitator")
}

func (s stubStoryLinkStoryboardSvc) StoryHiddenFrom(context.Context, string, string, string) (bool, error) {
	return s.hidden, s.err
}

func TestStoryboardStoryLinkGuards(t *testing.T) {
	const storyboardID = "11111111-1111-1111-1111-111111111111"
	team := "22222222-2222-2222-2222-222222222222"

	tests := []struct {
		name      string
		userType  string
		scope     *thunderdome.SessionScope
		roles     thunderdome.UserTeamRoleInfo
		svc       stubStoryLinkStoryboardSvc
		wantEdit  int
		wantStory int
	}{
		{name: "anyone taking part", wantEdit: http.StatusOK, wantStory: http.StatusOK},
		{name: "a viewer of its team", scope: &thunderdome.SessionScope{TeamID: team},
			roles: viewerRoles(thunderdome.EntityViewerUserType, ""), wantEdit: http.StatusForbidden,
			wantStory: http.StatusOK},
		{name: "not while editing is paused", svc: stubStoryLinkStoryboardSvc{paused: true},
			wantEdit: http.StatusForbidden, wantStory: http.StatusOK},
		{name: "a facilitator while editing is paused",
			svc: stubStoryLinkStoryboardSvc{paused: true, facilitator: true}, wantEdit: http.StatusOK,
			wantStory: http.StatusOK},
		{name: "a global admin while editing is paused", userType: thunderdome.AdminUserType,
			svc: stubStoryLinkStoryboardSvc{paused: true}, wantEdit: http.StatusOK, wantStory: http.StatusOK},
		{name: "a story hidden from them", svc: stubStoryLinkStoryboardSvc{hidden: true},
			wantEdit: http.StatusOK, wantStory: http.StatusNotFound},
		{name: "a failure", svc: stubStoryLinkStoryboardSvc{err: errors.New("boom")},
			wantEdit: http.StatusInternalServerError, wantStory: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &Service{
				Logger:          otelzap.New(zap.NewNop()),
				TeamServices:    TeamServices{TeamDataSvc: &viewerTeamStub{scope: tt.scope, roles: tt.roles}},
				SessionServices: SessionServices{StoryboardDataSvc: tt.svc},
			}
			ctx := context.WithValue(context.Background(), contextKeyUserID, "user-1")
			ctx = context.WithValue(ctx, contextKeyUserType, tt.userType)
			// reading what can be linked is for editors too
			request := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)

			edit := httptest.NewRecorder()
			allowed := service.confirmStoryEditor(edit, request, storyboardID)
			assert.Equal(t, tt.wantEdit == http.StatusOK, allowed)
			assert.Equal(t, tt.wantEdit, edit.Code)

			story := httptest.NewRecorder()
			shown := service.confirmStoryShown(story, request, thunderdome.LinkSession{
				Type: thunderdome.SessionTypeStoryboard, ID: storyboardID, StoryID: "story",
			})
			assert.Equal(t, tt.wantStory == http.StatusOK, shown)
			assert.Equal(t, tt.wantStory, story.Code)
		})
	}
}
