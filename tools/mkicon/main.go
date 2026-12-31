// mkicon — 生成 desktop/assets/icon.ico（go:embed 编译期必需），纯 Go 实现替代 icon.ps1：
// scripts/icon.png（方形 ≤256px PNG）→ 多尺寸帧（CatmullRom 缩放）→ 手写 ICO 容器；
// icon.png 缺失时绘制兜底图形（靛蓝渐变圆角方块 + 白色播放三角）。
// 用法：go run ./tools/mkicon（工作目录 = 项目根）
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

// ICO 帧档位：Windows 小图标（标题栏 16px/任务栏 32px）取最接近档位显示，
// 避免单 256 帧硬缩模糊；源尺寸以下的档不放大（避免糊）。
var frameSizes = []int{16, 24, 32, 48, 64, 128, 256}

func main() {
	outPath := filepath.Join("desktop", "assets", "icon.ico")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fatal(err)
	}

	var src image.Image
	if data, err := os.ReadFile(filepath.Join("scripts", "icon.png")); err == nil {
		src, err = decodeSquarePNG(data)
		if err != nil {
			fatal(fmt.Errorf("scripts/icon.png: %w", err))
		}
		fmt.Println("   使用 scripts/icon.png 生成图标...")
	} else {
		src = fallbackIcon()
		fmt.Println("   未找到 scripts/icon.png，绘制兜底图标（可后放 scripts/icon.png 自定义）...")
	}

	// 各档缩放 + PNG 编码
	var names []int
	var frames [][]byte
	sw := src.Bounds().Dx()
	for _, s := range frameSizes {
		if s > sw {
			continue
		}
		dst := image.NewRGBA(image.Rect(0, 0, s, s))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		buf := bytes.NewBuffer(nil)
		if err := png.Encode(buf, dst); err != nil {
			fatal(err)
		}
		names = append(names, s)
		frames = append(frames, buf.Bytes())
	}
	if len(frames) == 0 { // 源过小（<16px）：原样单帧
		buf := bytes.NewBuffer(nil)
		if err := png.Encode(buf, src); err != nil {
			fatal(err)
		}
		names, frames = []int{sw}, [][]byte{buf.Bytes()}
	}

	ico := buildIco(names, frames)
	if err := os.WriteFile(outPath, ico, 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("   帧尺寸: %v\n", names)
	fmt.Printf(">> 生成: desktop\\assets\\icon.ico (%d KB)\n", len(ico)/1024)
}

// decodeSquarePNG 校验 PNG（签名/方形/≤256）并解码。
func decodeSquarePNG(data []byte) (image.Image, error) {
	sig := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if len(data) < 24 || !bytes.Equal(data[:8], sig) {
		return nil, fmt.Errorf("不是有效 PNG（签名不符：可能被文本模式损坏，或为 JPEG/WebP 改名）")
	}
	w := int(binary.BigEndian.Uint32(data[16:20]))
	h := int(binary.BigEndian.Uint32(data[20:24]))
	if w != h {
		return nil, fmt.Errorf("必须为正方形，当前 %dx%d", w, h)
	}
	if w > 256 {
		return nil, fmt.Errorf("尺寸需 ≤256px，当前 %dx%d", w, h)
	}
	return png.Decode(bytes.NewReader(data))
}

// buildIco 组装多帧 ICO：ICONDIR + N×ICONDIRENTRY + 各帧（PNG 嵌入，256 槽位写 0）。
func buildIco(names []int, frames [][]byte) []byte {
	buf := bytes.NewBuffer(nil)
	u16 := func(v uint16) { _ = binary.Write(buf, binary.LittleEndian, v) }
	u32 := func(v uint32) { _ = binary.Write(buf, binary.LittleEndian, v) }
	u16(0) // reserved
	u16(1) // type: icon
	u16(uint16(len(frames)))
	offset := uint32(6 + 16*len(frames))
	for i, s := range names {
		slot := byte(s)
		if s >= 256 {
			slot = 0 // ICO 规范：256 用 0 表示
		}
		buf.WriteByte(slot) // width
		buf.WriteByte(slot) // height
		buf.WriteByte(0)    // 调色板色数
		buf.WriteByte(0)    // reserved
		u16(1)              // planes
		u16(32)             // bpp
		u32(uint32(len(frames[i])))
		u32(offset)
		offset += uint32(len(frames[i]))
	}
	for _, f := range frames {
		buf.Write(f)
	}
	return buf.Bytes()
}

// fallbackIcon 绘制兜底图标：靛蓝渐变圆角方块（边距 20/r=56，与旧 icon.ps1 同款）+ 白色播放三角。
func fallbackIcon() *image.RGBA {
	const size, margin, radius = 256, 20, 56
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	top := [3]uint8{86, 110, 180} // 渐变顶色
	bot := [3]uint8{60, 82, 144}  // 渐变底色
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if !inRoundedRect(x, y, margin, radius, size) {
				continue
			}
			t := float64(y) / float64(size-1)
			img.SetRGBA(x, y, color.RGBA{
				R: lerp(top[0], bot[0], t),
				G: lerp(top[1], bot[1], t),
				B: lerp(top[2], bot[2], t),
				A: 255,
			})
		}
	}
	// 播放三角：几何居中略偏右（视觉修正）
	tri := [3][2]float64{{112, 84}, {172, 128}, {112, 172}}
	for y := 84; y <= 172; y++ {
		for x := 104; x <= 180; x++ {
			if inTriangle(float64(x)+0.5, float64(y)+0.5, tri) {
				img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}
	return img
}

// inRoundedRect 圆角矩形内测试（SDF）：中心区直接过，四角做圆距判定。
func inRoundedRect(x, y, margin, r, size int) bool {
	half := size / 2
	ax := abs(x-half) - half + margin + r
	ay := abs(y-half) - half + margin + r
	if ax < 0 {
		ax = 0
	}
	if ay < 0 {
		ay = 0
	}
	return ax*ax+ay*ay <= r*r
}

// inTriangle 半平面法：点对三条边叉积同号即在内。
func inTriangle(px, py float64, t [3][2]float64) bool {
	d1 := cross(px, py, t[0], t[1])
	d2 := cross(px, py, t[1], t[2])
	d3 := cross(px, py, t[2], t[0])
	hasNeg := d1 < 0 || d2 < 0 || d3 < 0
	hasPos := d1 > 0 || d2 > 0 || d3 > 0
	return !(hasNeg && hasPos)
}

func cross(px, py float64, a, b [2]float64) float64 {
	return (px-a[0])*(b[1]-a[1]) - (py-a[1])*(b[0]-a[0])
}

func lerp(a, b uint8, t float64) uint8 {
	return uint8(float64(a) + (float64(b)-float64(a))*t)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
