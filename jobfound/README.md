# 招聘平台（jobfound）

基于 **Gin + gRPC + Eino AI** 两层微服务架构的全栈招聘平台，支持 HR 管理端与候选人用户端双端独立运行。

---

## 一、项目简介

本项目是一个完整的在线招聘系统，涵盖岗位发布、候选人投递、简历 OSS 云端管理、AI 智能问答等核心业务场景。

### 核心功能

| 模块 | HR 管理端 | 候选人用户端 |
|------|-----------|-------------|
| 账号 | 注册/登录（JWT） | 注册/登录（JWT） |
| 岗位 | 新增/编辑/下架（仅本人） | 游客浏览、搜索 |
| 投递 | 查看候选人台账 | 一键投递（需登录+完善资料+上传简历） |
| 简历 | 查看候选人简历 | OSS 签名直传/下载/删除 |
| AI | 自然语言问答（Eino） | - |

### 技术亮点

- **gRPC 两层架构**：Web 网关层（Gin）→ gRPC → Logic 业务层，严守微服务分层考点
- **JWT 统一鉴权**：无令牌禁止访问受保护接口
- **私有 OSS 全流程**：签名 URL 直传、签名下载，本地不缓存
- **Eino 框架 AI 对话**：自然语言查询 MySQL 真实业务数据，对话自动入库持久化
- **GORM 自动迁移**：启动即建表，无需手动执行 SQL

---

## 二、技术架构

```
┌──────────────────┐     ┌──────────────────┐
│   hr-frontend    │     │  user-frontend   │
│   React (HR端)   │     │  React (候选人端) │
│   Port :5173     │     │   Port :5174     │
└────────┬─────────┘     └────────┬─────────┘
         │  HTTP/REST             │  HTTP/REST
         └──────────┬─────────────┘
                    │
         ┌──────────▼──────────┐
         │   web-gin-service   │
         │   Gin HTTP 网关层    │
         │   Port :8080        │
         │   • JWT 鉴权        │
         │   • CORS 跨域       │
         │   • 参数校验         │
         └──────────┬──────────┘
                    │  gRPC (protobuf)
         ┌──────────▼──────────┐
         │ logic-grpc-service  │
         │  核心业务服务        │
         │  Port :50051        │
         │  • 用户/岗位/投递    │
         │  • OSS 签名调度      │
         │  • Eino AI 对话     │
         └──┬───────┬──────┬──┘
            │       │      │
    ┌───────▼──┐ ┌──▼──┐ ┌─▼──────┐
    │  MySQL   │ │ OSS │ │DeepSeek│
    │  数据库   │ │云存储│ │  LLM   │
    └──────────┘ └─────┘ └────────┘
```

**通信规范**：Web 服务 ↔ Logic 服务仅允许 gRPC 远程调用，禁止同工程本地函数直连。

---

## 三、项目目录结构

