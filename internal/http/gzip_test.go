package http

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStaticRoutesGzip(t *testing.T) {
	script := []byte(strings.Repeat("export const answer = 42;\n", 100))
	tiny := []byte("{}")
	files := fstest.MapFS{
		"assets/index-abc123.js":   {Data: script},
		"assets/index-abc123.css":  {Data: script},
		"assets/font-abc123.woff2": {Data: script},
		"img/logo.svg":             {Data: script},
		"img/logo.png":             {Data: script},
		"img/photo.jpg":            {Data: script},
		"content/data.json":        {Data: script},
		"content/tiny.json":        {Data: tiny},
	}

	const immutable = "public, max-age=31536000, immutable"

	tests := []struct {
		name           string
		off            bool
		prefix         string
		method         string
		path           string
		acceptEncoding string
		rangeHeader    string
		ifMatch        string
		status         int
		compressed     bool
		vary           bool
		contentType    string
		cacheControl   string
	}{
		{name: "script", path: "/assets/index-abc123.js", acceptEncoding: "gzip, deflate, br", compressed: true, vary: true, contentType: "text/javascript; charset=utf-8", cacheControl: immutable},
		{name: "stylesheet", path: "/assets/index-abc123.css", acceptEncoding: "gzip", compressed: true, vary: true, contentType: "text/css; charset=utf-8", cacheControl: immutable},
		{name: "vector image", path: "/img/logo.svg", acceptEncoding: "gzip", compressed: true, vary: true, contentType: "image/svg+xml"},
		{name: "data", path: "/content/data.json", acceptEncoding: "gzip", compressed: true, vary: true, contentType: "application/json"},
		{name: "under a path prefix", prefix: "/thunderdome", path: "/thunderdome/assets/index-abc123.js", acceptEncoding: "gzip", compressed: true, vary: true, cacheControl: immutable},
		{name: "head request", method: http.MethodHead, path: "/assets/index-abc123.js", acceptEncoding: "gzip", compressed: true, vary: true, cacheControl: immutable},
		{name: "quality above zero", path: "/img/logo.svg", acceptEncoding: "br;q=1.0, GZIP;q=0.5", compressed: true, vary: true},
		{name: "wildcard", path: "/img/logo.svg", acceptEncoding: "*", compressed: true, vary: true},
		{name: "old name of gzip", path: "/img/logo.svg", acceptEncoding: "x-gzip", compressed: true, vary: true},
		{name: "no accept encoding", path: "/assets/index-abc123.js", vary: true, cacheControl: immutable},
		{name: "another encoding only", path: "/img/logo.svg", acceptEncoding: "br", vary: true},
		{name: "refused", path: "/img/logo.svg", acceptEncoding: "gzip;q=0, br", vary: true},
		{name: "refused despite wildcard", path: "/img/logo.svg", acceptEncoding: "*, gzip; q=0.000", vary: true},
		{name: "refused by wildcard", path: "/img/logo.svg", acceptEncoding: "*;q=0", vary: true},
		{name: "setting off", off: true, path: "/assets/index-abc123.js", acceptEncoding: "gzip", cacheControl: immutable},
		{name: "font", path: "/assets/font-abc123.woff2", acceptEncoding: "gzip", cacheControl: immutable},
		{name: "png", path: "/img/logo.png", acceptEncoding: "gzip"},
		{name: "jpeg", path: "/img/photo.jpg", acceptEncoding: "gzip"},
		{name: "too small to gain", path: "/content/tiny.json", acceptEncoding: "gzip", vary: true},
		{name: "range request", path: "/assets/index-abc123.js", acceptEncoding: "gzip", rangeHeader: "bytes=0-9", status: http.StatusPartialContent, vary: true, cacheControl: immutable},
		{name: "missing file", path: "/assets/index-old456.js", acceptEncoding: "gzip", status: http.StatusNotFound},
		{name: "failed precondition", path: "/assets/index-abc123.js", acceptEncoding: "gzip", ifMatch: `"other"`, status: http.StatusPreconditionFailed, vary: true, cacheControl: immutable},
		{name: "directory listing", path: "/assets/", acceptEncoding: "gzip"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Config: &Config{PathPrefix: tt.prefix, GzipAssets: !tt.off}}
			router := http.NewServeMux()
			s.registerStaticRoutes(router, tt.prefix, files, http.FS(files))
			if tt.method == "" {
				tt.method = http.MethodGet
			}
			if tt.status == 0 {
				tt.status = http.StatusOK
			}

			// twice, as the second response comes from the cache
			for range 2 {
				req := httptest.NewRequest(tt.method, tt.path, nil)
				if tt.acceptEncoding != "" {
					req.Header.Set("Accept-Encoding", tt.acceptEncoding)
				}
				if tt.ifMatch != "" {
					req.Header.Set("If-Match", tt.ifMatch)
				}
				if tt.rangeHeader != "" {
					req.Header.Set("Range", tt.rangeHeader)
				}
				rr := httptest.NewRecorder()

				router.ServeHTTP(rr, req)

				assert.Equal(t, tt.status, rr.Code)
				assert.Equal(t, tt.cacheControl, rr.Header().Get("Cache-Control"))
				if tt.vary {
					assert.Equal(t, "Accept-Encoding", rr.Header().Get("Vary"))
				} else {
					assert.Empty(t, rr.Header().Get("Vary"))
				}
				if tt.contentType != "" {
					assert.Equal(t, tt.contentType, rr.Header().Get("Content-Type"))
				}
				if !tt.compressed {
					assert.Empty(t, rr.Header().Get("Content-Encoding"))
					continue
				}
				assert.Equal(t, "gzip", rr.Header().Get("Content-Encoding"))
				length, err := strconv.Atoi(rr.Header().Get("Content-Length"))
				require.NoError(t, err)
				if tt.method == http.MethodHead {
					assert.Positive(t, length)
					assert.Zero(t, rr.Body.Len())
					continue
				}
				assert.Equal(t, rr.Body.Len(), length)
				assert.Less(t, rr.Body.Len(), len(script))
				reader, err := gzip.NewReader(bytes.NewReader(rr.Body.Bytes()))
				require.NoError(t, err)
				body, err := io.ReadAll(reader)
				require.NoError(t, err)
				assert.Equal(t, script, body)
			}
		})
	}
}
