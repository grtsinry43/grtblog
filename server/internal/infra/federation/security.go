package federation

import (
	"context"
	"net/http"
	"net/netip"
	"time"

	"github.com/grtsinry43/grtblog-v2/server/internal/security/ssrf"
)

// ValidateRemoteURL delegates to the shared SSRF validator.
func ValidateRemoteURL(ctx context.Context, raw string) error {
	return ssrf.ValidateRemoteURL(ctx, raw)
}

// IsBlockedHost delegates to the shared SSRF host check.
func IsBlockedHost(host string) bool {
	return ssrf.IsBlockedHost(host)
}

// IsPrivateAddr delegates to the shared SSRF private address check.
func IsPrivateAddr(ip netip.Addr) bool {
	return ssrf.IsPrivateAddr(ip)
}

// NewSafeHTTPClient returns an HTTP client hardened for federation traffic via internal/security/ssrf.
func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	return ssrf.NewSafeHTTPClient(timeout)
}
