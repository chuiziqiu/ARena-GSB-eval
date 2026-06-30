package service

import (
	"errors"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func AdminLogin(studentNumber, password string) (*models.Student, error) {
	admin, err := models.GetStudentByNumber(studentNumber)
	if err != nil {
		return nil, err
	}
	if admin == nil {
		return nil, errors.New("用户不存在")
	}
	if admin.Role != "admin" {
		return nil, errors.New("请使用管理员账号登录")
	}

	if admin.PasswordHash != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
			if admin.PasswordHash != password {
				return nil, errors.New("密码错误")
			}
		}
	}

	return admin, nil
}

// HashPassword generates a bcrypt hash of the password.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
