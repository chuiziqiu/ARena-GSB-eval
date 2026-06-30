package models

import "github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"

type AnswerRecord struct {
	ID             int    `json:"id"`
	SessionID      int    `json:"session_id"`
	StudentID      int    `json:"student_id"`
	QuestionID     int    `json:"question_id"`
	SelectedAnswer string `json:"selected_answer"`
	IsCorrect      bool   `json:"is_correct"`
	AnsweredAt     string `json:"answered_at"`
}

func CreateAnswerRecord(sessionID, studentID, questionID int, selectedAnswer string, isCorrect bool) (*AnswerRecord, error) {
	isCorrectInt := 0
	if isCorrect {
		isCorrectInt = 1
	}
	result, err := database.DB.Exec(
		`INSERT INTO answer_records (session_id, student_id, question_id, selected_answer, is_correct)
		VALUES (?, ?, ?, ?, ?)`,
		sessionID, studentID, questionID, selectedAnswer, isCorrectInt,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &AnswerRecord{
		ID:             int(id),
		SessionID:      sessionID,
		StudentID:      studentID,
		QuestionID:     questionID,
		SelectedAnswer: selectedAnswer,
		IsCorrect:      isCorrect,
	}, nil
}

func GetAnswerRecordsBySession(sessionID int) ([]AnswerRecord, error) {
	rows, err := database.DB.Query(
		`SELECT ar.id, ar.session_id, ar.student_id, ar.question_id, ar.selected_answer, ar.is_correct, ar.answered_at
		FROM answer_records ar
		WHERE ar.session_id = ?
		ORDER BY ar.answered_at`, sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []AnswerRecord
	for rows.Next() {
		var r AnswerRecord
		var isCorrectInt int
		if err := rows.Scan(&r.ID, &r.SessionID, &r.StudentID, &r.QuestionID,
			&r.SelectedAnswer, &isCorrectInt, &r.AnsweredAt); err != nil {
			return nil, err
		}
		r.IsCorrect = isCorrectInt == 1
		records = append(records, r)
	}
	return records, rows.Err()
}

func HasStudentAnsweredQuestion(studentID, questionID int) (bool, error) {
	var count int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM answer_records WHERE student_id = ? AND question_id = ?",
		studentID, questionID,
	).Scan(&count)
	return count > 0, err
}
