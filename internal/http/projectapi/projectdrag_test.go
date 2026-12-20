package projectapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type dragLockStub struct {
	lockedBy string
	checked  []string
	released []string
}

func (d *dragLockStub) CheckItems(_ string, userID string, itemIDs ...string) error {
	d.checked = append(d.checked, itemIDs...)
	if d.lockedBy != "" && d.lockedBy != userID {
		return thunderdome.ErrItemLocked
	}

	return nil
}

func (d *dragLockStub) ReleaseItems(_ string, _ string, itemIDs ...string) {
	d.released = append(d.released, itemIDs...)
}

func TestGuardDrag(t *testing.T) {
	project := "/api/projects/" + scopeProjectID
	tests := []struct {
		name     string
		path     string
		body     string
		itemID   string
		lockedBy string
		status   int
		reached  bool
		checked  []string
		released []string
	}{
		{"a free item is moved and let go", project + "/items/" + scopeItemID + "/move", "", scopeItemID, "", http.StatusOK, true,
			[]string{scopeItemID}, []string{scopeItemID}},
		{"your own hold doesn't stop you", project + "/items/" + scopeItemID + "/rank", "", scopeItemID, ownerUserID, http.StatusOK, true,
			[]string{scopeItemID}, []string{scopeItemID}},
		{"someone else's hold does", project + "/items/" + scopeItemID + "/rank", "", scopeItemID, "someone", http.StatusConflict, false,
			[]string{scopeItemID}, nil},
		{"items sent to a sprint are named in the body", project + "/item-sprint", `{"itemIds":["a","b"],"sprintId":""}`, "", "someone",
			http.StatusConflict, false, []string{"a", "b"}, nil},
		{"a move that failed keeps the hold", project + "/items/" + scopeItemID + "/move", "", scopeItemID, "", http.StatusBadRequest, true,
			[]string{scopeItemID}, nil},
		{"a request naming no item is left alone", project + "/item-sprint", `{}`, "", "someone", http.StatusOK, true, nil, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			locks := &dragLockStub{lockedBy: tt.lockedBy}
			s := &Service{Guard: &access.Guard{}, Drags: locks}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPut, tt.path, strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			if tt.itemID != "" {
				req.SetPathValue("itemId", tt.itemID)
			}
			rec := httptest.NewRecorder()
			reached := false
			var seen string

			s.GuardDrag(func(w http.ResponseWriter, r *http.Request) {
				reached = true
				data, _ := io.ReadAll(r.Body)
				seen = string(data)
				w.WriteHeader(tt.status)
			})(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.reached, reached)
			assert.Equal(t, tt.checked, locks.checked)
			assert.Equal(t, tt.released, locks.released)
			if reached {
				assert.Equal(t, tt.body, seen, "the handler still reads the body")
			}
		})
	}

	t.Run("reading is never held back", func(t *testing.T) {
		locks := &dragLockStub{lockedBy: "someone"}
		s := &Service{Guard: &access.Guard{}, Drags: locks}
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, project+"/items/"+scopeItemID, nil)
		req.SetPathValue("itemId", scopeItemID)
		rec := httptest.NewRecorder()

		s.GuardDrag(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, locks.checked)
	})
}
