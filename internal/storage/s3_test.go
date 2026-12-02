package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func s3Config(endpoint string) S3Config {
	return S3Config{Endpoint: endpoint, Bucket: "files", AccessKey: "AKID", SecretKey: "secret", PathStyle: true}
}

func newS3(t *testing.T, config S3Config, client *http.Client) *s3 {
	t.Helper()
	backend, err := NewS3(config, client)
	require.NoError(t, err)

	return backend.(*s3)
}

func TestS3Settings(t *testing.T) {
	tests := []struct {
		name   string
		change func(*S3Config)
		valid  bool
	}{
		{name: "what is needed", change: func(*S3Config) {}, valid: true},
		{name: "no access key", change: func(c *S3Config) { c.AccessKey = "" }},
		{name: "no secret key", change: func(c *S3Config) { c.SecretKey = "" }},
		{name: "a bucket that is a path", change: func(c *S3Config) { c.Bucket = "a/b" }},
		{name: "an endpoint that isn't an address", change: func(c *S3Config) { c.Endpoint = "s3.example.com" }},
		{name: "an endpoint that isn't the web", change: func(c *S3Config) { c.Endpoint = "ftp://s3.example.com" }},
		{name: "a prefix with something odd in it", change: func(c *S3Config) { c.Prefix = "a b/../c" }},
		{name: "a prefix", change: func(c *S3Config) { c.Prefix = "/td/uploads/" }, valid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := s3Config("https://s3.example.com")
			tt.change(&config)

			_, err := NewS3(config, nil)

			assert.Equal(t, tt.valid, err == nil, "%v", err)
		})
	}

	t.Run("an Amazon S3 address is made from the region", func(t *testing.T) {
		backend := newS3(t, S3Config{Bucket: "b", AccessKey: "a", SecretKey: "s", Region: "eu-west-2"}, nil)

		assert.Equal(t, "https://s3.eu-west-2.amazonaws.com", backend.base.String())
	})
}

func TestS3SendsSignedRequests(t *testing.T) {
	var seen *http.Request
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, body = r, nil
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	config := s3Config(server.URL)
	config.SessionToken = "temporary"
	config.Prefix = "td"
	backend := newS3(t, config, nil)
	backend.now = func() time.Time { return time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC) }

	require.NoError(t, backend.Put(context.Background(), "images/ab/abcdef", "image/png", []byte("pixels")))

	// the bucket and prefix are in the path, and what is sent is what was signed
	assert.Equal(t, http.MethodPut, seen.Method)
	assert.Equal(t, "/files/td/images/ab/abcdef", seen.URL.Path)
	assert.Equal(t, "image/png", seen.Header.Get("Content-Type"))
	assert.Equal(t, "pixels", string(body))
	sum := sha256.Sum256([]byte("pixels"))
	assert.Equal(t, hex.EncodeToString(sum[:]), seen.Header.Get("X-Amz-Content-Sha256"))
	assert.Equal(t, "20261202T103000Z", seen.Header.Get("X-Amz-Date"))
	assert.Equal(t, "temporary", seen.Header.Get("X-Amz-Security-Token"))
	authorization := seen.Header.Get("Authorization")
	assert.Contains(t, authorization, "AWS4-HMAC-SHA256 Credential=AKID/20261202/us-east-1/s3/aws4_request")
	assert.Contains(t, authorization, "SignedHeaders=content-type;host;x-amz-content-sha256;x-amz-date;x-amz-security-token")
	assert.Regexp(t, `Signature=[0-9a-f]{64}$`, authorization)
	// the secret is never sent
	assert.NotContains(t, fmt.Sprint(seen.Header), "secret")
}

