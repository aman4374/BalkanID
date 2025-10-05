package database

import (
    "database/sql"
    _ "github.com/lib/pq"
    "fmt"
)

var DB *sql.DB

func Initialize(databaseURL string) (*sql.DB, error) {
    var err error
    DB, err = sql.Open("postgres", databaseURL)
    if err != nil {
        return nil, fmt.Errorf("error opening database: %w", err)
    }
    
    if err := DB.Ping(); err != nil {
        return nil, fmt.Errorf("error connecting to database: %w", err)
    }
    
    return DB, nil
}