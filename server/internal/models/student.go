package models

import (
	"database/sql"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
)

type Student struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	StudentNumber string `json:"student_number"`
	PasswordHash  string `json:"-"` // never serialize
	Role          string `json:"role"`
	CreatedAt     string `json:"created_at"`
}

type StudentRating struct {
	KPID              int     `json:"kp_id"`
	KPName            string  `json:"kp_name"`
	Mu                float64 `json:"mu"`
	Sigma             float64 `json:"sigma"`
	QuestionsAnswered int     `json:"questions_answered"`
}

func GetStudentByNumber(studentNumber string) (*Student, error) {
	var s Student
	err := database.DB.QueryRow(
		`SELECT id, name, student_number, password_hash, role, created_at
		FROM students WHERE student_number = ?`, studentNumber,
	).Scan(&s.ID, &s.Name, &s.StudentNumber, &s.PasswordHash, &s.Role, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func GetStudentByID(id int) (*Student, error) {
	var s Student
	err := database.DB.QueryRow(
		`SELECT id, name, student_number, password_hash, role, created_at
		FROM students WHERE id = ?`, id,
	).Scan(&s.ID, &s.Name, &s.StudentNumber, &s.PasswordHash, &s.Role, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func GetAllStudents() ([]Student, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, student_number, role, created_at FROM students WHERE role = 'student' ORDER BY id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.StudentNumber, &s.Role, &s.CreatedAt); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, rows.Err()
}

func CreateStudent(name, studentNumber, passwordHash, role string) (*Student, error) {
	result, err := database.DB.Exec(
		"INSERT INTO students (name, student_number, password_hash, role) VALUES (?, ?, ?, ?)",
		name, studentNumber, passwordHash, role,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return GetStudentByID(int(id))
}

func UpdateStudent(id int, name, studentNumber, passwordHash, role string) error {
	if passwordHash != "" {
		_, err := database.DB.Exec(
			"UPDATE students SET name=?, student_number=?, password_hash=?, role=? WHERE id=?",
			name, studentNumber, passwordHash, role, id,
		)
		return err
	}
	_, err := database.DB.Exec(
		"UPDATE students SET name=?, student_number=?, role=? WHERE id=?",
		name, studentNumber, role, id,
	)
	return err
}

func DeleteStudent(id int) error {
	_, err := database.DB.Exec("DELETE FROM students WHERE id = ?", id)
	return err
}

func GetStudentRatings(studentID int) ([]StudentRating, error) {
	// First ensure the student has rating rows for all knowledge points
	_, err := database.DB.Exec(`
		INSERT OR IGNORE INTO student_kp_ratings (student_id, kp_id, mu, sigma)
		SELECT ?, id, 100.0, 33.0 FROM knowledge_points
	`, studentID)
	if err != nil {
		return nil, err
	}

	rows, err := database.DB.Query(`
		SELECT kp.id, kp.name,
			COALESCE(skr.mu, 100.0) as mu,
			COALESCE(skr.sigma, 33.0) as sigma,
			(SELECT COUNT(*) FROM answer_records ar
			 JOIN question_knowledge_points qkp ON ar.question_id = qkp.question_id
			 WHERE ar.student_id = ? AND qkp.kp_id = kp.id) as questions_answered
		FROM knowledge_points kp
		LEFT JOIN student_kp_ratings skr ON kp.id = skr.kp_id AND skr.student_id = ?
		ORDER BY mu ASC
	`, studentID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ratings []StudentRating
	for rows.Next() {
		var r StudentRating
		if err := rows.Scan(&r.KPID, &r.KPName, &r.Mu, &r.Sigma, &r.QuestionsAnswered); err != nil {
			return nil, err
		}
		ratings = append(ratings, r)
	}
	return ratings, rows.Err()
}

// GetOrCreateStudentKPRating returns the current (mu, sigma) for a student-KP pair,
// creating a default row if one doesn't exist.
func GetOrCreateStudentKPRating(studentID, kpID int) (mu, sigma float64, err error) {
	err = database.DB.QueryRow(
		"SELECT mu, sigma FROM student_kp_ratings WHERE student_id = ? AND kp_id = ?",
		studentID, kpID,
	).Scan(&mu, &sigma)

	if err == sql.ErrNoRows {
		_, err = database.DB.Exec(
			"INSERT OR IGNORE INTO student_kp_ratings (student_id, kp_id, mu, sigma) VALUES (?, ?, 100.0, 33.0)",
			studentID, kpID,
		)
		if err != nil {
			return 0, 0, err
		}
		return 100.0, 33.0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	return mu, sigma, nil
}

func UpdateStudentKPRating(studentID, kpID int, mu, sigma float64) error {
	_, err := database.DB.Exec(
		"UPDATE student_kp_ratings SET mu=?, sigma=?, updated_at=datetime('now') WHERE student_id=? AND kp_id=?",
		mu, sigma, studentID, kpID,
	)
	return err
}

func ResetStudentRatings(studentID int) error {
	_, err := database.DB.Exec(
		"DELETE FROM student_kp_ratings WHERE student_id = ?", studentID,
	)
	return err
}
