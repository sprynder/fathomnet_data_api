package router

import (
	"go_api/internal/handlers"
	"go_api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func SetupRouter(db *pgxpool.Pool, rdb *redis.Client) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	r.GET("/images", handlers.GetRandomImage(db))
	r.GET("/unknowncount", handlers.GetUnknownCount(db))

	r.GET("/midwatercount", handlers.GetMidwaterCount(db))
	r.GET("/benthiccount", handlers.GetBenthicCount(db))

	r.PUT("/label", handlers.UpdateLabel(db))
	r.GET("/alllabels", handlers.GetAllLabels(db))

	r.POST("/searchImages", handlers.SearchImages(db, rdb))

	return r
}
