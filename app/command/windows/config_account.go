package windows

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
)

type ConfigAccount struct {
	linux.ConfigAccount
}

func (receiver ConfigAccount) Run(cmd *cobra.Command, args []string) {
	receiver.ConfigAccount.Run(cmd, args)
}

func (receiver ConfigAccount) RunInternal(cmd *cobra.Command, args []string) {
	receiver.ConfigAccount.RunInternal(cmd, args)
}

func (receiver ConfigAccount) getConfigFilePath() (string, error) {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json", nil
}

// getDeviceInfo 获取设备系统信息
func (receiver ConfigAccount) getDeviceInfo() string {
	return fmt.Sprintf("Windows")
}
