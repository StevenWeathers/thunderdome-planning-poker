package projectapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type gameCreateStub struct {
	PokerDataSvc
	created bool
}

func (s *gameCreateStub) GetEstimationScale(context.Context, string) (*thunderdome.EstimationScale, error) {
	return &thunderdome.EstimationScale{ID: testEntityID, IsPublic: true, Values: []string{"1"}}, nil
}

func (s *gameCreateStub) CreateGame(context.Context, string, string, string, []string, []*thunderdome.Story, bool,
	string, string, string, bool, string, thunderdome.PokerVoteTimer,
) (*thunderdome.Poker, error) {
	s.created = true
	return &thunderdome.Poker{ID: testEntityID}, nil
}

type gameItemsStub struct {
	WorkItemDataSvc
	checkErr error
	checked  string
	added    string
	link     string
}

func (s *gameItemsStub) CheckGameItems(_ context.Context, projectID string, _ string, _ []string) error {
	s.checked = projectID
	return s.checkErr
}

func (s *gameItemsStub) AddItemsToGame(_ context.Context, pokerID string, _ string, _ []string,
	itemLink func(string, string) string,
) error {
	s.added, s.link = pokerID, itemLink(testProjectID, "item")
	return nil
}

func TestCreateProjectPokerGameFromItems(t *testing.T) {
	validate = validator.New()
	body := `{"name":"Refine","estimationScaleId":"` + testEntityID + `","pointValuesAllowed":["1"],
		"pointAverageRounding":"ceil","workItemIds":["` + testUserID + `"]}`

	tests := []struct {
		name     string
		body     string
		projects bool
		checkErr error
		status   int
		created  bool
		added    bool
	}{
		{name: "makes the game with a story per item", body: body, projects: true, status: http.StatusOK,
			created: true, added: true},
		{name: "no game when an item is refused", body: body, projects: true,
			checkErr: thunderdome.ErrGameItemInvalid, status: http.StatusBadRequest},
		{name: "no items without projects", body: body, status: http.StatusBadRequest},
		{name: "ids must be ids", projects: true, status: http.StatusBadRequest,
			body: `{"name":"Refine","pointValuesAllowed":["1"],"pointAverageRounding":"ceil","workItemIds":["one"]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			games := &gameCreateStub{}
			items := &gameItemsStub{checkErr: tt.checkErr}
			s := projectService(&projectStub{})
			s.Config.FeatureProject = tt.projects
			s.WorkItemURL = func(projectID string, itemID string) string {
				return "https://example.com/app/projects/" + projectID + "/items/" + itemID
			}
			s.PokerDataSvc = games
			s.WorkItemDataSvc = items

			rec := serveProject(s.handleCreateProjectPokerGame(), http.MethodPost, tt.body, "REGISTERED", "ADMIN",
				map[string]string{"projectId": testProjectID})

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.created, games.created)
			if tt.added {
				assert.Equal(t, testProjectID, items.checked)
				assert.Equal(t, testEntityID, items.added)
				assert.Equal(t, "https://example.com/app/projects/"+testProjectID+"/items/item", items.link)
			} else {
				assert.Empty(t, items.added)
			}
		})
	}
}
