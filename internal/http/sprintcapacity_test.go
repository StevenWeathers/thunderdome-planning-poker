package http

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the route tests use the sprint stub
func (s *sprintStub) GetSprintCapacity(context.Context, string, string) (*thunderdome.SprintCapacity, error) {
	return &thunderdome.SprintCapacity{}, s.err
}

func (s *sprintStub) SetSprintCapacity(context.Context, string, string, string, thunderdome.SprintCapacityInput) error {
	return s.err
}

func (s *sprintStub) ClearSprintCapacity(context.Context, string, string, string) error { return s.err }
