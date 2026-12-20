package projectapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectLabelStub struct {
	WorkItemDataSvc
	err     error
	input   thunderdome.ProjectLabelInput
	userID  string
	targets []string
	called  bool
}

func (s *projectLabelStub) ListProjectLabels(context.Context, string) ([]*thunderdome.ProjectLabel, error) {
	s.called = true
	return []*thunderdome.ProjectLabel{{ID: testEntityID, Name: "bug", Color: "red", ItemCount: 2}}, s.err
}

func (s *projectLabelStub) CreateProjectLabel(_ context.Context, _ string, input thunderdome.ProjectLabelInput,
) (*thunderdome.ProjectLabel, error) {
	s.called, s.input = true, input
	return &thunderdome.ProjectLabel{Name: input.Name, Color: input.Color}, s.err
}

func (s *projectLabelStub) UpdateProjectLabel(_ context.Context, _ string, _ string, userID string,
	input thunderdome.ProjectLabelInput,
) (*thunderdome.ProjectLabel, error) {
	s.called, s.input, s.userID = true, input, userID
	return &thunderdome.ProjectLabel{Name: input.Name, Color: input.Color}, s.err
}

func (s *projectLabelStub) DeleteProjectLabel(_ context.Context, _ string, _ string, userID string) error {
	s.called, s.userID = true, userID
	return s.err
}

func (s *projectLabelStub) MergeProjectLabels(_ context.Context, _ string, _ string, sourceIDs []string, userID string,
) (*thunderdome.ProjectLabel, error) {
	s.called, s.targets, s.userID = true, sourceIDs, userID
	return &thunderdome.ProjectLabel{Name: "bug"}, s.err
}

func TestProjectLabelHandlers(t *testing.T) {
	validate = validator.New()
	path := map[string]string{"projectId": testProjectID, "labelId": testEntityID}

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		method  string
		body    string
		err     error
		status  int
		called  bool
		check   func(*testing.T, *projectLabelStub)
	}{
		{"list", (*Service).handleGetProjectLabels, http.MethodGet, "", nil, http.StatusOK, true, nil},
		{"create tidies the name", (*Service).handleProjectLabelCreate, http.MethodPost,
			`{"name":"  Tech   debt ","color":"red"}`, nil, http.StatusCreated, true,
			func(t *testing.T, s *projectLabelStub) {
				assert.Equal(t, thunderdome.ProjectLabelInput{Name: "Tech debt", Color: "red"}, s.input)
			}},
		{"create defaults the color", (*Service).handleProjectLabelCreate, http.MethodPost,
			`{"name":"bug"}`, nil, http.StatusCreated, true,
			func(t *testing.T, s *projectLabelStub) { assert.Equal(t, "gray", s.input.Color) }},
		{"create without a name", (*Service).handleProjectLabelCreate, http.MethodPost,
			`{"name":" "}`, nil, http.StatusBadRequest, false, nil},
		{"create with an unknown color", (*Service).handleProjectLabelCreate, http.MethodPost,
			`{"name":"bug","color":"brown"}`, nil, http.StatusBadRequest, false, nil},
		{"create twice", (*Service).handleProjectLabelCreate, http.MethodPost,
			`{"name":"bug"}`, thunderdome.ErrProjectLabelExists, http.StatusConflict, true, nil},
		{"create over the limit", (*Service).handleProjectLabelCreate, http.MethodPost,
			`{"name":"bug"}`, thunderdome.ErrProjectLabelLimitReached, http.StatusConflict, true, nil},
		{"update", (*Service).handleProjectLabelUpdate, http.MethodPut,
			`{"name":"defect","color":"blue"}`, nil, http.StatusOK, true,
			func(t *testing.T, s *projectLabelStub) { assert.Equal(t, testUserID, s.userID) }},
		{"update a label that is gone", (*Service).handleProjectLabelUpdate, http.MethodPut,
			`{"name":"defect"}`, thunderdome.ErrProjectLabelNotFound, http.StatusNotFound, true, nil},
		{"delete", (*Service).handleProjectLabelDelete, http.MethodDelete, "", nil, http.StatusOK, true, nil},
		{"delete a label that is gone", (*Service).handleProjectLabelDelete, http.MethodDelete, "",
			thunderdome.ErrProjectLabelNotFound, http.StatusNotFound, true, nil},
		{"merge", (*Service).handleProjectLabelMerge, http.MethodPost,
			`{"sourceIds":["` + testProjectID + `"]}`, nil, http.StatusOK, true,
			func(t *testing.T, s *projectLabelStub) { assert.Equal(t, []string{testProjectID}, s.targets) }},
		{"merge nothing", (*Service).handleProjectLabelMerge, http.MethodPost,
			`{"sourceIds":[]}`, nil, http.StatusBadRequest, false, nil},
		{"merge what is not an id", (*Service).handleProjectLabelMerge, http.MethodPost,
			`{"sourceIds":["bug"]}`, nil, http.StatusBadRequest, false, nil},
		{"merge into itself", (*Service).handleProjectLabelMerge, http.MethodPost,
			`{"sourceIds":["` + testEntityID + `"]}`, thunderdome.ErrProjectLabelInvalid, http.StatusBadRequest, true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &projectLabelStub{err: tt.err}
			s := projectService(&projectStub{})
			s.WorkItemDataSvc = stub

			rec := serveProject(tt.handler(s), tt.method, tt.body, "REGISTERED", "ADMIN", path)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
