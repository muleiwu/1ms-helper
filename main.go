/*
1ms-helper - 毫秒镜像助手工具

用于快速配置毫秒镜像（1ms.run）Docker加速服务的命令行工具。
支持多平台（Linux、macOS、Windows、Synology）的Docker镜像仓库配置。

GitHub: https://github.com/mliev/1ms-helper
Website: https://1ms.run

Copyright (c) 2024 mliev
*/

package main

import "mliev.com/1ms-helper/cmd"

func main() {
	cmd.Cmd{}.Execute()
}
