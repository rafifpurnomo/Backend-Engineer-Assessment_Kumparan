package repo

import (
	"context"
	"database/sql"
	"fmt"

	"articlesvc-kd7/src/models"

	"github.com/google/uuid"
)

type AuthorRepository struct {
	DB *sql.DB
}

func NewAuthorRepository(db *sql.DB) *AuthorRepository {
	return &AuthorRepository{
		DB: db,
	}
}

// CreateNewAuthor membuat author baru.
func (r *AuthorRepository) CreateNewAuthor(
	ctx context.Context,
	name string,
) (string, error) {
	authorID := uuid.NewString()

	query := `
		INSERT INTO authors (id, name)
		VALUES ($1, $2)
	`

	_, err := r.DB.ExecContext(ctx, query, authorID, name)
	if err != nil {
		return "", fmt.Errorf("gagal membuat author: %w", err)
	}

	return authorID, nil
}

func (r *AuthorRepository) GetAll(
	ctx context.Context,
) ([]models.Author, error) {

	var authors []models.Author

	query := `SELECT id, name FROM authors`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data authors: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var author models.Author

		if err := rows.Scan(&author.ID, &author.Name); err != nil {
			return nil, fmt.Errorf("gagal memindai data author: %w", err)
		}

		authors = append(authors, author)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca data authors: %w", err)
	}

	return authors, nil
}

// get by id
func (r *AuthorRepository) GetByID(
	ctx context.Context,
	id string,
) (*models.Author, error) {
	var author models.Author

	query := `
		SELECT id, name
		FROM authors
		WHERE id = $1
		LIMIT 1
	`

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&author.ID,
		&author.Name,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("gagal mencari author: %w", err)
	}

	return &author, nil
}