func TestS3SignatureChangesWithWhatIsSigned(t *testing.T) {
	at := time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC)
	request := func(method string, path string, query url.Values, payload string) string {
		canonical, _ := canonicalRequest(method, path, query,
			map[string]string{"host": "h", "x-amz-date": "20261202T103000Z"}, payload)

		return signature("secret", "us-east-1", at, canonical)
	}

	base := request("GET", "/b/k", nil, "e3b0")
	assert.Equal(t, base, request("GET", "/b/k", nil, "e3b0"), "the same request, the same signature")
	assert.NotEqual(t, base, request("PUT", "/b/k", nil, "e3b0"))
	assert.NotEqual(t, base, request("GET", "/b/other", nil, "e3b0"))
	assert.NotEqual(t, base, request("GET", "/b/k", url.Values{"a": {"1"}}, "e3b0"))
	assert.NotEqual(t, base, request("GET", "/b/k", nil, "ffff"))
	assert.NotEqual(t, base, signature("other", "us-east-1", at, "x"))
	// the order of the query doesn't matter
	assert.Equal(t,
		request("GET", "/", url.Values{"a": {"1"}, "b": {"2"}}, "p"), request("GET", "/", url.Values{"b": {"2"}, "a": {"1"}}, "p"))
}

func TestS3PutsTheBucketInTheHostWhenNotPathStyle(t *testing.T) {
	var host, path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, path = r.Host, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	// the name of the bucket's host isn't one that exists, so connections go to the server whatever the name
	address := server.Listener.Addr().String()
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}}}
	config := s3Config("http://s3.example.com")
	config.PathStyle = false
	backend := newS3(t, config, client)

	require.NoError(t, backend.Delete(context.Background(), "images/ab/abcdef"))

	assert.Equal(t, "files.s3.example.com", host)
	assert.Equal(t, "/images/ab/abcdef", path)
}

