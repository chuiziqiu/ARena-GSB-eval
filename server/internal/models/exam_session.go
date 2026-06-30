package models

import (
	"database/sql"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
)

type ExamSession struct {
	ID             int     `json:"id"`
	StudentID      int     `json:"student_id"`
	StartedAt      string  `json:"started_at"`
	EndedAt        string  `json:"ended_at"`
	TotalQuestions int     `json:"total_questions"`
	CorrectCount   int     `json:"correct_count"`
}

func CreateExamSession(studentID int) (*ExamSession, error) {
	result, err := database.DB.Exec(
		"INSERT INTO exam_sessions (student_id) VALUES (?)", studentID,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return GetExamSession(int(id))
}

func GetExamSession(id int) (*ExamSession, error) {
	var s ExamSession
	var endedAt sql.NullString
	err := database.DB.QueryRow(
		`SELECT id, student_id, started_at, ended_at, total_questions, correct_count
		FROM exam_sessions WHERE id = ?`, id,
	).Scan(&s.ID, &s.StudentID, &s.StartedAt, &endedAt, &s.TotalQuestions, &s.CorrectCount)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if endedAt.Valid {
		s.EndedAt = endedAt.String
	}
	return &s, nil
}

func EndExamSession(sessionID int) error {
	_, err := database.DB.Exec(
		"UPDATE exam_sessions SET ended_at=datetime('now') WHERE id=? AND ended_at IS NULL",
		sessionID,
	)
	return err
}

func UpdateExamSessionStats(sessionID int, isCorrect bool) error {
	if isCorrect {
		_, err := database.DB.Exec(
			"UPDATE exam_sessions SET total_questions=total_questions+1, correct_count=correct_count+1 WHERE id=?",
			sessionID,
		)
		return err
	}
	_, err := database.DB.Exec(
		"UPDATE exam_sessions SET total_questions=total_questions+1 WHERE id=?",
		sessionID,
	)
	return err
}

func GetStudentSessions(studentID int) ([]ExamSession, error) {
	rows, err := database.DB.Query(
		`SELECT id, student_id, started_at, COALESCE(ended_at,'') as ended_at, total_questions, correct_count
		FROM exam_sessions WHERE student_id = ? ORDER BY started_at DESC`,
		studentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []ExamSession
	for rows.Next() {
		var s ExamSession
		if err := rows.Scan(&s.ID, &s.StudentID, &s.StartedAt, &s.EndedAt, &s.TotalQuestions, &s.CorrectCount); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}
