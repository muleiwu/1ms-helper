package windows

import (
	"os"

	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
)

type RemoveAccount struct {
	linux.RemoveAccount
}

func (receiver RemoveAccount) Run(cmd *cobra.Command, args []string) {
	receiver.RemoveAccount.Run(cmd, args)
}

func (receiver RemoveAccount) RunInternal(cmd *cobra.Command, args []string) {
	receiver.RemoveAccount.RunInternal(cmd, args)
}

func (receiver RemoveAccount) getConfigFilePath() (string, error) {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json", nil
}
