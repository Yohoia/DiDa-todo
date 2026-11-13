# DiDa 账户服务

当前版本仅提供邮箱验证码登录与会话验证。支付功能已撤下，未来更换支付方式时再单独设计。待办、分组和设置保存在本机 SQLite，不上传到账户服务；登录凭证保存在 macOS 钥匙串。

首次验证邮箱时记录 7 天试用，同一邮箱重登不会重置。内测期间试用日期仅由服务记录，不在账户卡片展示，过期不会阻止已登录用户使用待办。会话令牌有效期为 30 天；最近成功验证后的 24 小时内可使用签名缓存离线恢复，之后需要联网验证。退出登录保留全部本地待办。

## 配置与运行

1. 复制 .env.example 为 .env，填写 DATABASE_URL、至少 32 字节随机的 JWT_SECRET、RESEND_API_KEY 和 RESEND_FROM。凭证文件不要提交或上传到部署包。
2. 在 server/ 执行 go run . -check-config，仅检查配置；随后执行 go run . 启动服务。GET /health 会检查数据库连接。
3. 仓库根目录设置 DIDA_API_URL=http://localhost:3000，再执行 go tool mygo dev 启动登录客户端。测试时设置独立的 DIDA_DATA_DIR。

源码构建不设置 API 地址时可直接运行本地清单。发布构建通过 MYGO_LDFLAGS 的 -X github.com/Yohoia/DiDa-todo/internal/app.defaultAPIURL 固定服务地址。

## 部署

现有登录测试项目为 dida-api-sandbox，服务地址为 https://dida-api-sandbox.vercel.app。部署目录为 server/，使用目录内的 vercel.json；显式指定该项目，避免意外新建项目。保留 DIDA_SANDBOX=1 或使用 -sandbox 可强制检查数据库 TLS 配置，这个兼容开关不再配置任何支付服务。

.vercelignore 排除真实环境变量文件和私钥，仅允许 .env.example。托管环境配置数据库、JWT 和邮件四项凭证。新数据库只创建用户、验证码与限流表；已有数据库的历史支付表和字段不做破坏性删除，运行中的代码不再读取或写入它们。

邮件发送失败时返回明确错误；验证码 5 分钟有效，发信至少间隔 1 分钟，连续错误会锁定验证。公开给其他用户前，需要使用自己的已验证发件域名。

## 验证

仓库根目录：CGO_ENABLED=0 go test ./...，go tool mygo vet .。

server/：go test ./...。配置 DIDA_TEST_DATABASE_URL 指向专用测试库后运行 go test ./... -count=1 可执行数据库集成测试。

集成测试会写入专用测试库，模拟邮件收件，不向邮件供应商发信。验证登录、重复验证码、限流、错误锁定、试用到期可用、令牌到期及已移除支付接口返回 404。

## 验证码邮件模板

邮件模板位于 service/email_assets/verification.html，随服务一起部署。使用内嵌的 DiDa 手写字标、可复制的验证码和中英文说明，并同时提供纯文本邮件。无需在 Resend 控制台另建模板。

在 server/ 下执行 DIDA_EMAIL_PREVIEW=/tmp/dida-email.html go test ./service -run TestEmailPreview -count=1，可生成包含示例验证码的本地预览。示例码不会建立真实登录会话。

Resend API 密钥保持 Sending access；更换时先创建同等权限的新密钥，同步本地 .env 和 dida-api-sandbox 的 Production/Preview 环境，重新部署并验证发信后再撤销旧密钥。不要将真实密钥写入模板、源码或聊天。
