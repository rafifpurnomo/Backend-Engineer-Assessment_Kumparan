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

// GET By Name /authors
func (ctrl *AuthorController) GetAuthorIDByName(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Nama author wajib diisi",
		})
		return
	}

	authorID, err := ctrl.AuthorService.GetAuthorIDByName(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "ID author berhasil didapatkan",
		"data":    authorID,
	})
}
