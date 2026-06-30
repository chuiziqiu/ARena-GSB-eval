package models

import (
	"database/sql"
	"strings"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
)

type Question struct {
	ID            int     `json:"id"`
	Content       string  `json:"content"`
	OptionA       string  `json:"option_a"`
	OptionB       string  `json:"option_b"`
	OptionC       string  `json:"option_c"`
	OptionD       string  `json:"option_d"`
	CorrectAnswer string  `json:"correct_answer"`
	Difficulty    float64 `json:"difficulty"`
	CreatedAt     string  `json:"created_at"`
}

type QuestionWithKPs struct {
	Question
	KPIDs []int `json:"kp_ids"`
}

func GetQuestionByID(id int) (*Question, error) {
	var q Question
	err := database.DB.QueryRow(
		`SELECT id, content, option_a, option_b, option_c, option_d, correct_answer, difficulty, created_at
		FROM questions WHERE id = ?`, id,
	).Scan(&q.ID, &q.Content, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD,
		&q.CorrectAnswer, &q.Difficulty, &q.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func GetQuestionWithKPs(id int) (*QuestionWithKPs, error) {
	q, err := GetQuestionByID(id)
	if err != nil || q == nil {
		return nil, err
	}

	rows, err := database.DB.Query(
		"SELECT kp_id FROM question_knowledge_points WHERE question_id = ? ORDER BY kp_id", id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kpIDs []int
	for rows.Next() {
		var kpID int
		if err := rows.Scan(&kpID); err != nil {
			return nil, err
		}
		kpIDs = append(kpIDs, kpID)
	}

	return &QuestionWithKPs{Question: *q, KPIDs: kpIDs}, rows.Err()
}

func GetAllQuestions(kpID int) ([]Question, error) {
	var rows *sql.Rows
	var err error

	if kpID > 0 {
		rows, err = database.DB.Query(
			`SELECT DISTINCT q.id, q.content, q.option_a, q.option_b, q.option_c, q.option_d, q.correct_answer, q.difficulty, q.created_at
			FROM questions q
			JOIN question_knowledge_points qkp ON q.id = qkp.question_id
			WHERE qkp.kp_id = ?
			ORDER BY q.id`, kpID,
		)
	} else {
		rows, err = database.DB.Query(
			`SELECT id, content, option_a, option_b, option_c, option_d, correct_answer, difficulty, created_at
			FROM questions ORDER BY id`,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var questions []Question
	for rows.Next() {
		var q Question
		if err := rows.Scan(&q.ID, &q.Content, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD,
			&q.CorrectAnswer, &q.Difficulty, &q.CreatedAt); err != nil {
			return nil, err
		}
		questions = append(questions, q)
	}
	return questions, rows.Err()
}

func CreateQuestion(q *QuestionWithKPs) (*Question, error) {
	tx, err := database.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`INSERT INTO questions (content, option_a, option_b, option_c, option_d, correct_answer, difficulty)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		q.Content, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.CorrectAnswer, q.Difficulty,
	)
	if err != nil {
		return nil, err
	}

	qID, _ := result.LastInsertId()

	for _, kpID := range q.KPIDs {
		_, err = tx.Exec(
			"INSERT OR IGNORE INTO question_knowledge_points (question_id, kp_id) VALUES (?, ?)",
			qID, kpID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return GetQuestionByID(int(qID))
}

func UpdateQuestion(id int, q *QuestionWithKPs) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`UPDATE questions SET content=?, option_a=?, option_b=?, option_c=?, option_d=?, correct_answer=?, difficulty=?
		WHERE id=?`,
		q.Content, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.CorrectAnswer, q.Difficulty, id,
	)
	if err != nil {
		return err
	}

	// Replace KP associations
	_, err = tx.Exec("DELETE FROM question_knowledge_points WHERE question_id = ?", id)
	if err != nil {
		return err
	}

	for _, kpID := range q.KPIDs {
		_, err = tx.Exec(
			"INSERT OR IGNORE INTO question_knowledge_points (question_id, kp_id) VALUES (?, ?)",
			id, kpID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func DeleteQuestion(id int) error {
	_, err := database.DB.Exec("DELETE FROM questions WHERE id = ?", id)
	return err
}

func GetQuestionKPIDs(questionID int) ([]int, error) {
	rows, err := database.DB.Query(
		"SELECT kp_id FROM question_knowledge_points WHERE question_id = ? ORDER BY kp_id", questionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func ValidateAnswer(answer string) bool {
	answer = strings.ToUpper(strings.TrimSpace(answer))
	return answer == "A" || answer == "B" || answer == "C" || answer == "D"
}
