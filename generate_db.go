package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"database.go": `package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/mateothegreat/chefanna-types"
	"github.com/mateothegreat/multilog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var ErrNotConnected = errors.New("database: not connected")

func Open(uri string) error {
	if uri == "" {
		return errors.New("database uri is empty")
	}

	db, err := gorm.Open(postgres.Open(uri), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	models := []interface{}{
		&types.Role{},
		&types.Permission{},
		&types.User{},
		&types.UserRole{},
		&types.Session{},
		&types.Recipe{},
		&types.Ingredient{},
		&types.Step{},
		&types.Course{},
		&types.Lesson{},
		&types.Post{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	DB = db
	return nil
}

func Connect(uri string) {
	if err := Open(uri); err != nil {
		multilog.Fatal("database", "could not connect to database", map[string]interface{}{"error": err.Error()})
	}
	multilog.Debug("database", "connected to database", nil)
}

func Disconnect() {
	if DB == nil {
		return
	}
	sqlDB, err := DB.DB()
	if err == nil {
		sqlDB.Close()
	}
}

func Ping(ctx context.Context) error {
	if DB == nil {
		return ErrNotConnected
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
`,
		"database_test.go": `package database

import (
	"context"
	"os"
	"testing"

	"github.com/mateothegreat/chefanna-types"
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
`,
	}

	for name, content := range files {
		os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/database", 0755)
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/database/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote database files")
}
