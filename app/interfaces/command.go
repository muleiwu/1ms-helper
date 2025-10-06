/*
Package Interfaces 定义应用程序的核心接口

本包提供了所有命令必须实现的接口定义，确保命令的一致性和可扩展性。
*/

package interfaces

import "github.com/spf13/cobra"

// ICommand 定义命令接口
// 所有命令实现都必须满足此接口
type ICommand interface {
	// GetUse 返回命令的使用标识符
	// 例如: "check", "config:account", "config:mirror" 等
	GetUse() string

	// GetShort 返回命令的简短描述
	// 用于在命令列表中显示
	GetShort() string

	// GetLong 返回命令的详细描述
	// 用于在命令帮助信息中显示
	GetLong() string

	// Run 执行命令的具体逻辑
	// cmd: cobra命令实例
	// args: 命令行参数
	Run(cmd *cobra.Command, args []string)
}
