package workitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemExportStub struct {
	WorkItemDataSvc
	err     error
	itemIDs []string
}

func (s *itemExportStub) ExportItems(_ context.Context, _ string, itemIDs []string,
) ([]*thunderdome.ExportedItem, error) {
	s.itemIDs = itemIDs

	return []*thunderdome.ExportedItem{{Key: "APP-1", Title: "Sign in"}}, s.err
}

func TestHandleProjectItemExport(t *testing.T) {
	validate = validator.New()
	ids := func(count int) string {
		return strings.TrimSuffix(strings.Repeat(`"`+scopeItemID+`",`, count), ",")
	}
	body := func(count int, format string) string {
		return `{"itemIds":[` + ids(count) + `],"format":"` + format + `"}`
	}

	tests := []struct {
		name        string
		body        string
		err         error
		status      int
		contentType string
		contains    string
	}{
		{name: "csv", body: body(1, "csv"), status: http.StatusOK, contentType: "text/csv; charset=utf-8",
			contains: "APP-1,"},
		{name: "xml", body: body(1, "xml"), status: http.StatusOK, contentType: "application/xml; charset=utf-8",
			contains: "<key>APP-1</key>"},
		{name: "json", body: body(1, "json"), status: http.StatusOK, contentType: "application/json; charset=utf-8",
			contains: `"key": "APP-1"`},
		{name: "the most items", body: body(thunderdome.ItemExportMaxItems, "csv"), status: http.StatusOK,
			contentType: "text/csv; charset=utf-8", contains: "APP-1,"},
		{name: "too many items", body: body(thunderdome.ItemExportMaxItems+1, "csv"), status: http.StatusBadRequest},
		{name: "no items", body: body(0, "csv"), status: http.StatusBadRequest},
		{name: "bad item ID", body: `{"itemIds":["nope"],"format":"csv"}`, status: http.StatusBadRequest},
		{name: "unknown format", body: body(1, "pdf"), status: http.StatusBadRequest},
		{name: "missing item", body: body(1, "csv"), err: thunderdome.ErrItemNotFound, status: http.StatusNotFound,
			contains: "ITEM_NOT_FOUND"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &itemExportStub{err: tt.err}
			s := &Service{WorkItemDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			r.SetPathValue("projectId", scopeItemID)
			w := httptest.NewRecorder()

			s.handleProjectItemExport().ServeHTTP(w, r)

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.contains)
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.contentType, w.Header().Get("Content-Type"))
				assert.Regexp(t, `^attachment; filename="work-items-\d{4}-\d{2}-\d{2}\.`+tt.name,
					strings.Replace(w.Header().Get("Content-Disposition"), ".csv", "."+tt.name, 1))
				assert.NotEmpty(t, stub.itemIDs)
			}
		})
	}
}
