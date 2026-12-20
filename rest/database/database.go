package database

import (
	"context"
	"errors"
	"fmt"

	types "github.com/mateothegreat/chefanna-types"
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
