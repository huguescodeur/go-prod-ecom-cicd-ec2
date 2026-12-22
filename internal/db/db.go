package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

func SQLStorage(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db error: %w", err)
	}

	bgctx := context.Background()
	ctx, cancel := context.WithTimeout(bgctx, time.Second*2)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db error: %w", err)
	}

	fmt.Println("Database connection established")

	return db, nil
}
