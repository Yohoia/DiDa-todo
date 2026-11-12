# DiDa 社交发布素材

本套素材围绕磨砂质感、简约桌面和轻巧操作制作，未发布到任何平台。

## 直接使用

- `xiaohongshu/01-cover.png` 至 `04-ball.png`：1080×1440，四张小红书配图，按编号发布。
- `x/01-launch-en.png`：1600×1000，英文 X 首发图。
- `x/02-launch-zh.png`：1600×1000，中文 X 首发图。
- `文案与发布建议.md`：推荐首发稿、标题备选、后续帖、短句和发布建议。
- `视频评估.md`：15 秒分镜、制作路径、注意事项；已制作的两个视频版本见下方。
- `preview.png`：全套预览，不作为单张发布图。

图片中的界面来自当前项目原生 UI 测试器，使用演示任务，并非对用户桌面的录屏。磨砂背景为 AI 生成的展示素材，原生系统玻璃的实机效果会随壁纸和系统版本变化。

## 视频

- `video/DiDa-demo-xiaohongshu.mp4`：15 秒，1080×1440，30 fps，中文字幕，无配乐。
- `video/DiDa-demo-X.mp4`：15 秒，1600×1000，30 fps，中文字幕，无配乐，适合中文 X 帖。
- `video/frame-*.png` 与 `video/x-frame-*.png`：关键帧，供检查或选封面。
- 视频为当前原生 UI 代码生成的演示动画，磨砂背景与窗口收起转场为后期合成，并非系统玻璃实机录屏。

## 素材与复现

- `assets/frosted-background.png`：使用内置 imagegen 工具生成，完整提示词见 `image-prompt.md`。
- `assets/ui-*.png`：应用原生界面的透明 PNG，用于准确保留文字与控件。
- `scripts/render.swift`：用 macOS AppKit 排版和导出图片；不依赖网页或额外 Python 包。
- `scripts/capture_test.go.txt`：用于捕获本次演示界面的源码存档；扩展名为 `.txt`，不参与应用编译。

在仓库根目录重新导出排版：

```sh
swift marketing/launch/scripts/render.swift marketing/launch
```

如需从代码重新生成演示界面，可临时将捕获源码复制到测试包；完成后删除临时测试文件：

```sh
cp marketing/launch/scripts/capture_test.go.txt internal/app/marketing_capture_test.go
CGO_ENABLED=0 go test ./internal/app -run TestMarketingCapture -count=1
rm internal/app/marketing_capture_test.go
swift marketing/launch/scripts/render.swift marketing/launch
```

界面示例数据只在测试内存中创建，不修改实际待办数据。

重新生成视频（需要 ffmpeg 和 macOS Swift）：

```sh
cp marketing/launch/scripts/video_capture_test.go.txt internal/app/marketing_video_test.go
CGO_ENABLED=0 go test ./internal/app -run TestMarketingVideo -count=1
rm internal/app/marketing_video_test.go
swift marketing/launch/scripts/video.swift
swift marketing/launch/scripts/video.swift --landscape
```

中间帧在被 Git 忽略的 `build/marketing-video/` 中；视频、字幕与脚本在本目录中。
