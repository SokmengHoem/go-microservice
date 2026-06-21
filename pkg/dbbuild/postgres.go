package dbbuild

import (
	"context"
	"fmt"

	"github.com/learnyoutube/white-label-chat/pkg/common/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(ctx context.Context, cfg config.Postgres) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseSource(cfg)), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

func databaseSource(cfg config.Postgres) string {
	host := cfg.Host
	if host == "" {
		host = "localhost"
	}

	port := cfg.Port
	if port == 0 {
		port = 5432
	}

	sslMode := cfg.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}

	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		cfg.User,
		cfg.Password,
		cfg.Name,
		sslMode,
	)
}
