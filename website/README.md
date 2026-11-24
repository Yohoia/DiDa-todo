# DiDa 官网（website/）

DiDa 的落地页：单个 `index.html` + 本地资源，零依赖、无构建，可直接静态托管。

## 结构

- `index.html` —— 页面本体（内联 CSS / JS）
- `assets/` —— 界面截图、App 图标、字体（Great Vibes / JetBrains Mono）
- `nginx.conf` —— 服务器部署参考（`dida.yohoia.cn`，80/443 + 证书 + dmg 下载头）
- `downloads/` —— 安装包目录，**不提交进 git**（见下）

## 本地预览

直接双击 `index.html`，或在本目录运行：

```sh
python3 -m http.server 8000
# 访问 http://localhost:8000
```

## 安装包

`downloads/` 已加入 `.gitignore`。要本地生成并放入：

```sh
cd ../..                      # 回到仓库根
go tool mygo build            # 产出 build/darwin-arm64/dida-0.1.0-arm64.dmg
mkdir -p website/downloads
cp build/darwin-arm64/dida-0.1.0-arm64.dmg website/downloads/
```

部署到服务器时把整个 `website/` 传上去，并把构建出的 dmg 放回 `website/downloads/` 即可。

## 界面截图

`assets/` 里的四张界面截图由视图测试以 4× 渲染（1520×2240）。重新生成时把
`internal/app/screenshots_test.go` 里的 `tt.SetScale(2)` 临时改为 `4`、`r = 48` 改为 `96`：

```sh
DIDA_SCREENSHOTS=1 CGO_ENABLED=0 go test ./internal/app -run TestScreenshots -count=1
```
