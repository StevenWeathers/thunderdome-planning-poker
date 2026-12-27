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

type stubDiagrams struct {
	applied int
	scope   thunderdome.DiagramScope
}

func (s *stubDiagrams) ApplyDiagramOps(_ context.Context, scope thunderdome.DiagramScope, _ string, _ string,
	_ []thunderdome.DiagramOp) (int, error) {
	s.applied++
	s.scope = scope

	return 7, nil
}

// seated is a service with one person at the diagram
func seated(diagrams DiagramDataSvc, who person) *Service {
	return &Service{diagrams: diagrams, people: map[seat]person{{"diagram", "user"}: who}}
}

func TestOps(t *testing.T) {
	const value = `{"clientId":"c","seq":3,"ops":[{"op":"remove","id":"a"}]}`
	for name, draws := range map[string]bool{"may draw": true, "may no longer draw": false} {
		t.Run(name, func(t *testing.T) {
			diagrams := &stubDiagrams{}
			scope := thunderdome.DiagramScope{TeamID: "team"}
			s := seated(diagrams, person{name: "Sam", scope: scope, draws: func() bool { return draws }})

			_, message, err, _ := s.Ops(context.Background(), "diagram", "user", value)

			if !draws {
				assert.Error(t, err)
				assert.Zero(t, diagrams.applied)

				return
			}
			require.NoError(t, err)
			assert.Equal(t, scope, diagrams.scope)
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

func TestOpsRefusesWhoeverDidNotConnect(t *testing.T) {
	diagrams := &stubDiagrams{}
	s := seated(diagrams, person{draws: func() bool { return true }})

	_, _, err, _ := s.Ops(context.Background(), "diagram", "stranger", `{"ops":[]}`)

	assert.ErrorIs(t, err, errNotAllowed)
	assert.Zero(t, diagrams.applied)
}

func TestPresenceNamesTheSender(t *testing.T) {
	s := seated(nil, person{name: "Sam"})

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
