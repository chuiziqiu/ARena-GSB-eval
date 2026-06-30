# ARena-GSB-eval

局域网考试教育系统。

## 技术栈

- **后端**: Go 1.22+，SQLite（modernc.org/sqlite，纯Go无CGo）
- **前端**: 原生 HTML/CSS/JS，编译进单一二进制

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
- 随机出题考试（每场10题）
- 答题后立即显示对错
- 历史考试记录

### 教师端
- 按学生/知识点查看学生列表
- 查看学生详细答题历史

### 管理端
- 知识点 CRUD
- 题目 CRUD（支持 3-4 个知识点关联）
- 学生 CRUD

## 项目结构
```
server/
├── main.go
├── internal/
│   ├── config/        # 配置常量
│   ├── database/      # SQLite 连接与迁移
│   ├── models/        # 数据模型与CRUD
│   ├── service/       # 业务逻辑
│   ├── handler/       # HTTP 处理器
│   └── router/        # 路由注册
├── web/
│   ├── templates/     # HTML 模板
│   └── static/        # CSS + JS
└── data/              # SQLite 运行时数据
```
