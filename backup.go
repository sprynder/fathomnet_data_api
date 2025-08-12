// package main

// import (
// 	"context"
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"os"

// 	"github.com/gin-gonic/gin"
// 	"github.com/jackc/pgx/v5/pgxpool"
// 	"github.com/joho/godotenv"
// )


// var db *pgxpool.Pool

// type LabelUpdate struct {
// 	UUID  string `json:"uuid"`
// 	Label string `json:"label"`
// }




// func initDB() {
// 	var err error

// 	err = godotenv.Load()
// 	if err != nil {
// 		log.Fatalf("Error loading .env file")
// 	}

// 	dsn := os.Getenv("DATABASE_URL")
// 	db, err = pgxpool.New(context.Background(), dsn)
// 	if err != nil {
// 		log.Fatalf("Unable to connect to database: %v", err)
// 	}
// }



// func main() {
// 	initDB()
// 	defer db.Close()

// 	// redis_client := redis.NewClient(&redis.Options{
// 	// 	Addr:	  "localhost:6379",
//     //     Password: "", // No password set
//     //     DB:		  0,  // Use default DB
//     //     Protocol: 2,  // Connection protocol
// 	// })
// 	// ctx := context.Background()
// 	// err := redis_client.Set(ctx, "foo", "bar", 0).Err()
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// 	// val, err := redis_client.Get(ctx, "foo").Result()
// 	// if err != nil {
// 	// 	panic(err)
// 	// }
// 	// fmt.Println("foo", val)
// 	r := gin.Default()

// 	r.Use(func(c *gin.Context) {
// 	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
// 	c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
// 	c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")
// 	if c.Request.Method == "OPTIONS" {
// 		c.AbortWithStatus(204)
// 		return
// 	}
// 	c.Next()
// 	})
// 	// Example: GET /items
// 	r.GET("/images", func(c *gin.Context) {
// 		rows, err := db.Query(context.Background(), "SELECT labels.uuid, label, url FROM labels INNER JOIN images ON labels.uuid = images.uuid WHERE label = 'unknown' ORDER BY random() LIMIT 1")
// 		if err != nil {
// 			fmt.Println(err)
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
// 			return
// 		}
// 		defer rows.Close()

// 		var results []map[string]interface{}
// 		for rows.Next() {
// 			var uuid string
// 			var label string
// 			var url string
// 			if err := rows.Scan(&uuid, &label, &url); err != nil {
// 				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan failed"})
// 				return
// 			}
// 			results = append(results, gin.H{"uuid": uuid, "label": label, "url": url})
// 		}

// 		c.JSON(http.StatusOK, results)
// 	})

// r.GET("/unknowns", func(c *gin.Context) {
// 	var count int
// 	err := db.QueryRow(context.Background(), "SELECT count(*) FROM labels WHERE label = 'unknown'").Scan(&count)
// 	if err != nil {
// 		log.Printf("Query failed: %v", err)
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "query/scan failed"})
// 		return
// 	}
// 	log.Println(count)
// 	c.JSON(http.StatusOK, gin.H{"count": count})
// })


// 	r.PUT("/label", func(c *gin.Context) {


// 		var payload LabelUpdate
// 		if err := c.ShouldBindJSON(&payload); err != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
// 			return
// 		}

// 		// Optional: validate inputs
// 		if payload.UUID == "" || payload.Label == "" {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "uuid and label are required"})
// 			return
// 		}

// 		// Perform the update
// 		cmdTag, err := db.Exec(
// 			context.Background(),
// 			"UPDATE labels SET label = $1 WHERE uuid = $2",
// 			payload.Label,
// 			payload.UUID,
// 		)
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "update failed"})
// 			return
// 		}

// 		if cmdTag.RowsAffected() == 0 {
// 			c.JSON(http.StatusNotFound, gin.H{"error": "uuid not found"})
// 			return
// 		}

// 		c.JSON(http.StatusOK, gin.H{"message": "label updated successfully"})
// 	})

// 	r.GET("/alllabels", func (c *gin.Context) {
// 	query := `SELECT uuid, label FROM labels ORDER BY uuid`

// 	rows, err := db.Query(context.Background(), query)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
// 		return
// 	}
// 	defer rows.Close()

// 	var labels []LabelUpdate

// 	for rows.Next() {
// 		var lbl LabelUpdate
// 		if err := rows.Scan(&lbl.UUID, &lbl.Label); err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "scan failed"})
// 			return
// 		}
// 		labels = append(labels, lbl)
// 	}

// 	c.JSON(http.StatusOK, labels)
// })
// 	r.Run(":8080") // or any port you want
// }



// //SELECT count(*) FROM public.labels AS l WHERE "label"='unknown'
