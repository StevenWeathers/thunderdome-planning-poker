package thunderdome

import (
	"errors"
	"regexp"
)

// ErrStoryboardNotFound is returned when there is no such storyboard, or no storyboard with the share link
var ErrStoryboardNotFound = errors.New("STORYBOARD_NOT_FOUND")

// StoryboardShareTokenLength is the length of a storyboard's share token, 32 random bytes in unpadded base64
const StoryboardShareTokenLength = 43

// SharedStoryboard is a storyboard as anyone with its share link sees it. It and the types it holds are built field by
// field, so that what is added to Storyboard later isn't shown unless it is added here too. Its ID is left out: on a
// board without a join code anyone who has it can join and edit.
type SharedStoryboard struct {
	Name        string                     `json:"name"`
	Goals       []*SharedStoryboardGoal    `json:"goals"`
	Releases    []*SharedStoryboardRelease `json:"releases"`
	Personas    []*SharedStoryboardPersona `json:"personas"`
	Labels      []*SharedStoryboardLabel   `json:"labels"`
	ColorLegend []*SharedStoryboardColor   `json:"color_legend"`
	// Journey is left out while the journey rows are off
	Journey *SharedStoryboardJourney `json:"journey,omitempty"`
}

// SharedStoryboardGoal is a goal of a shared storyboard
type SharedStoryboardGoal struct {
	ID          string                      `json:"id"`
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	SortOrder   string                      `json:"sort_order"`
	Personas    []*SharedStoryboardPersona  `json:"personas"`
	Columns     []*SharedStoryboardColumn   `json:"columns"`
	Activities  []*SharedStoryboardActivity `json:"activities"`
}

// SharedStoryboardActivity is an activity of a shared storyboard
type SharedStoryboardActivity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SharedStoryboardColumn is a column of a shared storyboard
type SharedStoryboardColumn struct {
	ID        string                     `json:"id"`
	Name      string                     `json:"name"`
	SortOrder string                     `json:"sort_order"`
	Personas  []*SharedStoryboardPersona `json:"personas"`
	Stories   []*SharedStoryboardStory   `json:"stories"`
	// ActivityID is the activity the column is in, nil while it is in none
	ActivityID *string `json:"activity_id"`
}

// SharedStoryboardStory is a story of a shared storyboard
type SharedStoryboardStory struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Color   string `json:"color"`
	Points  string `json:"points"`
	Status  string `json:"status"`
	// StatusName is the name of the project status the story was given, empty for the default statuses
	StatusName string `json:"status_name"`
	// StatusKey is set for a global project status, which is shown translated
	StatusKey string                       `json:"status_key"`
	Closed    bool                         `json:"closed"`
	ReleaseID *string                      `json:"release_id"`
	SortOrder string                       `json:"sort_order"`
	DueDate   *string                      `json:"due_date"`
	LabelIDs  []string                     `json:"label_ids"`
	Criteria  []*SharedStoryboardCriterion `json:"criteria"`
	DependsOn []string                     `json:"depends_on"`
}

// SharedStoryboardCriterion is an acceptance criterion of a shared story
type SharedStoryboardCriterion struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// SharedStoryboardRelease is a release of a shared storyboard
type SharedStoryboardRelease struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TargetDate  string `json:"targetDate"`
	SortOrder   string `json:"sortOrder"`
}

// SharedStoryboardPersona is a persona of a shared storyboard
type SharedStoryboardPersona struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

// SharedStoryboardLabel is a story label of a shared storyboard
type SharedStoryboardLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// SharedStoryboardColor is an entry of a shared storyboard's color legend
type SharedStoryboardColor struct {
	Color  string `json:"color"`
	Legend string `json:"legend"`
}

// SharedStoryboardJourney is the journey rows of a shared storyboard
type SharedStoryboardJourney struct {
	Enabled bool                           `json:"enabled"`
	Cells   []*SharedStoryboardJourneyCell `json:"cells"`
}

// SharedStoryboardJourneyCell is a cell of a shared storyboard's journey
type SharedStoryboardJourneyCell struct {
	ColumnID  string `json:"columnId"`
	Row       string `json:"row"`
	Text      string `json:"text"`
	Emotion   int    `json:"emotion"`
	PersonaID string `json:"personaId,omitempty"`
}

// mentionAttribute is the ID of the person a mention is of, which is kept in the markup of the text that names them
var mentionAttribute = regexp.MustCompile(`(<span\b[^>]*?)\s+data-mention="[^"]*"`)

func sharedPersonas(personas []*StoryboardPersona) []*SharedStoryboardPersona {
	shared := make([]*SharedStoryboardPersona, 0, len(personas))
	for _, persona := range personas {
		if persona == nil {
			continue
		}
		shared = append(shared, &SharedStoryboardPersona{
			ID: persona.ID, Name: persona.Name, Role: persona.Role, Description: persona.Description,
		})
	}

	return shared
}

