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

type RemoveMirror struct {
}

func (receiver RemoveMirror) GetUse() string {
	return "remove:docker:mirror"
}

func (receiver RemoveMirror) GetShort() string {
	return "移除Docker镜像配置"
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

	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		synology.RemoveMirror{}.Run(cmd, args)
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.RemoveMirror{}.Run(cmd, args)
	case "windows":
		windows.RemoveMirror{}.Run(cmd, args)
	case "darwin":
		darwin.RemoveMirror{}.Run(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
