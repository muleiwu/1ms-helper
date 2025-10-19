/*
Package interfaces 定义应用程序的核心接口

本文件定义了操作系统特定命令实现必须满足的接口
*/

package interfaces

import "github.com/spf13/cobra"

// IOSCommand 定义操作系统特定命令实现的接口
// 所有针对特定操作系统的命令实现都必须满足此接口
type IOSCommand interface {
	// Run 执行命令的具体逻辑
	// cmd: cobra命令实例
	// args: 命令行参数
	Run(cmd *cobra.Command, args []string)
}

// IOSCommandWithInternal 定义带有内部执行方法的OS命令接口
// 某些命令需要提供内部执行方法供其他命令调用（如Config命令）
type IOSCommandWithInternal interface {
	IOSCommand

	// RunInternal 内部执行方法，跳过某些检查（如Docker检查）
	// 用于被其他命令内部调用
	RunInternal(cmd *cobra.Command, args []string)
}
