package darwin

import (
	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// DNSCheck DNS检查和修复命令结构体
type DNSCheck struct{}

// Run 执行DNS检查和修复命令
func (receiver DNSCheck) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	color.Info.Println("🔍 macOS系统Docker DNS配置检查...")
	color.Notice.Println("检测到您正在使用 macOS 系统")
	color.Info.Println("")
	color.Info.Println("macOS 系统上的 Docker Desktop DNS配置需要通过图形界面完成：")
	color.Info.Println("1. 打开 Docker Desktop")
	color.Info.Println("2. 点击顶部菜单栏的 Docker 图标")
	color.Info.Println("3. 选择 'Preferences...' (偏好设置)")
	color.Info.Println("4. 选择 'Docker Engine'")
	color.Info.Println("5. 在 JSON 配置中添加或修改 DNS 配置：")
	color.Info.Println("")
	color.Comment.Println(`{
  "dns": [
    "119.29.29.29",
    "223.5.5.5",
    "114.114.114.114",
    "8.8.8.8"
  ]
}`)
	color.Info.Println("")
	color.Info.Println("6. 点击 'Apply & Restart' 应用配置")
	color.Info.Println("")
	color.Notice.Println("详细配置文档：https://www.mliev.com/docs/1ms.run/dns/macos")
}
