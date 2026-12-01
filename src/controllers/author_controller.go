package controllers

import (
	"articlesvc-kd7/src/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthorController struct {
	AuthorService *services.AuthorService
}

func NewAuthorController(authorService *services.AuthorService) *AuthorController {
	return &AuthorController{
		AuthorService: authorService,
	}
}

// Get All
func (ctrl *AuthorController) GetAuthors(c *gin.Context) {
	authors, err := ctrl.AuthorService.GetAllAuthors(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data authors berhasil diambil",
		"data":    authors,
	})
}

func (ctrl *AuthorController) GetAuthorByID(c *gin.Context) {
	id := c.Param("id")

	author, err := ctrl.AuthorService.GetAuthorID(
		c.Request.Context(),
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data author",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   author,
	})
}
