// build — 一键构建：图标（增量）→ Windows 资源 syso（增量）→ go build。
// 纯 Go 编排（替代 build.ps1，无 pwsh、无 go-winres 外部工具）：
// 图标由 internal/icon 从 scripts/icon.png 生成多尺寸 ICO，
// syso 由 tc-hib/winres 写出资源 ID 1（exe/任务栏图标）与 ID 3（Wails v3 标题栏图标）。
// 用法：go run ./tools/build [-debug]
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tc-hib/winres"

	"zigclub/internal/icon"
)

const (
	exeName   = "zigclub.exe"
	debugName = "zigclub-debug.exe"
	icoPath   = "desktop/assets/icon.ico"
	pngPath   = "scripts/icon.png"
	sysoPath  = "rsrc_windows_amd64.syso" // go build 按 GOOS/GOARCH 后缀自动链接
)

func main() {
	debug := flag.Bool("debug", false, "调试构建（-tags debug，含调试符号可开 devtools）")
	flag.Parse()

	// 1. 图标：缺失或比源图旧时生成（换 icon.png 后自动重生成）
	if stale(icoPath, pngPath) {
		fmt.Println(">> 生成应用图标...")
		if err := icon.Generate(icoPath, pngPath); err != nil {
			log.Fatal(err)
		}
	}

	// 2. syso：缺失或比 icon.ico 旧时生成（资源 ID 1 + ID 3，与旧 go-winres make 等效）
	if stale(sysoPath, icoPath) {
		fmt.Println(">> 生成 Windows 资源 (syso)...")
		if err := generateSyso(icoPath, sysoPath); err != nil {
			log.Fatal(err)
		}
	}

	// 3. Go 编译（production：免疫环境中残留的 FRONTEND_DEVSERVER_URL，关闭 devtools）
	out := filepath.Join("bin", exeName)
	args := []string{"build", "-tags", "production", "-trimpath",
		"-ldflags", "-s -w -H=windowsgui", "-o", out, "."}
	if *debug {
		out = filepath.Join("bin", debugName)
		args = []string{"build", "-tags", "debug", "-gcflags", "all=-N -l", "-o", out, "."}
	}
	fmt.Println(">> go build...")
	if err := os.MkdirAll("bin", 0o755); err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
	info, err := os.Stat(out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf(">> 完成: %s (%.1f MB)\n", filepath.ToSlash(out), float64(info.Size())/(1<<20))
}

// generateSyso 从 ICO 生成 COFF 资源对象（.syso）：
// SetIcon 内部写 RT_GROUP_ICON + 各尺寸 RT_ICON，WriteObject 按目标架构编码。
func generateSyso(icoPath, sysoPath string) error {
	f, err := os.Open(icoPath)
	if err != nil {
		return err
	}
	defer f.Close()
	ico, err := winres.LoadICO(f)
	if err != nil {
		return fmt.Errorf("解析 %s: %w", filepath.ToSlash(icoPath), err)
	}
	var rs winres.ResourceSet
	if err := rs.SetIcon(winres.ID(1), ico); err != nil { // exe/任务栏图标
		return err
	}
	if err := rs.SetIcon(winres.ID(3), ico); err != nil { // Wails v3 标题栏图标
		return err
	}
	var buf bytes.Buffer
	if err := rs.WriteObject(&buf, winres.ArchAMD64); err != nil {
		return err
	}
	return os.WriteFile(sysoPath, buf.Bytes(), 0o644)
}

// stale 目标缺失，或存在比它更年轻的源（源缺失时视为无需重建）。
func stale(target, src string) bool {
	ti, err := os.Stat(target)
	if err != nil {
		return true
	}
	si, err := os.Stat(src)
	if err != nil {
		return false
	}
	return si.ModTime().After(ti.ModTime())
}
