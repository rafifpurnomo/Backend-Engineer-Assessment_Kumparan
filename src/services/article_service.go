package services

import (
	"articlesvc-kd7/src/models"
	"articlesvc-kd7/src/models/res"
	"articlesvc-kd7/src/repo"
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type ArticleService struct {
	// Add any dependencies or repositories needed for the ArticleService
	ArticleRepo *repo.ArticleRepository
	authorRepo  *repo.AuthorRepository
}

// NewArticleService creates a new instance of ArticleService with the provided dependencies.
func NewArticleService(articleRepo *repo.ArticleRepository, authorRepo *repo.AuthorRepository) *ArticleService {
	return &ArticleService{
		ArticleRepo: articleRepo,
		authorRepo:  authorRepo,
	}
}

// Create New Article
func (s *ArticleService) CreateArticle(ctx context.Context, title string, body string, authorName string) (*res.ArticleResponse, error) {
	authorName = strings.TrimSpace(authorName)
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)

	if authorName == "" {
		return nil, fmt.Errorf("nama author tidak boleh kosong")
	}

	if title == "" {
		return nil, fmt.Errorf("judul artikel tidak boleh kosong")
	}

	if body == "" {
		return nil, fmt.Errorf("isi artikel tidak boleh kosong")
	}

	author, err := s.authorRepo.GetByName(ctx, authorName)
	if err != nil {
		return nil, err
	}

	if author == nil {
		return nil, fmt.Errorf("author dengan nama '%s' tidak ditemukan", authorName)
	}

	article := &models.Article{
		ID:       uuid.NewString(),
		Title:    title,
		Body:     body,
		AuthorID: author.ID,
	}

	err = s.ArticleRepo.Create(ctx, article)
	if err != nil {
		return nil, err
	}

	return &res.ArticleResponse{
		ID:    article.ID,
		Title: article.Title,
		Body:  article.Body,
		Author: models.Author{
			ID:   author.ID,
			Name: author.Name,
		},
	}, nil
}

// GetArticles mengambil daftar artikel.
func (s *ArticleService) GetArticles(
	ctx context.Context,
	query string,
	authorName string,
	page int,
	limit int,
) ([]res.ArticleResponse, error) {

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	var authorID string

	authorName = strings.TrimSpace(authorName)

	if authorName != "" {
		author, err := s.authorRepo.GetByName(ctx, authorName)
		if err != nil {
			return nil, err
		}

		if author == nil {
			return []res.ArticleResponse{}, nil
		}

		authorID = author.ID
	}

	offset := (page - 1) * limit

	return s.ArticleRepo.GetAll(
		ctx,
		strings.TrimSpace(query),
		authorID,
		limit,
		offset,
	)
}
