package Command

import (
	"github.com/spf13/cobra"
)

type Config struct {
}

func (receiver Config) GetUse() string {
	return "config"
}

func (receiver Config) GetShort() string {
	return "配置毫秒镜像、以及认证的快捷方式"
}

func (receiver Config) GetLong() string {
	return "将帮您首先配置毫秒镜像的仓库以及配置毫秒镜像的账号和密码，方便您使用"
}

func (receiver Config) Run(cmd *cobra.Command, args []string) {
	ConfigMirror{}.Run(cmd, args)
	ConfigAccount{}.Run(cmd, args)
}
