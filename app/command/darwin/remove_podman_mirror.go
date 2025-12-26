/*
Package darwin 提供 macOS 平台特定的命令实现

本文件实现 macOS 平台的 Podman 镜像加速配置移除命令
*/

package darwin

import (
	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// RemovePodmanMirror macOS 平台 Podman 镜像配置移除命令
type RemovePodmanMirror struct{}

// Run 执行 Podman 镜像配置移除命令
func (receiver RemovePodmanMirror) Run(cmd *cobra.Command, args []string) {
	podmanUtils := utils.PodmanUtils{}

	// 检查 Podman 是否安装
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

	// macOS 上 Podman 通过 Podman Machine 运行
	color.Notice.Println("macOS 平台检测到，将移除 Podman Machine 镜像加速配置")

	// 获取配置文件路径
	configPath, err := podmanUtils.GetConfigFilePath()
	if err != nil {
		color.Error.Printf("获取配置文件路径失败: %v\n", err)
		return
	}

	// 显示权限级别信息
	if podmanUtils.IsRunningAsRoot() {
		color.Notice.Println("以 root 权限运行，将移除系统级镜像加速配置")
	} else {
		color.Notice.Println("以普通用户权限运行，将移除用户级镜像加速配置")
	}
	color.Notice.Printf("配置文件路径: %s\n", configPath)

	// 检查配置文件是否存在
	if !podmanUtils.ConfigFileExists(configPath) {
		color.Warn.Println("配置文件不存在，无需移除配置")
		return
	}

	// 解析现有配置
	config, err := podmanUtils.ParseRegistriesConf(configPath)
	if err != nil {
		color.Error.Printf("解析配置文件失败: %v\n", err)
		return
	}

	// 检查是否已配置 1ms 镜像
	if !podmanUtils.HasMirror(config, utils.PodmanMirrorURL) {
		color.Success.Println("未发现毫秒镜像配置，无需移除")
		return
	}

	// 移除镜像配置
	color.Notice.Println("正在移除毫秒镜像加速配置...")
	config = podmanUtils.RemoveMirror(config, utils.PodmanMirrorURL)

	// 写入配置文件
	if err := podmanUtils.WriteRegistriesConf(configPath, config); err != nil {
		color.Error.Printf("写入配置文件失败: %v\n", err)
		return
	}

	color.Success.Println("毫秒镜像加速配置已移除！")

	// 显示 macOS 特定的验证提示
	color.Notice.Println("\n您可以使用以下命令验证配置:")
	color.Notice.Println("  podman info | grep -A 10 registries")
	color.Notice.Println("\n注意: 如果您正在使用 Podman Machine，可能需要重启 Machine 使配置生效:")
	color.Notice.Println("  podman machine stop && podman machine start")
}
