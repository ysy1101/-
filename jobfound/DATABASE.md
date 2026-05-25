# 数据库设计文档

## 一、概览

- **数据库**：MySQL 8.0
- **字符集**：utf8mb4 / utf8mb4_unicode_ci
- **ORM 框架**：GORM（启动时自动建表）
- **数据库名**：`recruitment`

共 **5 张业务表**，由 GORM AutoMigrate 在 logic-grpc-service 启动时自动创建。

---

## 二、ER 关系图

```
┌──────────────┐       ┌──────────────┐
│    users     │       │     jobs     │
├──────────────┤       ├──────────────┤
│ id (PK)      │──┐    │ id (PK)      │
│ username     │  │    │ hr_id (FK)   │──┐
│ password     │  │    │ title        │  │
│ role (1/2)   │  │    │ description  │  │
│ email        │  │    │ requirements │  │
│ phone        │  │    │ location     │  │
│ real_name    │  │    │ salary_min   │  │
│ education    │  │    │ salary_max   │  │
│ school       │  │    │ status       │  │
│ experience   │  │    │ created_at   │  │
│ skills       │  │    │ updated_at   │  │
│ created_at   │  │    └──────────────┘  │
│ updated_at   │  │                      │
└──────────────┘  │                      │
   │              │                      │
   │ 1:N          │ 1:N                  │ 1:N
   ▼              ▼                      ▼
┌──────────────┐ ┌──────────────────────┐
│   resumes    │ │     deliveries       │
├──────────────┤ ├──────────────────────┤
│ id (PK)      │ │ id (PK)              │
│ user_id (FK) │ │ user_id (FK→users)   │
│ file_name    │ │ job_id (FK→jobs)     │
│ file_path    │ │ resume_id (FK→resumes)│
│ file_size    │ │ status               │
│ file_type    │ │ created_at           │
│ uploaded_at  │ │ updated_at           │
└──────────────┘ └──────────────────────┘

┌────────────────────┐
│  ai_conversations  │
├────────────────────┤
│ id (PK)            │
│ hr_id (FK→users)   │
│ role (user/assist) │
│ content            │
│ created_at         │
└────────────────────┘
```

---

## 三、表结构详情

### 3.1 users（用户表）

存储 HR 和候选人账号信息，通过 `role` 字段区分角色。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | BIGINT | PK, AUTO_INCREMENT | 用户ID |
| `username` | VARCHAR(191) | UNIQUE, NOT NULL | 用户名 |
| `password` | VARCHAR(191) | NOT NULL | bcrypt 加密密码 |
| `role` | TINYINT | DEFAULT 2 | 角色：1=HR, 2=候选人 |
| `email` | VARCHAR(191) | NULL | 邮箱 |
| `phone` | VARCHAR(191) | NULL | 手机号 |
| `real_name` | VARCHAR(191) | NULL | 真实姓名 |
| `education` | VARCHAR(191) | NULL | 最高学历（大专/本科/硕士/博士/高中） |
| `school` | VARCHAR(191) | NULL | 毕业院校 |
| `experience` | TEXT | NULL | 工作/项目经历 |
| `skills` | VARCHAR(191) | NULL | 核心技能标签（逗号分隔） |
| `created_at` | DATETIME | NOT NULL | 注册时间 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 |

**索引**：
- PRIMARY KEY: `id`
- UNIQUE INDEX: `username`

---

### 3.2 jobs（岗位表）

HR 发布的招聘岗位。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | BIGINT | PK, AUTO_INCREMENT | 岗位ID |
| `hr_id` | BIGINT | NOT NULL | 发布者ID（FK→users.id） |
| `title` | VARCHAR(191) | NOT NULL | 岗位名称 |
| `description` | TEXT | NULL | 岗位描述 |
| `requirements` | TEXT | NULL | 岗位要求 |
| `location` | VARCHAR(191) | NULL | 工作地点 |
| `salary_min` | INT | NULL | 最低薪资（单位：k） |
| `salary_max` | INT | NULL | 最高薪资（单位：k） |
| `status` | TINYINT | DEFAULT 1 | 状态：1=在招, 2=已下架 |
| `created_at` | DATETIME | NOT NULL | 创建时间 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 |

**索引**：
- PRIMARY KEY: `id`
- INDEX: `hr_id`

---

### 3.3 resumes（简历表）

