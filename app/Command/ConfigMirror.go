package Command

import (
	"github.com/spf13/cobra"
	ConfigMirror2 "mliev.com/1ms-helper/app/Command/ConfigMirror"
	"mliev.com/1ms-helper/app/Utils"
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
	dockerUtils := Utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigMirror) runInternal(cmd *cobra.Command, args []string) {
	// 检查是否是群晖系统
	isRunningOnSynology := Utils.Utils{}.IsRunningOnSynology()
	if isRunningOnSynology {
		// 运行在群晖系统上
		ConfigMirror2.Synology{}.RunInternal(cmd, args)
	} else {
		ConfigMirror2.Linux{}.RunInternal(cmd, args)
	}
}
