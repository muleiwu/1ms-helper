package Utils

import (
	"os"
	"os/exec"
	"strings"
)

type Utils struct {
}

func (receiver Utils) Command(name string, arg ...string) ([]byte, error) {
	command := exec.Command(name, arg...)
	out, err := command.Output()
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (receiver Utils) IsRunningOnSynology() bool {
	// 检查多个群晖特有文件
	synologyFiles := []string{
		"/etc/synoinfo.conf",
		"/etc/VERSION",
		"/usr/syno/bin/synoups",
	}

	for _, file := range synologyFiles {
		if _, err := os.Stat(file); err == nil {
			return true
		}
	}

	// 检查进程列表
	if out, err := exec.Command("ps", "-ef").Output(); err == nil {
		if strings.Contains(string(out), "synoservice") {
			return true
		}
	}

	return false
}
