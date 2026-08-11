package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// interacts with postgres
type URLRepository struct {
	db *pgxpool.Pool
}

func NewURLRepository(db *pgxpool.Pool) *URLRepository {
	return &URLRepository{
		db: db,
	}
}

func (r *URLRepository) InsertURL(originalURL string) (int, error) {

	var id int

	err := r.db.QueryRow(
		context.Background(),
		`INSERT INTO urls (original_url)
     VALUES ($1)
     RETURNING id`,
		originalURL,
	).Scan(&id)

	if err != nil {
		return -1, err
	}

	return id, nil

}
