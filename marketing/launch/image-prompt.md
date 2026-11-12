# 背景生成记录

工具：内置 imagegen，生成模式，无参考图。背景与真实产品 UI 分开制作，中文、英文文案均由代码排版，避免生成文字变形。

## 完整提示词

Use case: ads-marketing. Generate a background-only asset for DiDa, a minimal macOS frosted-glass to-do app. No text, no lettering, no logo, no UI, no devices, no windows, no product objects. Landscape 3:2 composition suitable for cropping portrait and landscape. Quiet premium desktop wallpaper, warm ivory central negative space, extremely soft out-of-focus translucent light passing through frosted glass. Large broad organic washes of pale sage at lower left, muted peach at upper right, subtle dusty lavender near bottom. Tactile ground-glass diffusion, delicate natural light, sophisticated restrained palette with low saturation. Keep center very light, calm and uniform so a real app screenshot can be composited later. No sharp edges, no visible glass pane outlines, no shiny chrome, no neon, no dark vignette, no grain, no bokeh dots. The material feeling comes from the light diffusion and blurred color, minimal editorial design.

## 最终合成

小红书 1080×1440 四张，X 1600×1000 两张。主体使用当前应用原生 UI 的透明渲染结果，标题用系统中文字体，品牌字使用产品随附的 Great Vibes 字体。排版源文件为 `scripts/render.swift`。
