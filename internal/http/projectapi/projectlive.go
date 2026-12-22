package projectapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// Broadcaster tells those looking at a project that it changed
type Broadcaster interface {
	Publish(projectID string, actorID string, change projectlive.Change)
}

// liveSections are the parts of a project, by the first part of their address under it, whose changes are announced
var liveSections = map[string]bool{
	"items": true, "item-bulk": true, "item-release": true, "item-sprint": true, "sprints": true, "releases": true,
	"board-limits": true, "board-settings": true, "boards": true, "item-templates": true, "item-forms": true,
	"cycle-settings":    true,
	"cooldown-settings": true,
	"sprint-settings":   true,
	"appetite-settings": true,
}

// statusRecorder notes the status a handler answers with
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the writer underneath
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// AnnounceChange tells those looking at the project when a request changed its work items, sprints or releases. Only
// requests that worked are announced.
func (s *Service) AnnounceChange(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Live == nil || access.IsReadRequest(r) {
			h(w, r)
			return
		}

		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h(recorder, r)
		if recorder.status >= http.StatusMultipleChoices {
			return
		}

		// the address is /api/projects/{projectId}/{section}/..., behind any path prefix
		_, after, found := strings.Cut(r.URL.Path, "/api/projects/")
		if !found {
			return
		}
		parts := strings.Split(after, "/")
		if len(parts) < 2 || !liveSections[parts[1]] {
			return
		}

		section := parts[1]
		if section == "item-forms" {
			// a form makes a work item
			section = "items"
		}
		actorID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		s.Live.Publish(r.PathValue("projectId"), actorID, projectlive.Change{
			Section: section, ItemID: r.PathValue("itemId"),
		})
	}
}
