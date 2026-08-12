package repository

import (
	"context"

	"github.com/Cthulhu239/go_url_shortener/internal/models"
	"github.com/Cthulhu239/go_url_shortener/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

// interacts with postgres

type URLRepository struct {
	db *pgxpool.Pool
}

//constructor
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


func (r *URLRepository) CreateShortURL(id int) error {
	short_url := service.Base62_encode(id)

	_,err := r.db.Exec(context.Background(),
    `UPDATE urls
	 SET shortened_url = ($1)
	 WHERE id = ($2)`,short_url,id,
    )

	if err != nil{
		return err
	}
	return nil
}

func (r *URLRepository) FetchShortUrl(long_url string) (string,error){
    query := `SELECT shortened_url FROM urls
	          WHERE original_url = ($1)`
    var url models.URL
	
	err := r.db.QueryRow(context.Background(),query,long_url).Scan(
		&url.ShortenedURL,
	)

	if err != nil{
		return "",err
	}
    return url.ShortenedURL,nil
}