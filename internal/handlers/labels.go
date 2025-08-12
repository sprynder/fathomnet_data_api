package handlers

import (
	"go_api/internal/models"
	"go_api/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetUnknownCount(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		count, err := services.GetUnknownCount(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"count": count})
	}
}

func GetMidwaterCount(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		count, err := services.GetMidwaterCount(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"count": count})
	}
}

func GetBenthicCount(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		count, err := services.GetBenthicCount(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"count": count})
	}
}

func GetRandomImage(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		images, err := services.GetRandomUnknownImage(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
			return
		}
		c.JSON(http.StatusOK, images)
	}
}

func UpdateLabel(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload models.LabelUpdate
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
			return
		}

		if payload.UUID == "" || payload.Label == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "uuid and label are required"})
			return
		}

		affected, err := services.UpdateLabel(db, payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "update failed"})
			return
		}
		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "uuid not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "label updated successfully"})
	}
}

func GetAllLabels(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		labels, err := services.GetAllLabels(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
			return
		}
		c.JSON(http.StatusOK, labels)
	}
}