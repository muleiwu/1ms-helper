package synology

import (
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
