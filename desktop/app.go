// Package desktop — Wails v3 桌面壳：主窗口加载 zigclub站点（纯远程壳，无嵌入前端），
// 关窗隐藏、托盘常驻、单实例。
package desktop

import (
	_ "embed" // //go:embed 打包托盘图标到 []byte，只需空白导入
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// 站点地址：zigclub桌面客户端（外部托管，本应用仅作桌面壳）。
const siteURL = "https://igateway.top/zig-club/"

//go:embed assets/icon.ico
var iconBytes []byte

// Run 编排生命周期：Wails 应用（单实例 + 托盘 + 外部站点窗口）→ 阻塞至退出。
// 关窗被拦截转为隐藏（托盘常驻）；"退出"走 app.Quit() 直接销毁应用。
func Run() error {
	// 先声明窗口：单实例回调闭包引用 win。回调只在二次启动时触发
	// （此刻首实例早已赋值 win），nil 保护仅为编译与防御。
	var win *application.WebviewWindow

	app := application.New(application.Options{
		Name:        "zigclub",
		Description: "zigclub桌面客户端",
		Windows: application.WindowsOptions{
			// 固定 WebView2 用户数据目录：与可执行文件名/路径解耦，
			// 保留站点登录态，避免 go run ↔ 打包 exe
			// 各自落到不同的默认目录、登录态互相丢失。
			WebviewUserDataPath: webview2UserDataPath(),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.zigclub.desktop",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if win != nil {
					win.Show()
					win.Focus()
				}
			},
		},
	})

	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "zigclub",
		Width:     1440,
		Height:    900,
		MinWidth:  800,
		MinHeight: 600,
		// 外部绝对 URL：Wails 的 GetStartURL 对绝对地址原样返回，
		// Windows 侧直接 chromium.Navigate，无需嵌入任何前端资源。
		URL: siteURL,
	})

	// 关窗 = 隐藏到托盘（取消默认关闭行为后自行 Hide）。
	// 必须用 RegisterHook：hook 同步先于 listeners 执行，Cancel 后内置关闭行为不再触发；
	// OnWindowEvent 的 listener 是并发跑的，Cancel 会与内置关闭行为竞态导致窗口真被销毁。
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		win.Hide()
	})

	tray := app.SystemTray.New()
	tray.SetIcon(iconBytes)
	tray.SetTooltip("zigclub")
	// 托盘右键菜单不用 tray.SetMenu：Wails 默认按 Shell_NotifyIconGetRect 定位，
	// 图标在 Win11「隐藏图标」溢出区时拿到的是飞出窗坐标，菜单会贴在屏幕底部。
	// 改为主窗口 OpenContextMenu 路径，内部 ShowAtCursor() 始终在鼠标处弹出。
	trayMenu := app.ContextMenu.New()
	trayMenu.Add("显示主窗口").OnClick(func(*application.Context) {
		win.Show()
		win.Focus()
	})
	trayMenu.Add("在浏览器打开").OnClick(func(*application.Context) {
		openInDefaultBrowser(siteURL)
	})
	trayMenu.AddSeparator()
	trayMenu.Add("退出").OnClick(func(*application.Context) {
		app.Quit()
	})
	app.ContextMenu.Add("tray", trayMenu)
	tray.OnRightClick(func() {
		win.OpenContextMenu(&application.ContextMenuData{Id: "tray"})
	})
	// 左键单击直接唤回主窗口（不弹菜单），与单实例二次启动同一路径
	tray.OnClick(func() {
		win.Show()
		win.Focus()
	})

	return app.Run()
}

// openInDefaultBrowser 用系统协议处理器在默认浏览器打开 URL（零依赖）。
func openInDefaultBrowser(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// webview2UserDataPath 返回固定且专属的 WebView2 用户数据目录（与可执行文件名/路径无关）。
// 无法定位基准目录时返回空串，交由 Wails 使用默认目录。
func webview2UserDataPath() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.Getenv("AppData")
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, "zigclub", "webview2")
}
