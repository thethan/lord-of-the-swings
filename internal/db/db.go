package db

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib" // pgx PostgreSQL driver
)

// Open creates a sql.DB connection pool using pgx.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	// Reasonable defaults; tune for your workload.
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	return db, nil
}
