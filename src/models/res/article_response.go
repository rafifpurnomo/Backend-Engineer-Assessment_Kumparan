package response

import (
	"time"

	"articlesvc-kd7/src/models"
)

type ArticleResponse struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Body      string        `json:"body"`
	CreatedAt time.Time     `json:"created_at"`
	Author    models.Author `json:"author"`
}
