package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const boardID = "6f1c7e0a-0000-4000-8000-0000000000b1"

type boardStub struct {
	WorkItemDataSvc
	err    error
	called bool
	input  thunderdome.BoardInput
	board  string
}

func (s *boardStub) ListBoards(context.Context, string) ([]*thunderdome.Board, error) {
	s.called = true
	return []*thunderdome.Board{}, s.err
}

func (s *boardStub) CreateBoard(_ context.Context, _ string, input thunderdome.BoardInput) (*thunderdome.Board, error) {
	s.called, s.input = true, input
	return &thunderdome.Board{ID: boardID}, s.err
}

func (s *boardStub) UpdateBoard(_ context.Context, _ string, id string, input thunderdome.BoardInput) (*thunderdome.Board, error) {
	s.called, s.input, s.board = true, input, id
	return &thunderdome.Board{ID: id}, s.err
}

func (s *boardStub) SetDefaultBoard(_ context.Context, _ string, id string) error {
	s.called, s.board = true, id
	return s.err
}

func (s *boardStub) DeleteBoard(_ context.Context, _ string, id string) error {
	s.called, s.board = true, id
	return s.err
}

func (s *boardStub) GetBoardSettings(_ context.Context, _ string, id string) (thunderdome.BoardSettings, error) {
	s.called, s.board = true, id
	return thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeStatus}, s.err
}

func TestBoardHandlers(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		board   string
		err     error
		status  int
		called  bool
	}{
		{"list", (*Service).handleGetProjectBoards, "", "", nil, http.StatusOK, true},
		{"create", (*Service).handleProjectBoardCreate, `{"name":"  Red   team "}`, "", nil, http.StatusOK, true},
		{"create for a team", (*Service).handleProjectBoardCreate,
			`{"name":"Red","teamId":"6f1c7e0a-0000-4000-8000-0000000000c1","filters":{"label":"red"}}`, "", nil,
			http.StatusOK, true},
		{"no name", (*Service).handleProjectBoardCreate, `{"name":"  "}`, "", nil, http.StatusBadRequest, false},
		{"team that isn't an id", (*Service).handleProjectBoardCreate, `{"name":"Red","teamId":"red"}`, "", nil,
			http.StatusBadRequest, false},
		{"filters that aren't an object", (*Service).handleProjectBoardCreate, `{"name":"Red","filters":[1]}`, "",
			nil, http.StatusBadRequest, false},
		{"filters that aren't known", (*Service).handleProjectBoardCreate, `{"name":"Red","filters":{"sprintId":"x"}}`, "",
			nil, http.StatusBadRequest, false},
		{"filters with an empty value", (*Service).handleProjectBoardCreate, `{"name":"Red","filters":{"label":" "}}`, "",
			nil, http.StatusBadRequest, false},
		{"name taken", (*Service).handleProjectBoardCreate, `{"name":"Red"}`, "", thunderdome.ErrBoardExists,
			http.StatusConflict, true},
		{"team not of the project", (*Service).handleProjectBoardCreate, `{"name":"Red"}`, "",
			thunderdome.ErrBoardInvalid, http.StatusBadRequest, true},
		{"too many boards", (*Service).handleProjectBoardCreate, `{"name":"Red"}`, "",
			thunderdome.ErrBoardLimitReached, http.StatusConflict, true},
		{"update", (*Service).handleProjectBoardUpdate, `{"name":"Blue"}`, boardID, nil, http.StatusOK, true},
		{"update an unknown board", (*Service).handleProjectBoardUpdate, `{"name":"Blue"}`, boardID,
			thunderdome.ErrBoardNotFound, http.StatusNotFound, true},
		{"board that isn't an id", (*Service).handleProjectBoardUpdate, `{"name":"Blue"}`, "blue", nil,
			http.StatusBadRequest, false},
		{"choose the default", (*Service).handleProjectBoardDefault, "", boardID, nil, http.StatusOK, true},
		{"delete", (*Service).handleProjectBoardDelete, "", boardID, nil, http.StatusOK, true},
		{"delete the default", (*Service).handleProjectBoardDelete, "", boardID, thunderdome.ErrBoardDefault,
			http.StatusConflict, true},
		{"settings of a board", (*Service).handleGetBoardSettings, "", boardID, nil, http.StatusOK, true},
		{"settings of the default", (*Service).handleGetBoardSettings, "", "", nil, http.StatusOK, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &boardStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			if tt.board != "" {
				req.SetPathValue("boardId", tt.board)
			}
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.board, stub.board)
			}
		})
	}
}

func TestBoardInputNormalizes(t *testing.T) {
	stub := &boardStub{}
	s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/",
		strings.NewReader(`{"name":"  Red   team ","filters":{"label":"red"}}`))
	req.SetPathValue("projectId", scopeProjectID)

	s.handleProjectBoardCreate()(httptest.NewRecorder(), req)

	require.True(t, stub.called)
	assert.Equal(t, "Red team", stub.input.Name)
	assert.JSONEq(t, `{"label":"red"}`, string(stub.input.Filters))
}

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
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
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
