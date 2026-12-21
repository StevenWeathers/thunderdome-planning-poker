package http

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// gzipExtensions are the text formats worth compressing; images and fonts already are
var gzipExtensions = map[string]bool{".js": true, ".mjs": true, ".css": true, ".svg": true, ".json": true}

// gzipFile is a file as it was last compressed
type gzipFile struct {
	modTime time.Time
	size    int64
	data    []byte // nil when compressing doesn't make the file smaller
}

// gzipAssets sends text files compressed to the clients that accept it, leaving all else to next. Each file is
// compressed once, when first asked for, so only files of the app may be served: the cache grows with them.
func gzipAssets(files http.FileSystem, next http.Handler) http.Handler {
	var cache sync.Map

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Path
		// the check for ".." keeps the path from leading out of the files
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) || !gzipExtensions[path.Ext(name)] ||
			strings.Contains(name, "..") {
			next.ServeHTTP(w, r)
			return
		}

		// next answers missing files and directories
		file, err := files.Open(name)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || info.IsDir() {
			next.ServeHTTP(w, r)
			return
		}

		// shared caches have to keep the responses apart, the uncompressed one included
		w.Header().Set("Vary", "Accept-Encoding")

		// ranges are of the file as it is, and failed preconditions are errors, which stay uncompressed
		if r.Header.Get("Range") != "" || r.Header.Get("If-Match") != "" || r.Header.Get("If-Unmodified-Since") != "" ||
			!acceptsGzip(r.Header.Values("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}

		var entry *gzipFile
		if cached, ok := cache.Load(name); ok {
			entry = cached.(*gzipFile)
		}
		// files read from disk during development may change
		if entry == nil || !entry.modTime.Equal(info.ModTime()) || entry.size != info.Size() {
			data, err := compress(file)
			if err != nil {
				// next reads the file anew and reports what is wrong with it
				next.ServeHTTP(w, r)
				return
			}
			entry = &gzipFile{modTime: info.ModTime(), size: info.Size()}
			if int64(len(data)) < info.Size() {
				entry.data = data
			}
			cache.Store(name, entry)
		}

		if entry.data == nil {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Encoding", "gzip")
		// ServeContent leaves the length of encoded content to us, and drops it from a 304
		w.Header().Set("Content-Length", strconv.Itoa(len(entry.data)))
		http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(entry.data))
	})
}

func compress(r io.Reader) ([]byte, error) {
	var buf bytes.Buffer
	// the best compression, as the result is kept
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(zw, r); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// acceptsGzip reports whether the Accept-Encoding headers of a request allow gzip
func acceptsGzip(headers []string) bool {
	wildcard := false
	for _, header := range headers {
		for part := range strings.SplitSeq(header, ",") {
			coding, params, _ := strings.Cut(part, ";")
			allowed := true
			if name, value, ok := strings.Cut(params, "="); ok && strings.EqualFold(strings.TrimSpace(name), "q") {
				q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				allowed = err == nil && q > 0
			}

			switch strings.ToLower(strings.TrimSpace(coding)) {
			case "gzip", "x-gzip":
				// naming gzip outweighs the wildcard
				return allowed
			case "*":
				wildcard = allowed
			}
		}
	}

	return wildcard
}
