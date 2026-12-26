package diagramlive

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type stubProjects struct {
	member   bool
	role     string
	archived bool
}

func (s stubProjects) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.member, s.role, nil
}

func (s stubProjects) IsProjectArchived(context.Context, string) (bool, error) {
	return s.archived, nil
}

type stubDiagrams struct {
	DiagramDataSvc
	applied int
}

func (s *stubDiagrams) ApplyDiagramOps(_ context.Context, _ string, _ string, _ string,
	_ []thunderdome.DiagramOp) (int, error) {
	s.applied++

	return 7, nil
}

func TestOps(t *testing.T) {
	const value = `{"clientId":"c","seq":3,"ops":[{"op":"remove","id":"a"}]}`
	for name, tc := range map[string]struct {
		projects stubProjects
		applied  bool
	}{
		"member":           {stubProjects{member: true, role: "MEMBER"}, true},
		"viewer":           {stubProjects{member: true, role: thunderdome.EntityViewerUserType}, false},
		"no longer in":     {stubProjects{}, false},
		"archived project": {stubProjects{member: true, role: "ADMIN", archived: true}, false},
	} {
		t.Run(name, func(t *testing.T) {
			diagrams := &stubDiagrams{}
			s := &Service{projectService: tc.projects, diagramService: diagrams}
			s.projects.Store("diagram", "project")
			s.people.Store("user", person{name: "Sam"})

			_, message, err, _ := s.Ops(context.Background(), "diagram", "user", value)

			if !tc.applied {
				assert.Error(t, err)
				assert.Zero(t, diagrams.applied)

				return
			}
			require.NoError(t, err)
			var event struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			}
			require.NoError(t, json.Unmarshal(message, &event))
			assert.Equal(t, EventOps, event.Type)
			assert.JSONEq(t, `{"revision":7,"clientId":"c","seq":3,"ops":[{"op":"remove","id":"a"}]}`, event.Value)
		})
	}
}

func TestPresenceNamesTheSender(t *testing.T) {
	s := &Service{}
	s.people.Store("user", person{name: "Sam"})

	_, message, err, _ := s.Presence(context.Background(), "diagram", "user", `{"clientId":"c","name":"Someone else"}`)

	require.NoError(t, err)
	var event struct {
		Value string `json:"value"`
	}
	require.NoError(t, json.Unmarshal(message, &event))
	assert.JSONEq(t, `{"clientId":"c","name":"Sam"}`, event.Value)
}

func TestLaser(t *testing.T) {
	s := &Service{}

	_, message, err, _ := s.Laser(context.Background(), "diagram", "viewer", `{"clientId":"v","trail":"t","points":[1,2]}`)

	require.NoError(t, err)
	var event struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	require.NoError(t, json.Unmarshal(message, &event))
	assert.Equal(t, EventLaser, event.Type)
	assert.JSONEq(t, `{"clientId":"v","trail":"t","points":[1,2]}`, event.Value)

	for _, value := range []string{"not json", strings.Repeat(" ", presenceMaxBytes+1)} {
		_, _, err, _ = s.Laser(context.Background(), "diagram", "viewer", value)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramInvalid)
	}
}
