package modules

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func NewDB() (*sql.DB, error) {

	connStr := "host=localhost port=5432 user=postgres password=das123opa dbname=practice5 sslmode=disable"

	db, err := sql.Open("postgres", connStr)

	if err != nil {
		return nil, err
	}

	err = db.Ping()

	if err != nil {
		return nil, err
	}

	fmt.Println("Database connected")

	return db, nil
}
