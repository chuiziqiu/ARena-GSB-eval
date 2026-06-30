package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/service"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type examStartRequest struct {
	StudentID int `json:"student_id"`
}

type examAnswerRequest struct {
	SessionID  int    `json:"session_id"`
	StudentID  int    `json:"student_id"`
	QuestionID int    `json:"question_id"`
	Answer     string `json:"answer"`
}

type examEndRequest struct {
	SessionID int `json:"session_id"`
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var student interface{}
	var err error

	switch req.Role {
	case "student":
		student, err = service.StudentLogin(req.Username, req.Password)
	case "teacher":
		student, err = service.TeacherLogin(req.Username, req.Password)
	case "admin":
		student, err = service.AdminLogin(req.Username, req.Password)
	default:
		writeError(w, http.StatusBadRequest, "invalid role")
		return
	}

	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"student": student,
	})
}

func HandleStudentRatings(w http.ResponseWriter, r *http.Request) {
	studentIDStr := r.URL.Query().Get("student_id")
	if studentIDStr == "" {
		writeError(w, http.StatusBadRequest, "student_id is required")
		return
	}

	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid student_id")
		return
	}

	ratings, err := service.GetStudentRatings(studentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"student_id": studentID,
		"ratings":    ratings,
	})
}

func HandleExamStart(w http.ResponseWriter, r *http.Request) {
	var req examStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := service.StartExam(req.StudentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func HandleExamAnswer(w http.ResponseWriter, r *http.Request) {
	var req examAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := service.ProcessAnswer(req.SessionID, req.StudentID, req.QuestionID, req.Answer)
	if err != nil {
		// Check for "already answered" error
		if err.Error() == "question already answered" {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func HandleExamEnd(w http.ResponseWriter, r *http.Request) {
	var req examEndRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	session, err := service.EndExam(req.SessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	accuracy := float64(session.CorrectCount) / float64(session.TotalQuestions) * 100
	if session.TotalQuestions == 0 {
		accuracy = 0
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session_id":      session.ID,
		"total_questions": session.TotalQuestions,
		"correct_count":   session.CorrectCount,
		"accuracy":        accuracy,
	})
}

func HandleStudentSessions(w http.ResponseWriter, r *http.Request) {
	studentIDStr := r.URL.Query().Get("student_id")
	if studentIDStr == "" {
		writeError(w, http.StatusBadRequest, "student_id is required")
		return
	}

	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid student_id")
		return
	}

	sessions, err := service.GetStudentSessions(studentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"sessions": sessions,
	})
}
