package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/models"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/service"
)

// ---- Knowledge Points ----

func HandleAdminKPs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		kps, err := models.GetAllKnowledgePoints()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, kps)

	case http.MethodPost:
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		kp, err := models.CreateKnowledgePoint(req.Name, req.Description)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, kp)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func HandleAdminKP(w http.ResponseWriter, r *http.Request) {
	// Extract ID: /api/admin/knowledge-points/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/admin/knowledge-points/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		kp, err := models.GetKnowledgePointByID(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if kp == nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, kp)

	case http.MethodPut:
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := models.UpdateKnowledgePoint(id, req.Name, req.Description); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	case http.MethodDelete:
		if err := models.DeleteKnowledgePoint(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ---- Questions ----

func HandleAdminQuestions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		kpIDStr := r.URL.Query().Get("kp_id")
		kpID := 0
		if kpIDStr != "" {
			kpID, _ = strconv.Atoi(kpIDStr)
		}
		questions, err := models.GetAllQuestions(kpID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Enrich with KP IDs
		type QuestionWithKPIDs struct {
			models.Question
			KPIDs []int `json:"kp_ids"`
		}
		var enriched []QuestionWithKPIDs
		for _, q := range questions {
			kpIDs, _ := models.GetQuestionKPIDs(q.ID)
			enriched = append(enriched, QuestionWithKPIDs{Question: q, KPIDs: kpIDs})
		}
		writeJSON(w, http.StatusOK, enriched)

	case http.MethodPost:
		var req struct {
			Content       string  `json:"content"`
			OptionA       string  `json:"option_a"`
			OptionB       string  `json:"option_b"`
			OptionC       string  `json:"option_c"`
			OptionD       string  `json:"option_d"`
			CorrectAnswer string  `json:"correct_answer"`
			Difficulty    float64 `json:"difficulty"`
			KPIDs         []int   `json:"kp_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Difficulty == 0 {
			req.Difficulty = 100.0
		}

		q := &models.QuestionWithKPs{
			Question: models.Question{
				Content:       req.Content,
				OptionA:       req.OptionA,
				OptionB:       req.OptionB,
				OptionC:       req.OptionC,
				OptionD:       req.OptionD,
				CorrectAnswer: req.CorrectAnswer,
				Difficulty:    req.Difficulty,
			},
			KPIDs: req.KPIDs,
		}

		created, err := models.CreateQuestion(q)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, created)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func HandleAdminQuestion(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/admin/questions/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		q, err := models.GetQuestionWithKPs(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if q == nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, q)

	case http.MethodPut:
		var req struct {
			Content       string  `json:"content"`
			OptionA       string  `json:"option_a"`
			OptionB       string  `json:"option_b"`
			OptionC       string  `json:"option_c"`
			OptionD       string  `json:"option_d"`
			CorrectAnswer string  `json:"correct_answer"`
			Difficulty    float64 `json:"difficulty"`
			KPIDs         []int   `json:"kp_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		q := &models.QuestionWithKPs{
			Question: models.Question{
				Content:       req.Content,
				OptionA:       req.OptionA,
				OptionB:       req.OptionB,
				OptionC:       req.OptionC,
				OptionD:       req.OptionD,
				CorrectAnswer: req.CorrectAnswer,
				Difficulty:    req.Difficulty,
			},
			KPIDs: req.KPIDs,
		}

		if err := models.UpdateQuestion(id, q); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	case http.MethodDelete:
		if err := models.DeleteQuestion(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ---- Students (admin) ----

func HandleAdminStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		students, err := models.GetAllStudents()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, students)

	case http.MethodPost:
		var req struct {
			Name          string `json:"name"`
			StudentNumber string `json:"student_number"`
			Password      string `json:"password"`
			Role          string `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Role == "" {
			req.Role = "student"
		}

		hash, _ := service.HashPassword(req.Password)
		if hash == "" {
			hash = req.Password // fallback plaintext
		}

		student, err := models.CreateStudent(req.Name, req.StudentNumber, hash, req.Role)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, student)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func HandleAdminStudent(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/admin/students/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		student, err := models.GetStudentByID(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if student == nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, student)

	case http.MethodPut:
		var req struct {
			Name          string `json:"name"`
			StudentNumber string `json:"student_number"`
			Password      string `json:"password"`
			Role          string `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		hash := ""
		if req.Password != "" {
			hash, _ = service.HashPassword(req.Password)
			if hash == "" {
				hash = req.Password
			}
		}

		if err := models.UpdateStudent(id, req.Name, req.StudentNumber, hash, req.Role); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	case http.MethodDelete:
		if err := models.DeleteStudent(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func HandleAdminResetRatings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID int `json:"student_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := models.ResetStudentRatings(req.StudentID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
