# ClashKit

[MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) 的 gomobile 桥接，为
[VolitiOS](https://github.com/andforce/VolitiOS) 的 NetworkExtension 隧道扩展导出 C 函数
（gomobile ObjC 前缀 = 包名 `clashKit` 首字母大写 = `ClashKit`）：

| 导出符号 | 作用 |
|---|---|
| `ClashKitSetHomeDir(NSString*)` | 设 mihomo home 目录（MMDB / geosite / cache） |
| `ClashKitSetMemoryLimit(BOOL)` | 收紧 Go 堆（`SetGCPercent(10)` + `SetMemoryLimit(48MiB)` + 周期 `FreeOSMemory`），治 NE 扩展 ~50MB jetsam |
| `ClashKitSetup(NSString*, NSError**)` | 加载合并后的 YAML 并启动（`hub.Parse`） |
| `ClashKitStart()` / `ClashKitStop()` | 预留 / 关停 |

## 依赖

`go.mod` 用 `replace` 指向本地 `../mihomo`（MetaCubeX/mihomo，需带 `tun.file-descriptor`
支持的分支）。clone 后须保证 `../mihomo` 存在。

## 编译（iOS xcframework）

gomobile 装在 `~/go/bin`（若不在 PATH 先 export）：

```bash
export PATH="$HOME/go/bin:$PATH"
gomobile bind -target ios,iossimulator -trimpath -tags with_gvisor -ldflags="-s -w" \
  -o ClashKit.xcframework .
```

三个硬约束：

- **必须带 `-tags with_gvisor`**：否则 iOS NE 下 TUN 起不来、连上 VPN 全网断。
  验证 `strings <二进制> | grep -c gvisor/pkg/tcpip` 应为数千。
- **`-o` 的 basename 决定 framework 名**，必须是 `ClashKit.xcframework`
  （写成别的如 `ClashKit-mem` 会得到 framework 名 `ClashKit-Mem`，VolitiOS 侧 dlopen 找不到）。
- 产物是 gomobile **静态库**（c-archive）。VolitiOS 运行时用 `dlopen` 按需加载核心，
  需先逐 slice `clang -dynamiclib -force_load` 重链成动态库（参考 VolitiOS
  `scripts/repack_dynamic_xcframeworks.sh`），再覆盖 VolitiOS `Vendor/ClashKit.xcframework`。

> `ClashKit.xcframework` 是编译产物，不入库（见 `.gitignore`）。
