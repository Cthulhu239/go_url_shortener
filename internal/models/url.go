package models

import "time"

type Url struct {
	Id            int       `json:"id" db:"id"`
	Original_url  string    `json:"original_url" db:"original_url"`
	Shortened_url string    `json:"shortened_url" db:"shortened_url"`
	Visited       int       `json:"visited" db:"visited"`
	Created_at    time.Time `json:"created_at" db:"created_at"`
}
