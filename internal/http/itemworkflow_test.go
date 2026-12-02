package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const workflowTypeID = "88888888-8888-4888-8888-888888888888"

type workflowStub struct {
	WorkItemDataSvc
	err      error
	scope    thunderdome.ItemScope
	saved    thunderdome.ItemWorkflow
	called   bool
	existing []*thunderdome.ItemWorkflow
}

func (s *workflowStub) GetItemWorkflows(_ context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ItemWorkflow, error) {
	s.scope = scope
	return s.existing, s.err
}

func (s *workflowStub) SetItemWorkflow(_ context.Context, scope thunderdome.ItemScope, workflow thunderdome.ItemWorkflow) error {
	s.called, s.scope, s.saved = true, scope, workflow
	return s.err
}

func TestHandleItemWorkflowSave(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		id     string
		body   string
		err    error
		status int
		called bool
	}{
		{"saves a workflow", "orgId", scopeOrgID, `{"transitions":[{"fromStatusId":"a","toStatusId":"b"}],"requirements":[{"statusId":"b","fields":["assignee"]}]}`, nil, http.StatusOK, true},
		{"saves for a team", "teamId", scopeTeamID, `{"transitions":[],"requirements":[]}`, nil, http.StatusOK, true},
		{"saves for a department", "departmentId", scopeDeptID, `{}`, nil, http.StatusOK, true},
		{"a status to itself", "orgId", scopeOrgID, `{"transitions":[{"fromStatusId":"a","toStatusId":"a"}]}`, nil, http.StatusBadRequest, false},
		{"a field that can't be required", "orgId", scopeOrgID, `{"requirements":[{"statusId":"a","fields":["color"]}]}`, nil, http.StatusBadRequest, false},
		{"not JSON", "orgId", scopeOrgID, `nope`, nil, http.StatusBadRequest, false},
		{"not an ID", "orgId", "nope", `{}`, nil, http.StatusBadRequest, false},
		{"a status the scope doesn't offer", "orgId", scopeOrgID, `{}`, thunderdome.ErrItemWorkflowInvalid, http.StatusBadRequest, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &workflowStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue(tt.path, tt.id)
			req.SetPathValue("typeId", workflowTypeID)
			rec := httptest.NewRecorder()

			s.saveItemWorkflow(tt.path)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			if tt.called {
				assert.Equal(t, workflowTypeID, stub.saved.TypeID)
			}
		})
	}
}

func TestHandleGetItemWorkflows(t *testing.T) {
	stub := &workflowStub{existing: []*thunderdome.ItemWorkflow{{TypeID: workflowTypeID}}}
	s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	req.SetPathValue("teamId", scopeTeamID)
	rec := httptest.NewRecorder()

	s.handleGetTeamItemWorkflows()(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, scopeTeamID, stub.scope.TeamID)
	var response struct {
		Data []thunderdome.ItemWorkflow `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	require.Len(t, response.Data, 1)
	assert.Equal(t, workflowTypeID, response.Data[0].TypeID)
}

func TestWorkItemFailureForWorkflowRules(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"a move the workflow doesn't allow", thunderdome.ErrItemTransitionNotAllowed, http.StatusConflict,
			"ITEM_TRANSITION_NOT_ALLOWED"},
		{"names the fields still to fill in", &thunderdome.ItemFieldsRequiredError{Fields: []string{"assignee", "labels"}},
			http.StatusBadRequest, "ITEM_FIELDS_REQUIRED:assignee,labels"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop())}
			rec := httptest.NewRecorder()

			s.workItemFailure(rec, httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", nil), "save", tt.err)

			assert.Equal(t, tt.status, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.message)
		})
	}
}
