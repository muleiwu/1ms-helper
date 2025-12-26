/*
Package command 实现所有的命令行命令

ConfigPodmanAccount 命令提供 Podman 账户认证配置功能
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

// ConfigPodmanAccount Podman 账户配置命令结构体
type ConfigPodmanAccount struct{}

// GetUse 返回命令使用标识符
func (receiver ConfigPodmanAccount) GetUse() string {
	return "config:podman:account"
}

// GetShort 返回命令简短描述
func (receiver ConfigPodmanAccount) GetShort() string {
	return "配置Podman账号"
}

// GetLong 返回命令详细描述
func (receiver ConfigPodmanAccount) GetLong() string {
	return `配置Podman账号

此命令将为 Podman 配置毫秒镜像加速服务的账户认证信息。

支持的平台：
- Linux: 配置 ~/.config/containers/auth.json 或 /run/containers/$UID/auth.json
- macOS: 配置 Podman Machine 的 auth.json

使用示例：
  1ms-helper config:podman:account`
}

// Run 执行 Podman 账户配置命令
func (receiver ConfigPodmanAccount) Run(cmd *cobra.Command, args []string) {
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
func (receiver ConfigPodmanAccount) runInternal(cmd *cobra.Command, args []string) {
	// 根据 runtime.GOOS 路由到对应平台实现
	switch runtime.GOOS {
	case "linux":
		linux.ConfigPodmanAccount{}.RunInternal(cmd, args)
	case "darwin":
		darwin.ConfigPodmanAccount{}.RunInternal(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
		color.Notice.Println("Podman 账户配置目前仅支持 Linux 和 macOS 平台")
	}
}
