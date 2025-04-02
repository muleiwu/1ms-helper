package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/config"
	"os"
)

type Cmd struct {
}

var rootCmd = &cobra.Command{
	Use:   "1ms-helper",
	Short: "这是毫秒镜像的助手工具",
	Long: `这个工具能帮您快速完成 检查配置、配置账号、配置镜像等操作
【检查配置】./1ms-helper check
【配置账号】./1ms-helper config-account
【配置镜像】./1ms-helper config-mirror`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func (c Cmd) Execute() {

	for _, command := range config.Config {

		var tempCmd = &cobra.Command{
			Use:   command.GetUse(),
			Short: command.GetShort(),
			Long:  command.GetLong(),
			Run:   command.Run,
		}

		rootCmd.AddCommand(tempCmd)
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
