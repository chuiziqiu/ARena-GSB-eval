# ARena-GSB-eval

基于 **TrueSkill 贝叶斯评分算法**的局域网智能出题考试系统。

## 技术栈

- **后端**: Go 1.22+，SQLite（modernc.org/sqlite，纯Go无CGo）
- **前端**: 原生 HTML/CSS/JS，编译进单一二进制
- **算法**: TrueSkill 逐知识点独立评分，弱项优先出题

## 快速开始

### 前置条件
- Go 1.22 或更高版本

### 编译运行
```bash
cd server
go mod tidy
go build -o arena-server.exe .
./arena-server.exe
```

### 访问
- 学生端: `http://localhost:8080/student`
- 教师端: `http://localhost:8080/teacher`
- 管理端: `http://localhost:8080/admin`

局域网内其他设备通过服务器IP访问，如 `http://192.168.1.100:8080/student`

### 演示账号
| 角色 | 账号 | 密码 |
|------|------|------|
| 管理员 | admin | admin123 |
| 教师 | teacher1 | admin123 |
| 学生 | student1 | admin123 |

## 功能

### 学生端
- 查看各知识点 TrueSkill 评分（μ 值）
- 智能出题：优先推送薄弱知识点题目
- 答题后实时显示评分变化
- 历史考试记录

### 教师端
- 按学生查看：每个学生所有知识点评分
- 按知识点查看：每个知识点所有学生评分排序
- 查看学生详细答题历史

### 管理端
- 知识点 CRUD
- 题目 CRUD（支持 1-3 个知识点关联）
- 学生 CRUD
- 重置学生评分

## TrueSkill 参数
| 参数 | 值 | 含义 |
|------|-----|------|
| μ₀ | 100 | 初始评分 |
| σ₀ | 33 | 初始不确定性 |
| β | 16.5 | 表现方差 |
| τ | 0.33 | 动态因子 |

## 项目结构
```
server/
├── main.go
├── internal/
│   ├── config/        # 配置常量
│   ├── database/      # SQLite 连接与迁移
│   ├── models/        # 数据模型与CRUD
│   ├── trueskill/     # TrueSkill 算法实现
│   ├── service/       # 业务逻辑
│   ├── handler/       # HTTP 处理器
│   └── router/        # 路由注册
├── web/
│   ├── templates/     # HTML 模板
│   └── static/        # CSS + JS
└── data/              # SQLite 运行时数据
```
