# zigclub — zigclub桌面客户端桌面客户端

基于 **Wails v3** 的纯远程壳桌面应用（由 [heph](https://github.com/) 生成）：主窗口直接加载 [https://igateway.top/zig-club/](https://igateway.top/zig-club/)，无嵌入前端、无本地业务逻辑。

## 功能特性

- 主窗口加载远程站点（WebView2），默认 1440x900，最小 800x600
- 关窗不退出：隐藏到系统托盘常驻，托盘右键菜单支持"显示主窗口 / 在浏览器打开 / 退出"
- 单实例：二次启动唤回首实例窗口
- 固定 WebView2 用户数据目录（`%APPDATA%\zigclub\webview2`），保留站点登录态
- go-winres 嵌入应用图标（exe / 任务栏 / 标题栏）

## 一键打包

```powershell
.\build.ps1          # 或 npm run package
# 产出 bin\zigclub.exe
```

首次构建自动：生成图标（`scripts/icon.ps1`，可用 `scripts/icon.png` 自定义）→ 安装 go-winres（如缺失）→ 生成 `.syso` 资源 → Go 编译。

## 开发调试

```powershell
npm run dev          # go run .（无窗口参数，可见控制台输出）
npm run vet          # go vet ./...
npm run start        # 启动已构建的 exe
```

调试版（可开 WebView2 devtools，右键检查）：

```powershell
go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin\zigclub-debug.exe .
```

## 目录结构

```
zigclub/
├── main.go               # 入口
├── desktop/app.go        # 窗口 + 托盘 + 单实例 + 关窗隐藏
├── desktop/assets/       # 应用图标（icon.ps1 生成，不入库）
├── scripts/icon.ps1      # 图标生成（icon.png 优先，缺省内置默认图形）
├── build.ps1             # 一键打包脚本
└── package.json          # npm 脚本入口
```

## 发布

GitHub Actions 自动编译：push main 触发构建验证（artifact 14 天），打 `v*` tag 自动创建 Release 附带 exe：

```powershell
git tag v1.0.0
git push origin v1.0.0
```

仅支持 Windows（WebView2 运行时，Win11 自带）。
