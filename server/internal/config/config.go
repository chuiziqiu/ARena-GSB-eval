package config

// Server
const (
	Host = "0.0.0.0"
	Port = 8080
)

// Database
const (
	DBPath = "./data/arena.db"
)

// TrueSkill parameters
const (
	InitialMu       = 100.0
	InitialSigma    = 33.0
	Beta            = 16.5 // sigma_0 / 2
	Tau             = 0.33 // sigma_0 / 100
	QuestionMu      = 100.0 // fixed question difficulty
	QuestionSigma   = 0.0
	QuestionsPerExam = 10   // number of questions per exam session
	MinKPsPerQuestion = 1
	MaxKPsPerQuestion = 4
)

// Default admin account (created on first run)
const (
	DefaultAdminNumber = "admin"
	DefaultAdminPassword = "admin123"
)
