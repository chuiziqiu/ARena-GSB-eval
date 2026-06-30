package service

import (
	"errors"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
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
	Student models.Student         `json:"student"`
	Ratings []models.StudentRating `json:"ratings"`
}

// GetRatingsByStudent returns all students with their per-KP ratings.
func GetRatingsByStudent() ([]StudentRatingView, error) {
	students, err := models.GetAllStudents()
	if err != nil {
		return nil, err
	}

	var views []StudentRatingView
	for _, s := range students {
		ratings, err := models.GetStudentRatings(s.ID)
		if err != nil {
			return nil, err
		}
		views = append(views, StudentRatingView{
			Student: s,
			Ratings: ratings,
		})
	}
	return views, nil
}

type KPRatingView struct {
	KP       models.KnowledgePoint `json:"knowledge_point"`
	Students []KPStudentRating     `json:"students"`
}

type KPStudentRating struct {
	StudentID   int     `json:"student_id"`
	StudentName string `json:"student_name"`
	StudentNum  string `json:"student_number"`
	Mu          float64 `json:"mu"`
	Sigma       float64 `json:"sigma"`
}

// GetRatingsByKP returns all knowledge points with per-student ratings, sorted by mu desc.
func GetRatingsByKP() ([]KPRatingView, error) {
	kps, err := models.GetAllKnowledgePoints()
	if err != nil {
		return nil, err
	}

	var views []KPRatingView
	for _, kp := range kps {
		rows, err := database.DB.Query(`
			SELECT s.id, s.name, s.student_number,
				COALESCE(skr.mu, 100.0) as mu,
				COALESCE(skr.sigma, 33.0) as sigma
			FROM students s
			LEFT JOIN student_kp_ratings skr ON s.id = skr.student_id AND skr.kp_id = ?
			WHERE s.role = 'student'
			ORDER BY mu DESC
		`, kp.ID)
		if err != nil {
			return nil, err
		}

		var students []KPStudentRating
		for rows.Next() {
			var sr KPStudentRating
			if err := rows.Scan(&sr.StudentID, &sr.StudentName, &sr.StudentNum, &sr.Mu, &sr.Sigma); err != nil {
				rows.Close()
				return nil, err
			}
			students = append(students, sr)
		}
		rows.Close()

		views = append(views, KPRatingView{
			KP:       kp,
			Students: students,
		})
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
	QuestionContent string                  `json:"question_content"`
	SelectedAnswer  string                  `json:"selected_answer"`
	CorrectAnswer   string                  `json:"correct_answer"`
	IsCorrect       bool                    `json:"is_correct"`
	KPChanges       []models.AnswerKPChange `json:"kp_changes"`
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
			// Get question content for display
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
				KPChanges:       ar.KPChanges,
			})
		}

		sessionViews = append(sessionViews, SessionWithAnswers{
			ExamSession: sess,
			Answers:     answerViews,
		})
	}

	return &StudentHistory{
		Student:  *student,
		Sessions: sessionViews,
	}, nil
}
