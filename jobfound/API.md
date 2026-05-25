# API 接口文档

## 一、通用说明

### 1.1 基础信息

| 项目 | 说明 |
|------|------|
| 网关地址 | `http://localhost:8080` |
| 请求格式 | JSON |
| 字符编码 | UTF-8 |
| 鉴权方式 | Bearer Token（JWT） |
| 统一响应格式 | `{ "code": int, "message": string, ... }` |

### 1.2 状态码约定

| code | 含义 |
|------|------|
| 200 | 操作成功 |
| 400 | 参数错误 / 业务校验不通过 |
| 401 | 未认证 / Token 无效或过期 |
| 403 | 权限不足（如非 HR 操作岗位、操作他人资源） |
| 404 | 资源不存在 |
| 500 | 服务端错误 |

### 1.3 鉴权机制

- 登录成功后返回 `token`，前端存入 `localStorage`
- 后续请求在 Header 中携带：`Authorization: Bearer <token>`
- Token 有效期：24 小时
- Token 中携带 `user_id` 和 `role`，后端中间件解析后注入请求上下文

### 1.4 接口分类

| 类型 | 说明 | 标记 |
|------|------|------|
| 公开接口 | 无需登录即可访问 | 🔓 |
| 鉴权接口 | 需要携带有效 JWT Token | 🔒 |

---

## 二、用户模块

### 2.1 用户注册 🔓

```
POST /api/register
```

**请求体**：
```json
{
  "username": "string （必填）",
  "password": "string （必填）",
  "role": "int （必填，1=HR, 2=候选人）",
  "phone": "string （可选）",
  "email": "string （可选）"
}
```

**请求示例**：
```json
{
  "username": "hr_zhang",
  "password": "123456",
  "role": 1,
  "phone": "13900001111",
  "email": "hr@example.com"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "注册成功",
  "user_id": 1
}
```

**错误示例**：
```json
{
  "code": 400,
  "message": "用户名已存在"
}
```

---

### 2.2 用户登录 🔓

```
POST /api/login
```

**请求体**：
```json
{
  "username": "string （必填）",
  "password": "string （必填）"
}
```

**请求示例**：
```json
{
  "username": "hr_zhang",
  "password": "123456"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "登录成功",
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user_id": 1,
  "role": 1
}
```

**错误示例**：
```json
{
  "code": 401,
  "message": "用户名或密码错误"
}
```

---

### 2.3 获取用户信息 🔒

```
GET /api/user/info
```

**请求头**：`Authorization: Bearer <token>`

> 用户ID从JWT中自动解析，无需传参。

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "user": {
    "id": 1,
    "username": "hr_zhang",
    "role": 1,
    "email": "hr@example.com",
    "phone": "13900001111",
    "real_name": "张三",
    "education": "",
    "school": "",
    "experience": "",
    "skills": "",
    "created_at": "2026-05-22 20:00:00"
  }
}
```

---

### 2.4 更新用户信息 🔒

```
PUT /api/user/info
```

**请求体**（所有字段可选，传入才更新）：
```json
{
  "real_name": "string （姓名）",
  "phone": "string （联系电话）",
  "education": "string （学历：大专/本科/硕士/博士/高中）",
  "school": "string （毕业院校）",
  "experience": "string （工作/项目经历）",
  "skills": "string （技能标签，逗号分隔）"
}
```

**请求示例**：
```json
{
  "real_name": "张三",
  "phone": "13900001111",
  "education": "本科",
  "school": "北京大学",
  "experience": "3年前端开发经验，参与过多个大型项目",
  "skills": "Java,Spring,MySQL,Redis"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "更新成功"
}
```

---

## 三、岗位模块

### 3.1 岗位列表 🔓

```
GET /api/jobs
```

**查询参数**：

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `page` | int | 否 | 1 | 页码 |
| `page_size` | int | 否 | 10 | 每页条数 |
| `keyword` | string | 否 | - | 岗位名称关键词搜索 |

**请求示例**：
```
GET /api/jobs?page=1&page_size=10&keyword=Java
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "jobs": [
    {
      "id": 1,
      "hr_id": 1,
      "hr_name": "张HR",
      "title": "Java高级开发",
      "description": "负责后端服务开发...",
      "requirements": "3年以上Java经验...",
      "location": "北京",
      "salary_min": 15,
      "salary_max": 25,
      "status": 1,
      "created_at": "2026-05-22 20:00:00",
      "updated_at": "2026-05-22 20:00:00"
    }
  ],
  "total": 100
}
```

> **注意**：公开接口仅返回 `status=1`（在招）的岗位。

---

### 3.2 岗位详情 🔓

```
GET /api/jobs/:id
```

**路径参数**：`id` - 岗位ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "job": {
    "id": 1,
    "hr_id": 1,
    "hr_name": "张HR",
    "title": "Java高级开发",
    "description": "负责后端服务开发...",
    "requirements": "3年以上Java经验...",
    "location": "北京",
    "salary_min": 15,
    "salary_max": 25,
    "status": 1,
    "created_at": "2026-05-22 20:00:00",
    "updated_at": "2026-05-22 20:00:00"
  }
}
```

