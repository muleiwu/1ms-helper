package Interfaces

import "github.com/spf13/cobra"

type Command interface {
	GetUse() string
	GetShort() string
	GetLong() string
	Run(cmd *cobra.Command, args []string)
}
