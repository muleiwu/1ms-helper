package Command

import (
	"github.com/gookit/color"
	"github.com/spf13/cobra"
)

type ConfigAccount struct {
}

func (receiver ConfigAccount) GetUse() string {
	return "config:account"
}

func (receiver ConfigAccount) GetShort() string {
	return "配置毫秒镜像账号"
}

func (receiver ConfigAccount) GetLong() string {
	return "帮助你快速配置所有的毫秒支持的docker代理仓库的镜像地址"
}

func (receiver ConfigAccount) Run(cmd *cobra.Command, args []string) {
	color.Info.Println(receiver.GetUse())
}
