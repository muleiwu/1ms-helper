package command

import (
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/config_mirror"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigMirror struct{}

func (receiver ConfigMirror) GetUse() string {
	return "config:mirror"
}

func (receiver ConfigMirror) GetShort() string {
	return "快速配置毫秒镜像为您的镜像仓库首选"
}

func (receiver ConfigMirror) GetLong() string {
	return "快速配置毫秒镜像为您的镜像仓库首选"
}

func (receiver ConfigMirror) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigMirror) runInternal(cmd *cobra.Command, args []string) {
	// 检查是否是群晖系统
	isRunningOnSynology := utils.Utils{}.IsRunningOnSynology()
	if isRunningOnSynology {
		// 运行在群晖系统上
		config_mirror.Synology{}.RunInternal(cmd, args)
	} else {
		config_mirror.Linux{}.RunInternal(cmd, args)
	}
}
