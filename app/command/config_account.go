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

type ConfigAccount struct{}

func (receiver ConfigAccount) GetUse() string {
	return "config:docker:account"
}

func (receiver ConfigAccount) GetShort() string {
	return "配置Docker账号"
}

func (receiver ConfigAccount) GetLong() string {
	return "帮助你快速配置所有的毫秒支持的docker代理仓库的镜像地址"
}

func (receiver ConfigAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigAccount) runInternal(cmd *cobra.Command, args []string) {
	// 群晖检测优先
	utilsInstance := utils.Utils{}
	if utilsInstance.IsRunningOnSynology() {
		synology.ConfigAccount{}.RunInternal(cmd, args)
		return
	}

	// 根据runtime.GOOS路由
	switch runtime.GOOS {
	case "linux":
		linux.ConfigAccount{}.RunInternal(cmd, args)
	case "windows":
		windows.ConfigAccount{}.RunInternal(cmd, args)
	case "darwin":
		darwin.ConfigAccount{}.RunInternal(cmd, args)
	default:
		color.Error.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}
}