**错误示例**：
```json
{
  "code": 404,
  "message": "岗位不存在"
}
```

---

### 3.3 发布岗位 🔒（HR）

```
POST /api/jobs
```

**请求体**：
```json
{
  "title": "string （必填，岗位名称）",
  "description": "string （岗位描述）",
  "requirements": "string （岗位要求）",
  "location": "string （工作地点）",
  "salary_min": "int （最低薪资，单位k）",
  "salary_max": "int （最高薪资，单位k）"
}
```

**请求示例**：
```json
{
  "title": "高级前端工程师",
  "description": "负责Web前端架构设计与开发",
  "requirements": "5年以上前端经验，精通React/Vue",
  "location": "杭州",
  "salary_min": 20,
  "salary_max": 35
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "创建成功",
  "job_id": 5
}
```

---

### 3.4 编辑岗位 🔒（HR）

```
PUT /api/jobs/:id
```

**路径参数**：`id` - 岗位ID

**请求体**（字段可选，传入才更新）：
```json
{
  "title": "string",
  "description": "string",
  "requirements": "string",
  "location": "string",
  "salary_min": "int",
  "salary_max": "int",
  "status": "int （1=在招, 2=下架）"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "更新成功"
}
```

**错误示例**：
```json
{
  "code": 403,
  "message": "无权修改此岗位"
}
```

> **权限**：仅能编辑本人发布的岗位。

---

### 3.5 下架岗位 🔒（HR）

```
DELETE /api/jobs/:id
```

**路径参数**：`id` - 岗位ID

**响应示例**：
```json
{
  "code": 200,
  "message": "下架成功"
}
```

> **说明**：下架为软操作，将岗位 `status` 置为 2，不物理删除数据。

---

## 四、投递模块

### 4.1 投递简历 🔒（候选人）

```
POST /api/deliver
```

**请求体**：
```json
{
  "job_id": "int （必填，岗位ID）",
  "resume_id": "int （必填，使用的简历ID）"
}
```

**请求示例**：
```json
{
  "job_id": 1,
  "resume_id": 3
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "投递成功",
  "delivery_id": 10
}
```

**投递拦截规则**：

| 条件 | 错误码 | 说明 |
|------|--------|------|
| 用户不存在 | 404 | |
| 非候选人角色 | 403 | 只有候选人可以投递 |
| 岗位不存在 | 404 | |
| 岗位已下架 | 400 | status != 1 |
| 简历不存在 | 404 | |
| 简历不属于当前用户 | 403 | 无权使用此简历 |
| 重复投递 | 400 | 同一岗位只能投递一次 |

---

### 4.2 投递列表 🔒

```
GET /api/deliveries
```

**查询参数**：

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `page` | int | 否 | 1 | 页码 |
| `page_size` | int | 否 | 10 | 每页条数 |

> **自动区分**：后端根据 JWT 中的 `role` 自动判断查询逻辑：
> - HR（role=1）→ 查看自己岗位收到的所有投递
> - 候选人（role=2）→ 查看自己发出的所有投递

**响应示例（HR视角）**：
```json
{
  "code": 200,
  "message": "success",
  "deliveries": [
    {
      "id": 10,
      "job_id": 1,
      "job_title": "Java高级开发",
      "candidate_id": 5,
      "candidate_name": "李四",
      "candidate_phone": "13800138000",
      "resume_url": "简历文件名.pdf",
      "status": 1,
      "created_at": "2026-05-22 21:00:00"
    }
  ],
  "total": 25
}
```

**投递状态说明**：

| status | 含义 |
|--------|------|
| 1 | 已投递 |
| 2 | 已查看 |
| 3 | 已邀请 |
| 4 | 已拒绝 |

---

## 五、简历模块

### 5.1 获取OSS上传签名 🔒（候选人）

