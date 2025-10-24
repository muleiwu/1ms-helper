/*
Package Command 实现所有的命令行命令

Config 命令提供一键配置功能，按顺序执行镜像配置和账号配置
*/

package command

import (
	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// Config 一键配置命令结构体
type Config struct{}

// GetUse 返回命令使用标识符
func (receiver Config) GetUse() string {
	return "config:docker"
}

// GetShort 返回命令简短描述
func (receiver Config) GetShort() string {
	return "一键配置Docker镜像加速（推荐）"
}

// GetLong 返回命令详细描述
func (receiver Config) GetLong() string {
	return `一键配置Docker镜像加速（推荐新用户使用）

此命令将依次执行：
1. 配置Docker镜像加速设置
2. 配置毫秒镜像账号认证

这是最便捷的配置方式，特别适合首次使用的用户。

使用示例：
  1ms-helper config:docker`
}

// Run 执行一键配置命令
func (receiver Config) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	color.Info.Println("🚀 开始一键配置毫秒镜像...")
	color.Comment.Println("此过程将依次配置镜像加速和账号认证")

	// 步骤1: 配置镜像加速（跳过Docker检查）
	color.Info.Println("\n📦 第1步: 配置镜像加速...")
	ConfigMirror{}.runInternal(cmd, args)

	// 步骤2: 配置账号认证（跳过Docker检查）
	color.Info.Println("\n🔐 第2步: 配置账号认证...")
	ConfigAccount{}.runInternal(cmd, args)

	color.Success.Println("\n🎉 一键配置完成！")
	color.Notice.Println("现在您可以享受毫秒级的Docker镜像下载体验了！")
}
