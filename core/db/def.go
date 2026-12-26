package db

import "github.com/jackc/pgx/v5/pgxpool"

type Config struct {
	DSN string
}

type DB struct {
	Pool *pgxpool.Pool
}
