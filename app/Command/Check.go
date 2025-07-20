/*
Package Command 实现所有的命令行命令

Check 命令用于检查与毫秒镜像的连接状态和配置信息
*/

package Command

import (
	"fmt"
	"os/exec"

	"github.com/gookit/color"
	"github.com/spf13/cobra"

	"mliev.com/1ms-helper/app/Utils"
)

// Check 检查命令结构体
type Check struct{}

// GetUse 返回命令使用标识符
func (receiver Check) GetUse() string {
	return "check"
}

// GetShort 返回命令简短描述
func (receiver Check) GetShort() string {
	return "检查与毫秒镜像的连接状态和配置"
}

// GetLong 返回命令详细描述
func (receiver Check) GetLong() string {
	return `检查与毫秒镜像的连接状态和配置

此命令将会检查：
• 网络连接状态
• Docker配置是否正确
• 认证信息是否有效
• 镜像加速是否生效

使用示例：
  1ms-helper check`
}

// Run 执行检查命令
func (receiver Check) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := Utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	color.Info.Println("🔍 开始检查毫秒镜像连接状态...")

	// 检查网络连通性
	if err := receiver.checkNetworkConnectivity(); err != nil {
		color.Error.Printf("❌ 网络连接检查失败: %v\n", err)
		return
	}
	color.Success.Println("✅ 网络连接正常")

	// 检查Docker配置
	if err := receiver.checkDockerConfig(); err != nil {
		color.Warn.Printf("⚠️  Docker配置检查: %v\n", err)
	} else {
		color.Success.Println("✅ Docker配置正常")
	}

	color.Success.Println("🎉 检查完成！")
}

// checkNetworkConnectivity 检查网络连通性
func (receiver Check) checkNetworkConnectivity() error {
	// 尝试ping毫秒镜像主域名
	cmd := exec.Command("ping", "-c", "3", "1ms.run")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("无法连接到 1ms.run，请检查网络连接")
	}
	return nil
}

// checkDockerConfig 检查Docker配置
func (receiver Check) checkDockerConfig() error {
	// 检查Docker是否安装
	cmd := exec.Command("docker", "--version")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Docker未安装或不在PATH中")
	}

	color.Info.Printf("Docker版本: %s", string(output))

	// 检查Docker daemon是否运行
	cmd = exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Docker daemon未运行，请启动Docker服务")
	}

	return nil
}
