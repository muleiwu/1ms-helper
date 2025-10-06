package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Synology struct {
}

// 获取内核版本 (去除+号)
func (r Synology) GetKernelVersion() string {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.ReplaceAll(string(out), "+", ""))
}

// 获取平台名称
func (r Synology) GetPlatform() string {
	return r.getKeyValue("/etc.defaults/synoinfo.conf", "platform_name")
}

// 获取 DSM 版本 (major.minor)
func (r Synology) GetDSMVersion() string {
	major := r.getKeyValue("/etc.defaults/VERSION", "majorversion")
	minor := r.getKeyValue("/etc.defaults/VERSION", "minorversion")
	return fmt.Sprintf("%s.%s", major, minor)
}

// 从类似 key="value" 格式的文件中获取指定键的值
func (r Synology) getKeyValue(filepath, key string) string {
	file, err := os.Open(filepath)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, key+"=") {
			// 去除引号
			value := strings.Trim(strings.SplitN(line, "=", 2)[1], `"`)
			return strings.TrimSpace(value)
		}
	}
	return ""
}
