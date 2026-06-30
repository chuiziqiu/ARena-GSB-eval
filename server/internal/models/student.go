package models

import (
	"database/sql"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
)

type Student struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	StudentNumber string `json:"student_number"`
	PasswordHash  string `json:"-"`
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
