package synology

import (
	"os/exec"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigMirror struct {
}

func (receiver ConfigMirror) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.RunInternal(cmd, args)
}

// RunInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigMirror) RunInternal(cmd *cobra.Command, args []string) {
	// 检查是否是群晖系统
	color.Info.Printf("群晖系统内核：%s 平台：%s 版本：%s", utils.Synology{}.GetDSMVersion(), utils.Synology{}.GetPlatform(), utils.Synology{}.GetDSMVersion())

	color.Warnln("暂时不支持配置使用命令配置，建议手动配置")
	color.Warnln("配置参考：https://www.mliev.com/docs/1ms.run/config-mirror/synology")
	return

	///var/packages/ContainerManager  和  /var/packages/Docker 就行有哪个目录改哪个
	path := "/var/packages/ContainerManager/target/etc/docker/daemon.json"
	if !receiver.checkFileExists(path) {
		path = "/var/packages/Docker/target/etc/docker/daemon.json"
	}
	if !receiver.checkFileExists(path) {
		return
	}

	cmdStr := "cat " + path
	out, err := exec.Command("sh", "-c", cmdStr).Output()
	if err != nil {
		return
	}

	println(string(out))
}

func (receiver ConfigMirror) checkFileExists(path string) bool {
	cmdStr := "ls " + path
	out, err := exec.Command("sh", "-c", cmdStr).Output()
	if err != nil {
		return false
	}
	if string(out) == "" {
		return false
	}
	return true
}
