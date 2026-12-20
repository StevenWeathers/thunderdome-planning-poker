package integrationapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestHandleJiraStoryJQLSearchRejectsAnotherUsersInstance(t *testing.T) {
	validate = validator.New()
	s := &Service{JiraDataSvc: &jiraStub{}, Logger: otelzap.New(zap.NewNop())}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"jql":"project = X","startAt":0,"maxResults":10}`))
	req.SetPathValue("userId", ownerUserID)
	req.SetPathValue("instanceId", childID)
	req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID))
	rec := httptest.NewRecorder()

	s.handleJiraStoryJQLSearch()(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), "JIRA_INSTANCE_NOT_FOUND")
}

type jiraStub struct {
	JiraDataSvc
}

func (s *jiraStub) GetInstanceByID(context.Context, string) (thunderdome.JiraInstance, error) {
	return thunderdome.JiraInstance{ID: childID, UserID: otherUserID, Host: "https://example.com"}, nil
}
