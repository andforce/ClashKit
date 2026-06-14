// Package clashKit 是 MetaCubeX/mihomo 的 gomobile 桥接，为 VolitiOS Tunnel 扩展
// 导出 C 函数（gomobile ObjC 前缀 = 包名首字母大写 = "ClashKit"）：
//
//	ClashKitSetHomeDir(NSString*)            ← SetHomeDir
//	ClashKitSetMemoryLimit(BOOL)             ← SetMemoryLimit
//	ClashKitSetup(NSString*, NSError**)      ← Setup
//	ClashKitStart()                          ← Start
//	ClashKitStop()                           ← Stop
//
// 对应 VolitiOS Tunnel/Sources/CoreFrameworkLoader.swift MihomoHandle 的调用面。
// 配置 YAML 由 Swift 侧合并并注入 tun.file-descriptor（NE utun fd），mihomo
// 的 sing-tun system stack 直接接管该 fd，无需 gomobile 协议回调 openTun。
package clashKit

import (
	"math"
	"os"
	"runtime/debug"
	"sync"
	"time"

	"github.com/metacubex/mihomo/config"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
)

// SetHomeDir 设置 mihomo home 目录（MMDB / geosite / cache 落盘位置）。
// 必须在 Setup 之前调用。
func SetHomeDir(home string) {
	C.SetHomeDir(home)
}

var freeOSMemoryOnce sync.Once

// SetMemoryLimit 让 Go 运行时把堆压在 NE 扩展 ~50MB jetsam 上限内，对标 sing-box 的
// LibboxSetMemoryLimit（gomobile 导出为 ClashKitSetMemoryLimit(BOOL)，须在 Setup 前调一次）。
//
// 不调的话 mihomo 默认 GOGC=100 放任堆涨到存活量 2 倍；NE 扩展每次连接都是新进程、
// 内存上限仅 ~50MB，长跑必然贴顶被 jetsam 杀（VolitiOS 黑匣子实测：未限制的 mihomo
// 稳定 40MB、峰值冲到 48.7MB 被杀，而调了本函数的 sing-box 稳定在 20MB）。
//   - SetGCPercent(10)：堆一涨到存活 ×1.1 就触发 GC，把峰值压下来（主力手段）。
//   - SetMemoryLimit：软上限 28MiB——只限 Go 内存（不含 mmap(geoip)/系统部分），而 NE 扩展
//     ~40MB 就触发 jetsam，故软限须明显低于 40（实测 xray 用 env GOMEMLIMIT=28 → 稳 30MB；
//     48 够不着、到不了就先被 40 杀）。
//   - 周期 FreeOSMemory：Go 后台 scavenger 还内存给 OS 偏慢，而 jetsam 判定看的是
//     phys_footprint；定期把 GC 释放的内存立即归还，压住 footprint 不虚高。
func SetMemoryLimit(enabled bool) {
	if !enabled {
		debug.SetGCPercent(100)
		debug.SetMemoryLimit(math.MaxInt64)
		return
	}
	debug.SetGCPercent(10)
	debug.SetMemoryLimit(28 * 1024 * 1024)
	freeOSMemoryOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(20 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				debug.FreeOSMemory()
			}
		}()
	})
}

// Setup 加载 configPath 指向的完整 YAML 并启动 mihomo（listeners + tunnel + external-controller）。
// 与 mihomo main.go 的启动序列一致：SetConfig → config.Init → hub.Parse。
// hub.Parse 同步完成监听器启动后返回；调用方（Swift 侧）通过轮询代理端口确认就绪。
func Setup(configPath string) error {
	C.SetConfig(configPath)
	if err := config.Init(C.Path.HomeDir()); err != nil {
		return err
	}
	buf, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	return hub.Parse(buf)
}

// Start 预留：hub.Parse 已在 Setup 内完成启动，这里无事可做。
func Start() {}

// Stop 关停所有监听器与隧道（扩展进程随后会 exit(0)，此处仅尽力清理）。
func Stop() {
	executor.Shutdown()
}
