package workitem

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// finishedPerDay counts the moments that fall on each of the days, which are in order
func finishedPerDay(days []time.Time, finished []time.Time, zone *time.Location) []int {
	index := make(map[string]int, len(days))
	for i, day := range days {
		index[day.Format(time.DateOnly)] = i
	}

	counts := make([]int, len(days))
	for _, moment := range finished {
		if i, ok := index[dayStart(moment, zone).Format(time.DateOnly)]; ok {
			counts[i]++
		}
	}

	return counts
}

// forecastItems plays out the days ahead, each as one of the past days drawn at random, and gives how many items each
// of the futures finished, fewest first
func forecastItems(perDay []int, days int, draw *rand.Rand) []int {
	totals := make([]int, thunderdome.ForecastTrials)
	for trial := range totals {
		for range days {
			totals[trial] += perDay[draw.IntN(len(perDay))]
		}
	}
	slices.Sort(totals)

	return totals
}

// forecastDays plays out the days ahead as forecastItems does, and gives how many days each of the futures took to
// finish the items, fewest first. One that took longer than ForecastMaxDays has a day more than that.
func forecastDays(perDay []int, items int, draw *rand.Rand) []int {
	taken := make([]int, thunderdome.ForecastTrials)
	for trial := range taken {
		for left := items; left > 0 && taken[trial] <= thunderdome.ForecastMaxDays; taken[trial]++ {
			left -= perDay[draw.IntN(len(perDay))]
		}
	}
	slices.Sort(taken)

	return taken
}

// confidenceRank is how many of the futures make up a percentage of them, rounding up
func confidenceRank(total int, confidence int) int {
	return (total*confidence + 99) / 100
}

// forecastLevels are the levels of a forecast from the day after today, for a number of days when given, or else for a
// number of items. The same history always gives the same forecast, so that looking again doesn't change it.
func forecastLevels(perDay []int, days int, items int, today time.Time) []*thunderdome.ForecastLevel {
	draw := rand.New(rand.NewPCG(1, 2))
	levels := make([]*thunderdome.ForecastLevel, 0, len(thunderdome.ForecastConfidences))
	if days > 0 {
		totals := forecastItems(perDay, days, draw)
		for _, confidence := range thunderdome.ForecastConfidences {
			// that share of the futures finished this many or more
			levels = append(levels, &thunderdome.ForecastLevel{
				Confidence: confidence, Date: today.AddDate(0, 0, days).Format(time.DateOnly),
				Items: totals[len(totals)-confidenceRank(len(totals), confidence)],
			})
		}

		return levels
	}

	taken := forecastDays(perDay, items, draw)
	for _, confidence := range thunderdome.ForecastConfidences {
		level := &thunderdome.ForecastLevel{Confidence: confidence, Items: items}
		if needed := taken[confidenceRank(len(taken), confidence)-1]; needed <= thunderdome.ForecastMaxDays {
			level.Date = today.AddDate(0, 0, needed).Format(time.DateOnly)
		}
		levels = append(levels, level)
	}

	return levels
}

// GetForecast says how likely the items asked about are to be finished, see thunderdome.ForecastInput. It goes by the
// whole days before today, those since the project has history.
func (s *Service) GetForecast(ctx context.Context, projectID string, input thunderdome.ForecastInput,
) (*thunderdome.Forecast, error) {
	var now time.Time
	var since sql.NullTime
	if err := s.DB.QueryRowContext(ctx,
		`SELECT NOW(), (SELECT MIN(h.created_at) FROM thunderdome.project_item_history h
			JOIN thunderdome.project_item i ON i.id = h.item_id WHERE i.project_id = $1)`, projectID,
	).Scan(&now, &since); err != nil {
		return nil, fmt.Errorf("get forecast time error: %w", err)
	}
	zone := time.FixedZone("viewer", input.OffsetMinutes*60)
	today := dayStart(now, zone)

	forecast := &thunderdome.Forecast{Date: input.Date, Levels: make([]*thunderdome.ForecastLevel, 0)}
	var ahead int
	if input.Date != "" {
		date, err := time.ParseInLocation(time.DateOnly, input.Date, zone)
		if err != nil {
			return nil, thunderdome.ErrForecastInvalid
		}
		// the zone has no daylight saving, so every day is as long
		ahead = int(date.Sub(today).Hours() / 24)
		if ahead < 1 || ahead > thunderdome.ForecastMaxDays {
			return nil, thunderdome.ErrForecastInvalid
		}
	} else if forecast.Items = input.Items; forecast.Items == 0 {
		var err error
		if forecast.Items, err = s.countOpenItems(ctx, projectID, input); err != nil {
			return nil, err
		}
	}

	// today isn't over, so it would count as a day on which less was finished
	past := flowDays(input.Days+1, now, zone)
	past = past[:len(past)-1]
	past = slices.DeleteFunc(past, func(day time.Time) bool {
		return !since.Valid || day.Before(dayStart(since.Time, zone))
	})

	filter := input.ReportFilter
	filter.Days++
	delivered, err := s.ListCycleTimes(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}
	finished := make([]time.Time, 0, len(delivered))
	for _, item := range delivered {
		finished = append(finished, item.FinishedAt)
	}
	perDay := finishedPerDay(past, finished, zone)
	forecast.SampleDays = len(perDay)
	for _, count := range perDay {
		forecast.Finished += count
	}

	if forecast.Finished >= thunderdome.ForecastMinFinished && (ahead > 0 || forecast.Items > 0) {
		forecast.Levels = forecastLevels(perDay, ahead, forecast.Items, today)
	}

	return forecast, nil
}

// countOpenItems counts the unfinished items of a forecast's type and label, of one release when given
func (s *Service) countOpenItems(ctx context.Context, projectID string, input thunderdome.ForecastInput,
) (int, error) {
	if input.ReleaseID != "" {
		var found bool
		if err := s.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_release WHERE project_id = $1 AND id = $2)`,
			projectID, input.ReleaseID,
		).Scan(&found); err != nil {
			return 0, fmt.Errorf("find release for forecast error: %w", err)
		}
		if !found {
			return 0, thunderdome.ErrReleaseNotFound
		}
	}

	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item i
		WHERE i.project_id = $1 AND i.archived_at IS NULL AND `+unfinished+`
			AND ($2 = '' OR i.type_id::text = $2) AND `+labeled("$3")+`
			AND ($4 = '' OR i.release_id::text = $4)`,
		projectID, input.TypeID, input.Label, input.ReleaseID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count open items error: %w", err)
	}

	return count, nil
}