```
agentzhaopin/
├── go.work                          # Go Workspace（多模块管理）
├── README.md                        # 本文档
├── DATABASE.md                      # 数据库设计文档
├── API.md                           # HTTP API 接口文档
│
├── logic-grpc-service/              # Logic 核心业务服务（gRPC Server）
│   ├── main.go                      # 服务入口
│   ├── .env                         # 环境变量（密钥，不提交）
│   ├── go.mod / go.sum
│   ├── config/config.go             # 配置加载（DB/OSS/JWT/LLM）
│   ├── database/db.go               # MySQL 连接 + GORM 自动迁移
│   ├── model/model.go               # 数据模型（User/Job/Resume/Delivery/AIConversation）
│   ├── proto/
│   │   ├── recruitment.proto        # gRPC 服务与消息定义
│   │   ├── recruitment.pb.go        # protobuf 生成代码
│   │   └── recruitment_grpc.pb.go   # gRPC 生成代码
│   ├── service/
│   │   ├── recruitment.go           # 用户/岗位/投递/简历 业务逻辑
│   │   └── ai.go                    # Eino AI 对话 + 对话历史
│   └── utils/
│       ├── jwt.go                   # JWT 生成/解析
│       └── oss.go                   # OSS 签名URL（上传/下载）
│
├── web-gin-service/                 # Web 网关服务（Gin HTTP Server）
│   ├── main.go                      # 服务入口 + 路由注册
│   ├── go.mod / go.sum
│   ├── config/config.go             # 配置（gRPC地址/JWT密钥/端口）
│   ├── grpc_client/client.go        # gRPC 客户端连接管理
│   ├── middleware/
│   │   ├── cors.go                  # 全局跨域处理
│   │   └── jwt.go                   # JWT 鉴权中间件
│   ├── handler/
│   │   ├── user.go                  # 注册/登录/用户信息
│   │   ├── job.go                   # 岗位 CRUD + 列表/详情
│   │   ├── delivery.go              # 投递 + 投递列表
│   │   ├── resume.go                # OSS签名/简历保存/列表/删除
│   │   └── ai.go                    # AI对话 + 历史
│   └── proto/                       # 从 logic 服务复制的 proto 代码
│
├── hr-frontend/                     # HR 管理端前端（React + Vite）
│   ├── package.json
│   ├── vite.config.ts
│   └── src/
│       ├── App.tsx                   # 路由 + 登录保护
│       ├── api/index.ts              # Axios 封装 + 全部 API 调用
│       ├── components/Layout.tsx     # 侧边栏布局 + 退出登录
│       └── pages/
│           ├── Login.tsx             # HR 登录
│           ├── Register.tsx          # HR 注册
│           ├── JobManage.tsx         # 岗位管理（新增/编辑/下架）
│           ├── CandidateList.tsx     # 候选人台账
│           └── AIChat.tsx            # AI 智能对话窗口
│
└── user-frontend/                   # 候选人端前端（React + Vite）
    ├── package.json
    ├── vite.config.ts
    └── src/
        ├── App.tsx                   # 路由 + 登录保护
        ├── api/index.ts              # Axios 封装 + 全部 API 调用
        ├── components/Layout.tsx     # 顶部导航栏 + 登录状态
        └── pages/
            ├── JobList.tsx           # 岗位浏览（游客可访问）
            ├── JobDetail.tsx         # 岗位详情 + 投递
            ├── Login.tsx             # 候选人登录
            ├── Register.tsx          # 候选人注册
            ├── Profile.tsx           # 结构化个人资料编辑
            ├── MyResumes.tsx         # 简历管理（OSS上传/下载/删除）
            └── MyDeliveries.tsx      # 我的投递记录
```

---

## 四、环境配置

### 4.1 运行环境要求

| 组件 | 版本要求 |
|------|----------|
| Go | ≥ 1.26 |
| Node.js | ≥ 18 |
| MySQL | ≥ 8.0 |
| protoc | ≥ 3.x（仅生成 proto 时需要） |

### 4.2 环境变量配置

编辑 `logic-grpc-service/.env`：

```env
# MySQL 数据库
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=123456
DB_NAME=recruitment

# JWT 密钥
JWT_SECRET=your-secret-key

# gRPC 服务端口
GRPC_PORT=:50051

# 阿里云 OSS 配置
OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com
OSS_ACCESS_KEY=你的AccessKeyId
OSS_SECRET_KEY=你的AccessKeySecret
OSS_BUCKET=你的Bucket名称

# LLM 大模型配置（不配置则使用规则引擎回复）
LLM_API_KEY=你的API_Key
LLM_BASE_URL=https://api.deepseek.com
LLM_MODEL=deepseek-chat
```

> **安全提醒**：`.env` 文件含密钥，请勿提交到 Git 仓库。建议添加到 `.gitignore`。

### 4.3 web-gin-service 配置（环境变量）

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `SERVER_PORT` | `:8080` | HTTP 服务端口 |
| `GRPC_ADDR` | `localhost:50051` | Logic gRPC 地址 |
| `JWT_SECRET` | `your-secret-key` | JWT 签名密钥（需与 logic 服务一致） |

