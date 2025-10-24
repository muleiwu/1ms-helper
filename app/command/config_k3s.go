package command

import (
	"runtime"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigK3s struct{}

func (receiver ConfigK3s) GetUse() string {
	return "config:k3s"
}

func (receiver ConfigK3s) GetShort() string {
	return "配置K3s镜像加速（Beta）"
}

func (receiver ConfigK3s) GetLong() string {
	return `配置K3s容器运行时的镜像加速

此命令将帮助您配置K3s的镜像加速服务，支持：
• 自动检测节点类型（主节点/从节点）
• 配置免费镜像加速（docker.io, ghcr.io）
• 配置付费镜像加速（gcr.io, k8s.gcr.io, nvcr.io等）
• 自动添加认证信息（付费镜像需要）
• 支持配置热加载，无需重启服务

配置文件路径：/etc/rancher/k3s/registries.yaml

使用示例：
  1ms-helper config:k3s    # 配置K3s镜像加速

更多信息请访问：https://1ms.run`
}

func (receiver ConfigK3s) Run(cmd *cobra.Command, args []string) {
	// 检测K3s是否安装
	k3sUtils := utils.K3sUtils{}
	if !k3sUtils.DetectK3sInstalled() {
		color.Error.Println("未检测到K3s安装")
		color.Info.Println("请先安装K3s或使用其他配置命令：")
		color.Comment.Println("  • config:docker - 配置Docker镜像加速")
		color.Comment.Println("  • config:containerd - 配置Containerd镜像加速")
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法
func (receiver ConfigK3s) runInternal(cmd *cobra.Command, args []string) {
	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		color.Error.Println("群晖系统暂不支持K3s配置")
		color.Info.Println("请使用 config:docker 配置Docker镜像加速")
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.ConfigK3s{}.RunInternal(cmd, args)
	case "windows":
		color.Error.Println("Windows系统不支持K3s")
		color.Info.Println("K3s仅支持Linux系统，请使用 config:docker 配置Docker镜像加速")
	case "darwin":
		color.Error.Println("macOS系统不支持K3s")
		color.Info.Println("K3s仅支持Linux系统，请使用 config:docker 配置Docker镜像加速")
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
