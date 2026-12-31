<div align="center">

# ZigClub 桌面客户端

**网站转桌面应用 · Windows 原生壳 · WebView2 驱动 · 免安装绿色版**

[![Windows 10/11](https://img.shields.io/badge/Windows-10%20%7C%2011%20x64-0078D4?logo=windows&logoColor=white)](#%E2%9D%93%E5%B8%B8%E8%A7%81%E9%97%AE%E9%A2%98)
[![Wails v3](https://img.shields.io/badge/Wails-v3-BB4C51?logo=wails&logoColor=white)](https://v3alpha.wails.io/)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![WebView2](https://img.shields.io/badge/WebView2-Evergreen-5C2D91?logo=microsoftedge&logoColor=white)](https://developer.microsoft.com/microsoft-edge/webview2/)

[在线体验 ZigClub](https://igateway.top/zig-club/) · [一键打包](#-一键打包) · [常见问题](#-常见问题)

</div>

---

## 这是什么

ZigClub Desktop 把 [ZigClub 棋牌游戏门户](https://igateway.top/zig-club/) 变成一个真正的 **Windows 桌面应用**：从任务栏 / 开始菜单直接打开，关窗后驻留系统托盘，二次启动自动唤回窗口——像本地软件一样玩棋牌，而不是多开一个浏览器标签页。

基于 **Wails v3** 纯远程壳架构（由 [heph](https://github.com/larbing/heph) 脚手架生成）：主窗口直接加载站点，无嵌入前端、无本地业务逻辑，安装包仅 ~10 MB。

## 🎲 关于 ZigClub

[ZigClub](https://igateway.top/zig-club/) 是一个**经典棋牌游戏门户**，开箱即玩、无需注册：

- 🎴 **20 款经典棋牌**：麻将、斗地主、象棋、五子棋、双扣等，即点即玩
- 🎯 **真实对局**：多数游戏已支持一键开局，直达可玩的在线对局房间
- 📖 **规则百科**：每款游戏配备沉浸式详情页，新手也能快速上手
- 🔍 **快速找局**：分类筛选、搜索，以及「手气不错」随机来一局
- 🌐 **中英双语**：中文站 + 英文站（`/en/`）

## ✨ 功能特性

| 特性 | 说明 |
|------|------|
| 🪟 原生窗口 | WebView2 渲染远程站点，默认 1440×900，最小 800×600 |
| 📌 托盘常驻 | 关窗不退出，隐藏到系统托盘；右键菜单支持"显示主窗口 / 在浏览器打开 / 退出" |
| 🔁 单实例 | 二次启动唤回首实例窗口，杜绝多开 |
| 🔐 登录态保留 | 固定 WebView2 用户数据目录（`%APPDATA%\zigclub\webview2`），站点登录状态持久保存 |
| 🖼️ 应用图标 | winres 资源嵌入，exe / 任务栏 / 标题栏全场景多尺寸高清图标 |
| 📦 一键打包 | `npm run package` 产出绿色单文件 exe，无需安装器 |

## 🚀 一键打包

```powershell
npm run package       # 或 go run ./tools/build
# 产出 bin\zigclub.exe
```

首次构建自动完成：生成应用图标（`scripts/icon.png` → 多尺寸 ICO）→ 生成 `.syso` 资源（`tc-hib/winres` 纯 Go）→ Go 编译，全部由 `tools/build` 编排，增量构建、无 pwsh 与外部工具依赖。

## 🛠️ 开发调试

```powershell
npm run dev          # go run .（无窗口参数，可见控制台输出）
npm run vet          # go vet ./...
npm run start        # 启动已构建的 exe
```

调试版（可开 WebView2 devtools，右键检查）：

```powershell
go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin\zigclub-debug.exe .
```

## 📁 目录结构

```
zigclub/
├── main.go               # 入口
├── desktop/app.go        # 窗口 + 托盘 + 单实例 + 关窗隐藏
├── desktop/assets/       # 应用图标（mkicon 生成，不入库）
├── tools/mkicon/         # 图标生成器（纯 Go：icon.png → 多尺寸高清 ICO）
├── tools/build/          # 一键构建器（图标 → syso → go build，替代 build.ps1）
├── scripts/icon.png      # 图标源图（可替换为自定义方形 ≤256px PNG）
└── package.json          # npm 脚本入口
```

## 🏷️ 发布

GitHub Actions 自动编译：push main 触发构建验证（artifact 保留 14 天），打 `v*` tag 自动创建 Release 附带 exe：

```powershell
git tag v1.0.0
git push origin v1.0.0
```

## ❓ 常见问题

**和直接用浏览器打开有什么区别？**
独立窗口 + 独立进程，任务栏直达；关窗驻留托盘不丢会话；单实例防止重复打开；不与浏览器标签页、扩展、缓存互相干扰。

**支持哪些系统？**
仅 Windows。依赖 WebView2 运行时（Win11 自带，Win10 若缺失会自动引导安装）。

**数据（登录态）存在哪里？**
`%APPDATA%\zigclub\webview2`——删除该目录即完全重置应用数据。

---

<div align="center">

由 [heph](https://github.com/larbing/heph) 生成 · 网站链接 → 桌面应用，一条命令

</div>
