package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *storyboardHistoryStub) ImportStoryboardRows(_ context.Context, _ string, _ string, rows []thunderdome.StoryboardImportRow, dryRun bool) (*thunderdome.StoryboardImportResult, error) {
	s.importedRows, s.importDryRun = len(rows), dryRun
	if len(rows) == 0 {
		return nil, thunderdome.ErrStoryboardImportInvalid
	}

	return &thunderdome.StoryboardImportResult{Applied: !dryRun, Stories: len(rows)}, nil
}

func TestStoryboardImportRoute(t *testing.T) {
	body := `{"rows":[{"goal":"G","column":"C","story":"S"}]}`

	t.Run("a facilitator imports rows", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/import", body)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"applied":true`)
		assert.Equal(t, 1, board.importedRows)
		assert.False(t, board.importDryRun)
	})

	t.Run("a dry run is passed on", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/import", `{"dryRun":true,"rows":[{"story":"S"}]}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"applied":false`)
		assert.True(t, board.importDryRun)
	})

	t.Run("others may not import", func(t *testing.T) {
		board := &storyboardHistoryStub{}

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/import", body)

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Zero(t, board.importedRows)
	})

	t.Run("no rows, or a body that isn't JSON, are refused", func(t *testing.T) {
		router := storyboardHistoryRouter(&storyboardHistoryStub{facilitator: true})

		assert.Equal(t, http.StatusBadRequest, historyRequest(router, http.MethodPost, "/import", `{"rows":[]}`).Code)
		assert.Equal(t, http.StatusBadRequest, historyRequest(router, http.MethodPost, "/import", `nope`).Code)
	})

	t.Run("a file bigger than the limit on JSON bodies is still read", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}
		rows := strings.Repeat(`{"goal":"G","column":"C","story":"`+strings.Repeat("s", 100)+`"},`, 800)

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/import", `{"rows":[`+rows+`{"goal":"G","column":"C","story":"x"}]}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, 801, board.importedRows)
	})

	t.Run("only that route is exempt from the limit", func(t *testing.T) {
		post := func(path string) *http.Request {
			return httptest.NewRequest(http.MethodPost, path, strings.NewReader("x"))
		}
		base := "/api/storyboards/" + pokerBoardID

		assert.True(t, storyboardapi.IsStoryboardImport(post(base+"/import"), ""))
		assert.True(t, storyboardapi.IsStoryboardImport(post("/pre"+base+"/import"), "/pre"))
		assert.False(t, storyboardapi.IsStoryboardImport(post(base+"/snapshots"), ""))
		assert.False(t, storyboardapi.IsStoryboardImport(post(base+"/import/x"), ""))
		assert.False(t, storyboardapi.IsStoryboardImport(httptest.NewRequest(http.MethodGet, base+"/import", nil), ""))
	})

	t.Run("a body over its own limit is refused", func(t *testing.T) {
		board := &storyboardHistoryStub{facilitator: true}
		big := `{"rows":[{"goal":"` + strings.Repeat("g", int(storyboardapi.MaxStoryboardImportBodyBytes)) + `"}]}`

		rec := historyRequest(storyboardHistoryRouter(board), http.MethodPost, "/import", big)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})
}