候选人上传的简历文件元信息，实际文件存储在 OSS。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | BIGINT | PK, AUTO_INCREMENT | 简历ID |
| `user_id` | BIGINT | NOT NULL | 所属用户ID（FK→users.id） |
| `file_name` | VARCHAR(191) | NOT NULL | 原始文件名（如 resume.pdf） |
| `file_path` | VARCHAR(191) | NOT NULL | OSS 存储路径（object_key） |
| `file_size` | INT | NULL | 文件大小（字节） |
| `file_type` | VARCHAR(191) | NULL | MIME 类型 |
| `uploaded_at` | DATETIME | NOT NULL | 上传时间 |

**索引**：
- PRIMARY KEY: `id`
- INDEX: `user_id`

**格式限制**：仅支持 PDF（.pdf）、DOC（.doc）、DOCX（.docx），后端校验文件后缀 + 前端 accept 属性双重拦截。

**OSS 存储路径格式**：`resumes/{user_id}/{user_id}_{timestamp}.{ext}`

---

### 3.4 deliveries（投递记录表）

候选人投递岗位的关联记录。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | BIGINT | PK, AUTO_INCREMENT | 投递ID |
| `user_id` | BIGINT | NOT NULL | 候选人ID（FK→users.id） |
| `job_id` | BIGINT | NOT NULL | 岗位ID（FK→jobs.id） |
| `resume_id` | BIGINT | NOT NULL | 使用的简历ID（FK→resumes.id） |
| `status` | TINYINT | DEFAULT 1 | 状态：1=已投递, 2=已查看, 3=已邀请, 4=已拒绝 |
| `created_at` | DATETIME | NOT NULL | 投递时间 |
| `updated_at` | DATETIME | NOT NULL | 更新时间 |

**索引**：
- PRIMARY KEY: `id`
- INDEX: `user_id`
- INDEX: `job_id`
- UNIQUE 约束（应用层）：同一用户不能重复投递同一岗位

---

### 3.5 ai_conversations（AI 对话历史表）

HR 与 AI 助手的对话记录。

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | BIGINT | PK, AUTO_INCREMENT | 消息ID |
| `hr_id` | BIGINT | NOT NULL | HR用户ID（FK→users.id） |
| `role` | VARCHAR(191) | NOT NULL | 角色：`user` / `assistant` |
| `content` | TEXT | NOT NULL | 消息内容 |
| `created_at` | DATETIME | NOT NULL | 消息时间 |

**索引**：
- PRIMARY KEY: `id`
- INDEX: `hr_id`
- INDEX: `(hr_id, created_at)` — 用于按时间查询历史对话

---

## 四、数据库初始化

### 4.1 手动创建数据库

```sql
CREATE DATABASE IF NOT EXISTS recruitment
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;
```

### 4.2 自动建表

logic-grpc-service 启动时，GORM AutoMigrate 自动创建/更新以上 5 张表，无需手动执行 DDL。

实现代码（`database/db.go`）：

```go
DB.AutoMigrate(
    &model.User{},
    &model.Job{},
    &model.Resume{},
    &model.Delivery{},
    &model.AIConversation{},
)
```

### 4.3 初始化 SQL（可选，用于测试）

```sql
-- 创建 HR 账号（密码为 123456 的 bcrypt 哈希）
INSERT INTO users (username, password, role, real_name, created_at, updated_at)
VALUES ('hr_admin', '$2a$10$...', 1, '张HR', NOW(), NOW());

-- 创建候选人账号
INSERT INTO users (username, password, role, real_name, phone, education, school, skills, created_at, updated_at)
VALUES ('candidate1', '$2a$10$...', 2, '李四', '13800138000', '本科', '清华大学', 'Java,Spring,MySQL', NOW(), NOW());
```

---

## 五、数据关系说明

| 关系 | 说明 |
|------|------|
| users 1:N jobs | 一个 HR 可发布多个岗位 |
| users 1:N resumes | 一个候选人可上传多份简历 |
| users 1:N deliveries | 一个候选人可投递多个岗位 |
| jobs 1:N deliveries | 一个岗位可被多个候选人投递 |
| resumes 1:N deliveries | 使用某份简历投递 |
| users 1:N ai_conversations | 一个 HR 可有多条对话记录 |

**投递唯一性**：同一候选人（user_id）对同一岗位（job_id）只能投递一次，后端通过数据库查询拦截重复投递。
