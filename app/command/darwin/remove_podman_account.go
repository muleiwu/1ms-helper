/*
Package darwin 提供 macOS 平台特定的命令实现

本文件实现 macOS 平台的 Podman 账户配置移除命令
macOS 上 Podman 通常通过 Podman Machine 运行，认证文件位于用户目录
*/

package darwin

import (
	"fmt"
	"os"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// RemovePodmanAccount macOS 平台 Podman 账户移除命令
type RemovePodmanAccount struct{}

// Run 执行 Podman 账户移除命令
func (receiver RemovePodmanAccount) Run(cmd *cobra.Command, args []string) {
	// 检查 Podman 是否安装
	podmanUtils := utils.PodmanUtils{}
	if !podmanUtils.DetectPodmanInstalled() {
		color.Error.Println("Podman 未安装，无需移除配置")
		return
	}

	// 显示 Podman 版本信息
	version, err := podmanUtils.GetPodmanVersion()
	if err != nil {
		color.Warn.Printf("获取 Podman 版本失败: %v\n", err)
	} else {
		color.Notice.Printf("检测到 Podman 版本: %s\n", version)
	}

	receiver.RunInternal(cmd, args)
}

// RunInternal 内部执行方法，跳过 Podman 检查
func (receiver RemovePodmanAccount) RunInternal(cmd *cobra.Command, args []string) {
	// macOS 上 Podman 通过 Podman Machine 运行
	color.Notice.Println("macOS 平台检测到，将移除 Podman Machine 账户认证配置")
	color.Info.Println("正在检查当前配置的 Podman 账号信息...")

	podmanUtils := utils.PodmanUtils{}

	// 获取 auth.json 文件路径
	authPath, err := podmanUtils.GetAuthFilePath()
	if err != nil {
		color.Error.Println(fmt.Sprintf("获取认证文件路径失败: %s", err.Error()))
		os.Exit(1)
	}

	color.Info.Printf("认证文件路径: %s\n", authPath)

	// 检查文件是否存在
	if !podmanUtils.AuthFileExists(authPath) {
		color.Success.Println("认证文件不存在，无需移除")
		return
	}

	// 读取现有配置
	config, err := podmanUtils.ParseAuthJson(authPath)
	if err != nil {
		color.Error.Println(fmt.Sprintf("认证文件读取失败: %s", err.Error()))
		os.Exit(1)
	}

	// 定义所有 1ms 相关的镜像仓库
	registries := []struct {
		key  string
		name string
	}{
		{"docker.1ms.run", "Docker Container Registry For 毫秒镜像"},
		{"ghcr.1ms.run", "GitHub Container Registry For 毫秒镜像"},
		{"gcr.1ms.run", "Google Container Registry For 毫秒镜像"},
		{"nvcr.1ms.run", "NVIDIA Container Registry For 毫秒镜像"},
		{"quay.1ms.run", "Quay.io Container Registry For 毫秒镜像"},
		{"elastic.1ms.run", "Elastic Docker Registry For 毫秒镜像"},
		{"mcr.1ms.run", "Microsoft Container Registry For 毫秒镜像"},
		{"k8s.1ms.run", "Kubernetes Registry For 毫秒镜像"},
	}

	// 检查哪些仓库已配置
	configuredRegistries := []struct {
		key  string
		name string
	}{}

	for _, registry := range registries {
		if podmanUtils.HasAuthEntry(config, registry.key) {
			configuredRegistries = append(configuredRegistries, registry)
		}
	}

	if len(configuredRegistries) == 0 {
		color.Success.Println("未找到任何已配置的 1ms 镜像仓库账号")
		return
	}

	// 显示已配置的账号
	color.Notice.Println("发现以下已配置的 1ms 镜像仓库账号:")
	for i, registry := range configuredRegistries {
		color.Comment.Printf("  %d. %s (%s)\n", i+1, registry.name, registry.key)
	}

	// 确认是否要移除
	confirmed := axon.Confirm(fmt.Sprintf("<warn>确认要移除所有 %d 个已配置的账号?</>", len(configuredRegistries)), false)
	if !confirmed {
		color.Info.Println("操作已取消")
		return
	}

	// 移除账号配置
	removedCount := 0
	for _, registry := range configuredRegistries {
		config = podmanUtils.RemoveAuthEntry(config, registry.key)
		removedCount++
		color.Success.Printf("已移除 %s (%s)\n", registry.name, registry.key)
	}

	// 写入配置文件
	err = podmanUtils.WriteAuthJson(authPath, config)
	if err != nil {
		color.Error.Println(fmt.Sprintf("认证文件写入失败: %s", err.Error()))
		os.Exit(1)
	}

	color.Success.Printf("成功移除 %d 个 Podman 镜像仓库账号配置\n", removedCount)

	// 显示 macOS 特定的提示
	color.Notice.Println("\n注意: 如果您正在使用 Podman Machine，可能需要重启 Machine 使配置生效:")
	color.Notice.Println("  podman machine stop && podman machine start")
}
