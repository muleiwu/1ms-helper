package windows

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

	color.Info.Println("🔍 Windows系统Docker DNS配置检查...")
	color.Notice.Println("检测到您正在使用 Windows 系统")
	color.Info.Println("")
	color.Info.Println("Windows 系统上的 Docker Desktop DNS配置需要通过图形界面完成：")
	color.Info.Println("1. 打开 Docker Desktop")
	color.Info.Println("2. 点击右上角的设置图标（齿轮图标）")
	color.Info.Println("3. 选择 'Docker Engine'")
	color.Info.Println("4. 在 JSON 配置中添加或修改 DNS 配置：")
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
	color.Info.Println("5. 点击 'Apply & Restart' 应用配置")
	color.Info.Println("")
	color.Notice.Println("详细配置文档：https://www.mliev.com/docs/1ms.run/dns/windows")
}
