package routes

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HealthRoutes(router *gin.Engine, db *sql.DB) {
	router.GET("/health", func(c *gin.Context) {
		if db == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "error",
				"message": "Database connection is not initialized",
			})
			return
		}

		if err := db.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "error",
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"message": gin.H{
				"Database": "PostgreSQL connection is healthy",
				"API":      "Article Service is running",
			},
		})
	})
}
