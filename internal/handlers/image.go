package handlers

import (
	"fmt"
	"go_api/internal/models"
	"go_api/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func SearchImages(db *pgxpool.Pool, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload models.SearchQuery
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
			return
		}
		ctx := c.Request.Context()
		labels, err := services.SearchImages(db, payload, rdb, ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
			fmt.Println(err)
			return
		}
		c.JSON(http.StatusOK, labels)
	}
}
