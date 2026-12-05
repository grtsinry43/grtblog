package ssrf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// ErrResponseTooLarge is returned when a remote response exceeds the configured byte limit.
var ErrResponseTooLarge = errors.New("remote response exceeds maximum allowed size")

// Options configures a hardened SSRF-safe HTTP client.
type Options struct {
	Timeout          time.Duration
	RequireHTTPS     bool
	MaxRedirects     int
	MaxResponseBytes int64
}

// IsBlockedHost returns true if the hostname is empty, localhost, or a local domain.
func IsBlockedHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return true
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if strings.HasSuffix(host, ".local") {
		return true
	}
	return false
}

// IsPrivateAddr returns true if the address is non-public (private, loopback, link-local,
// multicast, or unspecified). IPv4-mapped IPv6 addresses are unmapped before inspection.
func IsPrivateAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}

// ValidateRemoteURL validates an http or https URL against SSRF rules.
func ValidateRemoteURL(ctx context.Context, raw string) error {
	return validateURL(ctx, raw, false)
}

// ValidateHTTPSURL validates an https-only URL without embedded userinfo against SSRF rules.
func ValidateHTTPSURL(ctx context.Context, raw string) error {
	return validateURL(ctx, raw, true)
}

func validateURL(ctx context.Context, raw string, httpsOnly bool) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	if httpsOnly {
		if parsed.Scheme != "https" {
			return fmt.Errorf("unsupported scheme: only https is allowed")
		}
		if parsed.User != nil {
			return fmt.Errorf("embedded userinfo in URL is not allowed")
		}
	} else if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported scheme")
	}

	host := strings.TrimSpace(parsed.Hostname())
	if host == "" {
		return fmt.Errorf("missing host")
	}
	if IsBlockedHost(host) {
		return fmt.Errorf("blocked host")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if IsPrivateAddr(ip) {
			return fmt.Errorf("private address blocked")
		}
		return nil
	}

	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	if len(ips) == 0 {
		return fmt.Errorf("host resolves to no address")
	}
	for _, ip := range ips {
		addr, ok := netip.AddrFromSlice(ip)
		if !ok {
			return fmt.Errorf("invalid ip")
		}
		if IsPrivateAddr(addr) {
			return fmt.Errorf("private address blocked")
		}
	}
	return nil
}

// NewSafeHTTPClient returns an HTTP client hardened against SSRF with default options.
func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	return NewSafeHTTPClientWithOptions(Options{
		Timeout:      timeout,
		MaxRedirects: 5,
	})
}

// NewSafeHTTPClientWithOptions returns an HTTP client that:
//   - rejects connections to private/loopback/link-local addresses at connect time;
//   - re-validates every redirect hop and caps redirects;
//   - optionally requires HTTPS only and bounds cumulative response bytes.
func NewSafeHTTPClientWithOptions(opts Options) *http.Client {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	maxRedirects := opts.MaxRedirects
	if maxRedirects <= 0 {
		maxRedirects = 5
	}

	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			addr, err := netip.ParseAddr(host)
			if err != nil {
				return fmt.Errorf("invalid dial address: %w", err)
			}
			if IsPrivateAddr(addr) {
				return fmt.Errorf("private address blocked: %s", host)
			}
			return nil
		},
	}

	var transport http.RoundTripper = &http.Transport{
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          20,
		IdleConnTimeout:       90 * time.Second,
	}
	if opts.MaxResponseBytes > 0 {
		transport = NewLimitedRoundTripper(transport, opts.MaxResponseBytes)
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			if opts.RequireHTTPS {
				return ValidateHTTPSURL(req.Context(), req.URL.String())
			}
			return ValidateRemoteURL(req.Context(), req.URL.String())
		},
	}
}

// NewLimitedRoundTripper wraps base and bounds the cumulative response body bytes read across requests.
func NewLimitedRoundTripper(base http.RoundTripper, maxBytes int64) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &limitedRoundTripper{
		base:     base,
		maxBytes: maxBytes,
	}
}

type limitedRoundTripper struct {
	base     http.RoundTripper
	maxBytes int64
	read     atomic.Int64
}

func (l *limitedRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if l.maxBytes > 0 && l.read.Load() > l.maxBytes {
		return nil, ErrResponseTooLarge
	}
	resp, err := l.base.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil || l.maxBytes <= 0 {
		return resp, err
	}
	resp.Body = &limitedReadCloser{
		rc:       resp.Body,
		counter:  &l.read,
		maxBytes: l.maxBytes,
	}
	return resp, nil
}

type limitedReadCloser struct {
	rc       io.ReadCloser
	counter  *atomic.Int64
	maxBytes int64
}

func (r *limitedReadCloser) Read(p []byte) (int, error) {
	remaining := r.maxBytes - r.counter.Load()
	if remaining <= 0 {
		// Probe one extra byte to distinguish exact-limit EOF from overflow.
		var probe [1]byte
		n, err := r.rc.Read(probe[:])
		if n > 0 {
			r.counter.Add(int64(n))
			return 0, ErrResponseTooLarge
		}
		if err != nil {
			return 0, err
		}
		return 0, ErrResponseTooLarge
	}
	if int64(len(p)) > remaining {
		p = p[:remaining]
	}
	n, err := r.rc.Read(p)
	if n > 0 {
		if r.counter.Add(int64(n)) > r.maxBytes {
			return n, ErrResponseTooLarge
		}
	}
	return n, err
}

func (r *limitedReadCloser) Close() error {
	return r.rc.Close()
}
