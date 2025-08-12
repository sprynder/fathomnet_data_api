package main

import (
	"go_api/internal/config"
	"go_api/internal/router"
	"log"
)

func main() {
	db := config.InitDB()
	rdb := config.InitRedis()
	defer db.Close()

	r := router.SetupRouter(db, rdb)

	log.Println("Server running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
