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
	}

}
