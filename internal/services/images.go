package services

import (
	"context"
	"encoding/json"
	"fmt"
	"go_api/internal/models"
	"go_api/pkg/utils"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)


func SearchImages(db *pgxpool.Pool, payload models.SearchQuery, rdb *redis.Client, ctx context.Context) ([]models.ImageGridElement, error) {
	
	// startCache := time.Now()
	key := utils.BuildCacheKey(payload)
	val, err := rdb.Get(ctx, key).Result()
	if err == nil {
	// Cache hit: unmarshal and return
	var result []models.ImageGridElement
	if err := json.Unmarshal([]byte(val), &result); err == nil {
		fmt.Println(key)
		// cacheDuration := time.Since(startCache)
   		// fmt.Println("⏱️ Cache lookup took:", cacheDuration)
		return result, nil
	}
}	
	query := `WITH temp AS (SELECT image_uuid, zone, supercategory FROM totalboundingboxes WHERE zone = ANY($1) AND supercategory = ANY($2)) SELECT DISTINCT ON (ti.uuid) ti.uuid, ti.url, t.zone, ti.split, t.supercategory FROM temp t LEFT JOIN totalimages ti ON ti.uuid = t.image_uuid WHERE ti.split = ANY($3) ORDER BY ti.uuid, t.supercategory LIMIT 16 OFFSET $4;`
 	// startDB := time.Now()
	rows, err := db.Query(context.Background(), query, payload.Zones, payload.Supercategories, payload.Splits, payload.Offset*16)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var labels []models.ImageGridElement
	for rows.Next() {
		var img models.ImageGridElement
		if err := rows.Scan(&img.UUID, &img.Url, &img.Zone, &img.Split, &img.Supercategory); err != nil {
			return nil, err
		}
		labels = append(labels, img)
	}
	// dbDuration := time.Since(startDB)
    // fmt.Println("🐢 DB query took:", dbDuration)
	jsonData, _ := json.Marshal(labels)
	rdb.Set(ctx, key, jsonData, time.Minute*10)
	return labels, nil
}
