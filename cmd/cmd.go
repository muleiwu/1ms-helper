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
	Short: "这个程序是毫秒镜像的助手工具",
	Long: `这个程序是毫秒镜像的助手工具
                可以帮助你快速的配置和使用毫秒镜像
                ./1ms-helper config 配置镜像`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("run hugo...")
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
