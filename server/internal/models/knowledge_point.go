package models

import (
	"database/sql"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
)

type KnowledgePoint struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

func GetAllKnowledgePoints() ([]KnowledgePoint, error) {
	rows, err := database.DB.Query("SELECT id, name, description, created_at FROM knowledge_points ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kps []KnowledgePoint
	for rows.Next() {
		var kp KnowledgePoint
		if err := rows.Scan(&kp.ID, &kp.Name, &kp.Description, &kp.CreatedAt); err != nil {
			return nil, err
		}
		kps = append(kps, kp)
	}
	return kps, rows.Err()
}

func GetKnowledgePointByID(id int) (*KnowledgePoint, error) {
	var kp KnowledgePoint
	err := database.DB.QueryRow(
		"SELECT id, name, description, created_at FROM knowledge_points WHERE id = ?", id,
	).Scan(&kp.ID, &kp.Name, &kp.Description, &kp.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &kp, nil
}

func CreateKnowledgePoint(name, description string) (*KnowledgePoint, error) {
	result, err := database.DB.Exec(
		"INSERT INTO knowledge_points (name, description) VALUES (?, ?)", name, description,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return GetKnowledgePointByID(int(id))
}

func UpdateKnowledgePoint(id int, name, description string) error {
	_, err := database.DB.Exec(
		"UPDATE knowledge_points SET name=?, description=? WHERE id=?", name, description, id,
	)
	return err
}

func DeleteKnowledgePoint(id int) error {
	_, err := database.DB.Exec("DELETE FROM knowledge_points WHERE id = ?", id)
	return err
}
