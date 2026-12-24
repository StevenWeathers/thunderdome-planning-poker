package projectapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramStub struct {
	DiagramDataSvc
	err  error
	name string
}

func (s *diagramStub) UpdateDiagram(_ context.Context, _ string, _ string, _ string, name string,
	data thunderdome.DiagramData, revision int) (*thunderdome.Diagram, error) {
	s.name = name

	return &thunderdome.Diagram{Name: name, Data: data, Revision: revision + 1}, s.err
}

func TestHandleProjectDiagramUpdate(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		saved  string
	}{
		{"saves", `{"name":" Flow ","data":{},"revision":1}`, nil, http.StatusOK, "Flow"},
		{"no name", `{"name":" ","data":{},"revision":1}`, nil, http.StatusBadRequest, ""},
		{"bad shape", `{"name":"Flow","data":{"nodes":[{"id":"a","type":"x"}]}}`, nil, http.StatusBadRequest, ""},
		{"not json", `{`, nil, http.StatusBadRequest, ""},
		{"changed by another", `{"name":"Flow","data":{}}`, thunderdome.ErrDiagramChanged, http.StatusConflict, "Flow"},
		{"gone", `{"name":"Flow","data":{}}`, thunderdome.ErrDiagramNotFound, http.StatusNotFound, "Flow"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", "2a0b7a53-7a34-4b4e-9a3a-1c2e6f0f9b11")
			req.SetPathValue("diagramId", "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55")
			rec := httptest.NewRecorder()

			s.handleProjectDiagramUpdate()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.name)
		})
	}
}

func (s *diagramStub) AttachDiagram(_ context.Context, _ string, _ string, diagramID string, _ string) error {
	s.name = diagramID

	return s.err
}

func TestHandleItemDiagramAttach(t *testing.T) {
	const id = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	tests := []struct {
		name    string
		diagram string
		err     error
		status  int
	}{
		{"attaches", id, nil, http.StatusOK},
		{"not an id", "x", nil, http.StatusBadRequest},
		{"not of the project", id, thunderdome.ErrDiagramNotFound, http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPut, "/", nil)
			req.SetPathValue("projectId", "2a0b7a53-7a34-4b4e-9a3a-1c2e6f0f9b11")
			req.SetPathValue("itemId", "5c1e0a44-9f1b-4d22-a1c4-0f7e2b9d6a21")
			req.SetPathValue("diagramId", tt.diagram)
			rec := httptest.NewRecorder()

			s.handleItemDiagramAttach()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
		})
	}
}

func (s *diagramStub) SetDiagramDetails(_ context.Context, _ string, _ string, description string,
	labelIDs []string) error {
	s.name = fmt.Sprintf("%s %d", description, len(labelIDs))

	return s.err
}

func TestHandleProjectDiagramDetails(t *testing.T) {
	const id = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	tests := []struct {
		name   string
		body   string
		status int
		saved  string
	}{
		{"saves, each label once", `{"description":" Flow ","labelIds":["` + id + `","` + id + `"]}`, http.StatusOK, "Flow 1"},
		{"too long", `{"description":"` + strings.Repeat("a", thunderdome.DiagramDescriptionMaxLength+1) + `"}`,
			http.StatusBadRequest, ""},
		{"not an id", `{"labelIds":["x"]}`, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", "2a0b7a53-7a34-4b4e-9a3a-1c2e6f0f9b11")
			req.SetPathValue("diagramId", id)
			rec := httptest.NewRecorder()

			s.handleProjectDiagramDetails()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.name)
		})
	}
}

func (s *diagramStub) SetDiagramFavorite(_ context.Context, _ string, _ string, _ string, favorite bool) error {
	s.name = strconv.FormatBool(favorite)

	return s.err
}

func (s *diagramStub) SetDiagramWatch(_ context.Context, _ string, _ string, _ string, watching bool) error {
	s.name = strconv.FormatBool(watching)

	return s.err
}

func TestHandleProjectDiagramFavorite(t *testing.T) {
	const id = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	tests := []struct {
		name     string
		diagram  string
		err      error
		favorite bool
		status   int
		reached  string
	}{
		{"marks", id, nil, true, http.StatusOK, "true"},
		{"unmarks", id, nil, false, http.StatusOK, "false"},
		{"no such diagram", id, thunderdome.ErrDiagramNotFound, true, http.StatusNotFound, "true"},
		{"not an id", "x", nil, true, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPut, "/", nil)
			req.SetPathValue("projectId", id)
			req.SetPathValue("diagramId", tt.diagram)
			rec := httptest.NewRecorder()

			s.handleProjectDiagramFavorite(tt.favorite)(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.reached, stub.name)
		})
	}
}

func TestHandleProjectDiagramWatch(t *testing.T) {
	const id = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	tests := []struct {
		name     string
		diagram  string
		err      error
		watching bool
		status   int
		reached  string
	}{
		{"watches", id, nil, true, http.StatusOK, "true"},
		{"stops", id, nil, false, http.StatusOK, "false"},
		{"no such diagram", id, thunderdome.ErrDiagramNotFound, true, http.StatusNotFound, "true"},
		{"not an id", "x", nil, true, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPut, "/", nil)
			req.SetPathValue("projectId", id)
			req.SetPathValue("diagramId", tt.diagram)
			rec := httptest.NewRecorder()

			s.handleProjectDiagramWatch(tt.watching)(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.reached, stub.name)
		})
	}
}

type targetProjectStub struct {
	ProjectDataSvc
	role string
}

func (s targetProjectStub) IsUserProjectMember(_ context.Context, _ string, _ string) (bool, string, error) {
	return s.role != "", s.role, nil
}

func (s *diagramStub) MoveDiagram(_ context.Context, _ string, _ string, target string) error {
	s.name = target

	return s.err
}

func (s *diagramStub) CloneDiagram(_ context.Context, _ string, _ string, _ string, target string, _ string,
	_ int) (*thunderdome.Diagram, error) {
	s.name = target

	return &thunderdome.Diagram{}, s.err
}

func TestHandleProjectDiagramTransfer(t *testing.T) {
	const source = "2a0b7a53-7a34-4b4e-9a3a-1c2e6f0f9b11"
	const target = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	tests := []struct {
		name    string
		role    string
		move    bool
		body    string
		status  int
		reached string
	}{
		{"moves to a project written to", "MEMBER", true, `{"targetProjectId":"` + target + `"}`, http.StatusOK, target},
		{"not moved to one only viewed", thunderdome.EntityViewerUserType, true, `{"targetProjectId":"` + target + `"}`,
			http.StatusForbidden, ""},
		{"not cloned into another's", "", false, `{"name":"Copy","targetProjectId":"` + target + `"}`,
			http.StatusForbidden, ""},
		{"cloned within the project", "", false, `{"name":"Copy"}`, http.StatusOK, source},
		{"a clone needs a name", "MEMBER", false, `{}`, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub,
				ProjectDataSvc: targetProjectStub{role: tt.role}}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, source)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", source)
			req.SetPathValue("diagramId", target)
			rec := httptest.NewRecorder()

			handler := s.handleProjectDiagramClone()
			if tt.move {
				handler = s.handleProjectDiagramMove()
			}
			handler(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.reached, stub.name)
		})
	}
}
