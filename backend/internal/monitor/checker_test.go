package monitor

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestDetermineStatus(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{200, StatusUP},
		{204, StatusUP},
		{301, StatusUP},
		{404, StatusUP},
		{499, StatusUP},
		{500, StatusDOWN},
		{503, StatusDOWN},
		{0, StatusDOWN},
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

	expiredCtx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(5 * time.Millisecond)

	res = CheckWebsite(expiredCtx, &http.Client{Timeout: 2 * time.Second}, "https://example.com")
	if res.Status != StatusDOWN || res.ErrorMessage == "" {
		t.Fatalf("expected DOWN with error on expired context, got %+v", res)
	}
}
