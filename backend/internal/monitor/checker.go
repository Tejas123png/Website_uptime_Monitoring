package monitor

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrBlockedTarget = errors.New("target URL resolves to a blocked or private address")

// NewHTTPClient returns a reusable HTTP client configured with a request timeout
// and SSRF protections on both initial connections and redirects.
func NewHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout: timeout,
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}

			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("no IP addresses found for host %q", host)
			}

			for _, ipAddr := range ips {
				if isBlockedIP(ipAddr.IP) {
					return nil, fmt.Errorf("%w: %s", ErrBlockedTarget, ipAddr.IP.String())
				}
			}

			// Connect to the first validated IP to prevent DNS rebinding between lookup and dial.
			var lastErr error
			for _, ipAddr := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ipAddr.IP.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if _, err := ValidateTargetURL(req.URL.String()); err != nil {
				return err
			}
			return nil
		},
	}
}

// ValidateTargetURL checks that rawURL is a valid http/https URL and does not
// directly reference localhost or a blocked IP address.
func ValidateTargetURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported URL scheme %q: must be http or https", parsed.Scheme)
	}

	host := parsed.Hostname()
	if host == "" {
		return nil, errors.New("URL host cannot be empty")
	}

	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") {
		return nil, fmt.Errorf("%w: %s", ErrBlockedTarget, host)
	}

	if ip := net.ParseIP(host); ip != nil && isBlockedIP(ip) {
		return nil, fmt.Errorf("%w: %s", ErrBlockedTarget, ip.String())
	}

	return parsed, nil
}

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}

const (
	StatusUP   = "UP"
	StatusDOWN = "DOWN"
)

// CheckResult holds the outcome of a single HTTP website check.
type CheckResult struct {
	Status         string
	StatusCode     int
	ResponseTimeMs int64
	ErrorMessage   string
}

// DetermineStatus maps an HTTP status code to UP (200-399) or DOWN.
func DetermineStatus(statusCode int) string {
	if statusCode >= 200 && statusCode <= 399 {
		return StatusUP
	}
	return StatusDOWN
}

// CheckWebsite validates targetURL against SSRF rules and checks its HTTP availability.
func CheckWebsite(ctx context.Context, client *http.Client, targetURL string) CheckResult {
	if _, err := ValidateTargetURL(targetURL); err != nil {
		return CheckResult{
			Status:       StatusDOWN,
			ErrorMessage: err.Error(),
		}
	}

	return performCheck(ctx, client, targetURL)
}

func performCheck(ctx context.Context, client *http.Client, targetURL string) CheckResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return CheckResult{
			Status:       StatusDOWN,
			ErrorMessage: fmt.Sprintf("failed to create request: %v", err),
		}
	}
	req.Header.Set("User-Agent", "UptimeMonitor/1.0")

	start := time.Now()
	resp, err := client.Do(req)
	responseTimeMs := time.Since(start).Milliseconds()
	if err != nil {
		return CheckResult{
			Status:         StatusDOWN,
			ResponseTimeMs: responseTimeMs,
			ErrorMessage:   err.Error(),
		}
	}
	defer resp.Body.Close()

	if strings.EqualFold(strings.TrimSpace(resp.Header.Get("x-railway-fallback")), "true") {
		return CheckResult{
			Status:         StatusDOWN,
			StatusCode:     resp.StatusCode,
			ResponseTimeMs: responseTimeMs,
			ErrorMessage:   "Hosting provider fallback: Application not found",
		}
	}

	return CheckResult{
		Status:         DetermineStatus(resp.StatusCode),
		StatusCode:     resp.StatusCode,
		ResponseTimeMs: responseTimeMs,
	}
}
