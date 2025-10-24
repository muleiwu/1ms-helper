/*
Package Command 实现所有的命令行命令

ConfigInteractive 命令提供交互式配置入口，让用户选择Docker或Containerd
*/

package command

import (
	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/muleiwu/axon/pkg/question"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

// ConfigInteractive 交互式配置命令结构体
type ConfigInteractive struct{}

// GetUse 返回命令使用标识符
func (receiver ConfigInteractive) GetUse() string {
	return "config"
}

// GetShort 返回命令简短描述
func (receiver ConfigInteractive) GetShort() string {
	return "配置镜像加速（Docker或Containerd）"
}

// GetLong 返回命令详细描述
func (receiver ConfigInteractive) GetLong() string {
	return `配置镜像加速（Docker或Containerd）

此命令会检测您系统中安装的容器运行时，并提供相应的配置选项。

支持的容器运行时：
• Docker - 配置Docker镜像加速
• Containerd - 配置Containerd镜像加速

使用示例：
  1ms-helper config    # 交互式选择配置

更多信息请访问：https://1ms.run`
}

// Run 执行交互式配置命令
func (receiver ConfigInteractive) Run(cmd *cobra.Command, args []string) {
	color.Info.Println("🚀 欢迎使用毫秒镜像配置助手")

	// 检测安装的容器运行时
	dockerUtils := utils.DockerUtils{}
	containerdUtils := utils.ContainerdUtils{}

	hasDocker := dockerUtils.DetectDockerInstalled()
	hasContainerd := containerdUtils.DetectContainerdInstalled()

	// 如果都没有安装
	if !hasDocker && !hasContainerd {
		color.Error.Println("\n未检测到Docker或Containerd安装")
		color.Info.Println("请先安装Docker或Containerd后再使用此工具")
		color.Comment.Println("\nDocker安装: https://docs.docker.com/get-docker/")
		color.Comment.Println("Containerd安装: https://containerd.io/docs/getting-started/")
		return
	}

	// 显示检测结果
	color.Info.Println("\n检测到已安装的容器运行时：")
	if hasDocker {
		color.Success.Println("  ✓ Docker")
	}
	if hasContainerd {
		color.Success.Println("  ✓ Containerd")
	}

	// 如果只有一个，提示用户
	if hasDocker && !hasContainerd {
		color.Notice.Println("\n将为您配置 Docker 镜像加速")
		receiver.showDockerMenu(cmd, args)
		return
	}

	if !hasDocker && hasContainerd {
		color.Notice.Println("\n将为您配置 Containerd 镜像加速")
		receiver.configureContainerd(cmd, args)
		return
	}

	// 两者都有，让用户选择
	color.Info.Println("")
	items := []question.SelectionItem{
		{
			Label:       "Docker",
			Description: "配置Docker容器运行时的镜像加速",
			Value:       "docker",
		},
		{
			Label:       "Containerd",
			Description: "配置Containerd容器运行时的镜像加速",
			Value:       "containerd",
		},
	}

	selected := axon.Selection("请选择要配置的容器运行时：", items)

	switch selected {
	case "docker":
		receiver.showDockerMenu(cmd, args)
	case "containerd":
		receiver.configureContainerd(cmd, args)
	default:
		color.Warn.Println("已取消配置")
	}
}

// showDockerMenu 显示Docker配置菜单
func (receiver ConfigInteractive) showDockerMenu(cmd *cobra.Command, args []string) {
	color.Info.Println("\n📦 Docker配置选项")

	items := []question.SelectionItem{
		{
			Label:       "一键配置（推荐）",
			Description: "自动配置镜像加速和账号认证",
			Value:       "config:docker",
		},
		{
			Label:       "仅配置账号",
			Description: "只配置毫秒镜像账号认证",
			Value:       "config:docker:account",
		},
		{
			Label:       "仅配置镜像",
			Description: "只配置Docker镜像加速地址",
			Value:       "config:docker:mirror",
		},
		{
			Label:       "移除账号配置",
			Description: "移除已配置的账号认证信息",
			Value:       "remove:docker:account",
		},
		{
			Label:       "移除镜像配置",
			Description: "移除已配置的镜像加速地址",
			Value:       "remove:docker:mirror",
		},
	}

	selected := axon.Selection("请选择操作：", items)

	switch selected {
	case "config:docker":
		color.Info.Println("")
		Config{}.Run(cmd, args)
	case "config:docker:account":
		color.Info.Println("")
		ConfigAccount{}.Run(cmd, args)
	case "config:docker:mirror":
		color.Info.Println("")
		ConfigMirror{}.Run(cmd, args)
	case "remove:docker:account":
		color.Info.Println("")
		RemoveAccount{}.Run(cmd, args)
	case "remove:docker:mirror":
		color.Info.Println("")
		RemoveMirror{}.Run(cmd, args)
	default:
		color.Warn.Println("已取消配置")
	}
}

// configureContainerd 配置Containerd
func (receiver ConfigInteractive) configureContainerd(cmd *cobra.Command, args []string) {
	color.Info.Println("\n📦 开始配置 Containerd 镜像加速")
	linux.ConfigContainerd{}.RunInternal(cmd, args)
}
