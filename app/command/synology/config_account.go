package synology

import (
	"fmt"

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

// getDeviceInfo 获取设备系统信息
func (receiver ConfigAccount) getDeviceInfo() string {
	return fmt.Sprintf("Synology NAS")
}
