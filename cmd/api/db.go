package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func conect() *sql.DB {
	connStr := "host=localhost port=5432 user=postgres password=Shatikman-123 dbname=books sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("failed connect")
	}

	return db

}