```
POST /api/resume/upload-sign
```

**请求体**：
```json
{
  "filename": "string （必填，原始文件名，如 resume.pdf）"
}
```

**请求示例**：
```json
{
  "filename": "resume.pdf"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "upload_url": "https://bucket.oss-cn-hangzhou.aliyuncs.com/resumes/5/5_1716384000.pdf?Expires=...&Signature=...",
  "object_key": "resumes/5/5_1716384000.pdf"
}
```

> **upload_url** 有效期 5 分钟，前端获取后直接 PUT 文件到 OSS。

**文件格式校验**：
- 仅允许 `.pdf`、`.doc`、`.docx` 三种后缀
- 非法格式返回 `400: "不支持的文件类型，请上传 PDF、DOC 或 DOCX 格式"`

**前端完整上传流程**：
```
1. POST /api/resume/upload-sign  { filename: "resume.pdf" }
   → 获取 upload_url、object_key

2. PUT {upload_url}  (body: 文件二进制, Content-Type: 文件MIME类型)
   → 文件直传 OSS

3. POST /api/resume/save  { file_name, object_key, file_size, file_type }
   → 保存元信息到 MySQL
```

---

### 5.2 保存简历记录 🔒（候选人）

```
POST /api/resume/save
```

**请求体**：
```json
{
  "file_name": "string （必填，原始文件名）",
  "object_key": "string （必填，OSS存储路径）",
  "file_size": "int （必填，文件字节数）",
  "file_type": "string （必填，MIME类型）"
}
```

**请求示例**：
```json
{
  "file_name": "resume.pdf",
  "object_key": "resumes/5/5_1716384000.pdf",
  "file_size": 102400,
  "file_type": "application/pdf"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "上传成功",
  "resume_id": 3,
  "file_path": "resumes/5/5_1716384000.pdf"
}
```

> **注意**：此接口仅保存元信息到 MySQL，文件已由前端直传 OSS。

---

### 5.3 简历列表 🔒（候选人）

```
GET /api/resumes
```

**查询参数**：

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `page` | int | 否 | 1 | 页码 |
| `page_size` | int | 否 | 10 | 每页条数 |

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "resumes": [
    {
      "id": 3,
      "file_name": "resume.pdf",
      "file_path": "resumes/5/5_1716384000.pdf",
      "file_size": 102400,
      "file_type": "application/pdf",
      "uploaded_at": "2026-05-22 21:00:00",
      "download_url": "https://bucket.oss-cn-hangzhou.aliyuncs.com/resumes/5/5_1716384000.pdf?Expires=...&Signature=..."
    }
  ],
  "total": 2
}
```

> **download_url**：每次请求重新生成签名，有效期为 30 分钟。

---

### 5.4 删除简历 🔒（候选人）

```
DELETE /api/resumes/:id
```

**路径参数**：`id` - 简历ID

**响应示例**：
```json
{
  "code": 200,
  "message": "删除成功"
}
```

**错误示例**：
```json
{
  "code": 403,
  "message": "无权删除此简历"
}
```

> **说明**：仅删除 MySQL 元数据记录，OSS 文件保留。仅简历所有者可删除。

---

## 六、AI 对话模块

### 6.1 AI 对话 🔒（HR）

```
POST /api/ai/chat
```

**请求体**：
```json
{
  "question": "string （必填，自然语言问题）"
}
```

**请求示例**：
```json
{
  "question": "当前投递总人数是多少？"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "answer": "您发布的5个岗位共收到 42 份投递。各岗位详情：\n- [在招] Java高级开发: 15 人投递\n- [在招] 前端工程师: 10 人投递\n..."
}
```

**支持的提问类型**：

| 类型 | 示例问题 | 查询逻辑 |
|------|----------|----------|
| 投递总数 | "投递总人数是多少？" | COUNT deliveries WHERE job IN (hr's jobs) |
| 岗位热度 | "岗位热度排名" / "哪些岗位投递最多？" | 按岗位分组 COUNT 排序 |
| 单岗位统计 | "Java开发岗多少人投递？" | COUNT deliveries WHERE job = specific |
| 候选人筛选 | "本科学历的候选人有哪些？" | 查询 deliveries → candidates，列出学历 |

**AI 对话流程图**：
```
用户问题
    │
    ▼
意图解析（关键词匹配）
    │
    ▼
查询 MySQL 业务数据（users/jobs/deliveries）
    │
    ▼
