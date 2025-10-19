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
	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		synology.ConfigMirror{}.RunInternal(cmd, args)
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.ConfigMirror{}.RunInternal(cmd, args)
	case "windows":
		windows.ConfigMirror{}.RunInternal(cmd, args)
	case "darwin":
		darwin.ConfigMirror{}.RunInternal(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