func TestS3Answers(t *testing.T) {
	var calls atomic.Int32
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path {
		case "/files/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<Error><Code>NoSuchKey</Code></Error>`))
		case "/files/big":
			_, _ = w.Write([]byte(strings.Repeat("x", 100)))
		case "/files/moved":
			http.Redirect(w, r, "https://elsewhere.example.com/files/moved", http.StatusMovedPermanently)
		case "/files/denied":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>`))
		default:
			w.WriteHeader(status)
			_, _ = w.Write([]byte("kept"))
		}
	}))
	defer server.Close()
	backend := newS3(t, s3Config(server.URL), nil)
	ctx := context.Background()

	t.Run("reads what is kept", func(t *testing.T) {
		data, err := backend.Get(ctx, "images/ab/abcdef", 100)
		require.NoError(t, err)
		assert.Equal(t, "kept", string(data))
	})
	t.Run("says what is not there", func(t *testing.T) {
		_, err := backend.Get(ctx, "missing", 100)
		assert.ErrorIs(t, err, ErrNotFound)
	})
	t.Run("does not read more than asked for", func(t *testing.T) {
		_, err := backend.Get(ctx, "big", 10)
		assert.ErrorIs(t, err, ErrTooLarge)
	})
	t.Run("is not sent anywhere else, with the credentials", func(t *testing.T) {
		_, err := backend.Get(ctx, "moved", 100)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "301")
	})
	t.Run("says why it was refused, without the credentials", func(t *testing.T) {
		_, err := backend.Get(ctx, "denied", 100)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "AccessDenied")
		assert.NotContains(t, err.Error(), "secret")
	})
	t.Run("removing what isn't there is fine", func(t *testing.T) {
		require.NoError(t, backend.Delete(ctx, "missing"))
	})
	t.Run("refuses a key that isn't one that is made here", func(t *testing.T) {
		for _, key := range []string{"", "../etc/passwd", "a//b", "/a", "a/", "a b", "a?x=1"} {
			assert.ErrorIs(t, backend.Put(ctx, key, "x/y", nil), ErrInvalidKey, key)
			_, err := backend.Get(ctx, key, 1)
			assert.ErrorIs(t, err, ErrInvalidKey, key)
			assert.ErrorIs(t, backend.Delete(ctx, key), ErrInvalidKey, key)
		}
	})
}

func TestS3TriesAgainForWhatMayPass(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("kept"))
	}))
	defer server.Close()
	backend := newS3(t, s3Config(server.URL), nil)

	data, err := backend.Get(context.Background(), "images/ab/abcdef", 10)

	require.NoError(t, err)
	assert.Equal(t, "kept", string(data))
	assert.Equal(t, int32(3), calls.Load())
}

func TestS3GivesUpAfterAFewTries(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	backend := newS3(t, s3Config(server.URL), nil)

	_, err := backend.Get(context.Background(), "images/ab/abcdef", 10)

	require.Error(t, err)
	assert.Equal(t, int32(3), calls.Load())
}

func TestS3ListsEveryPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "2", r.URL.Query().Get("list-type"))
		assert.Equal(t, "td/images/", r.URL.Query().Get("prefix"))
		if r.URL.Query().Get("continuation-token") == "" {
			_, _ = w.Write([]byte(`<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>more</NextContinuationToken>
				<Contents><Key>td/images/aa/one</Key><LastModified>2026-01-02T03:04:05.000Z</LastModified></Contents></ListBucketResult>`))
			return
		}
		assert.Equal(t, "more", r.URL.Query().Get("continuation-token"))
		_, _ = w.Write([]byte(`<ListBucketResult><IsTruncated>false</IsTruncated>
			<Contents><Key>td/images/bb/two</Key><LastModified>2026-01-03T03:04:05.000Z</LastModified></Contents></ListBucketResult>`))
	}))
	defer server.Close()
	config := s3Config(server.URL)
	config.Prefix = "td"
	backend := newS3(t, config, nil)

	keys := []string{}
	require.NoError(t, backend.List(context.Background(), "images/", func(key string, modified time.Time) bool {
		keys = append(keys, key)
		assert.False(t, modified.IsZero())
		return true
	}))

	assert.Equal(t, []string{"images/aa/one", "images/bb/two"}, keys, "without the prefix of the bucket")
}

// a real S3 compatible server checks the signatures, which nothing here can. It runs when one is given, such as
//
//	docker run -p 8000:8000 -e S3BACKEND=mem zenko/cloudserver
//
// with TEST_S3_ENDPOINT=http://localhost:8000, TEST_S3_ACCESS_KEY=accessKey1 and TEST_S3_SECRET_KEY=verySecretKey1.
func TestS3AgainstARealServer(t *testing.T) {
	endpoint := os.Getenv("TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("TEST_S3_ENDPOINT is not set")
	}
	config := S3Config{
		Endpoint: endpoint, Bucket: fmt.Sprintf("td-test-%d", time.Now().UnixNano()), PathStyle: true,
		AccessKey: os.Getenv("TEST_S3_ACCESS_KEY"), SecretKey: os.Getenv("TEST_S3_SECRET_KEY"), Prefix: "uploads",
	}
	backend := newS3(t, config, nil)
	ctx := context.Background()

	// the bucket, which nothing here makes in use
	response, err := backend.once(ctx, http.MethodPut, "", nil, "", nil)
	require.NoError(t, err)
	_ = response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)

	key, err := NewKey("images")
	require.NoError(t, err)
	picture := []byte("\x89PNG\r\n\x1a\n some bytes \x00\xff")

	require.NoError(t, backend.Put(ctx, key, "image/png", picture))
	got, err := backend.Get(ctx, key, 1024)
	require.NoError(t, err)
	assert.Equal(t, picture, got)

	// replacing, and reading more than is allowed
	require.NoError(t, backend.Put(ctx, key, "image/png", []byte("replaced")))
	got, err = backend.Get(ctx, key, 1024)
	require.NoError(t, err)
	assert.Equal(t, "replaced", string(got))
	_, err = backend.Get(ctx, key, 3)
	assert.ErrorIs(t, err, ErrTooLarge)

	// listing finds it, with the prefix of the bucket taken off
	other, err := NewKey("other")
	require.NoError(t, err)
	require.NoError(t, backend.Put(ctx, other, "text/plain", []byte("x")))
	listed := map[string]bool{}
	require.NoError(t, backend.List(ctx, "images/", func(k string, modified time.Time) bool {
		listed[k] = true
		assert.WithinDuration(t, time.Now(), modified, time.Hour)
		return true
	}))
	assert.Equal(t, map[string]bool{key: true}, listed)

	require.NoError(t, backend.Delete(ctx, key))
	_, err = backend.Get(ctx, key, 1024)
	assert.ErrorIs(t, err, ErrNotFound)
	require.NoError(t, backend.Delete(ctx, key), "removing it again is fine")

	// the wrong secret is turned down
	wrong := config
	wrong.SecretKey = "not-the-secret"
	_, err = newS3(t, wrong, nil).Get(ctx, key, 10)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "SignatureDoesNotMatch")
}
