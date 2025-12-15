package command

import (
	"runtime"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigK8s struct{}

func (receiver ConfigK8s) GetUse() string {
	return "config:k8s"
}

func (receiver ConfigK8s) GetShort() string {
	return "配置Kubernetes集群镜像加速（Beta）"
}

func (receiver ConfigK8s) GetLong() string {
	return `配置Kubernetes集群的镜像加速

此命令将帮助您配置标准Kubernetes集群（kubeadm）的镜像加速服务，支持：
• 自动检测Kubernetes集群和节点角色
• 自动检测Containerd版本（< 1.5 或 >= 1.5）
• 配置免费镜像加速（docker.io, ghcr.io）
• 配置付费镜像加速（registry.k8s.io, gcr.io, quay.io等）
• 自动添加认证信息（付费镜像需要）
• 智能重启服务（containerd 和 kubelet）

使用示例：
  1ms-helper config:k8s    # 配置Kubernetes集群镜像加速

注意：多节点集群需要在每个节点上分别执行此命令

更多信息请访问：https://1ms.run`
}

func (receiver ConfigK8s) Run(cmd *cobra.Command, args []string) {
	// 检测Containerd是否安装
	containerdUtils := utils.ContainerdUtils{}
	if !containerdUtils.DetectContainerdInstalled() {
		color.Error.Println("未检测到Containerd安装")
		color.Info.Println("Kubernetes集群通常使用Containerd作为容器运行时")
		color.Comment.Println("\n如果您使用的是：")
		color.Comment.Println("  • Docker Desktop - 请使用 config:mirror 配置")
		color.Comment.Println("  • K3s集群 - 请使用 config:k3s 配置")
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法
func (receiver ConfigK8s) runInternal(cmd *cobra.Command, args []string) {
	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		color.Error.Println("群晖系统暂不支持Kubernetes配置")
		color.Info.Println("请使用 config:mirror 配置Docker镜像加速")
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.ConfigK8s{}.RunInternal(cmd, args)
	case "windows":
		color.Error.Println("Windows系统暂不支持Kubernetes配置")
		color.Info.Println("请使用 config:mirror 配置Docker镜像加速")
	case "darwin":
		color.Error.Println("macOS系统暂不支持Kubernetes配置")
		color.Info.Println("请使用 config:mirror 配置Docker镜像加速")
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
