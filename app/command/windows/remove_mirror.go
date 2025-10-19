package windows

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type RemoveMirror struct{}

func (receiver RemoveMirror) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	path, err := receiver.getConfigFilePath()
	if err != nil {
		color.Errorln("文件路径获取失败：%s", err.Error())
		return
	}

	color.Notice.Println("配置文件路径：", path)

	config, err := receiver.readConfig()

	if err != nil {
		color.Error.Printf("读取配置文件失败: %v\n", err)
		return
	}

	registryMirrors, ok := config["registry-mirrors"].([]interface{})
	if !ok {
		color.Warn.Println("因为不存在毫秒镜像配置，所以您不需要移除配置！")
		return
	}

	mirrorURL := "https://docker.1ms.run"
	fmt.Printf("%+v\n", registryMirrors)
	if receiver.containsMirror(mirrorURL, registryMirrors) {
		if registryMirrors[0].(string) == mirrorURL {
			// 移除毫秒镜像配置
			color.Success.Println("正在移除毫秒镜像配置...")
			registryMirrors = receiver.removeMirror(mirrorURL, registryMirrors)
			config["registry-mirrors"] = registryMirrors
			err := receiver.writeConfig(config)
			if err != nil {
				color.Error.Println("配置文件写入失败，" + err.Error())
				return
			}
			receiver.reloadDocker()
			color.Success.Println("毫秒镜像配置移除成功")
			return
		}

		color.Success.Println("没有发现毫秒镜像配置，无需移除配置")
	}

	receiver.reloadDocker()
}

// getConfigFilePath 获取 Windows Docker Desktop 的配置文件路径
func (receiver RemoveMirror) getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", errors.New("无法获取用户主目录")
	}
	return filepath.Join(homeDir, ".docker", "daemon.json"), nil
}

// readConfig 读取配置文件
func (receiver RemoveMirror) readConfig() (map[string]any, error) {
	path, err := receiver.getConfigFilePath()
	if err != nil {
		return nil, err
	}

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

	return config, nil
}

// writeConfig 写入配置文件
func (receiver RemoveMirror) writeConfig(config map[string]any) error {
	configFilePath, err := receiver.getConfigFilePath()
	if err != nil {
		return fmt.Errorf("获取配置文件路径失败: %s", err.Error())
	}

	if err := receiver.ensureDirectoryExists(configFilePath); err != nil {
		return fmt.Errorf("创建目录失败: %s", err.Error())
	}

	registryMirrors, ok := config["registry-mirrors"]

	if !ok || registryMirrors == nil {
		config["registry-mirrors"] = []string{}
	}

	if len(registryMirrors.([]any)) == 0 {
		config["registry-mirrors"] = []string{}
	} else {
		config["registry-mirrors"] = registryMirrors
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

// ensureDirectoryExists 确保目录存在
func (receiver RemoveMirror) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

// containsMirror 检查镜像是否已配置
func (receiver RemoveMirror) containsMirror(url string, mirrors []any) bool {
	for _, mirror := range mirrors {
		if mirror.(string) == url {
			return true
		}
	}
	return false
}

// removeMirror 从列表中移除特定镜像
func (receiver RemoveMirror) removeMirror(url string, mirrors []any) []any {
	var result []any
	for _, mirror := range mirrors {
		if mirror != url {
			result = append(result, mirror)
		}
	}
	return result
}

// reloadDocker 重启 Docker Desktop (Windows 专用)
func (receiver RemoveMirror) reloadDocker() {
	dockerUtils := utils.DockerUtils{}
	dockerUtils.RestartDockerDesktop()
}
