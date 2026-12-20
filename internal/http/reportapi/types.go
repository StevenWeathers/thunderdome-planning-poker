package reportapi

import (
	"context"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// WorkItemDataSvc is what these handlers need of it
type WorkItemDataSvc interface {
	GetSprintBurndown(ctx context.Context, projectID string, sprintID string, offsetMinutes int) (*thunderdome.SprintBurndown, error)
	ListVelocity(ctx context.Context, projectID string, teamID string) ([]*thunderdome.SprintVelocity, error)
	ListCycleTimes(ctx context.Context, projectID string, filter thunderdome.ReportFilter) ([]*thunderdome.CycleTimeItem, error)
	GetCardAges(ctx context.Context, projectID string) (*thunderdome.CardAges, error)
	GetCumulativeFlow(ctx context.Context, projectID string, filter thunderdome.ReportFilter, offsetMinutes int) (*thunderdome.CumulativeFlow, error)
	GetForecast(ctx context.Context, projectID string, input thunderdome.ForecastInput) (*thunderdome.Forecast, error)
	GetCreatedResolved(ctx context.Context, projectID string, filter thunderdome.ReportFilter, offsetMinutes int) (*thunderdome.CreatedResolved, error)
	GetTechDebtReport(ctx context.Context, projectID string, filter thunderdome.TechDebtReportFilter) (*thunderdome.TechDebtReport, error)
	GetReleaseBurnup(ctx context.Context, projectID string, releaseID string, offsetMinutes int) (*thunderdome.ReleaseBurnup, error)
	ListTimesheet(ctx context.Context, projectID string, from time.Time, to time.Time, offsetMinutes int, userID string) (*thunderdome.Timesheet, error)
}
