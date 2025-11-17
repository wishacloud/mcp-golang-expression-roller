# MCP GoLang Service

一个简单的 Golang MCP 服务，提供两个主要工具：
- 数学表达式计算器（支持四则运算）
- 骰子滚动工具（生成 0-100 随机数）

## 功能特性

### 1. 计算器工具 (`/calculate`)
- 支持 `+`, `-`, `*`, `/` 四则运算
- 支持运算优先级
- 错误处理：除零、无效表达式返回 "NA"
- 请求格式：`POST /calculate` with JSON body `{"expression": "2+3*4"}`
- 响应格式：`{"result": 14}`

### 2. 骰子滚动工具 (`/roll`)
- 生成 0-100 范围的加密安全随机数
- 请求格式：`GET /roll`
- 响应格式：`{"result": 42}`

### 3. 健康检查 (`/health`)
- 检查服务状态
- 请求格式：`GET /health`
- 响应格式：`{"status": "ok", "service": "mcp-golang-service", "time": "..."}`

## API 端点

### 基础端点
- `POST /calculate` - 计算数学表达式
- `GET /roll` - 滚动骰子
- `GET /health` - 健康检查

### 版本化端点
- `POST /api/v1/calculate` - 计算数学表达式（v1）
- `GET /api/v1/roll` - 滚动骰子（v1）
- `GET /health` - 健康检查

## 环境变量

| 变量名 | 默认值 | 描述 |
|--------|--------|------|
| `PORT` | 8080 | 服务端口 |
| `GIN_MODE` | debug | Gin 运行模式 (debug/release) |
| `CORS_ORIGINS` | * | 允许的 CORS 源 |

## 本地开发

### 前置条件
- Go 1.21+
- Git

### 安装依赖
```bash
go mod tidy
```

### 运行服务
```bash
export PATH=~/go-install/go/bin:$PATH && export GOROOT=~/go-install/go
go run .
```

### 构建
```bash
export PATH=~/go-install/go/bin:$PATH && export GOROOT=~/go-install/go
go build .
```

### 运行测试
```bash
export PATH=~/go-install/go/bin:$PATH && export GOROOT=~/go-install/go
go test ./...
```

## Docker 部署

### 构建镜像
```bash
docker build -t mcp-golang-service .
```

### 运行容器
```bash
docker run -p 8080:8080 mcp-golang-service
```

### 使用 Docker Compose
```yaml
version: '3.8'
services:
  mcp-service:
    build: .
    ports:
      - "8080:8080"
    environment:
      - GIN_MODE=release
      - CORS_ORIGINS=http://localhost:3000
```

## API 使用示例

### 计算器示例
```bash
curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression": "2+3*4"}'
# 响应: {"result": 14}

curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression": "10/0"}'
# 响应: {"result": "NA"}
```

### 骰子滚动示例
```bash
curl http://localhost:8080/roll
# 响应: {"result": 42}
```

### 健康检查示例
```bash
curl http://localhost:8080/health
# 响应: {"status":"ok","service":"mcp-golang-service","time":"2024-01-01T12:00:00Z"}
```

## 项目结构

```
.
├── main.go                 # 主程序文件
├── go.mod                  # Go 模块定义
├── go.sum                  # 依赖校验文件
├── Dockerfile              # Docker 构建文件
├── README.md               # 项目文档
└── handlers/               # 处理器包
    ├── calculator.go       # 计算器处理器
    └── roller.go          # 骰子滚动处理器
```

## 技术栈

- **Web 框架**: Gin Web Framework
- **表达式计算**: govaluate
- **随机数生成**: crypto/rand
- **容器化**: Docker
- **构建工具**: Go Modules

## 安全特性

- 使用加密安全的随机数生成器
- 输入验证和错误处理
- 非特权用户运行 Docker 容器
- CORS 配置
- 表达式注入防护

## 许可证

MIT License