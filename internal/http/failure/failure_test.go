package failure

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestReporter(t *testing.T) {
	f := Reporter{Logger: otelzap.New(zap.NewNop())}
	project := func(w http.ResponseWriter, r *http.Request, err error) { f.Project(w, r, "test", err) }
	item := func(w http.ResponseWriter, r *http.Request, err error) { f.WorkItem(w, r, "test", err) }
	unexpected := errors.New("disk")

	tests := []struct {
		name  string
		write func(http.ResponseWriter, *http.Request, error)
		err   error
		code  int
		body  string
	}{
		{"project", project, thunderdome.ErrProjectNotFound, http.StatusNotFound, thunderdome.ErrProjectNotFound.Error()},
		{"disabled member of a project", project, fmt.Errorf("add: %w", thunderdome.ErrMemberDisabled),
			http.StatusConflict, thunderdome.ErrMemberDisabled.Error()},
		{"member", f.Member, thunderdome.ErrMemberNotFound, http.StatusNotFound, thunderdome.ErrMemberNotFound.Error()},
		{"work item", item, thunderdome.ErrItemNotFound, http.StatusNotFound, thunderdome.ErrItemNotFound.Error()},
		{"unexpected project error", project, unexpected, http.StatusInternalServerError, "Internal error."},
		{"unexpected work item error", item, unexpected, http.StatusInternalServerError, "Internal error."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()

			tc.write(rr, httptest.NewRequest(http.MethodGet, "/", nil), tc.err)

			assert.Equal(t, tc.code, rr.Code)
			assert.Contains(t, rr.Body.String(), tc.body)
		})
	}
}
