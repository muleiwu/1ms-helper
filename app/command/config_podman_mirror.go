/*
Package command 实现所有的命令行命令

ConfigPodmanMirror 命令提供 Podman 镜像加速配置功能
根据运行平台路由到对应的平台实现
*/

package command

import (
	"runtime"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/darwin"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

// ConfigPodmanMirror Podman 镜像配置命令结构体
type ConfigPodmanMirror struct{}

// GetUse 返回命令使用标识符
func (receiver ConfigPodmanMirror) GetUse() string {
	return "config:podman:mirror"
}

// GetShort 返回命令简短描述
func (receiver ConfigPodmanMirror) GetShort() string {
	return "配置Podman镜像加速"
}

// GetLong 返回命令详细描述
func (receiver ConfigPodmanMirror) GetLong() string {
	return `配置Podman镜像加速

此命令将为 Podman 配置毫秒镜像加速服务，提升容器镜像拉取速度。

支持的平台：
- Linux: 配置 /etc/containers/registries.conf 或 ~/.config/containers/registries.conf
- macOS: 配置 Podman Machine 的 registries.conf

使用示例：
  1ms-helper config:podman:mirror`
}

// Run 执行 Podman 镜像配置命令
func (receiver ConfigPodmanMirror) Run(cmd *cobra.Command, args []string) {
	// 检查 Podman 是否安装
	podmanUtils := utils.PodmanUtils{}
	if !podmanUtils.DetectPodmanInstalled() {
		color.Error.Println("Podman 未安装，请先安装 Podman")
		color.Notice.Println("安装指南: https://podman.io/getting-started/installation")
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过 Podman 检查（用于 ConfigPodman 命令调用）
func (receiver ConfigPodmanMirror) runInternal(cmd *cobra.Command, args []string) {
	// 根据 runtime.GOOS 路由到对应平台实现
	switch runtime.GOOS {
	case "linux":
		linux.ConfigPodmanMirror{}.RunInternal(cmd, args)
	case "darwin":
		darwin.ConfigPodmanMirror{}.RunInternal(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
		color.Notice.Println("Podman 镜像配置目前仅支持 Linux 和 macOS 平台")
	}
}
