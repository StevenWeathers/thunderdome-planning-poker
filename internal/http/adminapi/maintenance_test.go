package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// cleanupStub answers for all four of the data services cleanups go through
type cleanupStub struct {
	err     error
	deleted []string
}

func (s *cleanupStub) preview(daysOld int, count int) (*thunderdome.CleanupPreview, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.CleanupPreview{
		DaysOld: daysOld, Count: count, Cutoff: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}, nil
}

func (s *cleanupStub) delete(kind string, count int64) (int64, error) {
	s.deleted = append(s.deleted, kind)
	return count, s.err
}

type cleanupUsers struct {
	UserDataSvc
	*cleanupStub
}

func (s cleanupUsers) PreviewCleanGuests(_ context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	return s.preview(daysOld, 1)
}

func (s cleanupUsers) CleanGuests(context.Context, int) (int64, error) { return s.delete("guests", 1) }

type cleanupGames struct {
	PokerDataSvc
	*cleanupStub
}

func (s cleanupGames) PreviewPurgeOldGames(_ context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	return s.preview(daysOld, 2)
}

func (s cleanupGames) PurgeOldGames(context.Context, int) (int64, error) { return s.delete("games", 2) }

type cleanupRetros struct {
	RetroDataSvc
	*cleanupStub
}

func (s cleanupRetros) PreviewCleanRetros(_ context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	return s.preview(daysOld, 3)
}

func (s cleanupRetros) CleanRetros(context.Context, int) (int64, error) { return s.delete("retros", 3) }

type cleanupStoryboards struct {
	StoryboardDataSvc
	*cleanupStub
}

func (s cleanupStoryboards) PreviewCleanStoryboards(_ context.Context, daysOld int) (*thunderdome.CleanupPreview, error) {
	return s.preview(daysOld, 4)
}

func (s cleanupStoryboards) CleanStoryboards(context.Context, int) (int64, error) {
	return s.delete("storyboards", 4)
}

func cleanupService(data *cleanupStub, config Config) *Service {
	config.CleanupGuestsDaysOld, config.CleanupBattlesDaysOld = 10, 20
	config.CleanupRetrosDaysOld, config.CleanupStoryboardsDaysOld = 30, 40

	return &Service{
		Logger: otelzap.New(zap.NewNop()), Config: &config,
		UserDataSvc: cleanupUsers{cleanupStub: data}, PokerDataSvc: cleanupGames{cleanupStub: data},
		RetroDataSvc: cleanupRetros{cleanupStub: data}, StoryboardDataSvc: cleanupStoryboards{cleanupStub: data},
	}
}

func cleanupRequest(method string) *http.Request {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "admin-id")

	return httptest.NewRequestWithContext(ctx, method, "/", nil)
}

func TestHandleCleanupPreview(t *testing.T) {
	cutoff := `"cutoff":"2026-01-02T03:04:05Z"`
	tests := []struct {
		name   string
		config Config
		err    error
		status int
		data   string
	}{
		{name: "features off are left out", status: http.StatusOK,
			data: `{"guests":{"daysOld":10,` + cutoff + `,"count":1}}`},
		{name: "everything on", status: http.StatusOK,
			config: Config{FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true},
			data: `{"guests":{"daysOld":10,` + cutoff + `,"count":1},"games":{"daysOld":20,` + cutoff +
				`,"count":2},"retros":{"daysOld":30,` + cutoff + `,"count":3},"storyboards":{"daysOld":40,` + cutoff +
				`,"count":4}}`},
		{name: "failure", err: errors.New("boom"), status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &cleanupStub{err: tt.err}
			rec := httptest.NewRecorder()

			cleanupService(data, tt.config).handleCleanupPreview()(rec, cleanupRequest(http.MethodGet))

			assert.Equal(t, tt.status, rec.Code)
			assert.Empty(t, data.deleted)
			if tt.data == "" {
				return
			}
			var response struct {
				Data json.RawMessage `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			assert.JSONEq(t, tt.data, string(response.Data))
		})
	}
}

func TestHandleCleanup(t *testing.T) {
	tests := []struct {
		kind    string
		handler func(*Service) http.HandlerFunc
		data    string
	}{
		{kind: "guests", handler: (*Service).handleCleanGuests, data: `{"deleted":1}`},
		{kind: "games", handler: (*Service).handleCleanPokerGames, data: `{"deleted":2}`},
		{kind: "retros", handler: (*Service).handleCleanRetros, data: `{"deleted":3}`},
		{kind: "storyboards", handler: (*Service).handleCleanStoryboards, data: `{"deleted":4}`},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			data := &cleanupStub{}
			rec := httptest.NewRecorder()

			tt.handler(cleanupService(data, Config{}))(rec, cleanupRequest(http.MethodDelete))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, []string{tt.kind}, data.deleted)
			var response struct {
				Data json.RawMessage `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			assert.JSONEq(t, tt.data, string(response.Data))

			data.err = errors.New("boom")
			rec = httptest.NewRecorder()
			tt.handler(cleanupService(data, Config{}))(rec, cleanupRequest(http.MethodDelete))
			assert.Equal(t, http.StatusInternalServerError, rec.Code)
		})
	}
}
