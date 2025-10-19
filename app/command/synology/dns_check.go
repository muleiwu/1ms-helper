package synology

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

	color.Info.Println("🔍 群晖系统Docker DNS配置检查...")
	color.Notice.Println("检测到您正在使用 群晖系统")

	// 显示系统信息
	color.Info.Printf("群晖系统内核：%s 平台：%s 版本：%s\n",
		utils.Synology{}.GetDSMVersion(),
		utils.Synology{}.GetPlatform(),
		utils.Synology{}.GetDSMVersion())

	color.Info.Println("")
	color.Warn.Println("⚠️  群晖系统的Docker DNS配置需要通过DSM界面完成")
	color.Info.Println("")
	color.Info.Println("配置步骤：")
	color.Info.Println("1. 登录群晖DSM系统")
	color.Info.Println("2. 打开 'Container Manager' 或 'Docker' 套件")
	color.Info.Println("3. 进入设置页面")
	color.Info.Println("4. 配置DNS服务器")
	color.Info.Println("")
	color.Info.Println("推荐的DNS服务器：")
	color.Comment.Println("  119.29.29.29  (腾讯云DNS)")
	color.Comment.Println("  223.5.5.5     (阿里DNS)")
	color.Comment.Println("  114.114.114.114  (114DNS)")
	color.Comment.Println("  8.8.8.8       (Google DNS)")
	color.Info.Println("")
	color.Notice.Println("详细配置文档：https://www.mliev.com/docs/1ms.run/dns/synology")
}
