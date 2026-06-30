package models

import (
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
)

type AnswerRecord struct {
	ID             int              `json:"id"`
	SessionID      int              `json:"session_id"`
	StudentID      int              `json:"student_id"`
	QuestionID     int              `json:"question_id"`
	SelectedAnswer string           `json:"selected_answer"`
	IsCorrect      bool             `json:"is_correct"`
	AnsweredAt     string           `json:"answered_at"`
	KPChanges      []AnswerKPChange `json:"kp_changes,omitempty"`
}

type AnswerKPChange struct {
	KPID        int     `json:"kp_id"`
	KPName      string  `json:"kp_name"`
	MuBefore    float64 `json:"mu_before"`
	SigmaBefore float64 `json:"sigma_before"`
	MuAfter     float64 `json:"mu_after"`
	SigmaAfter  float64 `json:"sigma_after"`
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

func CreateAnswerKPChange(answerRecordID, kpID int, muBefore, sigmaBefore, muAfter, sigmaAfter float64) error {
	_, err := database.DB.Exec(
		`INSERT INTO answer_kp_changes (answer_record_id, kp_id, mu_before, sigma_before, mu_after, sigma_after)
		VALUES (?, ?, ?, ?, ?, ?)`,
		answerRecordID, kpID, muBefore, sigmaBefore, muAfter, sigmaAfter,
	)
	return err
}

func GetAnswerRecordsBySession(sessionID int) ([]AnswerRecord, error) {
	rows, err := database.DB.Query(
		`SELECT ar.id, ar.session_id, ar.student_id, ar.question_id, ar.selected_answer, ar.is_correct, ar.answered_at,
				q.content, q.correct_answer
		FROM answer_records ar
		JOIN questions q ON ar.question_id = q.id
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
		var questionContent, correctAnswer string
		if err := rows.Scan(&r.ID, &r.SessionID, &r.StudentID, &r.QuestionID,
			&r.SelectedAnswer, &isCorrectInt, &r.AnsweredAt,
			&questionContent, &correctAnswer); err != nil {
			return nil, err
		}
		r.IsCorrect = isCorrectInt == 1

		// Load KP changes for this answer
		kpChanges, err := GetKPChangesForAnswer(r.ID)
		if err != nil {
			return nil, err
		}
		r.KPChanges = kpChanges

		records = append(records, r)
	}
	return records, rows.Err()
}

func GetKPChangesForAnswer(answerRecordID int) ([]AnswerKPChange, error) {
	rows, err := database.DB.Query(
		`SELECT akc.kp_id, kp.name, akc.mu_before, akc.sigma_before, akc.mu_after, akc.sigma_after
		FROM answer_kp_changes akc
		JOIN knowledge_points kp ON akc.kp_id = kp.id
		WHERE akc.answer_record_id = ?
		ORDER BY akc.id`, answerRecordID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var changes []AnswerKPChange
	for rows.Next() {
		var c AnswerKPChange
		if err := rows.Scan(&c.KPID, &c.KPName, &c.MuBefore, &c.SigmaBefore, &c.MuAfter, &c.SigmaAfter); err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	return changes, rows.Err()
}

func HasStudentAnsweredQuestion(studentID, questionID int) (bool, error) {
	var count int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM answer_records WHERE student_id = ? AND question_id = ?",
		studentID, questionID,
	).Scan(&count)
	return count > 0, err
}
