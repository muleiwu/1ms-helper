package command

import (
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/remove_mirror"
	"mliev.com/1ms-helper/app/utils"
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
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	// 检查是否是群晖系统
	isRunningOnSynology := utils.Utils{}.IsRunningOnSynology()
	if isRunningOnSynology {
		// 运行在群晖系统上
		remove_mirror.Synology{}.Run(cmd, args)
	} else {
		remove_mirror.Linux{}.Run(cmd, args)
	}

}
