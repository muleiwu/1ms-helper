package Command

import (
	"fmt"
	"github.com/spf13/cobra"
)

type ConfigMirror struct{}

func (receiver ConfigMirror) GetUse() string {
	return "config:mirror"
}

func (receiver ConfigMirror) GetShort() string {
	return "快速配置毫秒镜像为您的镜像仓库首选"
}

func (receiver ConfigMirror) GetLong() string {
	return "快速配置毫秒镜像为您的镜像仓库首选"
}

func (receiver ConfigMirror) Run(cmd *cobra.Command, args []string) {
	fmt.Println(receiver.GetUse())
}
