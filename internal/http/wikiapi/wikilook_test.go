package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *wikiStub) SetPageLook(_ context.Context, _ string, _ string, look thunderdome.WikiPageLook) error {
	s.calls++
	s.look = look
	return s.err
}

func TestWikiPageLook(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	tests := []struct {
		name       string
		body       string
		role       string
		wantStatus int
		wantCalls  int
	}{
		{"sets them", `{"icon":" 🚀 ","cover":"color:blue"}`, "MEMBER", http.StatusOK, 1},
		{"refuses an image from elsewhere", `{"cover":"https://example.com/a.png"}`, "MEMBER", http.StatusBadRequest, 0},
		{"a viewer can't", `{"icon":"🚀"}`, "VIEWER", http.StatusForbidden, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: "w1"}

			rec := serveProject(wikiService(stub).handleWikiPageLook("projectId"), http.MethodPut, tt.body,
				"REGISTERED", tt.role, path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantCalls, stub.calls)
			if tt.wantCalls > 0 {
				assert.Equal(t, thunderdome.WikiPageLook{Icon: "🚀", Cover: "color:blue"}, stub.look)
			}
		})
	}
}
