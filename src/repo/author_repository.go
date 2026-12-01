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

// GetByName mengambil ID dan nama author berdasarkan nama.
func (r *AuthorRepository) GetByName(
	ctx context.Context,
	name string,
) (*models.Author, error) {
	var author models.Author

	query := `
		SELECT id, name
		FROM authors
		WHERE name = $1
		LIMIT 1
	`

	err := r.DB.QueryRowContext(ctx, query, name).Scan(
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
