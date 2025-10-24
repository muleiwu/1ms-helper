package command

import (
	"runtime"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigContainerd struct{}

func (receiver ConfigContainerd) GetUse() string {
	return "config:containerd"
}

func (receiver ConfigContainerd) GetShort() string {
	return "配置Containerd镜像加速（Beta）"
}

func (receiver ConfigContainerd) GetLong() string {
	return `配置Containerd容器运行时的镜像加速

此命令将帮助您配置Containerd的镜像加速服务，支持：
• 自动检测Containerd版本（< 1.5 或 >= 1.5）
• 配置免费镜像加速（docker.io, ghcr.io）
• 配置付费镜像加速（gcr.io, k8s.io, nvcr.io等）
• 自动添加认证信息（付费镜像需要）

使用示例：
  1ms-helper config:containerd    # 配置Containerd镜像加速

更多信息请访问：https://1ms.run`
}

func (receiver ConfigContainerd) Run(cmd *cobra.Command, args []string) {
	// 检测Containerd是否安装
	containerdUtils := utils.ContainerdUtils{}
	if !containerdUtils.DetectContainerdInstalled() {
		color.Error.Println("未检测到Containerd安装")
		color.Info.Println("请先安装Containerd或使用 config:mirror 配置Docker镜像加速")
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法
func (receiver ConfigContainerd) runInternal(cmd *cobra.Command, args []string) {
	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		color.Error.Println("群晖系统暂不支持Containerd配置")
		color.Info.Println("请使用 config:mirror 配置Docker镜像加速")
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.ConfigContainerd{}.RunInternal(cmd, args)
	case "windows":
		color.Error.Println("Windows系统暂不支持Containerd配置")
		color.Info.Println("请使用 config:mirror 配置Docker镜像加速")
	case "darwin":
		color.Error.Println("macOS系统暂不支持Containerd配置")
		color.Info.Println("请使用 config:mirror 配置Docker镜像加速")
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
