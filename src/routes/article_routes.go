package routes

import (
	"articlesvc-kd7/src/controllers"

	"github.com/gin-gonic/gin"
)

func ArticleRoutes(router *gin.Engine, articleController *controllers.ArticleController) {

	articles := router.Group("/articles")
	{
		articles.POST("", articleController.CreateArticle)
		articles.GET("", articleController.GetArticles)
		articles.GET("/:id", articleController.GetArticleByID)
		articles.PUT("/:id", articleController.UpdateArticle)
	}

}
