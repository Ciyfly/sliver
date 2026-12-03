package assets

import (
	"os"
	"strings"
)

// assetPlatformsEnvVar 限定资产生成只打包哪些平台，逗号分隔的 "os/arch" 列表，例如：
//
//	SLIVER_ASSET_PLATFORMS=linux/amd64
//
// 未设置时不改变上游行为（六个平台全打包）。
//
// 用途（gatling-pro 部署环境）：zig 的社区镜像源（ziglang.org 的 community-mirrors 列表）
// 在本网络内全部不可用或超时，无法为 darwin / windows 拉取 zig 包，资产生成会卡死。
// 而服务端运行时**只解包宿主平台那一份**（见 server/assets/assets-helpers.go：
// path.Join("fs", runtime.GOOS, runtime.GOARCH, ...)），且实测单份 linux/amd64 工具链即可
// 交叉编译出 linux/arm64、windows/amd64 的 implant（executable / shared / shellcode 全格式通过）。
// 因此只为容器目标平台打包，产物与上游一致，只是不再内嵌本部署用不到的其它平台资产。
const assetPlatformsEnvVar = "SLIVER_ASSET_PLATFORMS"

// platformSelected 判断 os/arch 是否在 SLIVER_ASSET_PLATFORMS 白名单内（未设置则全选）。
func platformSelected(goos, goarch string) bool {
	raw := strings.TrimSpace(os.Getenv(assetPlatformsEnvVar))
	if raw == "" {
		return true
	}
	want := goos + "/" + goarch
	for _, p := range strings.Split(raw, ",") {
		if strings.TrimSpace(p) == want {
			return true
		}
	}
	return false
}

// existingNonEmpty 报告目标文件是否已存在且非空 —— 用于跳过重复下载（慢速源上尤其重要）。
func existingNonEmpty(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Size() > 0
}
