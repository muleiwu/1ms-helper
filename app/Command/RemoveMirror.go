package Command

import (
	"github.com/spf13/cobra"
	RemoveMirror2 "mliev.com/1ms-helper/app/Command/RemoveMirror"
	"mliev.com/1ms-helper/app/Utils"
)

type RemoveMirror struct {
}

func (receiver RemoveMirror) GetUse() string {
	return "remove:mirror"
}

func (receiver RemoveMirror) GetShort() string {
	return "移除毫秒镜像配置"
}

func (receiver RemoveMirror) GetLong() string {
	return "将毫秒镜像配置移除"
}

func (receiver RemoveMirror) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := Utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	// 检查是否是群晖系统
	isRunningOnSynology := Utils.Utils{}.IsRunningOnSynology()
	if isRunningOnSynology {
		// 运行在群晖系统上
		RemoveMirror2.Synology{}.Run(cmd, args)
	} else {
		RemoveMirror2.Linux{}.Run(cmd, args)
	}

}
