package service

import (
	"errors"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func TeacherLogin(studentNumber, password string) (*models.Student, error) {
	teacher, err := models.GetStudentByNumber(studentNumber)
	if err != nil {
		return nil, err
	}
	if teacher == nil {
		return nil, errors.New("用户不存在")
	}
	if teacher.Role != "teacher" && teacher.Role != "admin" {
		return nil, errors.New("请使用教师账号登录")
	}
	if teacher.PasswordHash != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(teacher.PasswordHash), []byte(password)); err != nil {
			if teacher.PasswordHash != password {
				return nil, errors.New("密码错误")
			}
		}
	}
	return teacher, nil
}

type StudentRatingView struct {
	Student models.Student `json:"student"`
}

func GetRatingsByStudent() ([]StudentRatingView, error) {
	students, err := models.GetAllStudents()
	if err != nil {
		return nil, err
	}
	var views []StudentRatingView
	for _, s := range students {
		views = append(views, StudentRatingView{Student: s})
	}
	return views, nil
}

type KPRatingView struct {
	KP       models.KnowledgePoint `json:"knowledge_point"`
	Students []KPStudentRating     `json:"students"`
}

type KPStudentRating struct {
	StudentID   int    `json:"student_id"`
	StudentName string `json:"student_name"`
	StudentNum  string `json:"student_number"`
}

func GetRatingsByKP() ([]KPRatingView, error) {
	kps, err := models.GetAllKnowledgePoints()
	if err != nil {
		return nil, err
	}
	var views []KPRatingView
	for _, kp := range kps {
		students, err := models.GetAllStudents()
		if err != nil {
			return nil, err
		}
		var srList []KPStudentRating
		for _, s := range students {
			srList = append(srList, KPStudentRating{
				StudentID:   s.ID,
				StudentName: s.Name,
				StudentNum:  s.StudentNumber,
			})
		}
		views = append(views, KPRatingView{KP: kp, Students: srList})
	}
	return views, nil
}

type StudentHistory struct {
	Student  models.Student      `json:"student"`
	Sessions []SessionWithAnswers `json:"sessions"`
}

type SessionWithAnswers struct {
	models.ExamSession
	Answers []AnswerWithChanges `json:"answers"`
}

type AnswerWithChanges struct {
	QuestionContent string `json:"question_content"`
	SelectedAnswer  string `json:"selected_answer"`
	CorrectAnswer   string `json:"correct_answer"`
	IsCorrect       bool   `json:"is_correct"`
}

func GetStudentHistory(studentID int) (*StudentHistory, error) {
	student, err := models.GetStudentByID(studentID)
	if err != nil {
		return nil, err
	}
	if student == nil {
		return nil, errors.New("学生不存在")
	}
	sessions, err := models.GetStudentSessions(studentID)
	if err != nil {
		return nil, err
	}
	var sessionViews []SessionWithAnswers
	for _, sess := range sessions {
		answers, err := models.GetAnswerRecordsBySession(sess.ID)
		if err != nil {
			return nil, err
		}
		var answerViews []AnswerWithChanges
		for _, ar := range answers {
			q, _ := models.GetQuestionByID(ar.QuestionID)
			content := ""
			correctAns := ""
			if q != nil {
				content = q.Content
				correctAns = q.CorrectAnswer
			}
			answerViews = append(answerViews, AnswerWithChanges{
				QuestionContent: content,
				SelectedAnswer:  ar.SelectedAnswer,
				CorrectAnswer:   correctAns,
				IsCorrect:       ar.IsCorrect,
			})
		}
		sessionViews = append(sessionViews, SessionWithAnswers{
			ExamSession: sess,
			Answers:     answerViews,
		})
	}
	return &StudentHistory{Student: *student, Sessions: sessionViews}, nil
}
