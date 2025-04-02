package Command

import (
	"fmt"
	"github.com/spf13/cobra"
)

type Check struct {
}

func (receiver Check) GetUse() string {
	return "check"
}

func (receiver Check) GetShort() string {
	return "检查和毫秒镜像的连接，以及其他问题"
}

func (receiver Check) GetLong() string {
	return ""
}

func (receiver Check) Run(cmd *cobra.Command, args []string) {
	fmt.Println(receiver.GetUse())
}
