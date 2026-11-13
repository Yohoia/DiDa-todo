> 状态：支付功能已于 2026-11-13 撤下。以下为历史方案，不代表当前已启用功能；后续支付方式待定。

# DiDa 支付系统实施规划

> **版本**: v3.0
> **更新**: 2026-11-13
> **预计工期**: 4-6 周

---

## 目录

1. [项目概述](#项目概述)
2. [技术架构](#技术架构)
3. [开发顺序说明](#开发顺序说明)
4. [Phase 1: 数据层迁移](#phase-1-数据层迁移)
5. [Phase 2: 后端服务框架](#phase-2-后端服务框架)
6. [Phase 3: 邮箱认证系统](#phase-3-邮箱认证系统)
7. [Phase 4: 前端登录 UI](#phase-4-前端登录-ui)
8. [Phase 5: 试用期管理](#phase-5-试用期管理)
9. [Phase 6: 支付集成](#phase-6-支付集成)
10. [Phase 7: 部署上线](#phase-7-部署上线)
11. [成本估算](#成本估算)
12. [安全注意事项](#安全注意事项)
13. [常见问题](#常见问题)

---

## 项目概述

为 DiDa 待办事项应用（macOS 原生，Go + MyGo）添加：

- **用户认证**: 邮箱 + 验证码登录，无需密码
- **免费试用**: 首次登录后 7 天试用期
- **买断付费**: ¥99 一次性购买，永久使用
- **数据安全**: 本地任务数据从 JSON 迁移到 SQLite

---

## 技术架构

### 整体结构

```
DiDa 客户端 (macOS)
  └── SQLite 本地数据库（任务数据 + 用户缓存）
        │ HTTPS
        ▼
  后端 API (Go + Gin，部署在 Vercel)
  ├── Neon PostgreSQL（用户信息、订单记录）
  ├── Resend（发验证码邮件）
  └── VibePay（支付宝 AI 付，网页收款）
```

### 技术选型

| 层 | 技术 | 原因 |
|----|------|------|
| 客户端 | Go + MyGo | 现有技术栈 |
| 本地存储 | modernc.org/sqlite | 纯 Go，无需 CGO，兼容 MyGo |
| 后端框架 | Go + Gin | 与客户端同语言，轻量 |
| 云数据库 | Neon PostgreSQL | Serverless，免费额度，Vercel 生态 |
| 邮件 | Resend | 官方 Go SDK，免费 3000 封/月 |
| 支付 | VibePay（支付宝 AI 付） | 国内用户友好，弹出浏览器完成支付 |
| 部署 | Vercel | 原生支持 Go，零配置，免费额度 |
| Token | JWT（golang-jwt/jwt v5） | 轻量，无状态 |

### 项目目录结构（调整后）

```
DiDa-todo/
├── internal/
│   ├── app/           # 客户端应用（现有，会新增文件）
│   ├── db/            # 新增：SQLite 数据访问层
│   └── api/           # 新增：调用后端 API 的客户端
├── server/            # 新增：后端服务
│   ├── handlers/      # 路由处理器
│   ├── services/      # 业务逻辑
│   ├── models/        # 数据模型
│   ├── middleware/    # 中间件（JWT 鉴权等）
│   └── database/      # PostgreSQL 连接与操作
├── docs/
│   └── pay.md         # 本文档
├── vercel.json        # 新增：Vercel 部署配置
└── go.mod
```

---

## 开发顺序说明

```
Phase 1: 数据层迁移     → 基础，所有功能都依赖它
Phase 2: 后端服务框架   → 搭骨架，连接数据库，可本地测试
Phase 3: 邮箱认证系统   → 后端认证逻辑（发码、验码、JWT）
Phase 4: 前端登录 UI    → 客户端认证界面，对接 Phase 3 的 API
Phase 5: 试用期管理     → 前后端配合，检查和展示授权状态
Phase 6: 支付集成       → 最复杂，依赖前面所有模块
Phase 7: 部署上线       → 配置 Vercel + 生产环境测试
```

**核心原则**：
- 后端先于前端：API 稳定后再做 UI，不会互相阻塞
- 认证先于支付：支付依赖用户身份，必须认证完成才能做
- 每个阶段独立可测：每阶段完成后，自己可以独立验证

---

## Phase 1: 数据层迁移

**目标**：把现有的 JSON 文件存储改为 SQLite 数据库
**工期**：3-4 天
**依赖**：无

### 为什么要做这一步

现在 DiDa 的所有数据（任务、分组、设置）存在 `~/Library/Application Support/DiDa/dida.json` 这一个文件里。JSON 文件存储有几个问题：
- 每次读写都是全量操作，性能差
- 多线程访问容易出现竞争条件
- 明文存储，用户可以随意修改

SQLite 是 macOS 应用的标准本地存储方案（Chrome、VS Code、Slack 都用它）。

### 要做的事

**1. 添加 SQLite 依赖**
- 在 `go.mod` 中添加 `modernc.org/sqlite`（纯 Go 实现，不需要 CGO，这对 MyGo 很重要）
- 不要用 `mattn/go-sqlite3`，它需要 CGO，会和 MyGo 的编译过程冲突

**2. 设计 SQLite 表结构**
- `groups` 表：存分组数据（id、name、collapsed）
- `tasks` 表：存任务数据（id、title、group_id、status、done、时间字段等）
- `subtasks` 表：存子任务数据（id、task_id、title、done）
- `settings` 表：存设置（key-value 格式，value 存 JSON 字符串）
- `user_cache` 表：存登录用户信息（email、token、is_premium、trial_end_at 等）
- 给常用查询字段加索引（group_id、status、email）
- 开启外键约束（SQLite 默认是关的，要手动开启）

**3. 创建 DAO 层（`internal/db/`）**
- 为每张表创建对应的数据访问文件
- 封装 CRUD 操作，让上层代码不直接写 SQL
- 数据库连接需要启用 WAL 模式（提高并发读写性能）和设置 busy timeout（写锁等待时间）

**4. 编写迁移工具**
- 读取现有 `dida.json` 文件
- 解析其中的分组、任务、子任务、设置数据
- 按顺序插入 SQLite（先分组，再任务，再子任务，因为有外键依赖）
- 迁移完成后把原 JSON 文件备份为 `dida.json.backup`，不要删除
- 整个迁移过程用事务包裹，失败了可以回滚，不会损坏数据

**5. 修改 `store.go`**
- 现在 `store.go` 是用 JSON 存储的，需要改成 SQLite
- 对外提供的接口签名尽量保持不变，减少对 `app.go` 的改动
- 应用启动时检查：如果发现 `dida.json` 存在但 `dida.db` 不存在，自动执行迁移

**6. 写测试**
- 测试迁移前后数据一致性（分组数量、任务数量、设置值都对得上）
- 测试 DAO 的基本 CRUD 操作

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| 迁移前必须备份 | 迁移前将 `dida.json` 复制为 `dida.json.backup` |
| 外键约束顺序 | 插入顺序：groups → tasks → subtasks |
| SQLite BOOLEAN | 实际存 0/1 整数，读取时转 bool |
| 时间字段 | SQLite 没有原生时间类型，存 ISO 8601 字符串或 Unix 时间戳 |
| NULL 值 | Go 中用指针类型（*time.Time）对应 SQLite 的 NULL |
| 应用第一次启动 | dida.json 不存在时直接创建 SQLite，不执行迁移 |

### 验收标准

- [ ] 应用启动后，原有数据（任务、分组、设置）全部正确显示
- [ ] JSON 文件已备份为 `.backup`
- [ ] 新增、编辑、删除任务和分组功能正常
- [ ] 设置页面的配置项正确读写

---

## Phase 2: 后端服务框架

**目标**：搭建 Go 后端服务的基础框架，连接数据库，可以本地运行
**工期**：2-3 天
**依赖**：Phase 1 完成（需要理解数据结构）

### 要做的事

**1. 初始化后端项目**
- 在项目根目录下创建 `server/` 目录
- 在 `server/` 下初始化独立的 Go 模块（`go.mod`），与客户端代码解耦
- 添加依赖：Gin（HTTP 框架）、`lib/pq` 或 `pgx`（PostgreSQL 驱动）、`golang-jwt/jwt`（JWT）

**2. 连接 Neon PostgreSQL**
- 在 Neon 控制台创建数据库，获取连接字符串（`DATABASE_URL`）
- 后端启动时读取环境变量 `DATABASE_URL` 建立连接
- 配置连接池参数（最大连接数、空闲连接数、连接超时）
- Neon 是 Serverless 数据库，空闲会自动暂停，连接时有冷启动延迟（约 1-2 秒），需要设置合理的连接超时

**3. 设计 PostgreSQL 表结构**

需要三张表：

- `users` 表：记录每个邮箱用户的状态
  - id、email（唯一）、trial_started_at（首次登录时间）、is_premium（是否付费）、paid_at（付款时间）、created_at、updated_at

- `verification_codes` 表：存储验证码
  - id、email、code（6 位数字）、expires_at（5 分钟后过期）、used（是否已使用）、created_at

- `orders` 表：存储支付订单
  - id（唯一订单号）、user_id（外键）、amount、currency、status（pending/paid/failed）、vibepay_trade_no、paid_at、created_at

**4. 搭建 Gin 路由框架**
- 注册所有 API 路由（占位，处理器先返回 200 即可，后续再实现）
- 添加通用中间件：日志记录、CORS（允许客户端跨域调用）、Recovery（panic 恢复）
- 健康检查接口：`GET /health` 返回 OK，用于 Vercel 部署后验活

**5. 实现 JWT 中间件**
- 验证请求头 `Authorization: Bearer <token>` 中的 JWT
- token 验证通过后，把 user_id 和 email 写入请求上下文，方便后续处理器使用
- token 过期或非法时返回 401

**6. 配置环境变量**
- 本地开发使用 `.env` 文件
- 需要的环境变量：`DATABASE_URL`、`JWT_SECRET`、`RESEND_API_KEY`、`VIBEPAY_APP_ID`、`VIBEPAY_PRIVATE_KEY`、`VIBEPAY_PUBLIC_KEY`
- `.env` 文件加入 `.gitignore`，不能提交到 git

**7. 本地运行测试**
- 确保 `go run .` 能在 `server/` 目录下正常启动
- 用 curl 或 Postman 访问 `GET /health` 返回正常

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| Vercel Serverless 限制 | 函数执行时间最长 10 秒（免费版），API 要轻量 |
| Neon 冷启动 | 数据库连接要设置 5 秒以上的超时，第一次请求可能稍慢 |
| JWT_SECRET | 至少 32 位随机字符串，不能硬编码在代码里 |
| CORS 配置 | 客户端是 macOS 本地应用，不走浏览器，严格来说不需要 CORS，但 Vercel 预检请求需要 |
| 数据库迁移 | 在 Neon 控制台手动执行建表 SQL，或用迁移工具（goose/migrate）|

### 验收标准

- [ ] `server/` 目录本地可以启动（`go run .`）
- [ ] `GET /health` 返回 200
- [ ] 能连接 Neon 数据库，三张表已创建
- [ ] JWT 中间件能正确拒绝无效 token

---

## Phase 3: 邮箱认证系统

**目标**：实现完整的邮箱验证码登录 API
**工期**：3-4 天
**依赖**：Phase 2 完成

### 要做的事

**1. 集成 Resend 发送邮件**
- 在 Resend 官网注册，获取 API Key
- 在 Resend 添加并验证发件域名（比如 `noreply@dida-app.com`）
- 添加依赖：`github.com/resend/resend-go/v4`
- 封装邮件发送服务：传入收件人邮箱和验证码，发送一封格式化的 HTML 邮件

**2. 实现发送验证码接口 `POST /api/auth/send-code`**

业务逻辑：
- 验证邮箱格式是否合法
- 检查该邮箱在过去 1 分钟内是否已经发过验证码（防止短时间重复发送）
- 生成 6 位随机数字验证码
- 把验证码存入 `verification_codes` 表，5 分钟后过期
- 调用 Resend 把验证码发给用户邮箱
- 返回成功（不返回验证码本身）

**3. 实现验证验证码接口 `POST /api/auth/verify-code`**

业务逻辑：
- 验证邮箱和验证码格式
- 在 `verification_codes` 表中查找：邮箱匹配、验证码匹配、未过期、未使用
- 如果验证码无效，返回 401，不告诉用户具体是哪种错误（防止信息泄露）
- 验证成功后，把该验证码标记为已使用
- 检查 `users` 表中是否有该邮箱的用户：
  - 没有 → 创建新用户，记录 `trial_started_at` 为当前时间
  - 有 → 更新 `updated_at`
- 计算试用期状态（`trial_started_at` + 7 天，与当前时间比较）
- 生成 JWT token（有效期 30 天，包含 user_id 和 email）
- 返回 token 和用户状态（is_premium、trial_end_at、days_left）

**4. 实现授权检查接口 `GET /api/license/check`**

业务逻辑（需要 JWT）：
- 从 JWT 中取出 user_id
- 查询 `users` 表获取用户信息
- 判断授权状态：
  - `is_premium = true` → 永久有效
  - 当前时间 < `trial_started_at` + 7 天 → 试用中，计算剩余天数
  - 其他 → 试用期已过期
- 返回状态（is_valid、is_premium、is_trialing、days_left、trial_end_at）

**5. 实现登出接口 `POST /api/auth/logout`**

业务逻辑：
- 这个接口是可选的，因为 JWT 是无状态的
- 如果需要立即失效（比如用户举报被盗号），可以维护一个 token 黑名单
- 简单实现：直接返回 200，让客户端删除本地 token 即可

**6. 防刷保护**
- 对 `send-code` 接口添加频率限制：同一 IP 每分钟最多 5 次，同一邮箱每分钟最多 1 次
- 对 `verify-code` 接口添加错误限制：同一邮箱最多错误 5 次，之后锁定 15 分钟
- 可以先用内存实现（sync.Map + 定时清理），后续再迁移到 Redis

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| 验证码安全 | 生成用 `crypto/rand`，不要用 `math/rand` |
| 验证码泄露 | API 只返回"成功/失败"，永远不返回验证码内容 |
| 频率限制 | 防止攻击者暴力枚举，同一邮箱 1 分钟只能发 1 次 |
| 验证码过期 | 存入时记录 `expires_at`，查询时用 `WHERE expires_at > NOW()` |
| 重复使用 | 验证码验证成功后立即标记 `used = true` |
| 邮件延迟 | Resend 发送一般在 1-5 秒，告知用户稍等 |
| JWT 有效期 | 建议 30 天，不要设得太短导致用户频繁重新登录 |

### 验收标准

- [ ] 调用 `send-code`，收件箱能收到验证码邮件
- [ ] 调用 `verify-code`，新用户能创建成功并返回 token
- [ ] 调用 `license/check`，能正确返回试用期状态
- [ ] 错误的验证码返回 401
- [ ] 1 分钟内重复发送返回错误提示

---

## Phase 4: 前端登录 UI

**目标**：在 DiDa 客户端中实现邮箱登录界面，对接 Phase 3 的认证 API
**工期**：4-5 天
**依赖**：Phase 3 完成（API 可用）

### 要做的事

**1. 实现 API 客户端（`internal/api/client.go`）**

封装后端 API 调用：
- 配置后端 base URL（从环境变量或编译时常量获取，本地开发 vs 生产环境分开）
- 封装 `SendCode(email string) error`
- 封装 `VerifyCode(email, code string) (*LoginResponse, error)`
- 封装 `CheckLicense(token string) (*LicenseStatus, error)`
- 统一处理网络错误、超时、非 2xx 响应

**2. 实现 token 本地存储**

有两种方案：

- **macOS Keychain（推荐）**：使用 `github.com/keybase/go-keychain`，把 JWT 存在系统 Keychain 里。安全，用户换应用还在，但需要用户授权。
- **SQLite user_cache 表**：直接存在 SQLite 里。简单，但明文存储。

建议用 Keychain 存 token，SQLite 存其他用户状态（is_premium、trial_end_at 等）。

**3. 实现应用启动时的授权检查**

应用启动时的流程：
1. 从 Keychain/SQLite 读取本地 token
2. 没有 token → 显示登录界面
3. 有 token → 检查本地 user_cache 中的状态
   - is_premium = true → 直接进入主界面
   - trial_end_at 未过期 → 直接进入主界面（显示剩余天数）
   - 本地判断过期，或者距离上次同步超过 24 小时 → 调用 `GET /api/license/check` 刷新状态
   - 服务器返回过期 → 显示"试用期已结束"界面
   - 网络不通 → 允许使用（以本地缓存为准），后台继续重试

**4. 实现登出功能**

- 在设置页面添加"退出登录"选项
- 点击后删除 Keychain 中的 token 和 SQLite 中的 user_cache
- 应用下次启动时回到登录界面
- 注意：登出不清除任务数据，只清除登录状态

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| 网络不可用 | 有 token 时允许离线使用，显示"离线模式" |
| token 过期 | 收到 401 时清除本地 token，重新跳转到登录界面 |
| 验证码复制粘贴 | 要支持从剪贴板粘贴 6 位验证码 |
| 应用第一次启动 | 一定要先显示登录界面，不能直接进入主界面 |
| 登录后不清数据 | 登录和数据是分离的，登录成功不影响已有任务 |

### 验收标准

- [ ] 应用启动时，未登录状态下显示登录界面
- [ ] 输入邮箱、收到验证码、输入验证码、登录成功整个流程可以走通
- [ ] 退出登录后，下次启动重新显示登录界面
- [ ] 本地任务数据在登出前后不受影响

---

## Phase 5: 试用期管理

**目标**：实现完整的试用期倒计时和到期锁定逻辑
**工期**：2-3 天
**依赖**：Phase 4 完成（登录 UI 和授权状态显示已有基础）

### 要做的事

**1. 明确试用期判断逻辑**

判断优先级（从上到下）：
1. is_premium = true → 永久有效，不检查时间
2. 本地 trial_end_at 未过期 → 允许使用（快速路径，不调 API）
3. 本地判断过期 OR 超过 24 小时未同步 → 调 API 刷新，以服务器为准
4. API 调用失败（网络断开）→ 以本地缓存为准，给付费用户宽容，给试用用户保守处理

**2. 防止本地时间篡改**

- 客户端不能完全信任本地时间
- 每 24 小时必须联网同步一次服务器时间
- 在 user_cache 表中记录 `last_sync_at`
- 如果 `last_sync_at` 超过 48 小时，即使本地判断未过期，也要强制重新验证
- 付费用户：48 小时内可以离线使用；试用用户：24 小时内可以离线使用

**3. 应用进入后台再回来时的处理**

- 监听应用 activate 事件（macOS 点击 Dock 图标、全局快捷键唤起等）
- 每次回到前台时检查：距离上次检查超过 1 小时，则重新验证授权
- 避免频繁网络请求，1 小时内直接用缓存结果

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| 服务器宕机时 | 7 天内以本地缓存为准，超过 7 天提示"无法验证授权状态" |
| 试用期结束时正在使用 | 不要立刻锁定，等用户下次启动或回到前台时再锁定 |
| 用户卸载重装 | 因为试用期绑定邮箱存在服务器，重装不会重置 |

### 验收标准

- [ ] 模拟试用期过期（修改服务器数据），锁定界面正确出现
- [ ] 重新登录或购买后，锁定界面消失

---

## Phase 6: 支付集成

**目标**：实现完整的 VibePay 买断制支付流程
**工期**：5-7 天
**依赖**：Phase 5 完成（试用期锁定界面有购买按钮入口）

### 要做的事

**1. 注册 VibePay 开通商家**

在开发之前，需要先完成商家入驻：
- 访问 [https://aipay.alipay.com](https://aipay.alipay.com) 注册
- 选择「AI 网页应用收款」产品
- 完成个人/企业开发者认证
- 获取 AppID（应用 ID）
- 配置 RSA2 密钥对（生成公私钥，把公钥上传到支付宝）
- 配置 Webhook 回调地址（先填 Vercel 后的地址，Phase 7 配置）

> ⚠️ **注意**：这一步可能需要 1-3 个工作日的审核时间，提前开始。

**2. 实现后端订单创建接口 `POST /api/payment/create-order`（需要 JWT）**

业务逻辑：
- 验证用户未购买过（防止重复购买，也可以允许重复发起但只激活一次）
- 生成唯一订单号（建议格式：`DIDA_<时间戳>_<随机6位>`，方便调试）
- 在 `orders` 表中创建待支付订单记录（status = pending）
- 调用 VibePay 的 `alipay.trade.page.pay` 接口，传入：
  - 订单号、金额（99.00）、商品名称（"DiDa 买断版"）
  - notify_url（Webhook 地址）、return_url（支付后跳转地址）
- 请求需要用 RSA2 私钥签名（这是支付宝的安全验证机制）
- 返回支付链接给客户端

**3. 实现 RSA2 签名工具**

支付宝所有 API 请求都需要用私钥签名，步骤：
1. 把所有请求参数按 key 字母序排列，拼接成 `key=value&key=value` 格式
2. 用 RSA2（SHA256withRSA）算法和私钥对拼接字符串签名
3. 把签名 Base64 编码后作为 `sign` 参数加入请求
4. 验证支付宝回调时，用支付宝公钥验证签名（反过来）

> 建议用 Go 标准库的 `crypto/rsa` 和 `crypto/sha256` 实现，不要依赖第三方支付宝 SDK（官方 Go SDK 不完善）。

**4. 实现 Webhook 回调接口 `POST /api/webhooks/vibepay`**

这是支付成功后支付宝主动通知的接口：
- 支付宝会发 POST 请求，参数放在 body 里（form 格式）
- 必须先验证支付宝签名，确保是真实的支付宝通知（防止伪造）
- 获取 `out_trade_no`（订单号）和 `trade_status`
- `TRADE_SUCCESS` 或 `TRADE_FINISHED` 才算真正成功
- 更新 `orders` 表状态为 paid
- 更新 `users` 表 `is_premium = true`，记录 `paid_at`
- 返回字符串 `success`（不是 JSON！支付宝要求这样）
- 整个处理要有幂等性：同一个订单号收到多次通知，只处理一次

**5. 实现订单状态查询接口 `GET /api/payment/order/:id`（需要 JWT）**

- 查询 `orders` 表返回订单的当前状态
- 用于客户端轮询（每 3 秒查一次，直到收到 paid 或超时）
- 注意验证订单属于当前用户（防止查到别人的订单）

**6. 实现前端支付流程**

用户点击购买按钮后：
1. 调用后端 `create-order`，获取支付链接
2. 用 `exec.Command("open", paymentURL)` 打开系统默认浏览器
3. 在界面上显示"等待支付中"的状态（spinner + 文字说明）
4. 后台开始轮询订单状态（每 3 秒一次，最多 10 分钟）
5. 收到 paid 状态时：
   - 更新本地 user_cache 的 is_premium = true
   - 显示"支付成功"的庆祝提示（短暂动效）
   - 解除锁定，进入主界面
6. 10 分钟内没有收到 paid：
   - 停止轮询，显示"如已支付请稍候，可重试"的提示
   - 提供"刷新状态"按钮，让用户手动刷新

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| RSA2 签名顺序 | 参数必须按 key 字母序排列，遗漏一个都会签名失败 |
| Webhook 验证 | 一定要验证支付宝签名，否则攻击者可以伪造支付成功通知 |
| Webhook 幂等 | 同一笔订单可能收到多次通知，处理前检查订单是否已经是 paid |
| 返回值格式 | Webhook 必须返回字符串 `success`，不能返回 JSON |
| 沙箱测试 | 支付宝有沙箱环境，先用沙箱调试好再切换正式环境 |
| 支付链接有效期 | 支付链接有时效性（通常 2 小时），用户取消后需要重新发起 |
| 轮询频率 | 每 3 秒一次，10 分钟后停止，避免无限轮询 |
| 网络断开时 | 轮询失败不要报错，安静地继续重试，直到超时 |

### 验收标准

- [ ] 点击购买按钮，系统浏览器打开支付宝支付页面
- [ ] 在沙箱环境完成支付，客户端收到成功通知
- [ ] 支付成功后，锁定界面消失，可以正常使用
- [ ] 重启应用，付费状态持久化（is_premium = true）
- [ ] Webhook 签名验证正确（拒绝伪造的回调）

---

## Phase 7: 部署上线

**目标**：将后端服务部署到 Vercel，完成生产环境配置
**工期**：2-3 天
**依赖**：Phase 1-6 全部完成并本地测试通过

### 要做的事

**1. 准备 Vercel 部署配置**

在项目根目录创建 `vercel.json`，配置：
- 告诉 Vercel Go 后端的入口文件在 `server/` 目录
- 配置路由规则，所有 `/api/*` 请求转发到 Go 服务
- 设置函数超时时间（建议 10 秒，Webhook 处理不超过 5 秒）

**2. 配置 Vercel 环境变量**

在 Vercel 控制台的项目 Settings → Environment Variables 中添加：
- `DATABASE_URL`（Neon 连接字符串）
- `JWT_SECRET`（随机长字符串）
- `RESEND_API_KEY`
- `VIBEPAY_APP_ID`
- `VIBEPAY_PRIVATE_KEY`（RSA 私钥，注意换行符处理）
- `VIBEPAY_PUBLIC_KEY`（支付宝公钥）
- `APP_ENV`（production）

> ⚠️ **注意**：私钥是多行文本，在 Vercel 环境变量中存储时，换行符要改为 `\n`，代码里读取时要还原。

**3. 部署后端**

```bash
# 在项目根目录
vercel deploy --prod
```

部署完成后，Vercel 会给一个域名（比如 `dida-server.vercel.app`）。

**4. 配置 Webhook 地址**

部署完成后，把 Vercel 的域名填回 VibePay 控制台：
- Webhook 地址：`https://dida-server.vercel.app/api/webhooks/vibepay`
- 确保支付宝可以访问这个地址（Vercel 是公网可访问的）

**5. 更新客户端的 API 地址**

在客户端代码中：
- 本地开发时用 `http://localhost:8080`
- 生产版本用 `https://dida-server.vercel.app`
- 建议用编译时常量区分（`-ldflags "-X main.apiURL=..."`），或者在 `config.go` 中定义

**6. 生产环境端到端测试**

按以下顺序完整测试一遍：
1. 新用户注册流程（发验证码 → 验证 → 获得 token）
2. 试用期状态显示（设置页面显示剩余天数）
3. 整个支付流程（点击购买 → 打开浏览器 → 完成支付 → 收到成功通知）
4. 重启应用后付费状态持久化
5. 试用期过期后锁定界面出现
6. 离线模式（断网后应用是否可用）

**7. 打包发布新版本**

- 更新版本号（`mygo.json` 或代码中的版本常量）
- 用 `go tool mygo build` 打包 `.dmg`
- 在 GitHub Releases 发布新版本
- 更新 README 中的 Install 说明

### 注意事项

| 问题 | 处理方式 |
|------|---------|
| Vercel 冷启动 | Serverless 函数空闲后会休眠，第一次请求稍慢（1-2 秒），这是正常的 |
| Neon 冷启动 | 同上，空闲 5 分钟后 Neon 会暂停，第一次查询慢 |
| 两个冷启动叠加 | 最坏情况下首次请求会慢 3-4 秒，可以在设置页面加载时后台预热 |
| 私钥格式 | Vercel 环境变量不支持多行，存储时把 `\n` 替换为 `\\n`，读取时再还原 |
| Webhook 失败重试 | 支付宝会重试 Webhook（通知后 1 分钟、5 分钟、10 分钟...），设计要幂等 |
| HTTPS 强制 | Vercel 默认 HTTPS，客户端请求不要用 http:// |

### 验收标准

- [ ] `https://your-domain.vercel.app/health` 返回 200
- [ ] 完整注册登录流程在生产环境可以走通
- [ ] VibePay 沙箱支付在生产环境可以走通
- [ ] Webhook 回调地址在 VibePay 控制台验证通过
- [ ] 新版本 DMG 打包完成，安装后 API 指向生产环境

---

## 成本估算

### 启动阶段（0-100 用户）

| 服务 | 费用 | 备注 |
|------|------|------|
| Neon PostgreSQL | $0 | 免费套餐 0.5GB |
| Resend | $0 | 免费套餐每月 3000 封 |
| Vercel | $0 | Hobby 套餐免费 |
| VibePay | 按成交收手续费 | 无固定月费 |
| **合计** | **$0/月** | |

### 增长阶段（100-1000 用户）

| 服务 | 费用 | 备注 |
|------|------|------|
| Neon PostgreSQL | ~$20/月 | Pro 套餐 |
| Resend | ~$20/月 | 超出免费额度后 |
| Vercel | $20/月 | Pro 套餐 |
| VibePay | 按成交收手续费 | 无固定月费 |
| **合计** | **~$60/月** | |

---

## 安全注意事项

### Token 安全
- JWT token 存储在 macOS Keychain 中，不要存在普通文件里
- JWT 有效期设为 30 天，到期后需要重新登录
- 密钥（JWT_SECRET）至少 32 位随机字符串，定期轮换

### 防篡改
- 客户端试用期状态每 24 小时必须联网同步一次
- 服务器以自己的时间为准，不信任客户端传来的时间
- SQLite 数据库文件可以被用户修改，核心授权状态必须以服务器为准

### 支付安全
- Webhook 必须验证支付宝 RSA2 签名
- 私钥不能提交到 Git（加入 `.gitignore`）
- 订单处理要有幂等性，防止重复激活

### API 安全
- 所有业务接口都需要 JWT 认证
- 验证码接口要有频率限制（防暴力枚举）
- 使用 HTTPS（Vercel 默认提供）

### 数据隐私
- 本地 SQLite 只存任务数据，不存支付信息
- 服务器只存邮箱和授权状态，不存任务内容
- 支付信息（金额、交易号）由 VibePay/支付宝保管

---

## 常见问题

**Q: 用户修改本地时间能延长试用期吗？**
A: 不能。客户端每 24 小时必须联网同步一次，服务器以自己的时间为准。如果用户断网超过 24 小时且本地时间被改过，下次联网时会立刻同步真实状态。

**Q: 用户卸载重装，试用期会重置吗？**
A: 不会。试用期和邮箱账户绑定，存在服务器上。重装后用同一个邮箱登录，试用状态不变。

**Q: 支付宝没有账号的用户怎么支付？**
A: 支付宝网页支付支持扫码登录支付，不一定要有 PC 版支付宝，手机有支付宝 App 就行。这是国内用户的通用方案。

**Q: 如果 Vercel 或 Neon 宕机怎么办？**
A: 付费用户 7 天内离线可用（缓存授权状态）。试用用户 24 小时内离线可用。超出缓存期后会提示"无法连接服务器，请检查网络"，但不会立即锁定。

**Q: 用户如何确认自己已购买？**
A: 设置页面会显示"✓ 已购买永久版"和购买日期。同时支付宝会发支付成功的系统通知。

**Q: 以后想换支付平台怎么办？**
A: 后端的支付逻辑封装在 `server/services/vibepay.go` 中，更换时只需实现相同接口的新服务文件，不影响其他代码。

---

## 附录

### A. 参考文档

- [VibePay 官方文档](https://aipay.alipay.com/docs/vibe-pay.html)
- [Neon PostgreSQL 文档](https://neon.tech/docs)
- [Resend Go SDK](https://resend.com/go)
- [Vercel Go Runtime](https://vercel.com/docs/functions/runtimes/go)

### B. 关键依赖

```
# 客户端
modernc.org/sqlite          # SQLite 驱动（纯 Go）
github.com/keybase/go-keychain  # macOS Keychain 存储

# 服务端
github.com/gin-gonic/gin    # HTTP 框架
github.com/lib/pq            # PostgreSQL 驱动
github.com/golang-jwt/jwt/v5 # JWT
github.com/resend/resend-go/v4  # Resend 邮件
```

### C. 开发环境准备

开始开发前，需要先注册以下账号：
1. [Neon](https://neon.tech) - 创建数据库
2. [Resend](https://resend.com) - 获取 API Key，验证发件域名
3. [VibePay](https://aipay.alipay.com) - 商家入驻（需要实名认证）
4. [Vercel](https://vercel.com) - 部署后端

---

**文档版本**: v3.0
**最后更新**: 2026-11-13
