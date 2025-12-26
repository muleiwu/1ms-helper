/*
Package darwin 提供 macOS 平台特定的命令实现

本文件实现 macOS 平台的 Podman 账户配置命令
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

// ConfigPodmanAccount macOS 平台 Podman 账户配置命令
type ConfigPodmanAccount struct{}

// Run 执行 Podman 账户配置命令
func (receiver ConfigPodmanAccount) Run(cmd *cobra.Command, args []string) {
	// 检查 Podman 是否安装
	podmanUtils := utils.PodmanUtils{}
	if !podmanUtils.DetectPodmanInstalled() {
		color.Error.Println("Podman 未安装，请先安装 Podman")
		color.Notice.Println("安装指南: https://podman.io/getting-started/installation")
		color.Notice.Println("macOS 推荐使用 Homebrew 安装: brew install podman")
		os.Exit(1)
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

// RunInternal 内部执行方法，跳过 Podman 检查（用于 ConfigPodman 命令调用）
func (receiver ConfigPodmanAccount) RunInternal(cmd *cobra.Command, args []string) {
	// macOS 上 Podman 通过 Podman Machine 运行
	color.Notice.Println("macOS 平台检测到，将配置 Podman Machine 账户认证")

	question := axon.Confirm("<warn>您确认已经在毫秒镜像注册账号?</>", true)

	if !question {
		color.Error.Println("请先注册账号，网址：https://1ms.run")
		os.Exit(1)
	}

	// 使用 AuthUtils 执行完整的认证流程（包括失败后的手动输入）
	authUtils := utils.AuthUtils{}
	deviceInfo := receiver.getDeviceInfo()
	secret, err := authUtils.AuthenticateAndGetSecret(deviceInfo)
	if err != nil {
		color.Error.Println(fmt.Sprintf("认证失败: %s", err.Error()))
		os.Exit(1)
	}

	// 使用 "1ms" 作为账号，密钥作为密码
	account := "1ms"
	password := secret

	// 继续原有的配置流程
	err = receiver.configureRegistries(account, password)
	if err != nil {
		color.Error.Println(fmt.Sprintf("配置失败: %s", err.Error()))
		os.Exit(1)
	}
}

// configureRegistries 配置镜像仓库
func (receiver ConfigPodmanAccount) configureRegistries(account, password string) error {
	podmanUtils := utils.PodmanUtils{}

	// 获取 auth.json 文件路径
	authPath, err := podmanUtils.GetAuthFilePath()
	if err != nil {
		return fmt.Errorf("获取认证文件路径失败: %s", err.Error())
	}

	color.Info.Printf("认证文件路径: %s\n", authPath)

	// 读取现有配置
	config, err := podmanUtils.ParseAuthJson(authPath)
	if err != nil {
		return fmt.Errorf("认证文件读取失败: %s", err.Error())
	}

	// 检查是否已配置 docker.1ms.run
	if podmanUtils.HasAuthEntry(config, "docker.1ms.run") {
		color.Warn.Println("已经配置过 docker.1ms.run 的账号")
	} else {
		color.Warn.Println("未配置过 docker.1ms.run 的账号")
	}

	// 配置 ghcr.1ms.run
	is := axon.Confirm("是否加速 ghcr.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【ghcr.io】替换成【ghcr.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "ghcr.1ms.run", account, password)
	}

	// 配置 gcr.1ms.run
	is = axon.Confirm("是否加速 gcr.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【gcr.io】替换成【gcr.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "gcr.1ms.run", account, password)
	}

	// 配置 nvcr.1ms.run
	is = axon.Confirm("是否加速 nvcr.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【nvcr.io】替换成【nvcr.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "nvcr.1ms.run", account, password)
	}

	// 配置 quay.1ms.run
	is = axon.Confirm("是否加速 quay.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【quay.io】替换成【quay.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "quay.1ms.run", account, password)
	}

	// 配置 elastic.1ms.run
	is = axon.Confirm("是否加速 docker.elastic.co ？", true)
	if is {
		color.Notice.Println("使用方法：将【docker.elastic.co】替换成【elastic.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "elastic.1ms.run", account, password)
	}

	// 配置 mcr.1ms.run
	is = axon.Confirm("是否加速 mcr.microsoft.com ？", true)
	if is {
		color.Notice.Println("使用方法：将【mcr.microsoft.com】替换成【mcr.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "mcr.1ms.run", account, password)
	}

	// 配置 k8s.1ms.run
	is = axon.Confirm("是否加速 registry.k8s.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【registry.k8s.io】替换成【k8s.1ms.run】")
		config = podmanUtils.AddAuthEntry(config, "k8s.1ms.run", account, password)
	}

	// 配置 docker.1ms.run（主镜像）
	if podmanUtils.HasAuthEntry(config, "docker.1ms.run") {
		color.Warn.Println("已经配置过毫秒镜像的账号!!!")
		is = axon.Confirm("是否覆盖账号配置", true)
		if is {
			config = podmanUtils.AddAuthEntry(config, "docker.1ms.run", account, password)
		}
	} else {
		config = podmanUtils.AddAuthEntry(config, "docker.1ms.run", account, password)
	}

	// 写入配置文件
	err = podmanUtils.WriteAuthJson(authPath, config)
	if err != nil {
		return fmt.Errorf("认证文件写入失败: %s", err.Error())
	}

	color.Success.Println("Podman 账号配置成功")
	color.Warnln("请注意，如果您没有配置镜像加速，直接使用可能还有问题")
	color.Info.Println("建议运行 config:podman:mirror 命令配置镜像加速")

	// 显示 macOS 特定的提示
	color.Notice.Println("\n注意: 如果您正在使用 Podman Machine，可能需要重启 Machine 使配置生效:")
	color.Notice.Println("  podman machine stop && podman machine start")

	return nil
}

// getDeviceInfo 获取设备系统信息
func (receiver ConfigPodmanAccount) getDeviceInfo() string {
	return "macOS"
}
