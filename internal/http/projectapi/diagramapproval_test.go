package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func (s *diagramStub) DecideDiagramApproval(_ context.Context, _ string, _ string, _ string, _ int,
	decision string, _ string) error {
	s.name = decision

	return s.err
}

func (s *diagramStub) RequestDiagramApproval(_ context.Context, _ string, _ string, _ string, _ int,
	ids []string) error {
	s.name = strings.Join(ids, ",")

	return s.err
}

func TestHandleProjectDiagramSignOff(t *testing.T) {
	const id = "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55"
	ask := (*Service).handleProjectDiagramApprovalRequest
	decide := (*Service).handleProjectDiagramDecision
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		version string
		body    string
		status  int
		reached string
	}{
		{"asks", ask, "1", `{"userIds":["` + id + `"]}`, http.StatusOK, id},
		{"asks no one", ask, "1", `{"userIds":[]}`, http.StatusBadRequest, ""},
		{"asks a bad id", ask, "1", `{"userIds":["x"]}`, http.StatusBadRequest, ""},
		{"bad version", ask, "0", `{"userIds":["` + id + `"]}`, http.StatusBadRequest, ""},
		{"approves", decide, "1", `{"decision":"approved"}`, http.StatusOK, "approved"},
		{"unknown decision", decide, "1", `{"decision":"maybe"}`, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &diagramStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", id)
			req.SetPathValue("diagramId", id)
			req.SetPathValue("version", tt.version)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.reached, stub.name)
		})
	}
}
