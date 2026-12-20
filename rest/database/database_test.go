package database

import (
	"context"
	"os"
	"testing"

	types "github.com/mateothegreat/chefanna-types"
)

func TestDatabase(t *testing.T) {
	err := Ping(context.Background())
	if err != ErrNotConnected {
		t.Errorf("expected ErrNotConnected, got %v", err)
	}

	err = Open("")
	if err == nil {
		t.Error("expected error for empty uri")
	}

	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}

	// First open
	err = Open(uri)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	if !DB.Migrator().HasTable(&types.User{}) {
		t.Error("expected users table to exist")
	}

	err = Ping(context.Background())
	if err != nil {
		t.Errorf("Ping failed: %v", err)
	}

	// Second open should be safe
	err = Open(uri)
	if err != nil {
		t.Errorf("second Open failed: %v", err)
	}

	Disconnect()
}
