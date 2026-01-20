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
	return "配置镜像加速（Docker或Kubernetes）"
}

// GetLong 返回命令详细描述
func (receiver ConfigInteractive) GetLong() string {
	return `配置镜像加速（Docker或Kubernetes）

此命令会检测您系统中安装的容器运行时，并提供相应的配置选项。

支持的容器运行时：
• Docker - 配置Docker镜像加速
• Kubernetes - 配置Kubernetes集群镜像加速
• K3s - 配置K3s集群镜像加速

使用示例：
  1ms-helper config    # 交互式选择配置

更多信息请访问：https://1ms.run

源代码与安全审计：
  如需查看本工具源代码或进行安全审计，可访问仓库地址：
  https://cnb.cool/mliev/1ms.run/1ms-helper`
}

// Run 执行交互式配置命令
func (receiver ConfigInteractive) Run(cmd *cobra.Command, args []string) {
	color.Info.Println("🚀 欢迎使用毫秒镜像配置助手")

	// 检测安装的容器运行时
	dockerUtils := utils.DockerUtils{}
	k8sUtils := utils.K8sUtils{}
	k3sUtils := utils.K3sUtils{}

	hasDocker := dockerUtils.DetectDockerInstalled()
	hasK8s := k8sUtils.DetectK8sInstalled()
	hasK3s := k3sUtils.DetectK3sInstalled()

	// 如果都没有安装
	if !hasDocker && !hasK8s && !hasK3s {
		color.Error.Println("\n未检测到Docker、Kubernetes或K3s安装")
		color.Info.Println("请先安装容器运行时后再使用此工具")
		color.Comment.Println("\nDocker安装: https://docs.docker.com/get-docker/")
		color.Comment.Println("Kubernetes安装: https://kubernetes.io/docs/setup/")
		color.Comment.Println("K3s安装: https://k3s.io/")
		return
	}

	// 显示检测结果
	color.Info.Println("\n检测到已安装的容器运行时：")
	if hasDocker {
		color.Success.Println("  ✓ Docker")
	}
	if hasK8s {
		color.Success.Println("  ✓ Kubernetes")
	}
	if hasK3s {
		color.Success.Println("  ✓ K3s")
	}

	// 如果只有一个，提示用户
	if hasDocker && !hasK8s && !hasK3s {
		color.Notice.Println("\n将为您配置 Docker 镜像加速")
		receiver.showDockerMenu(cmd, args)
		return
	}

	if !hasDocker && hasK8s && !hasK3s {
		color.Notice.Println("\n将为您配置 Kubernetes 集群镜像加速")
		receiver.configureK8s(cmd, args)
		return
	}

	if !hasDocker && !hasK8s && hasK3s {
		color.Notice.Println("\n将为您配置 K3s 集群镜像加速")
		receiver.configureK3s(cmd, args)
		return
	}

	// 多个选项，让用户选择
	color.Info.Println("")
	var items []question.SelectionItem

	if hasDocker {
		items = append(items, question.SelectionItem{
			Label:       "Docker",
			Description: "配置Docker容器运行时的镜像加速",
			Value:       "docker",
		})
	}

	if hasK8s {
		items = append(items, question.SelectionItem{
			Label:       "Kubernetes (K8s)",
			Description: "配置标准Kubernetes集群的镜像加速",
			Value:       "k8s",
		})
	}

	if hasK3s {
		items = append(items, question.SelectionItem{
			Label:       "K3s",
			Description: "配置K3s轻量级集群的镜像加速",
			Value:       "k3s",
		})
	}

	selected := axon.Selection("请选择要配置的容器运行时：", items)

	switch selected {
	case "docker":
		receiver.showDockerMenu(cmd, args)
	case "k8s":
		receiver.configureK8s(cmd, args)
	case "k3s":
		receiver.configureK3s(cmd, args)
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

// configureK8s 配置Kubernetes
func (receiver ConfigInteractive) configureK8s(cmd *cobra.Command, args []string) {
	color.Info.Println("\n📦 开始配置 Kubernetes 集群镜像加速")
	linux.ConfigK8s{}.RunInternal(cmd, args)
}

// configureK3s 配置K3s
func (receiver ConfigInteractive) configureK3s(cmd *cobra.Command, args []string) {
	color.Info.Println("\n📦 开始配置 K3s 集群镜像加速")
	linux.ConfigK3s{}.RunInternal(cmd, args)
}
