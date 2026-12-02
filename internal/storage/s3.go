package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// S3Config says which S3 compatible bucket files are kept in. Any service that speaks the S3 API will do, such as
// Amazon S3, MinIO, Cloudflare R2, Backblaze B2 or Ceph.
type S3Config struct {
	// Endpoint is the address of the service, which for Amazon S3 is made from the region when it is left empty
	Endpoint string `mapstructure:"endpoint"`
	Region   string `mapstructure:"region"`
	Bucket   string `mapstructure:"bucket"`
	// AccessKey and SecretKey are the credentials, and SessionToken goes with temporary ones
	AccessKey    string `mapstructure:"access_key"`
	SecretKey    string `mapstructure:"secret_key"`
	SessionToken string `mapstructure:"session_token"`
	// PathStyle puts the bucket in the path of the address rather than in the name of the host, which services other
	// than Amazon S3 often need
	PathStyle bool `mapstructure:"path_style"`
	// Prefix is put in front of every key, to share a bucket with something else
	Prefix string `mapstructure:"prefix"`
}

// s3 keeps files in a bucket, speaking the S3 API with requests signed as Signature Version 4 asks, using nothing but
// the standard library
type s3 struct {
	config S3Config
	base   *url.URL
	prefix string
	client *http.Client
	now    func() time.Time
}

// the most a response that isn't a file is read of, which is an answer saying what went wrong
const maxAnswerBytes = 1 << 20

// NewS3 sets up the bucket, which is not asked anything until it is used. The client may be nil.
func NewS3(config S3Config, client *http.Client) (Backend, error) {
	if config.Region == "" {
		config.Region = "us-east-1"
	}
	if config.AccessKey == "" || config.SecretKey == "" {
		return nil, errors.New("an access key and secret key are needed")
	}
	if strings.ContainsAny(config.Bucket, "/ ") {
		return nil, errors.New("the bucket must be a name, not a path")
	}
	if config.Endpoint == "" {
		config.Endpoint = "https://s3." + config.Region + ".amazonaws.com"
	}
	base, err := url.Parse(config.Endpoint)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return nil, errors.New("the endpoint must be a web address such as https://s3.example.com")
	}
	// a path on the endpoint is for a service behind a proxy
	base.Path = strings.TrimRight(base.Path, "/")

	prefix := strings.Trim(config.Prefix, "/")
	if prefix != "" {
		prefix += "/"
		if !validKey(strings.TrimSuffix(prefix, "/")) {
			return nil, errors.New("the prefix may only have letters, numbers, hyphens, underscores and slashes")
		}
	}

	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	// credentials are only ever sent to the endpoint, whatever it answers, so a redirect is an error to be fixed in
	// the settings, usually the region
	copied := *client
	copied.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	return &s3{config: config, base: base, prefix: prefix, client: &copied, now: time.Now}, nil
}

func (s *s3) Name() string { return S3 }

// uriEncode escapes as Signature Version 4 asks: everything but letters, numbers, hyphens, underscores, dots and
// tildes, and slashes when they are part of a path
func uriEncode(text string, keepSlash bool) string {
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~':
			out.WriteByte(c)
		case c == '/' && keepSlash:
			out.WriteByte(c)
		default:
			fmt.Fprintf(&out, "%%%02X", c)
		}
	}

	return out.String()
}

// target is where a request for a key goes: the host and the path of the address, with the path as it is signed. An
// empty key is the bucket itself.
func (s *s3) target(key string) (host string, path string) {
	object := ""
	if key != "" {
		object = s.prefix + key
	}
	if s.config.PathStyle {
		path = s.base.Path + "/" + s.config.Bucket
		if object != "" {
			path += "/" + object
		}

		return s.base.Host, uriEncode(path, true)
	}

	path = s.base.Path + "/" + object

	return s.config.Bucket + "." + s.base.Host, uriEncode(path, true)
}

func hashHex(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))

	return mac.Sum(nil)
}

// signature is the signature for a request, given the headers it is sent with and signs
func signature(secretKey string, region string, at time.Time, canonicalRequest string) string {
	scope := at.UTC().Format("20060102") + "/" + region + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + at.UTC().Format("20060102T150405Z") + "\n" + scope + "\n" +
		hashHex([]byte(canonicalRequest))

	key := hmacSHA256([]byte("AWS4"+secretKey), at.UTC().Format("20060102"))
	key = hmacSHA256(key, region)
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")

	return hex.EncodeToString(hmacSHA256(key, toSign))
}

// canonicalRequest is what is signed of a request: its method, path, query and the headers named
func canonicalRequest(method string, path string, query url.Values, headers map[string]string, payloadHash string,
) (canonical string, signedHeaders string) {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, strings.ToLower(name))
	}
	sort.Strings(names)
	lowered := make(map[string]string, len(headers))
	for name, value := range headers {
		lowered[strings.ToLower(name)] = strings.TrimSpace(value)
	}
	var canonicalHeaders strings.Builder
	for _, name := range names {
		canonicalHeaders.WriteString(name + ":" + lowered[name] + "\n")
	}
	signedHeaders = strings.Join(names, ";")

	pairs := make([]string, 0, len(query))
	for name, values := range query {
		for _, value := range values {
			pairs = append(pairs, uriEncode(name, false)+"="+uriEncode(value, false))
		}
	}
	sort.Strings(pairs)

	return strings.Join([]string{method, path, strings.Join(pairs, "&"), canonicalHeaders.String(), signedHeaders, payloadHash}, "\n"),
		signedHeaders
}

