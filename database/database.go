package database

import (
    "database/sql"
    "fmt"
    "os"

    _ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
    host := env("DB_HOST", "localhost")
    port := env("DB_PORT", "5432")
    user := env("DB_USER", "postgres")
    password := env("DB_PASSWORD", "postgres")
    name := env("DB_NAME", "logapi")

    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        host, port, user, password, name)

    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }
    if err := db.Ping(); err != nil {
        db.Close()
        return nil, err
    }
    return db, nil
}

func env(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}
