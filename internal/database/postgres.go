package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)
//creates and maintains a pool of persistent connections that are reusable
//each connection is a tcp connection between the application (process- 1) and the postgres(process -2)
//let's say the pool has 10 connections, then 10 queries can be run simultaneously
func NewPostgres() (*pgxpool.Pool, error) {
	godotenv.Load()
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	connString := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s",
        user,
        password,
        host,
        port,
        dbname,
    )

	config,err := pgxpool.ParseConfig(connString)
    if err != nil{
		return nil,err
	}
	config.MaxConns = 50
	config.MinConns = 10

    pool,err := pgxpool.New(context.Background(),connString)
    if err != nil{
        return nil,err
    }
	stats := pool.Stat()

    fmt.Println(
    "total:", stats.TotalConns(),
    "acquired:", stats.AcquiredConns(),
    "idle:", stats.IdleConns(),
    )
    return pool,nil
}
