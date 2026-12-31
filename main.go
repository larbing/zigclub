// main.go — zigclub桌面客户端入口：Wails v3 远程壳（托盘 + 外部站点窗口）。
package main

import (
	"fmt"
	"os"

	"zigclub/desktop"
)

func main() {
	if err := desktop.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
