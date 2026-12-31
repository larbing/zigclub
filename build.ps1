# build.ps1 — 一键构建 zigclub.exe（图标 → go-winres → Go 编译）
# 用法：.\build.ps1
# 调试技巧：手动 `go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin\zigclub-debug.exe .`
# （不带 -tags production）可得可开 devtools（右键检查）的调试版。
param()

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

# 1. 图标：icon.ico 缺失时由 tools/mkicon（纯 Go）生成：scripts/icon.png 优先，
# 缺省绘制兜底图形；go:embed assets/icon.ico 编译期必需
if (-not (Test-Path 'desktop\assets\icon.ico')) {
    Write-Host '>> 生成应用图标...'
    go run ./tools/mkicon
}

# 2. go-winres 生成 .syso：图标需同时写入资源 ID 1（exe/任务栏图标）与 ID 3
# （Wails v3 标题栏图标，见 webview_window_windows.go 的 NewIconFromResource(..., 3)）。
# go-winres simply 只写 ID 1，故改用 winres.json + make。
# json 内的路径相对 json 所在目录解析，故把 ico 复制到同目录引用。
if (-not (Test-Path (Join-Path (go env GOPATH) 'bin\go-winres.exe'))) {
    Write-Host '>> 安装 go-winres...'
    go install github.com/tc-hib/go-winres@latest
}
$winres = Join-Path (go env GOPATH) 'bin\go-winres.exe'
$winresDir = Join-Path $env:TEMP 'zigclub-winres'
New-Item -ItemType Directory -Force $winresDir | Out-Null
Copy-Item 'desktop\assets\icon.ico' $winresDir -Force
@'
{
  "RT_GROUP_ICON": {
    "#1": { "0000": "icon.ico" },
    "#3": { "0000": "icon.ico" }
  }
}
'@ | Set-Content (Join-Path $winresDir 'winres.json') -Encoding UTF8
& $winres make --in (Join-Path $winresDir 'winres.json') --out rsrc --arch amd64

# 3. Go 编译（-tags production：免疫环境中残留的 FRONTEND_DEVSERVER_URL，关闭 devtools）
$ldflags = '-s -w -H=windowsgui'
Write-Host '>> go build...'
New-Item -ItemType Directory -Force bin | Out-Null
go build -tags production -trimpath -ldflags $ldflags -o bin\zigclub.exe .

Write-Host ">> 完成: bin\zigclub.exe ($([math]::Round((Get-Item bin\zigclub.exe).Length/1MB, 1)) MB)"
