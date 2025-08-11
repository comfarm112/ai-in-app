# AI in App - DeepSeek集成项目

这是一个使用Hertz框架集成DeepSeek AI的Go项目，提供了聊天API和Web界面。

## 项目结构

```
ai-in-app/
├── cmd/                    # 主程序入口
│   └── server/
├── internal/              # 内部包
│   ├── handler/           # HTTP处理器
│   ├── service/           # 业务逻辑
│   ├── model/             # 数据模型
│   └── config/            # 配置管理
├── api/                   # API定义
│   └── proto/             # Protocol Buffers定义
├── pkg/                   # 公共包
│   └── deepseek/          # DeepSeek客户端
├── biz/                   # 业务逻辑
│   └── handler/           # HTTP处理器
├── static/                # 静态文件
│   └── index.html         # Web界面
├── configs/               # 配置文件
├── scripts/               # 脚本文件
└── docs/                  # 文档
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 安装Hertz工具

```bash
go install github.com/cloudwego/hertz/cmd/hz@latest
```

### 3. 安装protoc

在Windows上安装protoc：
1. 下载：https://github.com/protocolbuffers/protobuf/releases
2. 解压到 `C:\protoc`
3. 将 `C:\protoc\bin` 添加到系统PATH

### 4. 配置环境变量

项目已包含 `.env` 文件模板。请按照以下步骤配置：

1. **复制环境变量文件**：
```bash
# 如果 .env 文件不存在，请创建并添加以下内容
```

2. **编辑 `.env` 文件**，设置以下变量：
```env
# DeepSeek API 配置
DEEPSEEK_API_KEY=your_actual_api_key_here
DEEPSEEK_BASE_URL=https://api.deepseek.com

# 服务器配置
SERVER_PORT=8888
SERVER_HOST=0.0.0.0
```

3. **重要**：请将 `your_actual_api_key_here` 替换为您的真实 DeepSeek API 密钥

### 5. 生成代码

```bash
hz update --idl api/proto/chat.proto
```

### 6. 运行服务

```bash
go run main.go
```

或者编译后运行：
```bash
go build -o ai-app.exe .
./ai-app.exe
```

## API接口

### 普通聊天
- **POST** `/api/v1/chat`
- **请求体**：
```json
{
  "message": "你好",
  "model": "deepseek-chat",
  "temperature": 0.7,
  "max_tokens": 1000,
  "history": []
}
```

### 流式聊天
- **POST** `/api/v1/chat/stream`
- **请求体**：同上
- **响应**：Server-Sent Events (SSE) 格式

## Web界面

启动服务后访问：http://localhost:8888

Web界面提供：
- 普通聊天功能
- 流式聊天功能
- 实时消息显示

## 在GoLand中使用

### 1. 打开项目
在GoLand中打开项目目录

### 2. 配置运行
- 右键 `main.go`
- 选择 "Run 'go build main.go'"
- 或者配置运行配置

### 3. 调试
- 设置断点在处理器函数中
- 使用GoLand的调试功能

### 4. 热重载
可以使用 `air` 工具实现热重载：
```bash
go install github.com/cosmtrek/air@latest
air
```

## 开发说明

### 使用Hertz工具生成代码

1. **修改proto文件**：
```bash
# 编辑 api/proto/chat.proto
```

2. **重新生成代码**：
```bash
hz update --idl api/proto/chat.proto
```

3. **查看生成的文件**：
- `router_gen.go` - 自动生成的路由
- `biz/handler/` - 处理器模板

### 添加新的API接口

1. 在 `api/proto/chat.proto` 中添加新的服务方法
2. 运行 `hz update` 生成代码
3. 在 `biz/handler/` 中实现处理器逻辑
4. 在 `router.go` 中添加路由

## 故障排除

### protoc未安装
错误：`build plugin command failed: protoc is not installed`
解决：按照上述步骤安装protoc

### API密钥错误
错误：`DEEPSEEK_API_KEY not configured`
解决：设置正确的环境变量

### 端口被占用
错误：`address already in use`
解决：修改端口或关闭占用端口的程序

## 许可证

MIT License
