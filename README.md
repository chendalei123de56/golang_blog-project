# 个人博客系统后端

基于 Go + Gin + GORM 实现的个人博客系统后端 API，支持用户认证、文章 CRUD 和评论功能。

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **认证**: JWT (dgrijalva/jwt-go)
- **密码加密**: bcrypt
- **日志**: logrus

## 运行环境

- Go 1.21 或更高版本
- MySQL 5.7+ 或 8.0+
- 已创建的 MySQL 数据库 `golang-blog`

## 快速开始

### 1. 创建数据库

登录 MySQL 并创建数据库：

```sql
CREATE DATABASE IF NOT EXISTS `golang-blog` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 2. 配置数据库连接

编辑 `config/config.go` 文件，根据实际情况修改数据库配置：

```go
const DBUser = "root"       // 数据库用户名
const DBPassword = "123456" // 数据库密码
const DBHost = "127.0.0.1"  // 数据库主机
const DBPort = "3306"       // 数据库端口
const DBName = "golang-blog" // 数据库名称
```

### 3. 启动服务

```bash
go run main.go
```

服务默认启动在 `http://localhost:8080`。

## API 接口文档

### 基础信息

- **Base URL**: `http://localhost:8080/api`
- **认证方式**: Bearer Token（在请求头中添加 `Authorization: Bearer <token>`）

---

### 1. 用户注册

注册新用户账号。

- **URL**: `POST /api/register`
- **认证**: 否
- **Content-Type**: `application/json`

**请求体**：

```json
{
  "username": "testuser",
  "password": "123456",
  "email": "test@example.com"
}
```

**成功响应**（201 Created）：

```json
{
  "message": "用户注册成功",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

---

### 2. 用户登录

使用用户名和密码登录，获取 JWT 令牌。

- **URL**: `POST /api/login`
- **认证**: 否
- **Content-Type**: `application/json`

**请求体**：

```json
{
  "username": "testuser",
  "password": "123456"
}
```

**成功响应**（200 OK）：

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

---

### 3. 创建文章

登录用户创建新的博客文章。

- **URL**: `POST /api/posts`
- **认证**: 是（需 Bearer Token）
- **Content-Type**: `application/json`

**请求体**：

```json
{
  "title": "我的第一篇博客",
  "content": "这是博客的正文内容..."
}
```

**成功响应**（201 Created）：

```json
{
  "message": "文章创建成功",
  "post": {
    "id": 1,
    "title": "我的第一篇博客",
    "content": "这是博客的正文内容...",
    "user_id": 1,
    "username": "testuser",
    "created_at": "2026-06-15 14:00:00",
    "updated_at": "2026-06-15 14:00:00"
  }
}
```

---

### 4. 获取文章列表

获取所有文章的列表（按创建时间倒序）。

- **URL**: `GET /api/posts`
- **认证**: 否

**成功响应**（200 OK）：

```json
{
  "posts": [
    {
      "id": 1,
      "title": "我的第一篇博客",
      "content": "这是博客的正文内容...",
      "user_id": 1,
      "username": "testuser",
      "created_at": "2026-06-15 14:00:00",
      "updated_at": "2026-06-15 14:00:00"
    }
  ]
}
```

---

### 5. 获取文章详情

获取单篇文章的详细信息（包含评论列表）。

- **URL**: `GET /api/posts/:id`
- **认证**: 否

**成功响应**（200 OK）：

```json
{
  "post": {
    "id": 1,
    "title": "我的第一篇博客",
    "content": "这是博客的正文内容...",
    "user_id": 1,
    "username": "testuser",
    "created_at": "2026-06-15 14:00:00",
    "updated_at": "2026-06-15 14:00:00",
    "comments": [
      {
        "id": 1,
        "content": "写得真好！",
        "user_id": 2,
        "username": "anotheruser",
        "post_id": 1,
        "created_at": "2026-06-15 14:30:00"
      }
    ]
  }
}
```

---

### 6. 更新文章

文章作者更新自己的文章。

- **URL**: `PUT /api/posts/:id`
- **认证**: 是（需 Bearer Token，仅文章作者可操作）
- **Content-Type**: `application/json`

**请求体**：

```json
{
  "title": "更新后的标题",
  "content": "更新后的内容..."
}
```

**成功响应**（200 OK）：

```json
{
  "message": "文章更新成功",
  "post": {
    "id": 1,
    "title": "更新后的标题",
    "content": "更新后的内容...",
    "user_id": 1,
    "username": "testuser",
    "created_at": "2026-06-15 14:00:00",
    "updated_at": "2026-06-15 15:00:00"
  }
}
```

---

### 7. 删除文章

文章作者删除自己的文章（同时删除该文章的所有评论）。

- **URL**: `DELETE /api/posts/:id`
- **认证**: 是（需 Bearer Token，仅文章作者可操作）

**成功响应**（200 OK）：

```json
{
  "message": "文章删除成功"
}
```

---

### 8. 发表评论

登录用户对某篇文章发表评论。

- **URL**: `POST /api/posts/:id/comments`
- **认证**: 是（需 Bearer Token）
- **Content-Type**: `application/json`

**请求体**：

```json
{
  "content": "这是一条评论"
}
```

**成功响应**（201 Created）：

```json
{
  "message": "评论发表成功",
  "comment": {
    "id": 1,
    "content": "这是一条评论",
    "user_id": 1,
    "username": "testuser",
    "post_id": 1,
    "created_at": "2026-06-15 14:30:00"
  }
}
```

---

### 9. 获取评论列表

获取某篇文章的所有评论。

- **URL**: `GET /api/posts/:id/comments`
- **认证**: 否

**成功响应**（200 OK）：

```json
{
  "comments": [
    {
      "id": 1,
      "content": "这是一条评论",
      "user_id": 1,
      "username": "testuser",
      "post_id": 1,
      "created_at": "2026-06-15 14:30:00"
    }
  ]
}
```

## Postman 测试指南

### 导入测试集合

1. 打开 Postman
2. 点击 "Import" → "Raw text"
3. 将以下内容粘贴并导入

### 测试用例流程

推荐的测试顺序：

1. **注册用户1** — `POST /api/register`
2. **注册用户2** — `POST /api/register`
3. **用户1登录** — `POST /api/login`（保存返回的 token）
4. **用户1创建文章** — `POST /api/posts`（使用用户1的 token）
5. **用户2创建文章** — `POST /api/posts`（使用用户2的 token）
6. **获取文章列表** — `GET /api/posts`
7. **获取文章详情** — `GET /api/posts/1`
8. **用户2对文章1发表评论** — `POST /api/posts/1/comments`（使用用户2的 token）
9. **获取文章1的评论** — `GET /api/posts/1/comments`
10. **用户1更新自己的文章** — `PUT /api/posts/1`（使用用户1的 token）
11. **用户2尝试更新文章1（应失败）** — `PUT /api/posts/1`（使用用户2的 token，应返回 403）
12. **用户2删除自己的文章** — `DELETE /api/posts/2`（使用用户2的 token）

### 环境变量设置

在 Postman 中设置以下环境变量：

| 变量名 | 初始值 | 说明 |
|--------|--------|------|
| `base_url` | `http://localhost:8080/api` | API 基础地址 |
| `token` | （登录后自动设置） | JWT 认证令牌 |

