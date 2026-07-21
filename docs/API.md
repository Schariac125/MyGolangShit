# Lab3 API 接口文档

> 基础地址：`http://localhost:8888`

---

## 目录

- [1. 通用说明](#1-通用说明)
- [2. 健康检查](#2-健康检查)
- [3. 用户模块](#3-用户模块)
- [3.1 用户注册](#31-用户注册)
- [3.2 用户登录](#32-用户登录)
- [3.3 用户登出](#33-用户登出)
- [4. 备忘录模块](#4-备忘录模块)
- [4.1 创建备忘录](#41-创建备忘录)
- [4.2 更新备忘录](#42-更新备忘录)
- [4.3 查询备忘录列表](#43-查询备忘录列表)
- [4.4 删除单条备忘录](#44-删除单条备忘录)
- [4.5 按状态批量删除](#45-按状态批量删除)
- [5. 数据模型](#5-数据模型)

---

## 1. 通用说明

### 认证方式

除 **注册** 和 **登录** 外，所有接口均需在请求头携带 JWT Token：

```
Authorization: Bearer <token>
```

Token 由登录接口返回，默认有效期 **24 小时**。

### Redis 黑名单说明

项目使用 Redis 存储 JWT 黑名单：

- 登录时，服务端会为 JWT 生成唯一 `jti`
- 登出时，当前 token 的 `jti` 会写入 Redis 黑名单
- 黑名单 key 的 TTL 与 token 剩余有效期一致
- 黑名单命中的 token 会返回 `401`，提示“令牌已失效”

### 列表缓存说明

项目对备忘录列表做了轻量缓存，但只在下面这个范围内生效：

- `page=1`
- 没有 `keyword`
- 没有 `start_time_after/start_time_before/end_time_after/end_time_before`

缓存特点：

- 按当前用户隔离
- 会区分 `status` 和 `pageSize`
- 创建、更新、删除、按状态批量删除后，会清理当前用户的列表缓存

### 数据隔离说明

所有备忘录相关接口都只会操作当前登录用户自己的数据：

- 创建时，`userId` 由服务端根据 JWT 自动写入。
- 查询列表时，只返回当前登录用户的备忘录。
- 更新、删除单条、按状态批量删除时，都只允许作用于当前登录用户自己的备忘录。

### 统一响应格式

绝大部分接口使用 `BaseResponse` 作为响应基类：

```json
{
  "code": 0,
  "message": "ok"
}
```

错误场景示例：

```json
{
  "code": 400,
  "message": "invalid status: must be 'pending' or 'approved'"
}
```

---

## 2. 健康检查

### `GET /ping`

无需认证。

**响应示例：**

```json
{
  "message": "pong"
}
```

---

## 3. 用户模块

### 3.1 用户注册

```
POST /api/register
```

> 无需认证

**请求体（JSON）：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 用户名（唯一） |
| password | string | 是 | 密码 |

**请求示例：**

```json
{
  "name": "alice",
  "password": "123456"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "注册成功"
}
```

**失败示例：**

```json
{
  "code": 400,
  "message": "username already exists"
}
```

---

### 3.2 用户登录

```
POST /api/login
```

> 无需认证

**请求体（JSON）：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 用户名 |
| password | string | 是 | 密码 |

**请求示例：**

```json
{
  "name": "alice",
  "password": "123456"
}
```

**响应示例：**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "userId": 1,
  "username": "alice"
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| token | string | JWT Token，后续请求需携带 |
| userId | int64 | 用户 ID |
| username | string | 用户名 |

**失败示例：**

```json
{
  "code": 401,
  "message": "invalid password"
}
```

---

### 3.3 用户登出

```
POST /api/logout
```

> 需要认证

**请求头：**

```text
Authorization: Bearer <token>
```

**说明：**

- 当前 token 会被加入 Redis 黑名单
- 登出成功后，当前 token 立即失效
- 使用同一个 token 再访问受保护接口会返回 `401`

**响应示例：**

```json
{
  "code": 0,
  "message": "登出成功"
}
```

**登出后再次访问受保护接口示例：**

```json
{
  "code": 401,
  "message": "令牌已失效"
}
```

---

## 4. 备忘录模块

> **全部需要认证**，请求头携带 `Authorization: Bearer <token>`

### 4.1 创建备忘录

```
POST /api/memos
```

**请求体（JSON）：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 标题 |
| content | string | 是 | 内容 |
| status | string | 否 | 状态：`pending`（默认）/ `approved` |
| start_time | int64 | 否 | 开始时间（Unix 秒级时间戳） |
| end_time | int64 | 否 | 结束时间（Unix 秒级时间戳） |

**请求示例：**

```json
{
  "title": "完成项目报告",
  "content": "周五前提交给主管审核",
  "status": "pending",
  "start_time": 1750000000,
  "end_time": 1750086400
}
```

**响应示例：**

```json
{
  "id": 1,
  "userId": 1,
  "title": "完成项目报告",
  "content": "周五前提交给主管审核",
  "status": 0,
  "start_time": 1750000000,
  "end_time": 1750086400,
  "createdAt": 1750000000,
  "updatedAt": 1750000000
}
```

> `status` 枚举值：`0 = Pending`，`1 = Approved`

---

### 4.2 更新备忘录

```
PUT /api/memos/:id
```

**路径参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int64 | 是 | 备忘录 ID |

> 只能更新属于自己的备忘录。

**请求体（JSON）：** 所有字段均为可选，只更新传入的字段。

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 否 | 标题 |
| content | string | 否 | 内容 |
| status | string | 否 | 状态：`pending` / `approved` |
| start_time | int64 | 否 | 开始时间（Unix 秒级时间戳） |
| end_time | int64 | 否 | 结束时间（Unix 秒级时间戳） |

**请求示例：**

```json
{
  "title": "完成项目报告（已修改）",
  "status": "approved"
}
```

**响应示例：** 同 [创建备忘录响应](#41-创建备忘录)

**失败示例：**

```json
{
  "code": 400,
  "message": "无权修改该备忘录"
}
```

---

### 4.3 查询备忘录列表

```
GET /api/memos
```

> 仅返回当前登录用户自己的备忘录。

**查询参数（Query String）：**

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| status | string | 否 | — | 按状态筛选：`pending` / `approved` |
| keyword | string | 否 | — | 关键词搜索（匹配标题和内容） |
| page | int64 | 否 | 1 | 页码 |
| pageSize | int64 | 否 | 10 | 每页条数 |
| start_time_after | int64 | 否 | — | 开始时间 >= 此值（Unix 秒级时间戳） |
| start_time_before | int64 | 否 | — | 开始时间 <= 此值 |
| end_time_after | int64 | 否 | — | 结束时间 >= 此值 |
| end_time_before | int64 | 否 | — | 结束时间 <= 此值 |

> 当 `pageSize` 小于等于 0 时，服务端默认使用 `10`；当 `pageSize` 大于 `100` 时，服务端会自动截断为 `100`。

> 只有第一页、无关键词、无时间范围筛选的查询才会命中 Redis 缓存。

**请求示例：**

```text
GET /api/memos?status=pending&page=1&pageSize=10
```

**响应示例：**

```json
{
  "memos": [
    {
      "id": 1,
      "userId": 1,
      "title": "完成项目报告",
      "content": "周五前提交",
      "status": 0,
      "start_time": 1750000000,
      "end_time": 1750086400,
      "createdAt": 1750000000,
      "updatedAt": 1750000000
    }
  ],
  "total": 1,
  "page": 1,
  "pageSize": 10
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| memos | array | 备忘录列表 |
| total | int64 | 总记录数 |
| page | int64 | 当前页码 |
| pageSize | int64 | 每页条数 |

---

### 4.4 删除单条备忘录

```
DELETE /api/memos/:id
```

**路径参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int64 | 是 | 备忘录 ID |

> 只能删除属于自己的备忘录。

**响应示例：**

```json
{
  "code": 0,
  "message": "删除成功"
}
```

**失败示例：**

```json
{
  "code": 400,
  "message": "备忘录不存在"
}
```

```json
{
  "code": 400,
  "message": "无权删除该备忘录"
}
```

---

### 4.5 按状态批量删除

```
DELETE /api/memos
```

**请求体（JSON）：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| status | string | 是 | 要删除的状态：`pending` / `approved` |

> 只会删除当前登录用户下指定状态的所有备忘录，不会影响其他用户的数据。

**请求示例：**

```json
{
  "status": "pending"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "成功删除 5 条备忘录"
}
```

---

## 5. 数据模型

### BaseResponse

| 字段 | 类型 | 说明 |
|------|------|------|
| code | int64 | 状态码：0=成功, 400/401/500=错误 |
| message | string | 提示信息 |

### MemoStatus 枚举

| 值 | 名称 | 说明 |
|----|------|------|
| 0 | Pending | 待处理 |
| 1 | Approved | 已完成 |

### Memo

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 备忘录 ID |
| userId | int64 | 所属用户 ID |
| title | string | 标题 |
| content | string | 内容 |
| status | MemoStatus | 状态 |
| start_time | int64? | 开始时间（Unix 秒级时间戳） |
| end_time | int64? | 结束时间（Unix 秒级时间戳） |
| createdAt | int64 | 创建时间（Unix 秒级时间戳） |
| updatedAt | int64 | 更新时间（Unix 秒级时间戳） |

### PaginatedMemoList

| 字段 | 类型 | 说明 |
|------|------|------|
| memos | Memo[] | 备忘录列表 |
| total | int64 | 总记录数 |
| page | int64 | 当前页码 |
| pageSize | int64 | 每页条数 |

---

## 错误码汇总

| code | 说明 |
|------|------|
| 0 | 成功 |
| 400 | 请求参数错误 / 业务逻辑错误（如用户名已存在、状态非法、无权操作） |
| 401 | 未认证：Token 缺失 / 无效 / 已过期 / 已进入黑名单 |
| 500 | 服务器内部错误 |
