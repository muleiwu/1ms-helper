package synology

import (
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
)

type Check struct {
	linux.Check
}

func (receiver Check) Run(cmd *cobra.Command, args []string) {
	receiver.Check.Run(cmd, args)
}
