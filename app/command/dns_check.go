/*
Package Command 实现所有的命令行命令

DNSCheck 命令用于检查和修复Docker DNS配置问题
*/

package command

import (
	"runtime"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/darwin"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/command/synology"
	"mliev.com/1ms-helper/app/command/windows"
	"mliev.com/1ms-helper/app/utils"
)

// DNSCheck DNS检查和修复命令结构体
type DNSCheck struct{}

// GetUse 返回命令使用标识符
func (receiver DNSCheck) GetUse() string {
	return "dns:check"
}

// GetShort 返回命令简短描述
func (receiver DNSCheck) GetShort() string {
	return "检查和修复Docker DNS配置问题"
}

// GetLong 返回命令详细描述
func (receiver DNSCheck) GetLong() string {
	return `检查和修复Docker DNS配置问题

此命令将会检查：
• Docker daemon.json中的DNS配置
• DNS服务器连通性测试
• Docker相关域名解析能力
• 自动修复DNS配置问题

支持的功能：
• 智能检测DNS问题类型
• 自动配置可用的DNS服务器
• 优化现有DNS配置
• 提供详细的修复建议

使用示例：
  1ms-helper dns:check`
}

// Run 执行DNS检查和修复命令
func (receiver DNSCheck) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		synology.DNSCheck{}.Run(cmd, args)
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.DNSCheck{}.Run(cmd, args)
	case "windows":
		windows.DNSCheck{}.Run(cmd, args)
	case "darwin":
		darwin.DNSCheck{}.Run(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
