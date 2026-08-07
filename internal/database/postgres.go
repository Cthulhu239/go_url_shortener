package database

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "os"
    "github.com/joho/godotenv"
)

func Connect() (*pgxpool.Pool, error) {
    godotenv.Load()
    dbURL := os.Getenv("DATABASE_URL")
    conn, err := pgxpool.New(
        context.Background(),
        dbURL,
    )

    if err != nil {
        return nil, err
    }

    return conn, nil
}