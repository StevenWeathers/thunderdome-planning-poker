package http

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestImageNotice(t *testing.T) {
	const imageAccept = "image/avif,image/webp,*/*;q=0.8"

	tests := []struct {
		name     string
		accept   string
		language string
		status   int
		want     string
		notice   bool
	}{
		{name: "a refused image says so", accept: imageAccept, status: http.StatusForbidden,
			want: "Image hidden", notice: true},
		{name: "in the browser's language", accept: imageAccept, language: "de-CH,de;q=0.9,en;q=0.5",
			status: http.StatusForbidden, want: "Bild ausgeblendet", notice: true},
		{name: "right to left", accept: imageAccept, language: "fa", status: http.StatusForbidden,
			want: `direction="rtl"`, notice: true},
		{name: "an unknown language gets English", accept: imageAccept, language: "!!", status: http.StatusForbidden,
			want: "Image hidden", notice: true},
		{name: "other requests keep the error", accept: "application/json", status: http.StatusForbidden,
			want: "refused"},
		{name: "allowed images are untouched", accept: imageAccept, status: http.StatusOK, want: "refused"},
		{name: "other failures are untouched", accept: imageAccept, status: http.StatusNotFound, want: "refused"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Accept", tt.accept)
			req.Header.Set("Accept-Language", tt.language)
			rec := httptest.NewRecorder()

			withImageNotice(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte("refused"))
			})(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.want)
			if tt.notice {
				assert.Equal(t, "image/svg+xml; charset=utf-8", rec.Header().Get("Content-Type"))
				assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
				assert.NotContains(t, rec.Body.String(), "refused")
			} else {
				assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestImageNoticesAreWellFormed(t *testing.T) {
	for _, notice := range imageNotices {
		var parsed struct{}
		assert.NoError(t, xml.Unmarshal(imageNotice(notice.tag.String()), &parsed), notice.tag.String())
	}
}
