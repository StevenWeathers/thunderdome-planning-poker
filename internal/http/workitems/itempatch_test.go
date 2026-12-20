package workitems

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemPatchStub struct {
	WorkItemDataSvc
	patch *thunderdome.ItemPatch
}

func (s *itemPatchStub) PatchItem(_ context.Context, _ string, _ string, patch thunderdome.ItemPatch,
) (*thunderdome.Item, error) {
	s.patch = &patch
	return &thunderdome.Item{}, nil
}

func TestItemPatchHandler(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name   string
		body   string
		status int
		check  func(*testing.T, thunderdome.ItemPatch)
	}{
		{name: "carries only what was sent", body: `{"title":"  New  "}`, status: http.StatusOK,
			check: func(t *testing.T, p thunderdome.ItemPatch) {
				assert.Equal(t, "New", *p.Title)
				assert.Nil(t, p.StatusID)
				assert.Nil(t, p.AssigneeIDs)
				assert.Nil(t, p.SprintID)
				assert.Equal(t, testUserID, p.ActorID)
			}},
		{name: "empty values clear", body: `{"priorityId":"","sprintId":"","assigneeIds":[]}`, status: http.StatusOK,
			check: func(t *testing.T, p thunderdome.ItemPatch) {
				assert.Empty(t, *p.PriorityID)
				assert.Empty(t, *p.SprintID)
				assert.Empty(t, *p.AssigneeIDs)
			}},
		{name: "estimate clears with zero", body: `{"originalEstimateHours":0}`, status: http.StatusOK,
			check: func(t *testing.T, p thunderdome.ItemPatch) {
				assert.InDelta(t, 0, *p.OriginalEstimateHours, 0)
			}},
		{name: "a blank title", body: `{"title":"  "}`, status: http.StatusBadRequest},
		{name: "no type", body: `{"typeId":""}`, status: http.StatusBadRequest},
		{name: "not an id", body: `{"sprintId":"one"}`, status: http.StatusBadRequest},
		{name: "not an assignee id", body: `{"assigneeIds":["one"]}`, status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemPatchStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}

			rec := serveProject(s.handleProjectItemPatch(), http.MethodPatch, tt.body, "REGISTERED", "MEMBER",
				map[string]string{"projectId": testProjectID, "itemId": testEntityID})

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check == nil {
				assert.Nil(t, stub.patch)
				return
			}
			tt.check(t, *stub.patch)
		})
	}
}
