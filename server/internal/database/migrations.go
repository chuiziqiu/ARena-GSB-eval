package database

const migrateSQL = `
CREATE TABLE IF NOT EXISTS knowledge_points (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT    NOT NULL UNIQUE,
    description TEXT    DEFAULT '',
    created_at  TEXT    DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS questions (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    content         TEXT    NOT NULL,
    option_a        TEXT    NOT NULL,
    option_b        TEXT    NOT NULL,
    option_c        TEXT    NOT NULL,
    option_d        TEXT    NOT NULL,
    correct_answer  TEXT    NOT NULL CHECK(correct_answer IN ('A','B','C','D')),
    difficulty      REAL    NOT NULL DEFAULT 100.0,
    created_at      TEXT    DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS question_knowledge_points (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    question_id INTEGER NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    kp_id       INTEGER NOT NULL REFERENCES knowledge_points(id) ON DELETE CASCADE,
    UNIQUE(question_id, kp_id)
);
CREATE INDEX IF NOT EXISTS idx_qkp_question ON question_knowledge_points(question_id);
CREATE INDEX IF NOT EXISTS idx_qkp_kp ON question_knowledge_points(kp_id);

CREATE TABLE IF NOT EXISTS students (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    name            TEXT    NOT NULL,
    student_number  TEXT    NOT NULL UNIQUE,
    password_hash   TEXT    NOT NULL DEFAULT '',
    role            TEXT    NOT NULL DEFAULT 'student' CHECK(role IN ('student','teacher','admin')),
    created_at      TEXT    DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS student_kp_ratings (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id  INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    kp_id       INTEGER NOT NULL REFERENCES knowledge_points(id) ON DELETE CASCADE,
    mu          REAL    NOT NULL DEFAULT 100.0,
    sigma       REAL    NOT NULL DEFAULT 33.0,
    updated_at  TEXT    DEFAULT (datetime('now')),
    UNIQUE(student_id, kp_id)
);
CREATE INDEX IF NOT EXISTS idx_skr_student ON student_kp_ratings(student_id);
CREATE INDEX IF NOT EXISTS idx_skr_kp ON student_kp_ratings(kp_id);
CREATE INDEX IF NOT EXISTS idx_skr_mu ON student_kp_ratings(kp_id, mu);

CREATE TABLE IF NOT EXISTS exam_sessions (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id      INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    started_at      TEXT    DEFAULT (datetime('now')),
    ended_at        TEXT,
    total_questions  INTEGER DEFAULT 0,
    correct_count   INTEGER DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_es_student ON exam_sessions(student_id);

CREATE TABLE IF NOT EXISTS answer_records (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id      INTEGER NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    student_id      INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    question_id     INTEGER NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    selected_answer TEXT    NOT NULL,
    is_correct      INTEGER NOT NULL,
    answered_at     TEXT    DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_ar_session ON answer_records(session_id);
CREATE INDEX IF NOT EXISTS idx_ar_student_q ON answer_records(student_id, question_id);

CREATE TABLE IF NOT EXISTS answer_kp_changes (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    answer_record_id INTEGER NOT NULL REFERENCES answer_records(id) ON DELETE CASCADE,
    kp_id            INTEGER NOT NULL REFERENCES knowledge_points(id) ON DELETE CASCADE,
    mu_before        REAL    NOT NULL,
    sigma_before     REAL    NOT NULL,
    mu_after         REAL    NOT NULL,
    sigma_after      REAL    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_akc_answer ON answer_kp_changes(answer_record_id);
`

