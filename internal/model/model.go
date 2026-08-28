package model

import "time"

type Url struct {
	ID          int64     `json:"id"`
	OriginalUrl string    `json:"url"`
	Alias       string    `json:"alias"`
	CreatedAt   time.Time `json:"created_at"`
}
