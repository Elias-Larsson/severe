package db

import (
	"context"
	"database/sql"
	"fmt"
	"server-api/internal/config"
	"time"

	_ "github.com/lib/pq"
)

func DbCon(cfg *config.PostgresConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.URL,
		cfg.Port,
		cfg.Username,
		cfg.Password,
		"postgres",
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}
