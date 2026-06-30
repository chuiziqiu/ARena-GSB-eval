package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/models"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/service"
)

func HandleTeacherStudents(w http.ResponseWriter, r *http.Request) {
	students, err := models.GetAllStudents()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"students": students,
	})
}

func HandleTeacherRatingsByStudent(w http.ResponseWriter, r *http.Request) {
	views, err := service.GetRatingsByStudent()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"students": views,
	})
}

func HandleTeacherRatingsByKP(w http.ResponseWriter, r *http.Request) {
	views, err := service.GetRatingsByKP()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"knowledge_points": views,
	})
}

func HandleTeacherStudentHistory(w http.ResponseWriter, r *http.Request) {
	// Extract student ID from path: /api/teacher/student/{id}/history
	path := strings.TrimPrefix(r.URL.Path, "/api/teacher/student/")
	path = strings.TrimSuffix(path, "/history")
	studentID, err := strconv.Atoi(path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid student ID in path")
		return
	}

	history, err := service.GetStudentHistory(studentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, history)
}

// HandleTeacherLogin is a convenience redirect to the unified login.
func HandleTeacherLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	teacher, err := service.TeacherLogin(req.Username, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"teacher": teacher,
	})
}
