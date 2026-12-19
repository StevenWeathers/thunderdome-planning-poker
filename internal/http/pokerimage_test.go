package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type imageGamesStub struct {
	PokerDataSvc
	joinCode string
	joined   error
	image    *thunderdome.ProjectImage
	imageErr error
	gameErr  error
}

func (s *imageGamesStub) GetGameByID(string, string) (*thunderdome.Poker, error) {
	return &thunderdome.Poker{JoinCode: s.joinCode}, s.gameErr
}

func (s *imageGamesStub) GetUserActiveStatus(string, string) error { return s.joined }

func (s *imageGamesStub) GetImportedImage(context.Context, string, string) (*thunderdome.ProjectImage, error) {
	return s.image, s.imageErr
}

func TestHandleGetPokerImage(t *testing.T) {
	validate = validator.New()
	image := &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png bytes")}

	tests := []struct {
		name     string
		games    *imageGamesStub
		userType string
		status   int
	}{
		{name: "an open game", games: &imageGamesStub{image: image}, userType: thunderdome.RegisteredUserType,
			status: http.StatusOK},
		{name: "a game with a code, joined", games: &imageGamesStub{image: image, joinCode: "x", joined: errors.New("DUPLICATE_BATTLE_USER")},
			userType: thunderdome.RegisteredUserType, status: http.StatusOK},
		{name: "a game with a code, not joined", games: &imageGamesStub{image: image, joinCode: "x", joined: errors.New("no")},
			userType: thunderdome.RegisteredUserType, status: http.StatusForbidden},
		{name: "a game with a code, not joined, global admin",
			games: &imageGamesStub{image: image, joinCode: "x", joined: errors.New("no")}, userType: thunderdome.AdminUserType,
			status: http.StatusOK},
		{name: "no such game", games: &imageGamesStub{gameErr: errors.New("no")}, userType: thunderdome.RegisteredUserType,
			status: http.StatusNotFound},
		{name: "no such image", games: &imageGamesStub{imageErr: thunderdome.ErrImageNotFound},
			userType: thunderdome.RegisteredUserType, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{PokerDataSvc: tt.games, TeamDataSvc: &viewerTeamStub{}, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.SetPathValue("battleId", childID)
			req.SetPathValue("imageId", ownerUserID)
			ctx := context.WithValue(req.Context(), contextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, contextKeyUserType, tt.userType)
			res := httptest.NewRecorder()

			s.handleGetPokerImage()(res, req.WithContext(ctx))

			assert.Equal(t, tt.status, res.Code)
			if tt.status == http.StatusOK {
				assert.Equal(t, "image/png", res.Header().Get("Content-Type"))
				assert.Equal(t, "nosniff", res.Header().Get("X-Content-Type-Options"))
				assert.Equal(t, "private, max-age=3600", res.Header().Get("Cache-Control"))
				assert.Equal(t, "png bytes", res.Body.String())
			} else {
				assert.NotContains(t, res.Body.String(), "png bytes")
			}
		})
	}
}

func TestImportedStoriesAskForImagesOnlyWhereThereAreSome(t *testing.T) {
	conn := thunderdome.Connection{ID: "c1", Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net"}
	issues := []thunderdome.ExternalIssue{
		{ID: "1", Key: "ABC-1", Title: "With", ImageHTML: `<img src="https://a.atlassian.net/s.png">`},
		{ID: "2", Key: "ABC-2", Title: "Without"},
	}

	asked := importedStories(conn, issues, "u1", true)
	assert.Equal(t, &thunderdome.StoryImageCopy{
		UserID: "u1", ConnectionID: "c1", HTML: `<img src="https://a.atlassian.net/s.png">`,
	}, asked[0].Images)
	assert.Nil(t, asked[1].Images)

	for _, story := range importedStories(conn, issues, "u1", false) {
		assert.Nil(t, story.Images)
	}
}
