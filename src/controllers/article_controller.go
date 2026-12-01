package controllers

import (
	"articlesvc-kd7/src/services"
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
		Author string `json:"author" binding:"required"`
		Title  string `json:"title" binding:"required"`
		Body   string `json:"body" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Author, title, dan body wajib diisi",
		})
		return
	}

	article, err := ctrl.ArticleService.CreateArticle(
		c.Request.Context(),
		request.Author,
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

	articles, err := ctrl.ArticleService.GetArticles(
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

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   articles,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
		},
	})
}
