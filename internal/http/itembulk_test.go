package http

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemBulkStub struct {
	WorkItemDataSvc
	ids    []string
	change *thunderdome.ItemBulkChange
	err    error
}

func (s *itemBulkStub) ChangeItems(_ context.Context, _ string, ids []string, change thunderdome.ItemBulkChange) error {
	s.ids, s.change = ids, &change
	return s.err
}

func TestItemBulkHandler(t *testing.T) {
	validate = validator.New()

	one := `"itemIds":["` + testEntityID + `"]`
	many := `"itemIds":[` + strings.Repeat(`"`+testEntityID+`",`, thunderdome.ItemBulkMaxItems) + `"` + testEntityID + `"]`
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		check  func(*testing.T, thunderdome.ItemBulkChange)
	}{
		{name: "carries only what was sent", body: `{` + one + `,"sprintId":"","assigneeIds":[]}`, status: http.StatusOK,
			check: func(t *testing.T, c thunderdome.ItemBulkChange) {
				assert.Empty(t, *c.SprintID)
				assert.Empty(t, *c.AssigneeIDs)
				assert.Nil(t, c.StatusID)
				assert.Nil(t, c.ReleaseID)
				assert.False(t, c.Archive)
				assert.Equal(t, testUserID, c.ActorID)
				assert.False(t, c.ActorIsProjectAdmin)
			}},
		{name: "archives", body: `{` + one + `,"archive":true}`, status: http.StatusOK,
			check: func(t *testing.T, c thunderdome.ItemBulkChange) { assert.True(t, c.Archive) }},
		{name: "nothing to change", body: `{` + one + `}`, status: http.StatusBadRequest},
		{name: "no items", body: `{"itemIds":[],"archive":true}`, status: http.StatusBadRequest},
		{name: "too many items", body: `{` + many + `,"archive":true}`, status: http.StatusBadRequest},
		{name: "not an item id", body: `{"itemIds":["one"],"archive":true}`, status: http.StatusBadRequest},
		{name: "a status cannot be cleared", body: `{` + one + `,"statusId":""}`, status: http.StatusBadRequest},
		{name: "not a sprint id", body: `{` + one + `,"sprintId":"one"}`, status: http.StatusBadRequest},
		{name: "not an assignee id", body: `{` + one + `,"assigneeIds":["one"]}`, status: http.StatusBadRequest},
		{name: "a refused change", body: `{` + one + `,"archive":true}`, err: thunderdome.ErrItemArchived,
			status: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemBulkStub{err: tt.err}
			s := projectService(&projectStub{})
			s.WorkItemDataSvc = stub

			rec := serveProject(s.handleProjectItemBulk(), http.MethodPut, tt.body, "REGISTERED", "MEMBER",
				map[string]string{"projectId": testProjectID})

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusBadRequest {
				assert.Nil(t, stub.change)
			}
			if tt.check != nil {
				assert.Equal(t, []string{testEntityID}, stub.ids)
				tt.check(t, *stub.change)
			}
		})
	}
}
