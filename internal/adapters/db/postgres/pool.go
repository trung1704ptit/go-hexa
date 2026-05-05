package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"go-hexa/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewDB creates a gorm DB from application config.
func NewDB(ctx context.Context, cfg config.Postgres) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open gorm postgres: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql DB from gorm: %w", err)
	}
	configureSQLPool(sqlDB, cfg)
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return db, nil
}

func configureSQLPool(sqlDB *sql.DB, cfg config.Postgres) {
	sqlDB.SetMaxOpenConns(int(cfg.MaxConns))
	sqlDB.SetMaxIdleConns(int(cfg.MinConns))
	sqlDB.SetConnMaxLifetime(cfg.MaxConnLifetime)
}
