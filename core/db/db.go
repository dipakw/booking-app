package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(cfg *Config) (*DB, error) {
	if cfg.DSN == "" {
		return nil, errors.New("Config.DSN is required")
	}

	config, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 50
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, err
	}

	db := &DB{
		Pool: pool,
	}

	return db, nil
}

func (db *DB) Tx() (pgx.Tx, context.Context, error) {
	ctx := context.Background()
	tx, err := db.Pool.Begin(ctx)
	return tx, ctx, err
}

func (db *DB) Cleanup() error {
	return nil
}
