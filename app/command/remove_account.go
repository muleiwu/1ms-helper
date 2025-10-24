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

type RemoveAccount struct {
}

func (receiver RemoveAccount) GetUse() string {
	return "remove:docker:account"
}

func (receiver RemoveAccount) GetShort() string {
	return "移除Docker账号配置"
}

func (receiver RemoveAccount) GetLong() string {
	return "帮助你快速移除所有已配置的毫秒支持的docker代理仓库的镜像账号"
}

func (receiver RemoveAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查
func (receiver RemoveAccount) runInternal(cmd *cobra.Command, args []string) {
	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		synology.RemoveAccount{}.RunInternal(cmd, args)
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.RemoveAccount{}.RunInternal(cmd, args)
	case "windows":
		windows.RemoveAccount{}.RunInternal(cmd, args)
	case "darwin":
		darwin.RemoveAccount{}.RunInternal(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
