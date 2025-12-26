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
	// 交互式配置入口
	command.ConfigInteractive{},

	// Docker配置命令
	command.Config{},        // config:docker
	command.ConfigAccount{}, // config:docker:account
	command.ConfigMirror{},  // config:docker:mirror
	command.RemoveAccount{}, // remove:docker:account
	command.RemoveMirror{},  // remove:docker:mirror

	// Podman配置命令
	command.ConfigPodman{},        // config:podman
	command.ConfigPodmanAccount{}, // config:podman:account
	command.ConfigPodmanMirror{},  // config:podman:mirror
	command.RemovePodmanAccount{}, // remove:podman:account
	command.RemovePodmanMirror{},  // remove:podman:mirror

	// Kubernetes配置命令
	command.ConfigK8s{}, // config:k8s

	// K3s配置命令
	command.ConfigK3s{}, // config:k3s

	// 其他工具命令
	command.Check{},
	command.DNSCheck{},
}
