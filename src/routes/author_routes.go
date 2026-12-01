package routes

import (
	"articlesvc-kd7/src/controllers"

	"github.com/gin-gonic/gin"
)

func AuthorRoutes(router *gin.Engine, authorController *controllers.AuthorController) {
	author := router.Group("/authors")
	{
		author.GET("", authorController.GetAuthors)
		author.GET("/:id", authorController.GetAuthorByID)
	}
}
