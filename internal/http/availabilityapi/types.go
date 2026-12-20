package availabilityapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AvailabilityDataSvc is what these handlers need of it
type AvailabilityDataSvc interface {
	ListTeamAvailability(ctx context.Context, teamID string) ([]*thunderdome.TeamMemberAvailability, error)
	SetTeamMemberAvailability(ctx context.Context, teamID string, userID string, input thunderdome.Availability) error
	ListTeamTimeOff(ctx context.Context, teamID string, from string, to string) ([]*thunderdome.TimeOff, error)
	CreateTeamTimeOff(ctx context.Context, teamID string, userID string, input thunderdome.TimeOffInput) (string, error)
	TeamTimeOffUser(ctx context.Context, teamID string, timeOffID string) (string, error)
	DeleteTeamTimeOff(ctx context.Context, teamID string, timeOffID string) error
	ListHolidays(ctx context.Context, scope availability.Scope) ([]*thunderdome.Holiday, error)
	CreateHoliday(ctx context.Context, scope availability.Scope, input thunderdome.HolidayInput) (*thunderdome.Holiday, error)
	DeleteHoliday(ctx context.Context, scope availability.Scope, holidayID string) error
}

// WorkItemDataSvc is what these handlers need of it
type WorkItemDataSvc interface {
	GetWorkload(ctx context.Context, owner thunderdome.ProjectOwnerFilter, viewerID string, r *thunderdome.WorkloadRange) (*thunderdome.Workload, error)
}
