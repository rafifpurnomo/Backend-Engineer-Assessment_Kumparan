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
func (s *ArticleService) CreateArticle(ctx context.Context, authorId string, title string, body string) (*res.ArticleResponse, error) {
	authorId = strings.TrimSpace(authorId)
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)

	if authorId == "" {
		return nil, fmt.Errorf("ID author tidak boleh kosong")
	}

	if title == "" {
		return nil, fmt.Errorf("judul artikel tidak boleh kosong")
	}

	if body == "" {
		return nil, fmt.Errorf("isi artikel tidak boleh kosong")
	}

	author, err := s.authorRepo.GetByID(ctx, authorId)
	if err != nil {
		return nil, err
	}

	if author == nil {
		return nil, fmt.Errorf("author dengan ID '%s' tidak ditemukan", authorId)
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
) ([]res.ArticleResponse, int64, error) {

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	query = strings.TrimSpace(query)
	authorName = strings.TrimSpace(authorName)

	// Hitung seluruh artikel berdasarkan filter
	totalData, err := s.ArticleRepo.Count(
		ctx,
		query,
		authorName,
	)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	// Ambil artikel sesuai halaman
	articles, err := s.ArticleRepo.GetAll(
		ctx,
		query,
		authorName,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}

	return articles, totalData, nil
}

// Get by id
func (s *ArticleService) GetArticleByID(ctx context.Context, id string) (*res.ArticleResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("ID artikel tidak boleh kosong")
	}

	article, err := s.ArticleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if article == nil {
		return nil, fmt.Errorf("artikel dengan ID '%s' tidak ditemukan", id)
	}

	return article, nil
}

// UpdateArticle memperbarui artikel berdasarkan ID.
func (s *ArticleService) UpdateArticle(ctx context.Context, id string, title string, body string) (*res.ArticleResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("ID artikel tidak boleh kosong")
	}

	if title == "" {
		return nil, fmt.Errorf("judul artikel tidak boleh kosong")
	}

	if body == "" {
		return nil, fmt.Errorf("isi artikel tidak boleh kosong")
	}

	err := s.ArticleRepo.EditArticle(ctx, id, title, body)
	if err != nil {
		return nil, err
	}

	article, err := s.ArticleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if article == nil {
		return nil, fmt.Errorf("artikel dengan ID '%s' tidak ditemukan", id)
	}

	return article, nil
}