// Seed data for initial setup
const seedSQL = `
INSERT OR IGNORE INTO students (name, student_number, password_hash, role) VALUES
('管理员', 'admin', 'admin123', 'admin'),
('张老师', 'teacher1', 'admin123', 'teacher'),
('李明', 'student1', 'admin123', 'student'),
('王小红', 'student2', 'admin123', 'student'),
('赵刚', 'student3', 'admin123', 'student');

INSERT OR IGNORE INTO knowledge_points (id, name, description) VALUES
(1, '整数加法', '两位及三位数的加法运算'),
(2, '整数减法', '两位及三位数的减法运算'),
(3, '乘法口诀', '1-9的乘法口诀'),
(4, '整数除法', '表内除法与有余数除法'),
(5, '分数概念', '分数的基本概念与表示'),
(6, '小数运算', '小数的加减法'),
(7, '几何图形', '平面图形的识别与性质'),
(8, '单位换算', '长度、质量、时间单位换算');

INSERT OR IGNORE INTO questions (id, content, option_a, option_b, option_c, option_d, correct_answer, difficulty) VALUES
(1, '计算：15 + 27 = ?', '32', '42', '52', '41', 'B', 100.0),
(2, '计算：138 + 256 = ?', '384', '394', '404', '374', 'B', 100.0),
(3, '计算：56 + 99 = ?', '145', '155', '165', '154', 'B', 100.0),
(4, '计算：345 + 678 = ?', '1013', '1023', '1033', '1024', 'B', 100.0),
(5, '小明有23颗糖，小红给了他18颗，小明现在有多少颗？', '31', '38', '41', '51', 'C', 100.0),
(6, '计算：73 - 28 = ?', '45', '55', '44', '35', 'A', 100.0),
(7, '计算：500 - 267 = ?', '243', '233', '223', '333', 'B', 100.0),
(8, '计算：91 - 56 = ?', '45', '34', '35', '25', 'C', 100.0),
(9, '图书馆有书356本，借出189本，还剩多少本？', '177', '167', '187', '157', 'B', 100.0),
(10, '计算：800 - 234 = ?', '576', '566', '556', '586', 'B', 100.0),
(11, '7 × 8 = ?', '54', '56', '58', '64', 'B', 100.0),
(12, '6 × 9 = ?', '52', '56', '54', '63', 'C', 100.0),
(13, '3 × 7 = ?', '21', '24', '18', '28', 'A', 100.0),
(14, '9 × 8 = ?', '68', '72', '64', '70', 'B', 100.0),
(15, '5 × 6 = ?', '28', '32', '30', '35', 'C', 100.0),
(16, '48 ÷ 6 = ?', '6', '7', '8', '9', 'C', 100.0),
(17, '63 ÷ 9 = ?', '6', '7', '8', '9', 'B', 100.0),
(18, '56 ÷ 7 = ?', '7', '6', '8', '9', 'C', 100.0),
(19, '有42个苹果，平均分给6个小朋友，每人分几个？', '6', '7', '8', '5', 'B', 100.0),
(20, '29 ÷ 4 = ?', '6余1', '7余1', '8余1', '7', 'B', 100.0),
(21, '1/2 + 1/2 = ?', '1/2', '1/4', '1', '2/2', 'C', 100.0),
(22, '把一个蛋糕平均分成4份，其中的1份用分数表示是多少？', '1/2', '1/3', '1/4', '2/4', 'C', 100.0),
(23, '3/4 和 1/4 哪个更大？', '1/4', '3/4', '一样大', '无法比较', 'B', 100.0),
(24, '1/3 + 2/3 = ?', '2/3', '1', '3/3', '1/3', 'B', 100.0),
(25, '下列哪个分数等于 1？', '1/2', '2/3', '4/4', '3/5', 'C', 100.0),
(26, '3.2 + 1.5 = ?', '4.5', '4.7', '5.7', '3.7', 'B', 100.0),
(27, '5.8 - 2.3 = ?', '2.5', '3.5', '3.0', '2.3', 'B', 100.0),
(28, '一瓶水2.5元，买3瓶需要多少钱？', '6.5元', '7.5元', '7.0元', '8.0元', 'B', 100.0),
(29, '10 - 3.7 = ?', '7.3', '6.3', '7.7', '6.7', 'B', 100.0),
(30, '4.6 + 2.8 = ?', '7.2', '6.4', '7.4', '6.8', 'C', 100.0),
(31, '下列哪个图形有4条边且4个角都是直角？', '平行四边形', '梯形', '正方形', '菱形', 'C', 100.0),
(32, '一个三角形的三个内角之和是多少度？', '90°', '180°', '270°', '360°', 'B', 100.0),
(33, '圆的周长与直径的比值是一个固定的数，叫做什么？', '半径', '直径', '圆周率', '面积', 'C', 100.0),
(34, '一个长方形长8厘米，宽5厘米，它的周长是多少？', '13厘米', '26厘米', '40厘米', '20厘米', 'B', 100.0),
(35, '下列图形中，哪个是轴对称图形？', '平行四边形', '等腰三角形', '梯形', '不规则四边形', 'B', 100.0),
(36, '1千米等于多少米？', '10米', '100米', '1000米', '10000米', 'C', 100.0),
(37, '1小时等于多少分钟？', '30分钟', '60分钟', '100分钟', '3600分钟', 'B', 100.0),
(38, '3千克等于多少克？', '30克', '300克', '3000克', '30000克', 'C', 100.0),
(39, '2米等于多少厘米？', '20厘米', '200厘米', '2000厘米', '100厘米', 'B', 100.0),
(40, '1吨等于多少千克？', '10千克', '100千克', '500千克', '1000千克', 'D', 100.0);

INSERT OR IGNORE INTO question_knowledge_points (question_id, kp_id) VALUES
-- Q1-5 加法为主 (3-4 KPs each)
(1,1),(1,2),(1,3),(1,7),
(2,1),(2,2),(2,3),(2,8),
(3,1),(3,2),(3,3),(3,6),
(4,1),(4,2),(4,3),(4,8),
(5,1),(5,2),(5,4),(5,8),
-- Q6-10 减法为主 (3-4 KPs each)
(6,2),(6,1),(6,3),(6,6),
(7,2),(7,1),(7,3),(7,8),
(8,2),(8,1),(8,3),(8,7),
(9,2),(9,1),(9,4),(9,8),
(10,2),(10,1),(10,3),(10,8),
-- Q11-15 乘法为主 (3-4 KPs each)
(11,3),(11,1),(11,4),(11,7),
(12,3),(12,1),(12,4),(12,6),
(13,3),(13,1),(13,2),(13,4),
(14,3),(14,1),(14,4),(14,6),
(15,3),(15,1),(15,4),(15,8),
-- Q16-20 除法为主 (3-4 KPs each)
(16,4),(16,3),(16,1),(16,5),
(17,4),(17,3),(17,2),(17,6),
(18,4),(18,3),(18,1),(18,8),
(19,4),(19,3),(19,2),(19,5),
(20,4),(20,3),(20,1),(20,5),
-- Q21-25 分数为主 (3-4 KPs each)
(21,5),(21,1),(21,4),(21,6),
(22,5),(22,4),(22,3),(22,7),
(23,5),(23,2),(23,4),(23,6),
(24,5),(24,1),(24,4),(24,6),
(25,5),(25,4),(25,3),(25,1),
-- Q26-30 小数为主 (3-4 KPs each)
(26,6),(26,1),(26,2),(26,5),
(27,6),(27,2),(27,1),(27,5),
(28,6),(28,3),(28,1),(28,8),
(29,6),(29,2),(29,1),(29,5),
(30,6),(30,1),(30,2),(30,5),
-- Q31-35 几何为主 (3-4 KPs each)
(31,7),(31,3),(31,1),(31,4),
(32,7),(32,1),(32,3),(32,5),
(33,7),(33,4),(33,3),(33,6),
(34,7),(34,3),(34,1),(34,4),
(35,7),(35,3),(35,5),(35,4),
-- Q36-40 单位换算为主 (3-4 KPs each)
(36,8),(36,3),(36,1),(36,6),
(37,8),(37,3),(37,4),(37,1),
(38,8),(38,3),(38,1),(38,6),
(39,8),(39,3),(39,4),(39,1),
(40,8),(40,3),(40,1),(40,6);
`
