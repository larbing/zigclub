# icon.ps1 — 生成 desktop/assets/icon.ico（go:embed 编译期必需）
# 优先级：scripts/icon.png（内置锻造默认图，可替换为自己的方形 ≤256px PNG）→ GDI+ 绘制简版图形兜底。
# ICO 容器采用单帧 PNG 嵌入（Windows Vista+ / go-winres 同机制）。
# 用法：pwsh -NoProfile -File scripts/icon.ps1
param()

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
Add-Type -AssemblyName System.Drawing

$root = Split-Path $PSScriptRoot -Parent
$pngPath = Join-Path $PSScriptRoot 'icon.png'
$assetDir = Join-Path $root 'desktop\assets'
New-Item -ItemType Directory -Force $assetDir | Out-Null

function Get-PngSize([byte[]]$png) {
    # 签名校验：非 PNG（文本模式损坏或 JPEG/WebP 改名）直接报错，避免读到荒诞尺寸
    $sig = [byte[]](0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A)
    if ($png.Length -lt 24) { throw 'icon.png 过小，不是有效 PNG' }
    for ($i = 0; $i -lt 8; $i++) {
        if ($png[$i] -ne $sig[$i]) { throw 'icon.png 不是有效 PNG（签名不符：可能被文本模式损坏，或为 JPEG/WebP 改名）' }
    }
    # PNG IHDR：宽高位于偏移 16/20，大端序
    $w = ([uint32]$png[16] -shl 24) -bor ([uint32]$png[17] -shl 16) -bor ([uint32]$png[18] -shl 8) -bor [uint32]$png[19]
    $h = ([uint32]$png[20] -shl 24) -bor ([uint32]$png[21] -shl 16) -bor ([uint32]$png[22] -shl 8) -bor [uint32]$png[23]
    return @{ W = $w; H = $h }
}

function New-DefaultIconPng {
    # 256px 透明画布：靛蓝渐变圆角方块 + 白色播放三角（中性图形，无品牌依赖）
    $bmp = New-Object System.Drawing.Bitmap 256, 256
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.SmoothingMode = 'AntiAlias'
    $g.Clear([System.Drawing.Color]::Transparent)

    $r = 56; $s = 20; $w = 256 - 2 * $s
    $path = New-Object System.Drawing.Drawing2D.GraphicsPath
    $path.AddArc($s, $s, 2 * $r, 2 * $r, 180, 90)
    $path.AddArc($s + $w - 2 * $r, $s, 2 * $r, 2 * $r, 270, 90)
    $path.AddArc($s + $w - 2 * $r, $s + $w - 2 * $r, 2 * $r, 2 * $r, 0, 90)
    $path.AddArc($s, $s + $w - 2 * $r, 2 * $r, 2 * $r, 90, 90)
    $path.CloseFigure()
    $brush = New-Object System.Drawing.Drawing2D.LinearGradientBrush(
        (New-Object System.Drawing.Point(0, 0)), (New-Object System.Drawing.Point(0, 256)),
        [System.Drawing.Color]::FromArgb(255, 86, 110, 180),
        [System.Drawing.Color]::FromArgb(255, 60, 82, 144))
    $g.FillPath($brush, $path)
    $path.Dispose(); $brush.Dispose()

    # 播放三角：几何居中略偏右（视觉修正）
    $pts = [System.Drawing.PointF[]]@(
        (New-Object System.Drawing.PointF(112, 84)),
        (New-Object System.Drawing.PointF(172, 128)),
        (New-Object System.Drawing.PointF(112, 172))
    )
    $g.FillPolygon([System.Drawing.Brushes]::White, $pts)
    $g.Dispose()

    $ms = New-Object IO.MemoryStream
    $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
    $bmp.Dispose()
    return ,$ms.ToArray()
}

function Write-Ico([byte[]]$srcPng, [string]$outPath) {
    $size = Get-PngSize $srcPng
    if ($size.W -ne $size.H) { throw "icon.png 必须为正方形，当前 $($size.W)x$($size.H)" }
    if ($size.W -gt 256) { throw "icon.png 尺寸需 ≤256px，当前 $($size.W)x$($size.H)" }

    # 多尺寸帧：Windows 小图标（标题栏 16px/任务栏 32px）取最接近档位，
    # 避免单 256 帧硬缩模糊；源尺寸以下的档不放大（避免糊）
    $sizes = @(@(16, 24, 32, 48, 64, 128, 256) | Where-Object { $_ -le $size.W })
    if (-not $sizes) { $sizes = @($size.W) }

    $srcImg = [System.Drawing.Image]::FromStream((New-Object IO.MemoryStream (,$srcPng)))
    $frames = @()
    foreach ($s in $sizes) {
        $bmp = New-Object System.Drawing.Bitmap $s, $s
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        $g.InterpolationMode = 'HighQualityBicubic'
        $g.SmoothingMode = 'HighQuality'
        $g.PixelOffsetMode = 'HighQuality'
        $g.DrawImage($srcImg, 0, 0, $s, $s)
        $g.Dispose()
        $ms = New-Object IO.MemoryStream
        $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
        $bmp.Dispose()
        $frames += ,$ms.ToArray()
    }
    $srcImg.Dispose()

    # ICO 容器：ICONDIR + N×ICONDIRENTRY + 各帧（PNG 嵌入，256 槽位写 0）
    $ms = New-Object IO.MemoryStream
    $bw = New-Object IO.BinaryWriter($ms)
    $bw.Write([uint16]0); $bw.Write([uint16]1); $bw.Write([uint16]$frames.Count)
    $offset = 6 + 16 * $frames.Count
    for ($i = 0; $i -lt $frames.Count; $i++) {
        $slot = if ($sizes[$i] -ge 256) { 0 } else { $sizes[$i] }
        $bw.Write([byte]$slot); $bw.Write([byte]$slot)     # width/height
        $bw.Write([byte]0); $bw.Write([byte]0)             # 调色板色数 / reserved
        $bw.Write([uint16]1); $bw.Write([uint16]32)        # planes / bpp
        $bw.Write([uint32]$frames[$i].Length); $bw.Write([uint32]$offset)
        $offset += $frames[$i].Length
    }
    foreach ($f in $frames) { $bw.Write($f) }
    $bw.Flush()
    [IO.File]::WriteAllBytes($outPath, $ms.ToArray())
    $bw.Dispose()
    Write-Host "   帧尺寸: $($sizes -join '/')"
}

if (Test-Path $pngPath) {
    Write-Host '>> 使用 scripts/icon.png 生成图标...'
    $png = [IO.File]::ReadAllBytes($pngPath)
} else {
    Write-Host '>> 绘制兜底图标（scripts/icon.png 不存在）...'
    $png = New-DefaultIconPng
}

$outPath = Join-Path $assetDir 'icon.ico'
Write-Ico $png $outPath
Write-Host ">> 生成: desktop\assets\icon.ico ($([math]::Round((Get-Item $outPath).Length/1KB)) KB)"
