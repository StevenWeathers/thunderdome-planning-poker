// Package httpx is the HTTP client for calling other tools at addresses people type, with their stored credentials
package httpx

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	// DefaultTimeout bounds a whole request, including reading the response
	DefaultTimeout = 30 * time.Second
	// DefaultMaxResponseBytes is generous because Jira Data Center sends every field of every issue
	DefaultMaxResponseBytes = 25 << 20
	defaultMaxRedirects     = 10
)

var (
	// ErrAddressNotAllowed is returned for an address on a private or otherwise non public network
	ErrAddressNotAllowed = errors.New("ADDRESS_NOT_ALLOWED")
	// ErrRedirectNotAllowed is returned for a redirect that would take credentials elsewhere
	ErrRedirectNotAllowed = errors.New("REDIRECT_NOT_ALLOWED")
	// ErrResponseTooLarge is returned when reading more than the response size limit
	ErrResponseTooLarge = errors.New("RESPONSE_TOO_LARGE")
	// ErrSchemeNotAllowed is returned for a plain HTTP request from a client that only makes HTTPS ones
	ErrSchemeNotAllowed = errors.New("SCHEME_NOT_ALLOWED")
)

// ranges that netip's own checks don't cover, or that can carry a request to a private IPv4 address
var reservedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // carrier grade NAT, also used inside cloud networks
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"), // 6to4
	netip.MustParsePrefix("fec0::/10"),
}

// Options configures a client, zero values take the defaults
type Options struct {
	// BlockPrivateAddresses refuses private, loopback and link local addresses. Self hosted tools are often on
	// such addresses, so it is off unless the server admin turns it on.
	BlockPrivateAddresses bool
	// AllowedPrefixes are private ranges reached despite BlockPrivateAddresses, for a server admin's own services.
	// Link local (where cloud metadata services are), multicast and unspecified addresses are never reached.
	AllowedPrefixes []netip.Prefix
	// HTTPSOnly refuses plain HTTP, on the first request and every redirect
	HTTPSOnly bool
	// MaxRedirects is how many same origin redirects are followed, the default when zero and none when negative
	MaxRedirects     int
	Timeout          time.Duration
	MaxResponseBytes int64
	// TLSConfig replaces the default TLS settings, for tests that trust their own certificate
	TLSConfig *tls.Config
}

// New returns a client that is safe to share between requests
func New(opts Options) *http.Client {
	if opts.Timeout == 0 {
		opts.Timeout = DefaultTimeout
	}
	if opts.MaxResponseBytes == 0 {
		opts.MaxResponseBytes = DefaultMaxResponseBytes
	}

	maxRedirects := opts.MaxRedirects
	if maxRedirects == 0 {
		maxRedirects = defaultMaxRedirects
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if opts.TLSConfig != nil {
		transport.TLSClientConfig = opts.TLSConfig
	}
	if opts.BlockPrivateAddresses {
		dialer := &net.Dialer{
			Timeout: 10 * time.Second, KeepAlive: 30 * time.Second, Control: refusePrivate(opts.AllowedPrefixes),
		}
		transport.DialContext = dialer.DialContext
		// through a proxy only the proxy's address would be checked
		transport.Proxy = nil
	}

	var next http.RoundTripper = &limitedTransport{next: transport, max: opts.MaxResponseBytes}
	if opts.HTTPSOnly {
		next = httpsOnlyTransport{next: next}
	}

	return &http.Client{
		Timeout:   opts.Timeout,
		Transport: next,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return ErrRedirectNotAllowed
			}
			return sameOriginOnly(req, via)
		},
	}
}

// refusePrivate checks the address actually being connected to, after DNS has resolved it. Checking here, and not
// the name before the request, means a name that resolves differently the second time can't get around it.
func refusePrivate(allowed []netip.Prefix) func(string, string, syscall.RawConn) error {
	return func(_ string, address string, _ syscall.RawConn) error {
		addrPort, err := netip.ParseAddrPort(address)
		if err != nil {
			return ErrAddressNotAllowed
		}
		if !isPublic(addrPort.Addr()) && !isAllowed(addrPort.Addr(), allowed) {
			return ErrAddressNotAllowed
		}

		return nil
	}
}

// isAllowed reports whether a server admin allowed the address. Link local addresses, where cloud metadata
// services answer, and addresses that aren't one host, can't be allowed.
func isAllowed(addr netip.Addr, allowed []netip.Prefix) bool {
	addr = addr.Unmap().WithZone("")
	if addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() ||
		addr.IsInterfaceLocalMulticast() {
		return false
	}

	return slices.ContainsFunc(allowed, func(p netip.Prefix) bool { return p.Contains(addr) })
}

// httpsOnlyTransport refuses plain HTTP, which a redirect or a discovered address could otherwise lead to
type httpsOnlyTransport struct {
	next http.RoundTripper
}

func (t httpsOnlyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" {
		return nil, ErrSchemeNotAllowed
	}

	return t.next.RoundTrip(req)
}

func isPublic(addr netip.Addr) bool {
	addr = addr.Unmap().WithZone("")

	return addr.IsGlobalUnicast() && !addr.IsPrivate() &&
		!slices.ContainsFunc(reservedPrefixes, func(p netip.Prefix) bool { return p.Contains(addr) })
}

// sameOriginOnly stops redirects to anywhere but the same host and port, or its HTTPS equivalent. Credentials added by
// a transport are sent on every request, and Go only drops the Authorization header when the host name changes.
func sameOriginOnly(req *http.Request, via []*http.Request) error {
	if len(via) >= defaultMaxRedirects {
		return ErrRedirectNotAllowed
	}

	from, to := via[0].URL, req.URL
	if !strings.EqualFold(from.Hostname(), to.Hostname()) {
		return ErrRedirectNotAllowed
	}
	if from.Scheme == to.Scheme && from.Port() == to.Port() {
		return nil
	}
	upgrade := from.Scheme == "http" && to.Scheme == "https" &&
		(from.Port() == "" || from.Port() == "80") && (to.Port() == "" || to.Port() == "443")
	if !upgrade {
		return ErrRedirectNotAllowed
	}

	return nil
}

type limitedTransport struct {
	next http.RoundTripper
	max  int64
}

func (t *limitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := t.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	res.Body = &limitedBody{ReadCloser: res.Body, remaining: t.max}

	return res, nil
}

// limitedBody fails rather than truncating, so a cut off response is never taken for a whole one
type limitedBody struct {
	io.ReadCloser
	remaining int64
}

func (b *limitedBody) Read(p []byte) (int, error) {
	if b.remaining < 0 {
		return 0, ErrResponseTooLarge
	}
	// one byte past the limit tells a response that is too large from one that is exactly the limit
	if int64(len(p)) > b.remaining+1 {
		p = p[:b.remaining+1]
	}
	n, err := b.ReadCloser.Read(p)
	b.remaining -= int64(n)
	if b.remaining < 0 {
		return n - 1, ErrResponseTooLarge
	}

	return n, err
}