---

## 五、快速启动

### 5.1 启动 MySQL

确保 MySQL 服务已运行，创建数据库：

```sql
CREATE DATABASE IF NOT EXISTS recruitment
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;
```

### 5.2 启动 Logic 业务服务

```bash
cd logic-grpc-service

# 加载环境变量（Linux/Mac）
set -a && source .env && set +a

# Windows CMD
# 手动设置环境变量或使用IDE运行

go run main.go
# 输出: Database connected!
#       gRPC server running on :50051
```

### 5.3 启动 Web 网关服务

```bash
cd web-gin-service

# 设置环境变量（Windows CMD）
set SERVER_PORT=:8080
set GRPC_ADDR=localhost:50051
set JWT_SECRET=your-secret-key

go run main.go
# 输出: gRPC client connected to localhost:50051
#       Web-gin-service running on :8080
```

### 5.4 启动前端

```bash
# HR 管理端（端口 5173）
cd hr-frontend
npm install
npm run dev

# 候选人端（端口 5174）
cd user-frontend
npm install
npm run dev
```

### 5.5 访问

| 应用 | 地址 | 说明 |
|------|------|------|
| HR 管理端 | http://localhost:5173 | 需注册HR账号后登录 |
| 候选人端 | http://localhost:5174 | 游客可直接浏览岗位 |

---

## 六、Eino AI 对话

### 6.1 对话流程

```
HR 输入自然语言提问
      │
      ▼
后端解析意图 → 查询 MySQL 业务数据
      │
      ▼
拼接：历史上下文 + 业务数据 + 用户问题
      │
      ▼
调用 Eino ChatModel（DeepSeek / OpenAI 兼容）
      │
      ▼
返回自然语言统计回答
      │
      ▼
对话成对存入 ai_conversations 表
```

### 6.2 支持的问题示例

| 问题类型 | 示例 |
|----------|------|
| 投递总人数 | "当前总投递人数是多少？" |
| 单岗位统计 | "Java开发岗有多少人投递？" |
| 岗位热度 | "岗位热度排名" |
| 候选人筛选 | "筛选本科学历的候选人" |

### 6.3 不配置 LLM 时

未配置 `LLM_API_KEY` 时，系统自动降级为**规则引擎模式**，基于 MySQL 数据直接拼接回复内容。

---

## 七、安全与权限模型

```
游客（未登录）
  ├── 浏览岗位列表 ✓
  ├── 查看岗位详情 ✓
  ├── 注册账号 ✓
  └── 投递岗位 ✗

候选人（role=2，已登录）
  ├── 游客全部权限
  ├── 编辑个人资料 ✓
  ├── 上传/管理简历 ✓
  ├── 投递岗位 ✓（需资料完整 + 有简历）
  └── 查看投递记录 ✓

HR（role=1，已登录）
  ├── 管理本人岗位 ✓
  ├── 查看候选人台账 ✓
  ├── 使用 AI 对话 ✓
  └── 操作他人岗位 ✗
```

---

## 八、作业考核点对照

| 考核要求 | 实现方式 |
|----------|----------|
| gRPC 两层服务架构 | web-gin-service → gRPC → logic-grpc-service |
| Gin 开发 + JWT 登录 | Gin 路由 + JWT 中间件 + bcrypt 密码加密 |
| 私有 OSS 签名上传/下载 | 阿里云 OSS SDK SignURL（PUT 上传 + GET 下载） |
| Eino 框架 AI 对话 | Eino ChatModel + DeepSeek API |
| MySQL 业务数据查询 | GORM + 按意图查询 users/jobs/deliveries |
| 对话持久化 | ai_conversations 表自动存取 |
| 两套独立前端 | hr-frontend + user-frontend（React + Vite） |
| 简历格式强限制 | 后端校验文件后缀 + OSS 签名前拦截 |
