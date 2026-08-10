package models

import "time"

type URL struct {
    ID           int       `json:"id" db:"id"`
    OriginalURL  string    `json:"original_url" db:"original_url"`
    ShortenedURL string    `json:"shortened_url" db:"shortened_url"`
    Visited      int       `json:"visited" db:"visited"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
}