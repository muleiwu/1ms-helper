/*
Package command 实现所有的命令行命令

ConfigPodman 命令提供 Podman 一键配置功能
执行镜像加速配置
*/

package command

import (
	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// ConfigPodman Podman 一键配置命令结构体
type ConfigPodman struct{}

// GetUse 返回命令使用标识符
func (receiver ConfigPodman) GetUse() string {
	return "config:podman"
}

// GetShort 返回命令简短描述
func (receiver ConfigPodman) GetShort() string {
	return "一键配置Podman镜像加速（推荐）"
}

// GetLong 返回命令详细描述
func (receiver ConfigPodman) GetLong() string {
	return `一键配置Podman镜像加速（推荐新用户使用）

此命令将为 Podman 配置毫秒镜像加速服务，提升容器镜像拉取速度。

支持的平台：
- Linux: 配置 /etc/containers/registries.conf 或 ~/.config/containers/registries.conf
- macOS: 配置 Podman Machine 的 registries.conf

这是最便捷的配置方式，特别适合首次使用的用户。

使用示例：
  1ms-helper config:podman`
}

// Run 执行 Podman 一键配置命令
func (receiver ConfigPodman) Run(cmd *cobra.Command, args []string) {
	// 检查 Podman 是否安装
	podmanUtils := utils.PodmanUtils{}
	if !podmanUtils.DetectPodmanInstalled() {
		color.Error.Println("Podman 未安装，请先安装 Podman")
		color.Notice.Println("安装指南: https://podman.io/getting-started/installation")
		return
	}

	// 显示 Podman 版本信息
	version, err := podmanUtils.GetPodmanVersion()
	if err != nil {
		color.Warn.Printf("获取 Podman 版本失败: %v\n", err)
	} else {
		color.Notice.Printf("检测到 Podman 版本: %s\n", version)
	}

	color.Info.Println("🚀 开始一键配置 Podman 毫秒镜像...")

	// 执行镜像加速配置（跳过 Podman 检查）
	color.Info.Println("\n📦 配置镜像加速...")
	ConfigPodmanMirror{}.runInternal(cmd, args)

	color.Success.Println("\n🎉 Podman 一键配置完成！")
	color.Notice.Println("现在您可以享受毫秒级的容器镜像下载体验了！")
}
