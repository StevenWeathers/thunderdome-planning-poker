package workitems

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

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
		{name: "carries the other fields", body: `{` + one + `,"typeId":"` + testEntityID + `","priorityId":"","parentId":"","startDate":"2026-03-01","endDate":"","originalEstimateHours":0,"customFields":{"` + testEntityID + `":"Acme","other":null}}`,
			status: http.StatusOK,
			check: func(t *testing.T, c thunderdome.ItemBulkChange) {
				assert.Equal(t, testEntityID, *c.TypeID)
				assert.Empty(t, *c.PriorityID)
				assert.Empty(t, *c.ParentID)
				assert.Equal(t, "2026-03-01", *c.StartDate)
				assert.Empty(t, *c.EndDate)
				assert.InDelta(t, 0, *c.OriginalEstimateHours, 0)
				assert.Equal(t, "Acme", c.CustomFields[testEntityID])
				assert.Contains(t, c.CustomFields, "other")
				assert.Nil(t, c.CustomFields["other"])
			}},
		{name: "custom fields alone are a change", body: `{` + one + `,"customFields":{"` + testEntityID + `":1}}`,
			status: http.StatusOK},
		{name: "empty custom fields are nothing to change", body: `{` + one + `,"customFields":{}}`,
			status: http.StatusBadRequest},
		{name: "a type cannot be cleared", body: `{` + one + `,"typeId":""}`, status: http.StatusBadRequest},
		{name: "not a priority id", body: `{` + one + `,"priorityId":"one"}`, status: http.StatusBadRequest},
		{name: "not a parent id", body: `{` + one + `,"parentId":"one"}`, status: http.StatusBadRequest},
		{name: "a refused change", body: `{` + one + `,"archive":true}`, err: thunderdome.ErrItemArchived,
			status: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemBulkStub{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}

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
