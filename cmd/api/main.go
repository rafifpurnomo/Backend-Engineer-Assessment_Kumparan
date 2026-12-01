package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"articlesvc-kd7/src/config"
	"articlesvc-kd7/src/controllers"
	"articlesvc-kd7/src/repo"
	"articlesvc-kd7/src/routes"
	"articlesvc-kd7/src/services"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan")
	}

	// Connect PostgreSQL
	db, err := config.ConnectDB()
	if err != nil {
		log.Printf("Database connection failed: %v", err)
	} else {
		defer db.Close()
		log.Println("PostgreSQL connected successfully")
	}

	// Initialize Gin
	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Repositories
	authorRepo := repo.NewAuthorRepository(db)
	articleRepo := repo.NewArticleRepository(db)

	// Services
	authorService := services.NewAuthorService(authorRepo)
	articleService := services.NewArticleService(articleRepo, authorRepo)

	// Controllers
	articleController := controllers.NewArticleController(articleService)
	authorController := controllers.NewAuthorController(authorService)

	// Routes
	routes.HealthRoutes(router, db)
	routes.ArticleRoutes(router, articleController)
	routes.AuthorRoutes(router, authorController)

	// Start server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
