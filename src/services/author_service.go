package services

import (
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

// Get by Name
func (s *AuthorService) GetAuthorIDByName(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("nama author tidak boleh kosong")
	}

	author, err := s.AuthorRepo.GetByName(ctx, name)
	if err != nil {
		return "", err
	}

	if author.ID == "" {
		return "", err
	}

	return author.ID, nil

}
