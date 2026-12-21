package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storageStub struct {
	AdminDataSvc
	err error

	ownerType string
	sort      string
	desc      bool
	limit     int
	offset    int
	limits    thunderdome.StorageLimits
}

func (s *storageStub) StorageTotals(context.Context) (*thunderdome.StorageTotals, error) {
	return &thunderdome.StorageTotals{TotalBytes: 5, ByKind: map[string]int64{"user_avatar": 5}}, s.err
}

func (s *storageStub) StorageOwners(_ context.Context, ownerType string, sort string, desc bool, limit int, offset int,
) ([]*thunderdome.StorageOwner, int, error) {
	s.ownerType, s.sort, s.desc, s.limit, s.offset = ownerType, sort, desc, limit, offset
	return []*thunderdome.StorageOwner{{ID: "1", Name: "org", TotalBytes: 5}}, 7, s.err
}

func (s *storageStub) StorageLimitUse(_ context.Context, limits thunderdome.StorageLimits, limit int, offset int,
) ([]*thunderdome.StorageLimitUse, int, int, error) {
	s.limits, s.limit, s.offset = limits, limit, offset
	return []*thunderdome.StorageLimitUse{{Name: "proj", Percent: 90, NearLimit: true}}, 3, 2, s.err
}

func storageService(data *storageStub) *Service {
	return &Service{
		Logger:       otelzap.New(zap.NewNop()),
		AdminDataSvc: data,
		Config:       &Config{SubscriptionsEnabled: true, ProjectAttachmentsMaxBytes: 1234},
	}
}

func serveStorage(handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
	ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, target, nil))

	return rec
}

func TestHandleGetStorageTotals(t *testing.T) {
	rec := serveStorage(storageService(&storageStub{}).handleGetStorageTotals(), "/")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"success":true,"error":"","data":{"totalBytes":5,"byKind":{"user_avatar":5}},"meta":{}}`,
		rec.Body.String())

	rec = serveStorage(storageService(&storageStub{err: errors.New("boom")}).handleGetStorageTotals(), "/")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "boom")
}

func TestHandleGetStorageOwners(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		err       error
		code      int
		ownerType string
		sort      string
		desc      bool
		limit     int
		offset    int
	}{
		{name: "largest organizations by default", target: "/", code: http.StatusOK,
			ownerType: "organization", sort: "total", desc: true, limit: 20},
		{name: "sorted and paged", target: "/?type=user&sort=name&order=asc&limit=5&offset=10", code: http.StatusOK,
			ownerType: "user", sort: "name", limit: 5, offset: 10},
		{name: "by a kind", target: "/?type=team&sort=wiki_file&order=desc", code: http.StatusOK,
			ownerType: "team", sort: "wiki_file", desc: true, limit: 20},
		{name: "page size is capped", target: "/?limit=100000", code: http.StatusOK,
			ownerType: "organization", sort: "total", desc: true, limit: 100},
		{name: "unknown type", target: "/?type=project", code: http.StatusBadRequest},
		{name: "unknown sort", target: "/?sort=secret", code: http.StatusBadRequest},
		{name: "unknown order", target: "/?order=sideways", code: http.StatusBadRequest},
		{name: "failure", target: "/", err: errors.New("boom"), code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &storageStub{err: tt.err}
			rec := serveStorage(storageService(data).handleGetStorageOwners(), tt.target)

			assert.Equal(t, tt.code, rec.Code)
			if tt.code == http.StatusOK {
				assert.Equal(t, tt.ownerType, data.ownerType)
				assert.Equal(t, tt.sort, data.sort)
				assert.Equal(t, tt.desc, data.desc)
				assert.Equal(t, tt.limit, data.limit)
				assert.Equal(t, tt.offset, data.offset)
				assert.Contains(t, rec.Body.String(), `"count":7`)
			}
		})
	}
}

func TestHandleGetStorageLimits(t *testing.T) {
	data := &storageStub{}
	rec := serveStorage(storageService(data).handleGetStorageLimits(), "/?limit=10&offset=20")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, thunderdome.StorageLimits{
		SubscriptionsEnabled: true,
		ImagesBytes:          thunderdome.ProjectImagesMaxTotalBytes,
		ImagesFreeBytes:      thunderdome.ProjectImagesMaxFreeBytes,
		AttachmentsBytes:     1234,
	}, data.limits)
	assert.Equal(t, 10, data.limit)
	assert.Equal(t, 20, data.offset)
	assert.Contains(t, rec.Body.String(), `"nearLimit":true`)
	assert.Contains(t, rec.Body.String(), `"count":3`)
	assert.Contains(t, rec.Body.String(), `"nearLimitCount":2`)

	rec = serveStorage(storageService(&storageStub{err: errors.New("boom")}).handleGetStorageLimits(), "/")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
