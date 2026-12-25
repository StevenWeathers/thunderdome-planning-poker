package projectapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestProjectDiagramSpecCreate(t *testing.T) {
	s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop())}
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.SetPathValue("projectId", "4f1b2c3d-0000-4000-8000-000000000001")
		rec := httptest.NewRecorder()
		s.handleProjectDiagramSpecCreate()(rec, req)

		return rec
	}

	t.Run("says which connector is wrong and why", func(t *testing.T) {
		rec := post(`{"name":"Flow","nodes":[{"id":"a","type":"server"}],"edges":[{"from":"a","to":"b"}]}`)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), `connector 1 from \"a\" to \"b\": must join two shapes`)
	})

	t.Run("says which shape has a position that can't be", func(t *testing.T) {
		rec := post(`{"name":"Flow","nodes":[{"id":"a","type":"server","x":1e12}],"edges":[]}`)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "shape 1 has a position or size out of range")
	})
}
