package config

import (
	"mliev.com/1ms-helper/app/Command"
	"mliev.com/1ms-helper/app/Interfaces"
)

var Config []Interfaces.Command = []Interfaces.Command{
	Command.Config{},
	Command.Check{},
	Command.ConfigAccount{},
	Command.ConfigMirror{},
	Command.RemoveMirror{},
}
