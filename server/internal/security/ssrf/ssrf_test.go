package ssrf

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestIsPrivateAddr(t *testing.T) {
	cases := []struct {
		ip      string
		private bool
	}{
		{"127.0.0.1", true},
		{"10.0.0.1", true},
		{"172.16.0.1", true},
		{"192.168.1.10", true},
		{"169.254.169.254", true},
		{"0.0.0.0", true},
		{"::1", true},
		{"fe80::1", true},
		{"::ffff:127.0.0.1", true},
		{"::ffff:10.1.2.3", true},
		{"1.1.1.1", false},
		{"8.8.8.8", false},
		{"2606:4700:4700::1111", false},
	}

	for _, tc := range cases {
		addr := netip.MustParseAddr(tc.ip)
		if got := IsPrivateAddr(addr); got != tc.private {
			t.Errorf("IsPrivateAddr(%s) = %v, want %v", tc.ip, got, tc.private)
		}
	}
}

func TestValidateHTTPSURL(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"file scheme", "file:///etc/passwd", true},
		{"http scheme", "http://example.com/repo.git", true},
		{"ssh scheme", "ssh://git@github.com/org/repo.git", true},
		{"localhost", "https://localhost/repo.git", true},
		{"sub localhost", "https://foo.localhost/repo.git", true},
		{"dot local", "https://nas.local/repo.git", true},
		{"loopback ipv4", "https://127.0.0.1/repo.git", true},
		{"private 10/8", "https://10.0.0.5/repo.git", true},
		{"metadata ip", "https://169.254.169.254/latest/meta-data", true},
		{"loopback ipv6", "https://[::1]/repo.git", true},
		{"mapped ipv6", "https://[::ffff:127.0.0.1]/repo.git", true},
		{"embedded userinfo", "https://user:pass@1.1.1.1/repo.git", true},
		{"public ipv4 https", "https://1.1.1.1/org/repo.git", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateHTTPSURL(ctx, tc.url)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateHTTPSURL(%q) err = %v, wantErr=%v", tc.url, err, tc.wantErr)
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSafeHTTPClientBlocksLoopbackAtDial(t *testing.T) {
	client := NewSafeHTTPClientWithOptions(Options{
		Timeout:      2 * time.Second,
		RequireHTTPS: false,
	})
	resp, err := client.Get("http://127.0.0.1:1/secret")
	if err == nil {
		_ = resp.Body.Close()
		t.Fatalf("expected loopback dial to be blocked, got nil error")
	}
	if !strings.Contains(err.Error(), "private address blocked") {
		t.Fatalf("expected private address blocked error, got: %v", err)
	}
}

func TestLimitedRoundTripperBoundsResponseBytes(t *testing.T) {
	base := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(strings.Repeat("a", 128))),
		}, nil
	})

	client := &http.Client{
		Transport: NewLimitedRoundTripper(base, 64),
	}

	resp, err := client.Get("https://example.com/big")
	if err != nil {
		t.Fatalf("unexpected request error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	_, readErr := io.ReadAll(resp.Body)
	if !errors.Is(readErr, ErrResponseTooLarge) {
		t.Fatalf("expected ErrResponseTooLarge, got %v", readErr)
	}
}

func TestSafeClientRedirectValidation(t *testing.T) {
	client := NewSafeHTTPClientWithOptions(Options{
		Timeout:      2 * time.Second,
		RequireHTTPS: true,
	})
	req, _ := http.NewRequest(http.MethodGet, "https://1.1.1.1/start", nil)
	err := client.CheckRedirect(
		&http.Request{URL: req.URL},
		[]*http.Request{req},
	)
	if err != nil {
		t.Fatalf("unexpected error for public redirect target: %v", err)
	}

	privReq, _ := http.NewRequest(http.MethodGet, "https://127.0.0.1/private", nil)
	err = client.CheckRedirect(privReq, []*http.Request{req})
	if err == nil || !strings.Contains(err.Error(), "private address blocked") {
		t.Fatalf("expected private redirect target to be blocked, got %v", err)
	}
}
