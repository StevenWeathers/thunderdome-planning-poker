package workitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type boardItemsStub struct {
	WorkItemDataSvc
	board  *thunderdome.Board
	err    error
	filter thunderdome.ItemFilter
}

func (s *boardItemsStub) GetBoard(context.Context, string, string) (*thunderdome.Board, error) {
	return s.board, s.err
}

func (s *boardItemsStub) ListItems(_ context.Context, _ string, filter thunderdome.ItemFilter, _ int, _ int) (
	[]*thunderdome.Item, int, error,
) {
	s.filter = filter
	return []*thunderdome.Item{}, 0, nil
}

func TestItemListAppliesBoardFilters(t *testing.T) {
	const boardID = "6f1c7e0a-0000-4000-8000-0000000000b1"

	tests := []struct {
		name    string
		board   *thunderdome.Board
		err     error
		query   string
		status  int
		label   string
		flagged bool
	}{
		{"board filters narrow the list", &thunderdome.Board{Filters: []byte(`{"label":"red","flagged":"true"}`)},
			nil, "label=blue", http.StatusOK, "red", true},
		{"a board without filters leaves the request alone", &thunderdome.Board{}, nil, "label=blue", http.StatusOK,
			"blue", false},
		{"filters the board can't have are ignored", &thunderdome.Board{Filters: []byte(`{"search":"x"}`)}, nil,
			"label=blue", http.StatusOK, "blue", false},
		{"unknown board", nil, thunderdome.ErrBoardNotFound, "", http.StatusNotFound, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &boardItemsStub{board: tt.board, err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
				"/?boardId="+boardID+"&"+tt.query, nil)
			req.SetPathValue("projectId", scopeProjectID)
			rec := httptest.NewRecorder()

			s.handleGetProjectItems()(rec, req)

			require.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.label, stub.filter.Label)
				assert.Equal(t, tt.flagged, stub.filter.Flagged)
				assert.Empty(t, stub.filter.Search)
			}
		})
	}
}
