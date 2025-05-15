package Command

import (
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/Lib"
)

type RemoveMirror struct {
}

func (receiver RemoveMirror) GetUse() string {
	return "remove:mirror"
}

func (receiver RemoveMirror) GetShort() string {
	return "移除毫秒镜像配置"
}

func (receiver RemoveMirror) GetLong() string {
	return "将毫秒镜像配置移除"
}

func (receiver RemoveMirror) Run(cmd *cobra.Command, args []string) {

	is := Lib.Ask{}.ConfirmationQuestion("是否加速 ghcr.io ？默认:y [y/n] ", true)
	if is {

	}

}
