# DiDa 更新与发布

当前发布目标为 Apple Silicon。v0.1.0 用户需要手动安装一次含更新器的版本。
开发构建和只读磁盘映像无法原地更新。测试时请把应用拷贝到可写的应用程序目录。

## 发布稳定版

1. 在 `mygo.json` 修改三段式版本号，在 `CHANGELOG.md` 增加同名二级标题。保持应用标识和更新公钥不变。
2. 提交代码，推送对应的 `vX.Y.Z` 标签。GitHub Actions 执行测试、MyGo 检查、Apple Silicon 打包和更新签名，上传到 GitHub Release 草稿。仅对可信提交打标签。不要对已发布的版本重复构建上传。
3. 验证草稿中的 DMG、清单和更新包后，将其发布为最新稳定版。首次发布后再用下一个更高版本测试正式客户端的更新提示和重启。
4. 在有 `Aliyun-server` SSH 配置和已登录 gh 的 Mac 上，从相同版本的项目根目录运行 `scripts/mirror-release.sh --publish`。这一步同步已发布的文件，不会重新构建。服务器登录密钥只在本机使用。
5. 检查 [国内清单](https://yohoia.cn/downloads/dida/latest/update-darwin-arm64.json) 与 [GitHub 清单](https://github.com/Yohoia/DiDa-todo/releases/latest/download/update-darwin-arm64.json) 版本一致。

国内源正常时优先读取国内清单。若漏做同步，客户端可能仍看到旧版本。下载按版本目录定位，旧目录应保留。清单请求失败、格式不符或文件连接失败时尝试 GitHub。下载中断或验签失败时需要重新检查。国内发布在服务器临时目录校验 SHA256，成功后原子切换 latest。相同版本内容不同或版本倒退会中止。修复已安装的错误版本需要发布更高版本。

## 本机验证

更新私钥保存在本机配置目录和仓库的 Actions Secret `MYGO_UPDATER_PRIVATE_KEY`。另做加密离线备份，切勿提交到仓库。MyGo 更新签名与 Apple Developer ID 签名、公证分别配置。当前构建使用 macOS 临时签名。

```sh
CGO_ENABLED=0 go test ./...
go tool mygo vet .
go test -race ./...
MYGO_UPDATER_PRIVATE_KEY="$(cat ~/.config/dida/mygo-update.key)" go tool mygo build -platform darwin/arm64 -o build/check
scripts/mirror-release.sh --check build/check/darwin-arm64
```

最后一条命令上传到服务器非公开临时目录，校验后清理，保留现有线上版本。
