package database

import (
	"context"
	"testing"
)

func TestConnectFailsWithEmptyOrInvalidURL(t *testing.T) {
	if _, err := Connect(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty DATABASE_URL, got nil")
	}

	if _, err := Connect(context.Background(), "not-a-postgres-url"); err == nil {
		t.Fatal("expected error for invalid DATABASE_URL, got nil")
	}
}
