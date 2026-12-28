package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectSprintStub struct {
	ProjectDataSvc
	sprint *thunderdome.SprintChoice
}

func (s projectSprintStub) GetSprintChoice(context.Context, string) (*thunderdome.SprintChoice, error) {
	if s.sprint == nil {
		return nil, thunderdome.ErrSprintInvalid
	}

	return s.sprint, nil
}

func TestConfirmProjectSprint(t *testing.T) {
	tests := []struct {
		name   string
		sprint *thunderdome.SprintChoice
		want   bool
	}{
		{name: "one of the project's", sprint: &thunderdome.SprintChoice{ProjectID: "mine"}, want: true},
		{name: "not another project's", sprint: &thunderdome.SprintChoice{ProjectID: "theirs"}},
		{name: "not one that can't be picked"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{ProjectDataSvc: projectSprintStub{sprint: tt.sprint}, Logger: otelzap.New(zap.NewNop())}
			w := httptest.NewRecorder()

			got := s.confirmProjectSprint(w, httptest.NewRequest(http.MethodPost, "/", nil), "mine", "sprint")

			assert.Equal(t, tt.want, got)
			if !tt.want {
				assert.Equal(t, http.StatusBadRequest, w.Code)
			}
		})
	}
}
