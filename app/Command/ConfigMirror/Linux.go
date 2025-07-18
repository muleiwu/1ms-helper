package ConfigMirror

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/Lib"
	"mliev.com/1ms-helper/app/Utils"
)

type Linux struct {
}

func (receiver Linux) Run(cmd *cobra.Command, args []string) {

	path, err := receiver.getConfigFilePath()
	if err != nil {
		color.Errorln("文件不存在，路径：%s", path)
		return
	}

	color.Notice.Println("配置文件路径：", path)

	config, err := receiver.readConfig()

	if err != nil {
		config = make(map[string]any)
		config["log-level"] = "error"
		color.Error.Printf("读取配置文件失败: %v\n", err)

		is := Lib.Ask{}.ConfirmationQuestion("<warn>是否继续强行配置，且覆盖原配置文件？</>，默认:n [y/n] ", false)
		if !is {
			return
		}
	}

	registryMirrors, ok := config["registry-mirrors"].([]interface{})
	if !ok {
		//color.Warn.Println("配置文件中的 registry-mirrors 格式不正确，应为 []string 类型")
		//color.Warn.Printf("配置文件中的 registry-mirrors 数据是 %+v\n", config)
		//color.Warn.Printf("配置文件中的 registry-mirrors 数据类型 %T\n", config["registry-mirrors"])
		//color.Warn.Printf("配置文件中的 registry-mirrors 数据是 %+v\n", config["registry-mirrors"])
		registryMirrors = []interface{}{}
	}

	mirrorURL := "https://docker.1ms.run"
	fmt.Printf("%+v\n", registryMirrors)
	if receiver.containsMirror(mirrorURL, registryMirrors) {
		if registryMirrors[0].(string) == mirrorURL {
			color.Success.Println("您已经配置过毫秒镜像")
			receiver.reloadDocker()
			return
		}

		is := Lib.Ask{}.ConfirmationQuestion("检测到【毫秒镜像】不在首位，是否设置为首位加速？，默认:y [y/n] ", true)
		if !is {
			color.Warn.Println("配置已结束！！！")
			receiver.reloadDocker()
			return
		}

		registryMirrors = append([]any{mirrorURL}, receiver.removeMirror(mirrorURL, registryMirrors)...)
		config["registry-mirrors"] = registryMirrors
		err := receiver.writeConfig(config)
		if err != nil {
			color.Error.Println("配置文件写入失败，" + err.Error())
			return
		}
		color.Success.Println("配置完成")
	} else {
		registryMirrors = append([]any{mirrorURL}, registryMirrors...)
		config["registry-mirrors"] = registryMirrors
		err := receiver.writeConfig(config)
		if err != nil {
			color.Error.Println("配置文件写入失败，" + err.Error())
			return
		}
		color.Success.Println("配置完成")
	}

	receiver.reloadDocker()
}

func (receiver Linux) Command(name string, arg ...string) []byte {
	command := exec.Command(name, arg...)
	out, err := command.Output()
	if err != nil {
		color.Error.Println(err.Error())
	}

	return out
}

// Helper functions
func (receiver Linux) containsMirror(url string, mirrors []any) bool {
	for _, mirror := range mirrors {
		if mirror.(string) == url {
			return true
		}
	}
	return false
}

func (receiver Linux) reloadDocker() {

	is := Lib.Ask{}.ConfirmationQuestion("是否重新加载Docker配置文件（重启Docker）已便生效配置？，默认:n [y/n] ", false)

	if !is {
		color.Warn.Println("未重新加载启动Docker，请手动执行以下命令以便生效！！！")

		// 根据系统类型显示相应的手动命令
		serviceType := receiver.getDockerServiceType()
		switch serviceType {
		case "snap":
			color.Warn.Println("systemctl daemon-reload && systemctl restart snap.docker.dockerd")
		case "service":
			color.Warn.Println("service docker restart")
		default: // systemctl
			color.Warn.Println("systemctl daemon-reload && systemctl restart docker")
		}
		return
	}

	color.Notice.Println("即将重新加载Docker配置，并且重启Docker")

	// 获取Docker服务管理方式
	serviceType := receiver.getDockerServiceType()

	switch serviceType {
	case "snap":
		color.Notice.Println("检测到Docker通过Snap安装")
		color.Notice.Println("执行：systemctl daemon-reload ...")
		command := receiver.Command("systemctl", "daemon-reload")
		fmt.Println(string(command))

		color.Notice.Println("执行：systemctl restart snap.docker.dockerd ...")
		command = receiver.Command("systemctl", "restart", "snap.docker.dockerd")
		fmt.Println(string(command))
		// 延迟一秒再继续，不要太快否则会提示错误，虽然没问题，但是用户可能不这么认为
		time.Sleep(1 * time.Second)

	case "service":
		color.Notice.Println("检测到Ubuntu系统，使用service命令管理Docker")
		color.Notice.Println("执行：service docker restart ...")
		command := receiver.Command("service", "docker", "restart")
		fmt.Println(string(command))

	default: // systemctl
		color.Notice.Println("使用systemctl管理Docker服务")
		color.Notice.Println("执行：systemctl daemon-reload ...")
		command := receiver.Command("systemctl", "daemon-reload")
		fmt.Println(string(command))

		color.Notice.Println("执行：systemctl restart docker ...")
		command = receiver.Command("systemctl", "restart", "docker")
		fmt.Println(string(command))
	}

	color.Notice.Println("执行：docker info ...")
	command := receiver.Command("docker", "info")
	fmt.Println(string(command))
}

