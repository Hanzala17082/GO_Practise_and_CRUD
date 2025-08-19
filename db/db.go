package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	connStr := "postgres://postgres:12345@localhost:5432/crud?sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr) // ✅ fixed driver name
	if err != nil {
		log.Fatalf("❌ Error opening DB: %v", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("❌ Error connecting to DB: %v", err)
	}

	fmt.Println("✅ Connected to PostgreSQL!")
}
