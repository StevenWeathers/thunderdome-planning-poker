package diagramapi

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
	err     error
	name    string
	creator string
}

func (s *diagramStub) UpdateDiagram(_ context.Context, _ thunderdome.DiagramScope, _ string, _ string, name string,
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

			s.handleDiagramUpdate("projectId")(rec, req)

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

func (s *diagramStub) SetDiagramDetails(_ context.Context, _ thunderdome.DiagramScope, _ string, description string,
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

			s.handleDiagramDetails("projectId")(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.name)
		})
	}
}

func (s *diagramStub) SetDiagramFavorite(_ context.Context, _ thunderdome.DiagramScope, _ string, _ string, favorite bool) error {
	s.name = strconv.FormatBool(favorite)

	return s.err
}

func (s *diagramStub) SetDiagramWatch(_ context.Context, _ thunderdome.DiagramScope, _ string, _ string, watching bool) error {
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

			s.handleDiagramFavorite("projectId", tt.favorite)(rec, req)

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

			s.handleDiagramWatch("projectId", tt.watching)(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.reached, stub.name)
		})
	}
}

type ownersStub struct {
	Owners
	draws   bool
	targets []*thunderdome.DiagramTarget
}

func (s ownersStub) CanDraw(context.Context, string, string, thunderdome.DiagramTarget) bool {
	return s.draws
}

func (s ownersStub) Targets(context.Context, string) ([]*thunderdome.DiagramTarget, error) {
	return s.targets, nil
}

func (s *diagramStub) MoveDiagram(_ context.Context, _ thunderdome.DiagramScope, _ string,
	target thunderdome.DiagramScope, _ map[string]string) error {
	s.name = target.ProjectID + target.TeamID

	return s.err
}

func (s *diagramStub) CloneDiagram(_ context.Context, _ thunderdome.DiagramScope, _ string, _ string,
	target thunderdome.DiagramScope, _ string, _ int, _ map[string]string) (*thunderdome.Diagram, error) {
	s.name = target.ProjectID + target.TeamID

	return &thunderdome.Diagram{}, s.err
}

func (s *diagramStub) GetDiagram(context.Context, thunderdome.DiagramScope, string) (*thunderdome.Diagram, error) {
	return &thunderdome.Diagram{CreatedBy: s.creator}, s.err
}

func (s *diagramStub) DiagramImages(context.Context, thunderdome.DiagramScope, string) ([]string, error) {
	return nil, nil
}

func (s *diagramStub) DeleteDiagram(context.Context, thunderdome.DiagramScope, string) error {
	s.name = "deleted"

	return s.err
}

func TestHandleDiagramTransfer(t *testing.T) {
	const source = "2a0b7a53-7a34-4b4e-9a3a-1c2e6f0f9b11"
	const target = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	tests := []struct {
		name    string
		draws   bool
		move    bool
		body    string
		status  int
		reached string
	}{
		{"moves to a project written to", true, true, `{"targetProjectId":"` + target + `"}`, http.StatusOK, target},
		{"not moved to one only viewed", false, true, `{"targetProjectId":"` + target + `"}`, http.StatusForbidden, ""},
		{"not cloned into another's", false, false, `{"name":"Copy","targetProjectId":"` + target + `"}`,
			http.StatusForbidden, ""},
		{"cloned within the project", false, false, `{"name":"Copy"}`, http.StatusOK, source},
		{"a clone needs a name", true, false, `{}`, http.StatusBadRequest, ""},
		{"moves to a team written to", true, true, `{"kind":"team","id":"` + target + `"}`, http.StatusOK, target},
		{"not to a team the person doesn't know of", true, true, `{"kind":"team","id":"` + source + `"}`,
			http.StatusForbidden, ""},
		{"not to where it is", true, true, `{"kind":"project","id":"` + source + `"}`, http.StatusBadRequest, ""},
		{"not to an unknown kind", true, true, `{"kind":"user","id":"` + target + `"}`, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub, Owners: ownersStub{
				draws: tt.draws, targets: []*thunderdome.DiagramTarget{{Kind: "team", ID: target}},
			}}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, source)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", source)
			req.SetPathValue("diagramId", target)
			rec := httptest.NewRecorder()

			handler := s.handleDiagramClone("projectId")
			if tt.move {
				handler = s.handleDiagramMove("projectId")
			}
			handler(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.reached, stub.name)
		})
	}
}

func TestDeleteForOwnersOtherThanProjects(t *testing.T) {
	const id = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	admin := thunderdome.AdminUserType
	member := "MEMBER"
	tests := []struct {
		name    string
		creator string
		role    *string
		status  int
	}{
		{"by whoever made it", "me", &member, http.StatusOK},
		{"by an admin of the team", "another", &admin, http.StatusOK},
		{"not by another member", "another", &member, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{creator: tt.creator}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "me")
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			ctx = context.WithValue(ctx, web.ContextKeyUserTeamRoles, &thunderdome.UserTeamRoleInfo{TeamRole: tt.role})
			req := httptest.NewRequestWithContext(ctx, http.MethodDelete, "/", nil)
			req.SetPathValue("teamId", id)
			req.SetPathValue("diagramId", id)
			rec := httptest.NewRecorder()

			s.handleDiagramDelete("teamId")(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.status == http.StatusOK, stub.name == "deleted")
		})
	}
}
