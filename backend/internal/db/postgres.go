package db

import (
    "database/sql"
    "fmt"
    "log"

    _ "github.com/lib/pq" // PostgreSQL driver
)

var db *sql.DB

// Connect establishes a connection to the PostgreSQL database.
func Connect(connStr string) {
    var err error
    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatalf("Failed to connect to the database: %v", err)
    }

    if err = db.Ping(); err != nil {
        log.Fatalf("Failed to ping the database: %v", err)
    }

    fmt.Println("Successfully connected to the database")
}

// GetDB returns the database connection.
func GetDB() *sql.DB {
    return db
}

// ExecuteQuery executes a query on the database.
func ExecuteQuery(query string, args ...interface{}) (sql.Result, error) {
    return db.Exec(query, args...)
}

// QueryRow executes a query that is expected to return a single row.
func QueryRow(query string, args ...interface{}) *sql.Row {
    return db.QueryRow(query, args...)
}