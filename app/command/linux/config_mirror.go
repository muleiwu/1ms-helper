package linux

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
	"mliev.com/1ms-helper/pkg/mirror"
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
	// 检查Docker代理设置
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.WarnIfProxyConfigured() {
		color.Warn.Println("操作已取消")
		return
	}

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

		is := axon.Confirm("<warn>是否继续强行配置，且覆盖原配置文件？</>", false)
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

	// 使用公共方法配置镜像位置
	pm := mirror.PositionManager{}
	registryMirrors = pm.ConfigureMirrorPosition(mirrorURL, registryMirrors)
	config["registry-mirrors"] = registryMirrors

	// Docker DNS 配置检查
	dm := mirror.DNSManager{}
	dm.CheckAndFixDockerDNS(config, receiver)

	err = receiver.writeConfig(config)
	if err != nil {
		color.Error.Println("配置文件写入失败，" + err.Error())
		return
	}
	color.Success.Println("配置完成")

	receiver.reloadDocker()
}

func (receiver ConfigMirror) Command(name string, arg ...string) []byte {
	command := exec.Command(name, arg...)
	out, err := command.Output()
	if err != nil {
		color.Error.Println(err.Error())
	}

	return out
}

func (receiver ConfigMirror) reloadDocker() {
	dockerUtils := utils.DockerUtils{}
	dockerUtils.ReloadDocker()
}

// ReloadDocker 实现 DockerConfigWriter 接口
func (receiver ConfigMirror) ReloadDocker() {
	receiver.reloadDocker()
}

// WriteConfig 实现 DockerConfigWriter 接口
func (receiver ConfigMirror) WriteConfig(config map[string]any) error {
	return receiver.writeConfig(config)
}

func (receiver ConfigMirror) writeConfig(config map[string]any) error {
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

func (receiver ConfigMirror) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (receiver ConfigMirror) readConfig() (map[string]any, error) {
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

func (receiver ConfigMirror) getConfigFilePath() (string, error) {
	switch runtime.GOOS {
	case "linux":
		return receiver.getLinuxConfigFilePath(), nil
	//case "windows":
	//case "darwin":
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver ConfigMirror) getLinuxConfigFilePath() string {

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

func (receiver ConfigMirror) parseCommand(command string) map[string]string {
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
func (receiver ConfigMirror) getDockerServiceType() string {
	utils := utils.Utils{}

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

// ReadConfig 导出版本的readConfig方法，供外部包调用
func (receiver ConfigMirror) ReadConfig() (map[string]any, error) {
	return receiver.readConfig()
}
