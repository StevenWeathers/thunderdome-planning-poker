package projectapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// DragLocks holds the work items people are in the middle of dragging, which is only kept in memory
type DragLocks interface {
	CheckItems(projectID string, userID string, itemIDs ...string) error
	ReleaseItems(projectID string, userID string, itemIDs ...string)
}

// GuardDrag refuses to move a work item that someone else is dragging, so their drop isn't overwritten, and lets go of
// the items the person held once their move is saved
func (s *Service) GuardDrag(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Drags == nil || access.IsReadRequest(r) {
			h(w, r)
			return
		}

		projectID := r.PathValue("projectId")
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		itemIDs := s.draggedItemIDs(r)
		if len(itemIDs) == 0 {
			h(w, r)
			return
		}

		if err := s.Drags.CheckItems(projectID, userID, itemIDs...); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "move item", err)
			return
		}

		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h(recorder, r)
		if recorder.status < http.StatusMultipleChoices {
			s.Drags.ReleaseItems(projectID, userID, itemIDs...)
		}
	}
}

// draggedItemIDs are the items a request moves, from its address or from the list in its body
func (s *Service) draggedItemIDs(r *http.Request) []string {
	if itemID := r.PathValue("itemId"); itemID != "" {
		return []string{itemID}
	}
	if r.Body == nil {
		return nil
	}

	// the handler reads the body again, so it is put back
	body, err := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return nil
	}
	var input struct {
		ItemIDs []string `json:"itemIds"`
	}
	if json.Unmarshal(body, &input) != nil {
		return nil
	}

	return input.ItemIDs
}
