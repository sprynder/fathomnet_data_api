package services

import (
	"context"
	"fmt"
	"go_api/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetUnknownCount(db *pgxpool.Pool) (int, error) {
	var count int
	err := db.QueryRow(context.Background(), "SELECT count(*) FROM CompleteLabels WHERE label = 'unknown'").Scan(&count)
	return count, err
}

func GetMidwaterCount(db *pgxpool.Pool) (int, error) {
	var count int
	err := db.QueryRow(context.Background(), "SELECT count(*) FROM CompleteLabels WHERE label = 'midwater'").Scan(&count)
	return count, err
}


func GetBenthicCount(db *pgxpool.Pool) (int, error) {
	var count int
	err := db.QueryRow(context.Background(), "SELECT count(*) FROM CompleteLabels WHERE label = 'benthic'").Scan(&count)
	return count, err
}


func GetRandomUnknownImage(db *pgxpool.Pool) ([]map[string]interface{}, error) {
	rows, err := db.Query(context.Background(),
		"SELECT labels.uuid, labels.label, images.url FROM CompleteLabels as labels INNER JOIN CompleteImages as images ON labels.uuid = images.uuid WHERE label = 'unknown' ORDER BY random() LIMIT 1")
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var uuid, label, url string
		if err := rows.Scan(&uuid, &label, &url); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{"uuid": uuid, "label": label, "url": url})
	}
	return results, nil
}

func UpdateLabel(db *pgxpool.Pool, payload models.LabelUpdate) (int64, error) {
	cmdTag, err := db.Exec(context.Background(),
		"UPDATE CompleteLabels SET label = $1 WHERE uuid = $2", payload.Label, payload.UUID)
	if err != nil {
		return 0, err
	}
	return cmdTag.RowsAffected(), nil
}

func GetAllLabels(db *pgxpool.Pool) ([]models.LabelUpdate, error) {
	query := `SELECT uuid, label FROM CompleteLabels ORDER BY uuid`
	rows, err := db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var labels []models.LabelUpdate
	for rows.Next() {
		var lbl models.LabelUpdate
		if err := rows.Scan(&lbl.UUID, &lbl.Label); err != nil {
			return nil, err
		}
		labels = append(labels, lbl)
	}
	return labels, nil
}