// NewSharedStoryboard gives what a share link shows of a storyboard. Stories a brainstorm hides are left out, as are
// dependencies on stories that aren't shown. statuses are those of the project the storyboard belongs to.
func NewSharedStoryboard(board *Storyboard, statuses []*ItemLookup) *SharedStoryboard {
	statusByID := make(map[string]*ItemLookup, len(statuses))
	for _, status := range statuses {
		statusByID[status.ID] = status
	}

	shown := make(map[string]bool)
	for _, goal := range board.Goals {
		for _, column := range goal.Columns {
			for _, story := range column.Stories {
				if !story.Hidden {
					shown[story.ID] = true
				}
			}
		}
	}

	shared := &SharedStoryboard{
		Name:        board.Name,
		Goals:       make([]*SharedStoryboardGoal, 0, len(board.Goals)),
		Releases:    make([]*SharedStoryboardRelease, 0, len(board.Releases)),
		Personas:    sharedPersonas(board.Personas),
		Labels:      make([]*SharedStoryboardLabel, 0, len(board.Labels)),
		ColorLegend: make([]*SharedStoryboardColor, 0, len(board.ColorLegend)),
	}
	for _, release := range board.Releases {
		shared.Releases = append(shared.Releases, &SharedStoryboardRelease{
			ID: release.ID, Name: release.Name, Description: release.Description, TargetDate: release.TargetDate,
			SortOrder: release.SortOrder,
		})
	}
	for _, label := range board.Labels {
		shared.Labels = append(shared.Labels, &SharedStoryboardLabel{ID: label.ID, Name: label.Name, Color: label.Color})
	}
	for _, color := range board.ColorLegend {
		shared.ColorLegend = append(shared.ColorLegend, &SharedStoryboardColor{Color: color.Color, Legend: color.Legend})
	}
	if board.Journey != nil && board.Journey.Enabled {
		journey := &SharedStoryboardJourney{Enabled: true, Cells: make([]*SharedStoryboardJourneyCell, 0)}
		for _, cell := range board.Journey.Cells {
			journey.Cells = append(journey.Cells, &SharedStoryboardJourneyCell{
				ColumnID: cell.ColumnID, Row: cell.Row, Text: cell.Text, Emotion: cell.Emotion, PersonaID: cell.PersonaID,
			})
		}
		shared.Journey = journey
	}

	for _, goal := range board.Goals {
		sharedGoal := &SharedStoryboardGoal{
			ID: goal.ID, Name: goal.Name, Description: goal.Description, SortOrder: goal.SortOrder,
			Personas:   sharedPersonas(goal.Personas),
			Columns:    make([]*SharedStoryboardColumn, 0, len(goal.Columns)),
			Activities: make([]*SharedStoryboardActivity, 0, len(goal.Activities)),
		}
		for _, activity := range goal.Activities {
			sharedGoal.Activities = append(sharedGoal.Activities, &SharedStoryboardActivity{ID: activity.ID, Name: activity.Name})
		}
		for _, column := range goal.Columns {
			sharedColumn := &SharedStoryboardColumn{
				ID: column.ID, Name: column.Name, SortOrder: column.SortOrder, Personas: sharedPersonas(column.Personas),
				Stories:    make([]*SharedStoryboardStory, 0, len(column.Stories)),
				ActivityID: column.ActivityID,
			}
			for _, story := range column.Stories {
				if shown[story.ID] {
					sharedColumn.Stories = append(sharedColumn.Stories, sharedStory(story, shown, statusByID))
				}
			}
			sharedGoal.Columns = append(sharedGoal.Columns, sharedColumn)
		}
		shared.Goals = append(shared.Goals, sharedGoal)
	}

	return shared
}

func sharedStory(story *StoryboardStory, shown map[string]bool, statuses map[string]*ItemLookup,
) *SharedStoryboardStory {
	shared := &SharedStoryboardStory{
		ID: story.ID, Name: story.Name, Content: mentionAttribute.ReplaceAllString(story.Content, "$1"),
		Color: story.Color, Points: story.Points, Status: story.Status, Closed: story.Closed, ReleaseID: story.ReleaseID,
		SortOrder: story.SortOrder, DueDate: story.DueDate,
		LabelIDs:  append(make([]string, 0, len(story.LabelIDs)), story.LabelIDs...),
		Criteria:  make([]*SharedStoryboardCriterion, 0, len(story.Criteria)),
		DependsOn: make([]string, 0, len(story.DependsOn)),
	}
	if story.StatusID != nil {
		if status, ok := statuses[*story.StatusID]; ok {
			shared.StatusName = status.Name
			if status.IsGlobal {
				shared.StatusKey = status.Key
			}
		}
	}
	for _, criterion := range story.Criteria {
		shared.Criteria = append(shared.Criteria, &SharedStoryboardCriterion{
			ID: criterion.ID, Text: criterion.Text, Done: criterion.Done,
		})
	}
	for _, id := range story.DependsOn {
		if shown[id] {
			shared.DependsOn = append(shared.DependsOn, id)
		}
	}

	return shared
}
