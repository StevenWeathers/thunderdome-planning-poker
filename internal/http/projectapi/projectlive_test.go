package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type liveRecorder struct {
	projectID string
	actorID   string
	change    projectlive.Change
	published int
}

func (l *liveRecorder) Publish(projectID string, actorID string, change projectlive.Change) {
	l.projectID, l.actorID, l.change = projectID, actorID, change
	l.published++
}

func TestAnnounceChange(t *testing.T) {
	project := "/api/projects/" + scopeProjectID
	tests := []struct {
		name      string
		method    string
		path      string
		status    int
		published bool
		section   string
		itemID    string
	}{
		{"an item created", http.MethodPost, project + "/items", http.StatusOK, true, "items", ""},
		{"an item changed", http.MethodPatch, project + "/items/" + scopeItemID, http.StatusOK, true, "items", scopeItemID},
		{"behind a path prefix", http.MethodPut, "/thunderdome" + project + "/items/" + scopeItemID + "/rank", http.StatusOK, true, "items", scopeItemID},
		{"items changed together", http.MethodPut, project + "/item-bulk", http.StatusOK, true, "item-bulk", ""},
		{"a sprint started", http.MethodPost, project + "/sprints/" + scopeItemID + "/start", http.StatusOK, true, "sprints", ""},
		{"reading changes nothing", http.MethodGet, project + "/items", http.StatusOK, false, "", ""},
		{"a failed change", http.MethodPut, project + "/items/" + scopeItemID, http.StatusBadRequest, false, "", ""},
		{"members aren't work items", http.MethodPost, project + "/users", http.StatusOK, false, "", ""},
		{"exporting only reads", http.MethodPost, project + "/item-export", http.StatusOK, false, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			live := &liveRecorder{}
			s := &Service{Guard: &access.Guard{}, Live: live}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, tt.method, tt.path, nil)
			req.SetPathValue("projectId", scopeProjectID)
			if tt.itemID != "" {
				req.SetPathValue("itemId", tt.itemID)
			}
			rec := httptest.NewRecorder()

			s.AnnounceChange(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tt.status) })(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			if !tt.published {
				assert.Zero(t, live.published)
				return
			}
			assert.Equal(t, 1, live.published)
			assert.Equal(t, scopeProjectID, live.projectID)
			assert.Equal(t, ownerUserID, live.actorID)
			assert.Equal(t, projectlive.Change{Section: tt.section, ItemID: tt.itemID}, live.change)
		})
	}

	t.Run("nobody to tell", func(t *testing.T) {
		rec := httptest.NewRecorder()
		(&Service{Guard: &access.Guard{}}).AnnounceChange(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })(
			rec, httptest.NewRequest(http.MethodPost, project+"/items", nil))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})
}
