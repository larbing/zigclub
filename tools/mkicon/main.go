// mkicon — 独立生成应用图标 desktop/assets/icon.ico（go:embed 编译期必需）。
// 核心实现在 internal/icon 包；一般无需手动调用——tools/build 在图标缺失/
// 过期时会自动生成。换 scripts/icon.png 后想立即重生成时使用。
// 用法：go run ./tools/mkicon
package main

import (
	"log"

	"zigclub/internal/icon"
)

func main() {
	if err := icon.Generate("desktop/assets/icon.ico", "scripts/icon.png"); err != nil {
		log.Fatal(err)
	}
}
