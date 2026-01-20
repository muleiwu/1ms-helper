/*
Package cmd 提供命令行接口的核心实现

本包使用 cobra 库构建命令行工具，动态加载配置中的所有命令，
并提供统一的命令行接口。
*/

package cmd

import (
	"os"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/muleiwu/axon/pkg/question"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
	"mliev.com/1ms-helper/config"
)

// Cmd 命令行工具结构体
type Cmd struct{}

// rootCmd 根命令定义
var rootCmd = &cobra.Command{
	Use:   "1ms-helper",
	Short: "毫秒镜像助手工具",
	Long: `1ms-helper - 毫秒镜像助手工具

这个工具能帮您快速完成Docker和Kubernetes集群镜像加速配置，包括：
• 支持Docker、Kubernetes（K8s）和K3s容器运行时
• 检查与毫秒镜像的连接状态
• 配置毫秒镜像账号和认证信息  
• 配置多种镜像仓库的加速地址
• 移除已配置的镜像加速设置

使用示例：
  1ms-helper config                    # 交互式配置（推荐）
  1ms-helper config:docker             # Docker一键配置
  1ms-helper config:docker:account     # 配置Docker账号
  1ms-helper config:docker:mirror      # 配置Docker镜像
  1ms-helper config:k8s                # 配置Kubernetes集群镜像
  1ms-helper config:k3s                # 配置K3s集群镜像
  1ms-helper check                     # 检查连接状态

更多信息请访问：https://1ms.run

源代码与安全审计：
  如需查看本工具源代码或进行安全审计，可访问仓库地址：
  https://cnb.cool/mliev/1ms.run/1ms-helper`,
	Run: func(cmd *cobra.Command, args []string) {
		// 如果没有提供子命令，显示命令选择菜单
		color.Info.Println("欢迎使用毫秒镜像配置助手，如果使用有问题请联系我们QQ群：1037364653")
		showCommandSelectionMenu()
	},
}

// showDisclaimer 显示免责声明并要求用户确认
// 返回 true 表示用户接受，false 表示用户拒绝
func showDisclaimer() bool {
	color.Warn.Println("\n==============================================")
	color.Warn.Println("              免责声明")
	color.Warn.Println("==============================================")
	color.Comment.Println("本工具按原样提供，使用者需自行承担风险。")
	color.Comment.Println("开发者不对因使用本工具而产生的任何直接或间接损失负责。")
	color.Comment.Println("")
	color.Comment.Println("如需查看本工具源代码或进行安全审计，可访问：")
	color.Cyan.Println("  https://cnb.cool/mliev/1ms.run/1ms-helper")
	color.Warn.Println("==============================================\n")

	// 使用 axon 库的确认对话框，默认值为 false，要求用户主动确认
	confirmed := axon.Confirm("是否同意以上免责声明并继续使用？", false)
	return confirmed
}

// showCommandSelectionMenu 显示命令选择菜单
func showCommandSelectionMenu() {

	// 构建选择项列表
	var items []question.SelectionItem
	for _, command := range config.Config {
		items = append(items, question.SelectionItem{
			Label:       command.GetUse(),
			Description: command.GetShort(),
			Value:       command.GetUse(),
		})
	}

	// 显示选择菜单
	selected := axon.Selection("请选择要执行的命令：", items)

	// 如果用户选择退出
	if selected == "exit" {
		color.Info.Println("感谢使用！")
		return
	}

	// 找到对应的命令并执行
	for _, command := range config.Config {
		if command.GetUse() == selected {
			// 创建一个临时的 cobra 命令来执行
			tempCmd := &cobra.Command{
				Use:   command.GetUse(),
				Short: command.GetShort(),
				Long:  command.GetLong(),
				Run:   command.Run,
			}
			command.Run(tempCmd, []string{})
			return
		}
	}

	color.Error.Sprintf("命令 '%s' 未找到\n", selected)
}

// Execute 执行命令行工具
// 动态加载配置中的所有命令并执行
func (c Cmd) Execute() {
	// 显示免责声明并要求用户确认
	if !showDisclaimer() {
		color.Info.Println("\n您已拒绝免责声明。")
		color.Notice.Println("\n📖 如果您需要手动配置，可以参考我们的文档中心：")
		color.Cyan.Println("   https://n3.ink/1ms-doc")
		color.Comment.Println("\n文档中心包含详细的配置步骤和常见问题解答。")
		color.Info.Println("\n感谢您的关注，再见！")
		os.Exit(0)
	}

	// 权限检查和自动提权
	privilegeUtils := utils.PrivilegeUtils{}
	if !privilegeUtils.CheckAndElevateIfNeeded() {
		// 用户拒绝提权或提权失败，退出程序
		os.Exit(1)
	}

	// 禁用默认的 help 命令
	rootCmd.SetHelpCommand(&cobra.Command{
		Use:    "no-help",
		Hidden: true,
	})
	rootCmd.CompletionOptions.DisableDefaultCmd = true

	// 遍历配置中的所有命令并添加到根命令
	for _, command := range config.Config {
		tempCmd := &cobra.Command{
			Use:   command.GetUse(),
			Short: command.GetShort(),
			Long:  command.GetLong(),
			Run:   command.Run,
		}
		rootCmd.AddCommand(tempCmd)
	}

	// 执行根命令
	if err := rootCmd.Execute(); err != nil {
		color.Error.Sprintf("执行命令时发生错误: %v\n", err)
		os.Exit(1)
	}
}
