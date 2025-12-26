/*
Package darwin 提供 macOS 平台特定的命令实现

本文件实现 macOS 平台的 Podman 镜像加速配置命令
macOS 上 Podman 通常通过 Podman Machine 运行，配置文件位于用户目录
*/

package darwin

import (
	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// ConfigPodmanMirror macOS 平台 Podman 镜像配置命令
type ConfigPodmanMirror struct{}

// Run 执行 Podman 镜像配置命令
// 首先检查 Podman 是否安装，然后执行配置
func (receiver ConfigPodmanMirror) Run(cmd *cobra.Command, args []string) {
	podmanUtils := utils.PodmanUtils{}

	// 检查 Podman 是否安装
	if !podmanUtils.DetectPodmanInstalled() {
		color.Error.Println("Podman 未安装，请先安装 Podman")
		color.Notice.Println("安装指南: https://podman.io/getting-started/installation")
		color.Notice.Println("macOS 推荐使用 Homebrew 安装: brew install podman")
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
// 用于被 ConfigPodman 命令内部调用
func (receiver ConfigPodmanMirror) RunInternal(cmd *cobra.Command, args []string) {
	podmanUtils := utils.PodmanUtils{}

	// macOS 上 Podman 通过 Podman Machine 运行
	// 配置文件通常位于用户目录 ~/.config/containers/registries.conf
	color.Notice.Println("macOS 平台检测到，将配置 Podman Machine 镜像加速")

	// 获取配置文件路径
	configPath, err := podmanUtils.GetConfigFilePath()
	if err != nil {
		color.Error.Printf("获取配置文件路径失败: %v\n", err)
		return
	}

	// 显示权限级别信息
	if podmanUtils.IsRunningAsRoot() {
		color.Notice.Println("以 root 权限运行，将配置系统级镜像加速")
	} else {
		color.Notice.Println("以普通用户权限运行，将配置用户级镜像加速")
	}
	color.Notice.Printf("配置文件路径: %s\n", configPath)

	// 解析现有配置
	config, err := podmanUtils.ParseRegistriesConf(configPath)
	if err != nil {
		color.Error.Printf("解析配置文件失败: %v\n", err)

		is := axon.Confirm("<warn>是否继续强行配置，且覆盖原配置文件？</>", false)
		if !is {
			return
		}
		// 使用默认配置
		config = nil
	}

	// 检查是否已配置 1ms 镜像
	if podmanUtils.HasMirror(config, utils.PodmanMirrorURL) {
		color.Success.Println("毫秒镜像加速已配置，无需重复配置")
		return
	}

	// 添加镜像配置
	color.Notice.Println("正在配置毫秒镜像加速...")
	config = podmanUtils.AddMirror(config, utils.PodmanMirrorURL)

	// 写入配置文件
	if err := podmanUtils.WriteRegistriesConf(configPath, config); err != nil {
		color.Error.Printf("写入配置文件失败: %v\n", err)
		return
	}

	color.Success.Println("Podman 镜像加速配置完成！")
	color.Notice.Printf("镜像地址: %s\n", utils.PodmanMirrorURL)

	// 显示 macOS 特定的配置验证提示
	color.Notice.Println("\n您可以使用以下命令验证配置:")
	color.Notice.Println("  podman info | grep -A 10 registries")
	color.Notice.Println("\n注意: 如果您正在使用 Podman Machine，可能需要重启 Machine 使配置生效:")
	color.Notice.Println("  podman machine stop && podman machine start")
}
