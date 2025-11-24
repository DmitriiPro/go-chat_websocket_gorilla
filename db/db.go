package db

import (
	"database/sql"
	// "github.com/golang-migrate/migrate/v4"
	// "github.com/golang-migrate/migrate/v4/database/postgres"
	//  _ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

type Database struct {
	db *sql.DB
}

func NewDatabase() (*Database, error) {
	conn, err := sql.Open("postgres", "postgresql://postgres:password@localhost:5433/go-chat?sslmode=disable")

	if err != nil {
		return nil, err
	}

	return &Database{
		db: conn,
	}, nil
}

func (d *Database) Close() {
	d.db.Close()
}

func (d *Database) GetDB() *sql.DB {
	return d.db
}
