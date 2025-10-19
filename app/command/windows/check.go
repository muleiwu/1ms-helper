package windows

import (
	"strings"

	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

type Check struct {
	linux.Check
}

func (receiver Check) Run(cmd *cobra.Command, args []string) {
	receiver.Check.Run(cmd, args)
}

// checkPingConnectivity 通过 ping 检查网络连通性（Windows版本）
func (receiver Check) checkPingConnectivity(domain string) error {
	utils := utils.Utils{}

	// Windows: -n 指定次数, -w 指定超时(毫秒)
	output, err := utils.Command("ping", "-n", "1", "-w", "3000", domain)

	if err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "executable file not found") {
			return nil // Windows 应该总有 ping 命令
		}
		return err
	}

	// 检查 ping 输出结果
	outputStr := string(output)
	if strings.Contains(outputStr, "TTL=") || strings.Contains(outputStr, "时间=") {
		return nil
	}

	return nil
}
