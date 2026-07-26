package database

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
)

func Connect() (*pgxpool.Pool, error) {
    conn, err := pgxpool.New(
        context.Background(),
        "postgres://postgres:password@localhost:5432/mydb",
    )

    if err != nil {
        return nil, err
    }

    return conn, nil
}