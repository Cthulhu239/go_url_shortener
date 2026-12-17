package repository

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// interacts with postgres

type URLRepository struct {
	db *pgxpool.Pool
}

// constructor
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
		log.Println("INSERTION ERROR", err)
		return -1, err
	}

	return id, nil
}

func (r *URLRepository) CreateShortURL(id int, short_url string) (string, error) {
	var short string
	query := `UPDATE urls
	 SET shortened_url = ($1)
	 WHERE id = ($2)
	 RETURNING shortened_url`
	err := r.db.QueryRow(context.Background(), query, short_url, id).Scan(
		&short,
	)
	if err != nil {
		return "", err
	}
	return short, nil
}

func (r *URLRepository) GetShortURLByLongURL(long_url string) (string, error) {
	query := `SELECT shortened_url FROM urls WHERE original_url = ($1)`
	var url string

	err := r.db.QueryRow(context.Background(), query, long_url).Scan(
		&url,
	)

	if err != nil {
		return "", err
	}
	return url, nil
}

func (r *URLRepository) GetLongURLByShortURL(short_url string) (string, error) {
	query := `SELECT original_url FROM urls WHERE shortened_url = ($1)`
	var url string
	err := r.db.QueryRow(context.Background(), query, short_url).Scan(&url)

	if err != nil {
		return "", err
	}
	return url, nil
}

func (r *URLRepository) IncreaseVisit(short_url string) error {
	query := `UPDATE urls
	          SET visited = visited + 1
			  WHERE shortened_url = ($1)
			  RETURNING visited`
	_, err := r.db.Exec(context.Background(), query, short_url)

	if err != nil {
		return err
	}
	return nil
}

func (r *URLRepository) IncreaseVisitBy(tx pgx.Tx, short_url string, count int64) error {
	query := `UPDATE urls
	          SET visited = visited + ($1)
			  WHERE shortened_url = ($2)
			  RETURNING visited`
	_, err := tx.Exec(context.Background(), query, count, short_url)

	return err
}

func (r *URLRepository) RecordClickEvent(tx pgx.Tx, eventID string) (bool, error) {
	result, err := tx.Exec(context.Background(), `
    INSERT INTO processed_click_events (event_id)
    VALUES ($1)
    ON CONFLICT (event_id) DO NOTHING
    `, eventID)

	if err != nil {
		return false, err
	}

	return result.RowsAffected() == 1, nil
}

func (r *URLRepository) ProcessClickEvent(
	eventID string,
	shortURL string,
	count int64,
) error {
    ctx := context.Background()
	tx, err := r.db.Begin(ctx)
    if err != nil {
    return err
    }
    defer tx.Rollback(ctx)

	inserted, err := r.RecordClickEvent(tx, eventID)
	if err != nil {
		return err
	}
    log.Println("EVENT ADDED TO DB")
	if !inserted {
		return tx.Commit(ctx)
	}

	err = r.IncreaseVisitBy(tx, shortURL, count)
	if err != nil {
		return err
	}
    log.Println("VISITS SYNCED FOR:",shortURL)
	return tx.Commit(ctx)
}
