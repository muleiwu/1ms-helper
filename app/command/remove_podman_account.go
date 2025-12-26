/*
Package command 实现所有的命令行命令

RemovePodmanAccount 命令提供 Podman 账户认证配置移除功能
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

// RemovePodmanAccount Podman 账户配置移除命令结构体
type RemovePodmanAccount struct{}

// GetUse 返回命令使用标识符
func (receiver RemovePodmanAccount) GetUse() string {
	return "remove:podman:account"
}

// GetShort 返回命令简短描述
func (receiver RemovePodmanAccount) GetShort() string {
	return "移除Podman账号配置"
}

// GetLong 返回命令详细描述
func (receiver RemovePodmanAccount) GetLong() string {
	return `移除Podman账号配置

此命令将从 Podman 配置中移除毫秒镜像加速服务的账户认证信息。
其他已配置的镜像仓库认证将被保留。

支持的平台：
- Linux: 修改 ~/.config/containers/auth.json 或 /run/containers/$UID/auth.json
- macOS: 修改 Podman Machine 的 auth.json

使用示例：
  1ms-helper remove:podman:account`
}

// Run 执行 Podman 账户配置移除命令
func (receiver RemovePodmanAccount) Run(cmd *cobra.Command, args []string) {
	// 检查 Podman 是否安装
	podmanUtils := utils.PodmanUtils{}
	if !podmanUtils.DetectPodmanInstalled() {
		color.Error.Println("Podman 未安装，无需移除配置")
		return
	}

	// 根据 runtime.GOOS 路由到对应平台实现
	switch runtime.GOOS {
	case "linux":
		linux.RemovePodmanAccount{}.Run(cmd, args)
	case "darwin":
		darwin.RemovePodmanAccount{}.Run(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
		color.Notice.Println("Podman 账户配置移除目前仅支持 Linux 和 macOS 平台")
	}
}
