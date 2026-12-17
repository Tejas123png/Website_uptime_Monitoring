package monitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDetermineStatus(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{200, StatusUP},
		{301, StatusUP},
		{399, StatusUP},
		{400, StatusDOWN},
		{401, StatusDOWN},
		{403, StatusDOWN},
		{404, StatusDOWN},
		{500, StatusDOWN},
		{503, StatusDOWN},
		{0, StatusDOWN},
		{100, StatusDOWN},
	}

	for _, tc := range tests {
		if got := DetermineStatus(tc.code); got != tc.want {
			t.Errorf("DetermineStatus(%d) = %q, want %q", tc.code, got, tc.want)
		}
	}
}

func TestValidateTargetURL(t *testing.T) {
	valid := []string{
		"https://example.com",
		"http://example.com/health",
	}
	for _, u := range valid {
		if _, err := ValidateTargetURL(u); err != nil {
			t.Errorf("expected valid URL %q, got error: %v", u, err)
		}
	}

	invalid := []string{
		"",
		"not-a-url",
		"ftp://example.com",
		"http://localhost:8080",
		"http://127.0.0.1:8080",
		"http://10.0.0.1",
		"http://192.168.1.1",
		"http://169.254.169.254/latest/meta-data/",
	}
	for _, u := range invalid {
		if _, err := ValidateTargetURL(u); err == nil {
			t.Errorf("expected error for invalid/blocked URL %q, got nil", u)
		}
	}
}

func TestCheckWebsiteHandlesInvalidURLAndTimeout(t *testing.T) {
	client := NewHTTPClient(2 * time.Second)

	res := CheckWebsite(context.Background(), client, "ftp://example.com")
	if res.Status != StatusDOWN || res.ErrorMessage == "" {
		t.Fatalf("expected DOWN with error for invalid scheme, got %+v", res)
	}

	res = CheckWebsite(context.Background(), client, "http://127.0.0.1:8080")
	if res.Status != StatusDOWN || res.ErrorMessage == "" {
		t.Fatalf("expected DOWN with error for blocked loopback target, got %+v", res)
	}

	expiredCtx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(5 * time.Millisecond)

	res = CheckWebsite(expiredCtx, &http.Client{Timeout: 2 * time.Second}, "https://example.com")
	if res.Status != StatusDOWN || res.ErrorMessage == "" {
		t.Fatalf("expected DOWN with error on expired context, got %+v", res)
	}
}

func TestPerformCheckRailwayFallbackAndStatusCodes(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		fallbackHeader string
		wantStatus     string
		wantErrMsg     string
	}{
		{
			name:       "HTTP 200 without fallback is UP",
			statusCode: http.StatusOK,
			wantStatus: StatusUP,
		},
		{
			name:       "HTTP 404 without fallback is DOWN",
			statusCode: http.StatusNotFound,
			wantStatus: StatusDOWN,
		},
		{
			name:           "Railway fallback header with HTTP 404 is DOWN",
			statusCode:     http.StatusNotFound,
			fallbackHeader: "true",
			wantStatus:     StatusDOWN,
			wantErrMsg:     "Hosting provider fallback: Application not found",
		},
		{
			name:           "Railway fallback header with HTTP 200 is DOWN",
			statusCode:     http.StatusOK,
			fallbackHeader: "true",
			wantStatus:     StatusDOWN,
			wantErrMsg:     "Hosting provider fallback: Application not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.fallbackHeader != "" {
					w.Header().Set("x-railway-fallback", tc.fallbackHeader)
				}
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(`{"status":"error","code":404,"message":"Application not found"}`))
			}))
			defer srv.Close()

			res := performCheck(context.Background(), srv.Client(), srv.URL)
			if res.Status != tc.wantStatus {
				t.Fatalf("got status %q, want %q (res=%+v)", res.Status, tc.wantStatus, res)
			}
			if res.StatusCode != tc.statusCode {
				t.Fatalf("got statusCode %d, want %d", res.StatusCode, tc.statusCode)
			}
			if res.ErrorMessage != tc.wantErrMsg {
				t.Fatalf("got errorMessage %q, want %q", res.ErrorMessage, tc.wantErrMsg)
			}
		})
	}
}
