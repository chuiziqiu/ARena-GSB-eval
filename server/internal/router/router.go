package router

import (
	"net/http"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/handler"
)

func New() http.Handler {
	mux := http.NewServeMux()

	// ---- Pages ----
	mux.HandleFunc("GET /", handler.HandlePage("student"))
	mux.HandleFunc("GET /student", handler.HandlePage("student"))
	mux.HandleFunc("GET /teacher", handler.HandlePage("teacher"))
	mux.HandleFunc("GET /admin", handler.HandlePage("admin"))

	// ---- Static files ----
	mux.Handle("GET /static/", handler.HandleStatic())

	// ---- Unified Login ----
	mux.HandleFunc("POST /api/login", handler.HandleLogin)

	// ---- Student API ----
	mux.HandleFunc("GET /api/student/ratings", handler.HandleStudentRatings)
	mux.HandleFunc("POST /api/student/exam/start", handler.HandleExamStart)
	mux.HandleFunc("POST /api/student/exam/answer", handler.HandleExamAnswer)
	mux.HandleFunc("POST /api/student/exam/end", handler.HandleExamEnd)
	mux.HandleFunc("GET /api/student/sessions", handler.HandleStudentSessions)

	// ---- Teacher API ----
	mux.HandleFunc("GET /api/teacher/students", handler.HandleTeacherStudents)
	mux.HandleFunc("POST /api/teacher/login", handler.HandleTeacherLogin)
	mux.HandleFunc("GET /api/teacher/ratings/by-student", handler.HandleTeacherRatingsByStudent)
	mux.HandleFunc("GET /api/teacher/ratings/by-kp", handler.HandleTeacherRatingsByKP)
	mux.HandleFunc("GET /api/teacher/student/", handler.HandleTeacherStudentHistory)

	// ---- Admin API ----
	mux.HandleFunc("GET /api/admin/knowledge-points", handler.HandleAdminKPs)
	mux.HandleFunc("POST /api/admin/knowledge-points", handler.HandleAdminKPs)
	mux.HandleFunc("GET /api/admin/knowledge-points/", handler.HandleAdminKP)
	mux.HandleFunc("PUT /api/admin/knowledge-points/", handler.HandleAdminKP)
	mux.HandleFunc("DELETE /api/admin/knowledge-points/", handler.HandleAdminKP)

	mux.HandleFunc("GET /api/admin/questions", handler.HandleAdminQuestions)
	mux.HandleFunc("POST /api/admin/questions", handler.HandleAdminQuestions)
	mux.HandleFunc("GET /api/admin/questions/", handler.HandleAdminQuestion)
	mux.HandleFunc("PUT /api/admin/questions/", handler.HandleAdminQuestion)
	mux.HandleFunc("DELETE /api/admin/questions/", handler.HandleAdminQuestion)

	mux.HandleFunc("GET /api/admin/students", handler.HandleAdminStudents)
	mux.HandleFunc("POST /api/admin/students", handler.HandleAdminStudents)
	mux.HandleFunc("GET /api/admin/students/", handler.HandleAdminStudent)
	mux.HandleFunc("PUT /api/admin/students/", handler.HandleAdminStudent)
	mux.HandleFunc("DELETE /api/admin/students/", handler.HandleAdminStudent)

	mux.HandleFunc("POST /api/admin/reset-ratings", handler.HandleAdminResetRatings)

	// ---- Health check ----
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Apply middleware
	var h http.Handler = mux
	h = handler.LoggingMiddleware(h)
	h = handler.CORSMiddleware(h)

	return h
}
