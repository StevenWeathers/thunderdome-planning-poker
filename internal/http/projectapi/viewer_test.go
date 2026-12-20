package projectapi

import (
	"net/http"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestViewerCannotLinkSessionToProject(t *testing.T) {
	// a facilitator demoted to viewer must not gain a role that lets them take part again
	s := &Service{
		Guard: &access.Guard{Teams: &viewerTeamStub{
			scope: &thunderdome.SessionScope{TeamID: viewerTestEntityID, OwnsSession: true},
			roles: viewerRoles("VIEWER", ""),
		}},
		Logger: otelzap.New(zap.NewNop()),
	}
	req, rec := viewerRequest(http.MethodPost, "projectId")
	req.SetPathValue("gameId", viewerTestEntityID)

	s.linkProjectSession(rec, req, "gameId", thunderdome.SessionTypePoker,
		func(string, string) error { return nil },
		func(string, string) error {
			t.Fatal("the session must not be linked")
			return nil
		})

	assert.Equal(t, http.StatusForbidden, rec.Code)
}
