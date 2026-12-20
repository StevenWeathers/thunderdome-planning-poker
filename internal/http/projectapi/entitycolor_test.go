package projectapi

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectColorInRequests(t *testing.T) {
	path := map[string]string{"teamId": testEntityID, "projectId": testProjectID}

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantColor  string
	}{
		{"a label color is stored", `{"projectKey":"ABC","name":"n","color":"violet"}`, http.StatusOK, "violet"},
		{"leaving it out sends none, which defaults or keeps it", `{"projectKey":"ABC","name":"n"}`, http.StatusOK, ""},
		{"an unknown color is refused", `{"projectKey":"ABC","name":"n","color":"mauve"}`, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run("create: "+tt.name, func(t *testing.T) {
			stub := &projectStub{}

			rec := serveProject(projectService(stub).handleTeamProjectCreate(), http.MethodPost, tt.body, "REGISTERED", "ADMIN", path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, tt.wantColor, stub.created.Color)
				assert.Contains(t, rec.Body.String(), `"color":"`+tt.wantColor+`"`)
			} else {
				assert.Nil(t, stub.created)
				assert.Contains(t, rec.Body.String(), "ENTITY_COLOR_INVALID")
			}
		})
	}
}
