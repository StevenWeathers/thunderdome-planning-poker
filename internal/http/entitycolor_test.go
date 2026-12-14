package http

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type colorStub struct {
	TeamDataSvc
	OrganizationDataSvc
	color  string
	called bool
}

func (c *colorStub) TeamCreate(_ context.Context, _ string, name string, color string) (*thunderdome.Team, error) {
	c.called, c.color = true, color
	return &thunderdome.Team{Name: name, Color: thunderdome.EntityColorOrDefault(color)}, nil
}

func (c *colorStub) OrganizationCreate(_ context.Context, _ string, name string, color string) (*thunderdome.Organization, error) {
	c.called, c.color = true, color
	return &thunderdome.Organization{Name: name, Color: thunderdome.EntityColorOrDefault(color)}, nil
}

func (c *colorStub) OrganizationUpdate(_ context.Context, _ string, name string, color string) (*thunderdome.Organization, error) {
	c.called, c.color = true, color
	return &thunderdome.Organization{Name: name, Color: color}, nil
}

func (c *colorStub) DepartmentCreate(_ context.Context, _ string, name string, color string) (*thunderdome.Department, error) {
	c.called, c.color = true, color
	return &thunderdome.Department{Name: name, Color: thunderdome.EntityColorOrDefault(color)}, nil
}

func (c *colorStub) DepartmentUpdate(_ context.Context, _ string, name string, color string) (*thunderdome.Department, error) {
	c.called, c.color = true, color
	return &thunderdome.Department{Name: name, Color: color}, nil
}

func (c *colorStub) OrganizationTeamCreate(_ context.Context, _ string, name string, color string) (*thunderdome.Team, error) {
	c.called, c.color = true, color
	return &thunderdome.Team{Name: name, Color: thunderdome.EntityColorOrDefault(color)}, nil
}

func (c *colorStub) DepartmentTeamCreate(_ context.Context, _ string, name string, color string) (*thunderdome.Team, error) {
	c.called, c.color = true, color
	return &thunderdome.Team{Name: name, Color: thunderdome.EntityColorOrDefault(color)}, nil
}

func TestEntityColorInRequests(t *testing.T) {
	path := map[string]string{"userId": testUserID, "orgId": testEntityID, "departmentId": testEntityID, "teamId": testEntityID}
	handlers := map[string]func(*Service) http.HandlerFunc{
		"create team":              (*Service).handleCreateTeam,
		"create organization":      (*Service).handleCreateOrganization,
		"update organization":      (*Service).handleOrganizationUpdate,
		"create department":        (*Service).handleCreateDepartment,
		"update department":        (*Service).handleDepartmentUpdate,
		"create organization team": (*Service).handleCreateOrganizationTeam,
		"create department team":   (*Service).handleCreateDepartmentTeam,
	}

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantColor  string
	}{
		{"a label color is passed on", `{"name":"Core","color":"teal"}`, http.StatusOK, "teal"},
		{"spaces around it are trimmed", `{"name":"Core","color":" rose "}`, http.StatusOK, "rose"},
		{"leaving it out passes none, which keeps or defaults it", `{"name":"Core"}`, http.StatusOK, ""},
		{"an unknown color is refused", `{"name":"Core","color":"mauve"}`, http.StatusBadRequest, ""},
		{"a hex color is refused", `{"name":"Core","color":"#ff0000"}`, http.StatusBadRequest, ""},
	}

	for handlerName, handler := range handlers {
		for _, tt := range tests {
			t.Run(handlerName+": "+tt.name, func(t *testing.T) {
				stub := &colorStub{}
				s := &Service{
					Config: &Config{OrganizationsEnabled: true}, TeamDataSvc: stub, OrganizationDataSvc: stub,
					Logger: otelzap.New(zap.NewNop()),
				}

				rec := serveProject(handler(s), http.MethodPost, tt.body, "REGISTERED", "ADMIN", path)

				assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
				assert.Equal(t, tt.wantStatus == http.StatusOK, stub.called)
				assert.Equal(t, tt.wantColor, stub.color)
			})
		}
	}
}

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
