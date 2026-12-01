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

// GetAll mengambil artikel dengan filter dan pagination.
func (r *ArticleRepository) GetAll(
	ctx context.Context,
	queryText string,
	authorName string,
	limit int,
	offset int,
) ([]res.ArticleResponse, error) {

	// ...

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
			($1 = '' OR a.title ILIKE '%' || $1 || '%'
					  OR a.body ILIKE '%' || $1 || '%')
			AND
			($2 = '' OR au.name ILIKE '%' || $2 || '%')
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.DB.QueryContext(
		ctx,
		query,
		queryText,  // $1
		authorName, // $2
		limit,      // $3
		offset,     // $4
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

// Count menghitung jumlah artikel berdasarkan filter.
func (r *ArticleRepository) Count(
	ctx context.Context,
	queryText string,
	authorName string,
) (int64, error) {

	var total int64

	query := `
        SELECT COUNT(*)
        FROM articles_kd7 a
        JOIN authors au ON au.id = a.author_id
        WHERE
            ($1 = '' OR a.title ILIKE '%' || $1 || '%'
                      OR a.body ILIKE '%' || $1 || '%')
            AND
            ($2 = '' OR au.name ILIKE '%' || $2 || '%')
    `

	err := r.DB.QueryRowContext(
		ctx,
		query,
		queryText,
		authorName,
	).Scan(&total)

	if err != nil {
		return 0, fmt.Errorf("gagal menghitung artikel: %w", err)
	}

	return total, nil
}

// EditArticle mengedit artikel berdasarkan ID.
func (r *ArticleRepository) EditArticle(ctx context.Context, id string, title string, body string) error {
	query := `
		UPDATE articles_kd7
		SET title = $1, body = $2
		WHERE id = $3
	`

	_, err := r.DB.ExecContext(ctx, query, title, body, id)
	if err != nil {
		return fmt.Errorf("gagal mengedit artikel: %w", err)
	}

	return nil
}
