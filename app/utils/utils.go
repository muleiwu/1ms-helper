/*
Package Utils 提供应用程序的通用工具函数

本包包含系统检测、命令执行等实用工具函数，
支持跨平台操作和环境检测。
*/

package utils

import (
	"os"
	"os/exec"
	"strings"
)

// Utils 工具类结构体
type Utils struct {
}

// Command 执行系统命令并返回输出
// name: 命令名称
// arg: 命令参数
// 返回: 命令输出和错误信息
func (receiver Utils) Command(name string, arg ...string) ([]byte, error) {
	command := exec.Command(name, arg...)
	out, err := command.Output()
	if err != nil {
		return nil, err
	}

	return out, nil
}

// IsRunningOnSynology 检测是否运行在群晖(Synology)系统上
// 通过检查群晖特有的文件和进程来判断
// 返回: true表示运行在群晖系统上
func (receiver Utils) IsRunningOnSynology() bool {
	// 检查多个群晖特有文件
	synologyFiles := []string{
		"/etc/synoinfo.conf",    // 群晖系统信息配置文件
		"/etc/VERSION",          // 群晖版本信息文件
		"/usr/syno/bin/synoups", // 群晖UPS服务二进制文件
	}

	// 遍历检查每个特征文件是否存在
	for _, file := range synologyFiles {
		if _, err := os.Stat(file); err == nil {
			return true
		}
	}

	// 检查进程列表中是否包含群晖特有进程
	if out, err := exec.Command("ps", "-ef").Output(); err == nil {
		if strings.Contains(string(out), "synoservice") {
			return true
		}
	}

	return false
}

// IsSnapDocker 检测Docker是否通过Snap包管理器安装
// Snap是Ubuntu等Linux发行版使用的包管理器
// 返回: bool表示是否为Snap安装的Docker，error表示检测过程中的错误
func (receiver Utils) IsSnapDocker() (bool, error) {
	// 检查snap命令是否存在
	_, err := exec.LookPath("snap")
	if err != nil {
		// snap命令不存在，说明系统不支持或未安装snap
		return false, nil
	}

	// 执行snap list命令并检查docker是否在已安装列表中
	output, err := receiver.Command("bash", "-c", "snap list | grep docker")
	if err != nil {
		// 命令执行失败，可能是权限问题或docker未通过snap安装
		return false, err
	}

	// 如果输出为空，说明docker不是通过snap安装的
	if strings.TrimSpace(string(output)) == "" {
		return false, nil
	}

	return true, nil
}

// IsRunningOnUbuntu 检测是否运行在Ubuntu系统上
// 通过检查特定的文件和内容来判断
// 返回: true表示运行在Ubuntu系统上
func (receiver Utils) IsRunningOnUbuntu() bool {
	// 检查 /etc/os-release 文件是否存在
	if content, err := os.ReadFile("/etc/os-release"); err == nil {
		// 检查文件内容中是否包含 "Ubuntu"
		if strings.Contains(string(content), "Ubuntu") {
			return true
		}
	}
	return false
}
