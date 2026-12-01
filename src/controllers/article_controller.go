package controllers

import (
	"articlesvc-kd7/src/services"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ArticleController struct {
	ArticleService *services.ArticleService
}

func NewArticleController(articleService *services.ArticleService) *ArticleController {
	return &ArticleController{
		ArticleService: articleService,
	}
}

// POST /articles
func (ctrl *ArticleController) CreateArticle(c *gin.Context) {
	var request struct {
		AuthorId string `json:"author_id" binding:"required"`
		Title    string `json:"title" binding:"required"`
		Body     string `json:"body" binding:"required"`
	}

	fmt.Println(request)
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Author, title, dan body wajib diisi",
		})
		return
	}

	article, err := ctrl.ArticleService.CreateArticle(
		c.Request.Context(),
		request.AuthorId,
		request.Title,
		request.Body,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Artikel berhasil dibuat",
		"data":    article,
	})
}

// GET /articles
func (ctrl *ArticleController) GetArticles(c *gin.Context) {
	query := c.Query("query")
	author := c.Query("author")

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Parameter page harus berupa angka positif",
		})
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Parameter limit harus antara 1 sampai 100",
		})
		return
	}

	articles, totalData, err := ctrl.ArticleService.GetArticles(
		c.Request.Context(),
		query,
		author,
		page,
		limit,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil artikel",
		})
		return
	}

	// Hitung total halaman
	totalPages := (totalData + int64(limit) - 1) / int64(limit)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   articles,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total_data":  totalData,
			"total_pages": totalPages,
		},
	})
}

// Get /articles/:id
func (ctrl *ArticleController) GetArticleByID(c *gin.Context) {
	id := c.Param("id")

	article, err := ctrl.ArticleService.GetArticleByID(
		c.Request.Context(),
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil artikel",
		})
		return
	}

	if article == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Artikel tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   article,
	})
}

// UPDATE /articles/:id
func (ctrl *ArticleController) UpdateArticle(c *gin.Context) {
	id := c.Param("id")

	var request struct {
		Title string `json:"title" binding:"required"`
		Body  string `json:"body" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Title dan body wajib diisi",
		})
		return
	}

	article, err := ctrl.ArticleService.UpdateArticle(
		c.Request.Context(),
		id,
		request.Title,
		request.Body,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Artikel berhasil diupdate",
		"data":    article,
	})
}