拼接上下文：历史对话 + 业务数据 + 用户问题
    │
    ▼
调用 Eino ChatModel → DeepSeek / OpenAI 兼容 API
    │
    ▼
返回自然语言回答
    │
    ▼
用户问题 + AI回答 → 成对存入 ai_conversations 表
```

> **无 LLM 时**：若未配置 `LLM_API_KEY`，AI 自动降级为规则引擎，直接基于 MySQL 数据生成结构化回复。

---

### 6.2 对话历史 🔒（HR）

```
GET /api/ai/history
```

**查询参数**：

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `limit` | int | 否 | 50 | 返回最近多少条消息 |

**请求示例**：
```
GET /api/ai/history?limit=20
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "messages": [
    {
      "role": "user",
      "content": "总投递人数？",
      "created_at": "2026-05-22 20:00:00"
    },
    {
      "role": "assistant",
      "content": "您发布的5个岗位共收到 42 份投递。",
      "created_at": "2026-05-22 20:00:01"
    },
    {
      "role": "user",
      "content": "哪些岗位最热门？",
      "created_at": "2026-05-22 20:01:00"
    },
    {
      "role": "assistant",
      "content": "岗位热度排名如下：\n- Java高级开发: 15人\n- 前端工程师: 10人\n...",
      "created_at": "2026-05-22 20:01:02"
    }
  ]
}
```

> **前端使用**：HR 进入 AI 对话页面时，调用此接口加载历史上下文，实现页面刷新后对话不丢失。

---

## 七、接口汇总表

| 序号 | 方法 | 路径 | 鉴权 | 适用角色 | 说明 |
|------|------|------|------|----------|------|
| 1 | POST | `/api/register` | 🔓 | 全部 | 用户注册 |
| 2 | POST | `/api/login` | 🔓 | 全部 | 用户登录 |
| 3 | GET | `/api/jobs` | 🔓 | 全部 | 岗位列表（仅在招） |
| 4 | GET | `/api/jobs/:id` | 🔓 | 全部 | 岗位详情 |
| 5 | GET | `/api/user/info` | 🔒 | 全部 | 获取用户信息 |
| 6 | PUT | `/api/user/info` | 🔒 | 全部 | 更新用户信息 |
| 7 | POST | `/api/jobs` | 🔒 | HR | 发布岗位 |
| 8 | PUT | `/api/jobs/:id` | 🔒 | HR | 编辑岗位 |
| 9 | DELETE | `/api/jobs/:id` | 🔒 | HR | 下架岗位 |
| 10 | POST | `/api/deliver` | 🔒 | 候选人 | 投递简历 |
| 11 | GET | `/api/deliveries` | 🔒 | 全部 | 投递列表 |
| 12 | POST | `/api/resume/upload-sign` | 🔒 | 候选人 | 获取OSS上传签名 |
| 13 | POST | `/api/resume/save` | 🔒 | 候选人 | 保存简历记录 |
| 14 | GET | `/api/resumes` | 🔒 | 候选人 | 简历列表 |
| 15 | DELETE | `/api/resumes/:id` | 🔒 | 候选人 | 删除简历 |
| 16 | POST | `/api/ai/chat` | 🔒 | HR | AI对话 |
| 17 | GET | `/api/ai/history` | 🔒 | HR | 对话历史 |

---

## 八、gRPC 内部接口（Web ↔ Logic）

Web 服务与 Logic 服务之间通过 gRPC 通信，proto 定义文件：
`logic-grpc-service/proto/recruitment.proto`

| RPC 方法 | 对应的 HTTP 接口 |
|----------|-----------------|
| `Register` | POST /api/register |
| `Login` | POST /api/login |
| `GetUserInfo` | GET /api/user/info |
| `UpdateUserInfo` | PUT /api/user/info |
| `CreateJob` | POST /api/jobs |
| `UpdateJob` | PUT /api/jobs/:id |
| `DeleteJob` | DELETE /api/jobs/:id |
| `GetJobList` | GET /api/jobs |
| `GetJobDetail` | GET /api/jobs/:id |
| `DeliverResume` | POST /api/deliver |
| `GetDeliveryList` | GET /api/deliveries |
| `GetUploadSign` | POST /api/resume/upload-sign |
| `UploadResume` | POST /api/resume/save |
| `GetResumeList` | GET /api/resumes |
| `DeleteResume` | DELETE /api/resumes/:id |
| `ChatAI` | POST /api/ai/chat |
| `GetConversationHistory` | GET /api/ai/history |
