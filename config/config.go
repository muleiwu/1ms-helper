/*
Package config 管理应用程序的命令配置

本包负责定义和管理所有可用的命令，提供统一的命令注册接口。
所有命令都需要实现 Interfaces.Command 接口。
*/

package config

import (
	"mliev.com/1ms-helper/app/command"
	"mliev.com/1ms-helper/app/interfaces"
)

// Config 定义所有可用的命令列表
// 新增命令时需要在此处注册
var Config []interfaces.ICommand = []interfaces.ICommand{
	// 一键配置命令（推荐）
	command.Config{},

	// 连接检查命令
	command.Check{},

	// DNS检查和修复命令
	command.DNSCheck{},

	// 账号配置命令
	command.ConfigAccount{},

	// 账号移除命令
	command.RemoveAccount{},

	// 镜像配置命令
	command.ConfigMirror{},

	// 镜像移除命令
	command.RemoveMirror{},
}