建议在登录接口的 Tests 中添加以下脚本自动设置 token：

```javascript
var jsonData = pm.response.json();
pm.environment.set("token", jsonData.token);
```

## 项目结构

```
golang_blog-project/
├── main.go                    # 入口文件，路由注册
├── go.mod / go.sum            # Go 依赖管理
├── config/
│   └── config.go              # 配置文件（数据库、JWT 密钥等）
├── database/
│   └── database.go            # 数据库连接和初始化
├── models/
│   ├── user.go                # 用户模型
│   ├── post.go                # 文章模型
│   └── comment.go             # 评论模型
├── handlers/
│   ├── auth.go                # 用户注册和登录处理
│   ├── post.go                # 文章 CRUD 处理
│   └── comment.go             # 评论处理
├── middleware/
│   └── auth.go                # JWT 认证中间件
└── logger/
    └── logger.go              # 日志配置
```

## 数据库表结构

### users 表

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | bigint unsigned | PRIMARY KEY, AUTO_INCREMENT | 用户 ID |
| username | varchar(50) | UNIQUE, NOT NULL | 用户名 |
| password | varchar(255) | NOT NULL | 加密后的密码 |
| email | varchar(100) | UNIQUE, NOT NULL | 邮箱 |

### posts 表

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | bigint unsigned | PRIMARY KEY, AUTO_INCREMENT | 文章 ID |
| title | varchar(200) | NOT NULL | 文章标题 |
| content | text | NOT NULL | 文章内容 |
| user_id | bigint unsigned | NOT NULL, INDEX | 作者 ID（关联 users.id） |
| created_at | datetime | NOT NULL | 创建时间 |
| updated_at | datetime | NOT NULL | 更新时间 |

### comments 表

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | bigint unsigned | PRIMARY KEY, AUTO_INCREMENT | 评论 ID |
| content | text | NOT NULL | 评论内容 |
| user_id | bigint unsigned | NOT NULL, INDEX | 评论者 ID（关联 users.id） |
| post_id | bigint unsigned | NOT NULL, INDEX | 所属文章 ID（关联 posts.id） |
| created_at | datetime | NOT NULL | 创建时间 |
