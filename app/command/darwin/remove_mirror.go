package darwin

import (
	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type RemoveMirror struct{}

func (receiver RemoveMirror) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	color.Notice.Println("检测到您正在使用 macOS 系统")
	color.Info.Println("macOS 系统上的 Docker Desktop 移除镜像加速需要通过图形界面完成")
	color.Info.Println("")
	color.Info.Println("操作步骤：")
	color.Info.Println("1. 打开 Docker Desktop")
	color.Info.Println("2. 点击顶部菜单栏的 Docker 图标")
	color.Info.Println("3. 选择 'Preferences...' (偏好设置)")
	color.Info.Println("4. 选择 'Docker Engine'")
	color.Info.Println("5. 在 JSON 配置中移除 registry-mirrors 相关配置")
	color.Info.Println("6. 点击 'Apply & Restart' 应用配置")
	color.Info.Println("")
	color.Notice.Println("详细配置文档：https://www.mliev.com/docs/1ms.run/config-mirror/macos")
}
