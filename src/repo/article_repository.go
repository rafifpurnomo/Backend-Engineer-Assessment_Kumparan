package repo

import (
	"context"
	"database/sql"
	"fmt"

	"articlesvc-kd7/src/models"
	"articlesvc-kd7/src/models/res"
)

type ArticleRepository struct {
	DB *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{
		DB: db,
	}
}

// Create menyimpan artikel baru.
func (r *ArticleRepository) Create(ctx context.Context, article *models.Article) error {
	query := `
		INSERT INTO articles_kd7 (id, author_id, title, body)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	err := r.DB.QueryRowContext(
		ctx,
		query,
		article.ID,
		article.AuthorID,
		article.Title,
		article.Body,
	).Scan(&article.CreatedAt)

	if err != nil {
		return fmt.Errorf("gagal menyimpan artikel: %w", err)
	}

	return nil
}

// GetAll mengambil artikel dengan filter dan pagination.
func (r *ArticleRepository) GetAll(
	ctx context.Context,
	queryText string,
	authorID string,
	limit int,
	offset int,
) ([]res.ArticleResponse, error) {

	query := `
		SELECT
			a.id,
			a.title,
			a.body,
			a.created_at,
			au.id,
			au.name
		FROM articles_kd7 a
		JOIN authors au ON au.id = a.author_id
		WHERE
			($1 = '' OR a.author_id = $1)
			AND (
				$2 = ''
				OR a.title ILIKE '%' || $2 || '%'
				OR a.body ILIKE '%' || $2 || '%'
			)
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.DB.QueryContext(
		ctx,
		query,
		authorID,
		queryText,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar artikel: %w", err)
	}
	defer rows.Close()

	articles := make([]res.ArticleResponse, 0)

	for rows.Next() {
		var article res.ArticleResponse

		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Body,
			&article.CreatedAt,
			&article.Author.ID,
			&article.Author.Name,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca data artikel: %w", err)
		}

		articles = append(articles, article)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("terjadi kesalahan saat membaca artikel: %w", err)
	}

	return articles, nil
}

// GetByID mengambil satu artikel berdasarkan ID.
func (r *ArticleRepository) GetByID(
	ctx context.Context,
	id string,
) (*res.ArticleResponse, error) {

	query := `
		SELECT
			a.id,
			a.title,
			a.body,
			a.created_at,
			au.id,
			au.name
		FROM articles_kd7 a
		JOIN authors au ON au.id = a.author_id
		WHERE a.id = $1
	`

	var article res.ArticleResponse

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&article.ID,
		&article.Title,
		&article.Body,
		&article.CreatedAt,
		&article.Author.ID,
		&article.Author.Name,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("gagal mengambil artikel: %w", err)
	}

	return &article, nil
}
