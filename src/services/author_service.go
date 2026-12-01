package services

import (
	"articlesvc-kd7/src/models"
	"articlesvc-kd7/src/repo"
	"context"
	"fmt"
)

type AuthorService struct {
	AuthorRepo *repo.AuthorRepository
}

func NewAuthorService(authorRepo *repo.AuthorRepository) *AuthorService {
	return &AuthorService{
		AuthorRepo: authorRepo,
	}
}

func (s *AuthorService) GetAllAuthors(
	ctx context.Context,
) ([]models.Author, error) {

	authors, err := s.AuthorRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data authors: %w", err)
	}

	return authors, nil
}

// new author
func (s *AuthorService) CreateAuthor(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("nama author tidak boleh kosong")
	}

	authorID, err := s.AuthorRepo.CreateNewAuthor(ctx, name)
	if err != nil {
		return "", err
	}

	return authorID, nil
}

// Get by id
func (s *AuthorService) GetAuthorID(ctx context.Context, id string) (*models.Author, error) {
	if id == "" {
		return nil, fmt.Errorf("ID author tidak boleh kosong")
	}

	author, err := s.AuthorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return author, nil

}
