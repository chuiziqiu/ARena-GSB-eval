package service

import (
	"errors"
	"strings"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/config"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/models"
)

type AnswerResult struct {
	Correct       bool              `json:"correct"`
	CorrectAnswer string            `json:"correct_answer"`
	NextQuestion  *models.Question  `json:"next_question"`
	HasMore       bool              `json:"has_more_questions"`
	ExamComplete  bool              `json:"exam_complete,omitempty"`
	SessionStats  SessionStats      `json:"session_stats"`
}

type SessionStats struct {
	TotalAnswered  int `json:"total_answered"`
	CorrectCount   int `json:"correct_count"`
	TotalQuestions int `json:"total_questions"`
}

type StartExamResult struct {
	SessionID      int              `json:"session_id"`
	Question       *models.Question `json:"question"`
	HasMore        bool             `json:"has_more_questions"`
	TotalQuestions int              `json:"total_questions"`
}

func StartExam(studentID int) (*StartExamResult, error) {
	session, err := models.CreateExamSession(studentID)
	if err != nil {
		return nil, err
	}

	question, err := SelectRandomQuestion(studentID)
	if err != nil {
		return nil, err
	}

	return &StartExamResult{
		SessionID:      session.ID,
		Question:       question,
		HasMore:        question != nil,
		TotalQuestions: config.QuestionsPerExam,
	}, nil
}

func ProcessAnswer(sessionID, studentID, questionID int, selectedAnswer string) (*AnswerResult, error) {
	selectedAnswer = strings.ToUpper(strings.TrimSpace(selectedAnswer))
	if !models.ValidateAnswer(selectedAnswer) {
		return nil, errors.New("invalid answer, must be A/B/C/D")
	}

	hasAnswered, err := models.HasStudentAnsweredQuestion(studentID, questionID)
	if err != nil {
		return nil, err
	}
	if hasAnswered {
		return nil, errors.New("question already answered")
	}

	question, err := models.GetQuestionByID(questionID)
	if err != nil {
		return nil, err
	}
	if question == nil {
		return nil, errors.New("question not found")
	}

	isCorrect := selectedAnswer == question.CorrectAnswer

	_, err = models.CreateAnswerRecord(sessionID, studentID, questionID, selectedAnswer, isCorrect)
	if err != nil {
		return nil, err
	}

	if err := models.UpdateExamSessionStats(sessionID, isCorrect); err != nil {
		return nil, err
	}

	session, err := models.GetExamSession(sessionID)
	if err != nil {
		return nil, err
	}

	examComplete := session.TotalQuestions >= config.QuestionsPerExam

	var nextQuestion *models.Question
	if examComplete {
		if err := models.EndExamSession(sessionID); err != nil {
			return nil, err
		}
	} else {
		nextQuestion, err = SelectRandomQuestion(studentID)
		if err != nil {
			return nil, err
		}
	}

	return &AnswerResult{
		Correct:       isCorrect,
		CorrectAnswer: question.CorrectAnswer,
		NextQuestion:  nextQuestion,
		HasMore:       nextQuestion != nil && !examComplete,
		ExamComplete:  examComplete,
		SessionStats: SessionStats{
			TotalAnswered:  session.TotalQuestions,
			CorrectCount:   session.CorrectCount,
			TotalQuestions: config.QuestionsPerExam,
		},
	}, nil
}

func SelectRandomQuestion(studentID int) (*models.Question, error) {
	query := `
		SELECT q.id, q.content, q.option_a, q.option_b, q.option_c, q.option_d,
		       q.correct_answer, q.difficulty, q.created_at
		FROM questions q
		WHERE q.id NOT IN (
			SELECT DISTINCT question_id FROM answer_records WHERE student_id = ?
		)
		ORDER BY RANDOM()
		LIMIT 1
	`

	var q models.Question
	err := database.DB.QueryRow(query, studentID).Scan(
		&q.ID, &q.Content, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD,
		&q.CorrectAnswer, &q.Difficulty, &q.CreatedAt,
	)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil
		}
		return nil, err
	}
	return &q, nil
}

func EndExam(sessionID int) (*models.ExamSession, error) {
	if err := models.EndExamSession(sessionID); err != nil {
		return nil, err
	}
	return models.GetExamSession(sessionID)
}
