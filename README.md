# Gin Template

一个生产就绪的 Go + Gin Web 应用模板，帮助你快速启动新项目。

## 特性

- 规范的 Go 项目结构 (遵循 [golang-standards/project-layout](https://github.com/golang-standards/project-layout))
- Gin Web 框架集成
- 环境变量配置管理
- 内置中间件 (Logger, Recovery, CORS)
- 完整的单元测试示例
- Docker 多阶段构建
- Air 热重载开发
- GitHub Actions CI/CD
- Makefile 任务管理

## 快速开始

### 环境要求

- Go 1.24+
- Docker (可选)
- [Air](https://github.com/air-verse/air) (可选，用于热重载开发)

### 使用模板

1. 点击 GitHub 上的 "Use this template" 按钮
2. 克隆你的新仓库
3. 修改 `go.mod` 中的模块名

```bash
# 克隆项目
git clone https://github.com/your-username/your-project.git
cd your-project

# 修改模块名
go mod edit -module your-module-name

# 全局替换 import 路径
find . -type f -name "*.go" -exec sed -i '' 's|gin-template|your-module-name|g' {} +
```

### 本地开发

```bash
# 下载依赖
go mod download

# 运行应用
go run ./cmd/server

# 或使用 Air 热重载
air

# 或使用 Make
make dev
```

### 访问 API

```bash
# 根路径
curl http://localhost:8080/

# Hello World
curl http://localhost:8080/hello

# 个性化问候
curl http://localhost:8080/hello/YourName

# 健康检查
curl http://localhost:8080/health

# 就绪检查
curl http://localhost:8080/ready

# API v1
curl http://localhost:8080/api/v1/hello
```

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go          # 应用入口
├── internal/
│   ├── config/
│   │   ├── config.go        # 配置管理
│   │   └── config_test.go
│   ├── handler/
│   │   ├── hello.go         # Hello 处理器
│   │   ├── hello_test.go
│   │   ├── health.go        # 健康检查处理器
│   │   └── health_test.go
│   ├── middleware/
│   │   ├── logger.go        # 日志中间件
│   │   ├── recovery.go      # 恢复中间件
│   │   └── cors.go          # CORS 中间件
│   └── router/
│       └── router.go        # 路由配置
├── pkg/                      # 可被外部引用的包
├── scripts/                  # 脚本文件
├── .air.toml                 # Air 热重载配置
├── .env.example              # 环境变量示例
├── docker-compose.yml        # Docker Compose 配置
├── Dockerfile                # 生产环境 Dockerfile
├── Dockerfile.dev            # 开发环境 Dockerfile
├── Makefile                  # Make 任务
├── go.mod
└── go.sum
```

## 配置

支持通过环境变量配置:

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 服务端口 |
| `GIN_MODE` | `debug` | Gin 模式 (debug/release/test) |
| `APP_NAME` | `gin-template` | 应用名称 |

## 命令

使用 Makefile 管理常用任务:

```bash
make help           # 显示帮助
make build          # 构建应用
make run            # 运行应用
make dev            # 热重载开发
make test           # 运行测试
make test-coverage  # 测试覆盖率
make lint           # 代码检查
make fmt            # 格式化代码
make clean          # 清理构建产物
make docker         # 构建 Docker 镜像
make docker-run     # 运行 Docker 容器
```

## Docker

### 构建镜像

```bash
docker build -t gin-template .
```

### 运行容器

```bash
docker run -p 8080:8080 gin-template
```

### Docker Compose

```bash
# 生产模式
docker-compose up

# 开发模式 (带热重载)
docker-compose --profile dev up
```

## 测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示详情
go test -v ./...

# 运行测试并生成覆盖率报告
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 运行单个测试
go test -v -run TestHelloHandler_Hello ./internal/handler/...
```

## API 文档

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/` | 欢迎信息 |
| GET | `/hello` | 返回 "hello world" |
| GET | `/hello/:name` | 返回 "hello {name}" |
| GET | `/health` | 健康检查 |
| GET | `/ready` | 就绪检查 |
| GET | `/api/v1/hello` | API v1 hello |
| GET | `/api/v1/hello/:name` | API v1 hello with name |

## CI/CD

项目包含 GitHub Actions 工作流:

- **Test**: 运行单元测试
- **Lint**: 代码质量检查 (golangci-lint)
- **Build**: 构建应用
- **Security**: 安全扫描 (gosec)
- **Docker**: 构建并推送 Docker 镜像

## 开发指南

### 添加新路由

1. 在 `internal/handler/` 创建新的 handler
2. 在 `internal/router/router.go` 注册路由
3. 添加相应的测试文件

### 添加中间件

1. 在 `internal/middleware/` 创建新的中间件
2. 在 `internal/router/router.go` 中使用 `r.Use()` 注册

### 配置管理

在 `internal/config/config.go` 中添加新的配置项，并在 `.env.example` 中记录。

## 许可证

MIT License
