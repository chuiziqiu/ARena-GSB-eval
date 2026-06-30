package service

import (
	"errors"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func StudentLogin(studentNumber, password string) (*models.Student, error) {
	student, err := models.GetStudentByNumber(studentNumber)
	if err != nil {
		return nil, err
	}
	if student == nil {
		return nil, errors.New("用户不存在")
	}
	if student.Role != "student" {
		return nil, errors.New("请使用学生账号登录")
	}

	// Allow plain-text password comparison for simplicity in LAN environment,
	// but also support bcrypt hashes
	if student.PasswordHash != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(student.PasswordHash), []byte(password)); err != nil {
			// Also try direct comparison for plain-text passwords
			if student.PasswordHash != password {
				return nil, errors.New("密码错误")
			}
		}
	}

	return student, nil
}

func GetStudentRatings(studentID int) ([]models.StudentRating, error) {
	return models.GetStudentRatings(studentID)
}

func GetStudentSessions(studentID int) ([]models.ExamSession, error) {
	return models.GetStudentSessions(studentID)
}