func (receiver Linux) removeMirror(url string, mirrors []any) []any {
	var result []any
	for _, mirror := range mirrors {
		if mirror != url {
			result = append(result, mirror)
		}
	}
	return result
}

func (receiver Linux) writeConfig(config map[string]any) error {
	configFilePath, err := receiver.getConfigFilePath()
	if err != nil {
		return fmt.Errorf("获取配置文件路径失败: %s", err.Error())
	}

	if err := receiver.ensureDirectoryExists(configFilePath); err != nil {
		return fmt.Errorf("创建目录失败: %s", err.Error())
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置数据失败: %s", err.Error())
	}

	err = os.WriteFile(configFilePath, data, 0644)
	if err != nil {
		return fmt.Errorf("写入配置文件失败: %s", err.Error())
	}

	return nil
}

func (receiver Linux) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (receiver Linux) readConfig() (map[string]any, error) {
	path, err := receiver.getConfigFilePath()
	if err != nil {
		return nil, err
	}

	// Go判断文件是否存在

	config := map[string]any{}

	// 判断文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		color.Warnf("文件不存在，路径：%s", path)
		return config, nil
	} else if err != nil {
		return nil, fmt.Errorf("无法访问配置文件 %s: %v", path, err)
	}

	// 如果文件存在，继续读取文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析配置文件内容
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	//fmt.Printf("读取文件内容：%+v\n", config)
	return config, nil

}

func (receiver Linux) getConfigFilePath() (string, error) {
	switch runtime.GOOS {
	case "linux":
		return receiver.getLinuxConfigFilePath(), nil
	//case "windows":
	//case "darwin":
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver Linux) getLinuxConfigFilePath() string {

	output := receiver.Command("bash", "-c", "ps aux | grep dockerd | grep -v grep")

	command := ""
	lines := strings.Split(string(output), "\n") // 按行分割
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue // 跳过空行
		}

		// 按空格分割字段
		fields := strings.Fields(line)
		if len(fields) < 11 {
			fmt.Println("Unexpected format:", line)
			continue
		}

		// 提取命令及参数（从第11个字段开始）
		command = strings.Join(fields[10:], " ")
		break
	}

	parseCommand := receiver.parseCommand(command)

	if _, ok := parseCommand["config-file"]; ok {
		return parseCommand["config-file"]
	}

	return "/etc/docker/daemon.json"
}

func (receiver Linux) parseCommand(command string) map[string]string {
	// 初始化结果存储
	params := make(map[string]string)

	// 分割命令字符串
	parts := strings.Fields(command)

	// 第一个部分是程序路径
	if len(parts) > 0 {
		params["program"] = parts[0]
	}

	// 解析参数部分
	for i := 1; i < len(parts); i++ {
		part := parts[i]
		if strings.HasPrefix(part, "--") {
			// 如果参数是以 "--" 开头的，解析为键值对
			if strings.Contains(part, "=") {
				keyValue := strings.SplitN(part[2:], "=", 2) // 去掉 "--" 并分割
				params[keyValue[0]] = keyValue[1]
			} else {
				// 如果参数没有值（例如 --flag），将值设为空字符串
				params[part[2:]] = ""
			}
		} else if strings.HasPrefix(part, "-") {
			// 如果参数是以 "-" 开头的（短参数）
			params[part[1:]] = ""
		} else {
			// 处理非参数部分，例如位置参数
			params[fmt.Sprintf("arg%d", i)] = part
		}
	}

	return params
}

// getDockerServiceType 检测Docker服务管理方式
// 返回: "snap", "service", "systemctl"
func (receiver Linux) getDockerServiceType() string {
	utils := Utils.Utils{}

	// 首先检查是否为snap安装
	if isSnap, _ := utils.IsSnapDocker(); isSnap {
		return "snap"
	}

	// 检查是否为Ubuntu系统
	if utils.IsRunningOnUbuntu() {
		// 检查systemctl是否可用且Docker服务存在
		if _, err := exec.LookPath("systemctl"); err == nil {
			// 检查docker服务是否存在于systemd中
			if out, err := exec.Command("systemctl", "list-unit-files", "docker.service").Output(); err == nil {
				if strings.Contains(string(out), "docker.service") {
					return "systemctl"
				}
			}
		}

		// 检查service命令是否可用
		if _, err := exec.LookPath("service"); err == nil {
			// 检查docker服务是否存在
			if out, err := exec.Command("service", "--status-all").Output(); err == nil {
				if strings.Contains(string(out), "docker") {
					return "service"
				}
			}
		}

		// 默认尝试systemctl（对于较新的Ubuntu版本）
		return "systemctl"
	}

	// 非Ubuntu系统，默认使用systemctl
	return "systemctl"
}