// send makes a signed request, trying again for what may pass: a connection that failed, a service that is busy or
// down. What it answers is returned, unless it is something to try again.
func (s *s3) send(ctx context.Context, method string, key string, query url.Values, contentType string, body []byte,
) (*http.Response, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(200<<attempt) * time.Millisecond):
			}
		}

		response, err := s.once(ctx, method, key, query, contentType, body)
		switch {
		case err != nil:
			if ctx.Err() != nil {
				return nil, err
			}
			last = err
		case response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500:
			last = fmt.Errorf("s3 %s: %s", method, answer(response))
			_ = response.Body.Close()
		default:
			return response, nil
		}
	}

	return nil, last
}

func (s *s3) once(ctx context.Context, method string, key string, query url.Values, contentType string, body []byte,
) (*http.Response, error) {
	host, path := s.target(key)
	address := s.base.Scheme + "://" + host + path
	if len(query) > 0 {
		pairs := make([]string, 0, len(query))
		for name, values := range query {
			for _, value := range values {
				pairs = append(pairs, uriEncode(name, false)+"="+uriEncode(value, false))
			}
		}
		sort.Strings(pairs)
		address += "?" + strings.Join(pairs, "&")
	}
	request, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Host = host

	now := s.now().UTC()
	payloadHash := hashHex(body)
	headers := map[string]string{
		"host": host, "x-amz-content-sha256": payloadHash, "x-amz-date": now.Format("20060102T150405Z"),
	}
	if contentType != "" {
		headers["content-type"] = contentType
		request.Header.Set("Content-Type", contentType)
	}
	if s.config.SessionToken != "" {
		headers["x-amz-security-token"] = s.config.SessionToken
		request.Header.Set("X-Amz-Security-Token", s.config.SessionToken)
	}
	request.Header.Set("X-Amz-Content-Sha256", payloadHash)
	request.Header.Set("X-Amz-Date", headers["x-amz-date"])

	canonical, signed := canonicalRequest(method, path, query, headers, payloadHash)
	request.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s/%s/s3/aws4_request, SignedHeaders=%s, Signature=%s",
		s.config.AccessKey, now.Format("20060102"), s.config.Region, signed, signature(s.config.SecretKey, s.config.Region, now, canonical)))

	return s.client.Do(request)
}

// answer is what a service said went wrong, which is its code and message and nothing of the request, so that it can
// be logged
func answer(response *http.Response) string {
	data, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	var failure struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	}
	if xml.Unmarshal(data, &failure) == nil && failure.Code != "" {
		return fmt.Sprintf("%d %s: %s", response.StatusCode, failure.Code, failure.Message)
	}

	return fmt.Sprintf("%d %s", response.StatusCode, http.StatusText(response.StatusCode))
}

func (s *s3) Put(ctx context.Context, key string, contentType string, data []byte) error {
	if !validKey(key) {
		return ErrInvalidKey
	}
	response, err := s.send(ctx, http.MethodPut, key, nil, contentType, data)
	if err != nil {
		return fmt.Errorf("s3 put: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("s3 put: %s", answer(response))
	}

	return nil
}

func (s *s3) Get(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	if !validKey(key) {
		return nil, ErrInvalidKey
	}
	response, err := s.send(ctx, http.MethodGet, key, nil, "", nil)
	if err != nil {
		return nil, fmt.Errorf("s3 get: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, ErrNotFound
	default:
		return nil, fmt.Errorf("s3 get: %s", answer(response))
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("s3 get: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrTooLarge
	}

	return data, nil
}

func (s *s3) Delete(ctx context.Context, key string) error {
	if !validKey(key) {
		return ErrInvalidKey
	}
	response, err := s.send(ctx, http.MethodDelete, key, nil, "", nil)
	if err != nil {
		return fmt.Errorf("s3 delete: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	// a file that isn't there is as good as one that was removed
	if response.StatusCode != http.StatusNoContent && response.StatusCode != http.StatusOK &&
		response.StatusCode != http.StatusNotFound {
		return fmt.Errorf("s3 delete: %s", answer(response))
	}

	return nil
}

func (s *s3) List(ctx context.Context, prefix string, fn func(key string, modified time.Time) bool) error {
	token := ""
	for {
		query := url.Values{"list-type": {"2"}, "prefix": {s.prefix + prefix}}
		if token != "" {
			query.Set("continuation-token", token)
		}
		response, err := s.send(ctx, http.MethodGet, "", query, "", nil)
		if err != nil {
			return fmt.Errorf("s3 list: %w", err)
		}
		if response.StatusCode != http.StatusOK {
			failure := answer(response)
			_ = response.Body.Close()
			return fmt.Errorf("s3 list: %s", failure)
		}
		var page struct {
			Contents []struct {
				Key          string `xml:"Key"`
				LastModified string `xml:"LastModified"`
			} `xml:"Contents"`
			Truncated bool   `xml:"IsTruncated"`
			Next      string `xml:"NextContinuationToken"`
		}
		err = xml.NewDecoder(io.LimitReader(response.Body, maxAnswerBytes*8)).Decode(&page)
		_ = response.Body.Close()
		if err != nil {
			return fmt.Errorf("s3 list: %w", err)
		}

		for _, object := range page.Contents {
			modified, _ := time.Parse(time.RFC3339, object.LastModified)
			if !fn(strings.TrimPrefix(object.Key, s.prefix), modified) {
				return nil
			}
		}
		if !page.Truncated || page.Next == "" {
			return nil
		}
		token = page.Next
	}
}
