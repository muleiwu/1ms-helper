package Command

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"
	RemoveMirror2 "mliev.com/1ms-helper/app/Command/RemoveMirror"
	"mliev.com/1ms-helper/app/Utils"
)

type RemoveAccount struct {
}

func (receiver RemoveAccount) GetUse() string {
	return "remove:account"
}

func (receiver RemoveAccount) GetShort() string {
	return "配置毫秒镜像账号"
}

func (receiver RemoveAccount) GetLong() string {
	return "帮助你快速配置所有的毫秒支持的docker代理仓库的镜像地址"
}

func (receiver RemoveAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := Utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	// 检查是否是群晖系统
	isRunningOnSynology := Utils.Utils{}.IsRunningOnSynology()
	if isRunningOnSynology {
		// 运行在群晖系统上
		RemoveMirror2.Synology{}.Run(cmd, args)
	} else {
		RemoveMirror2.Linux{}.Run(cmd, args)
	}

}

func (receiver RemoveAccount) readConfig() (map[string]any, error) {
	path, err := receiver.getConfigFilePath()
	if err != nil {
		return nil, err
	}

	// Go判断文件是否存在

	config := map[string]any{}

	// 判断文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return config, nil
	} else if err != nil {
		return nil, fmt.Errorf("无法访问配置文件 %s: %v", path, err)
	}

	// 如果文件存在，继续读取文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	//{
	//        "docker.1ms.run": {
	//            "auth": "=="
	//        },
	//        "https://index.docker.io/v1/": {
	//            "auth": "=="
	//        }
	//    }
	// 解析配置文件内容
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return config, nil

}

func (receiver RemoveAccount) getConfigFilePath() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return receiver.getWindowsConfigFilePath(), nil
	case "darwin":
		return receiver.getDarwinConfigFilePath(), nil
	case "linux":
		return receiver.getLinuxConfigFilePath()
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver RemoveAccount) getWindowsConfigFilePath() string {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)

	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json"
}

func (receiver RemoveAccount) getLinuxConfigFilePath() (string, error) {
	// 获取当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	isSnapDocker, err := Utils.Utils{}.IsSnapDocker()
	if err != nil {
		return "", err
	}

	if isSnapDocker {
		return fmt.Sprintf("%s/snap/docker/current/.docker/config.json", homeDir), nil
	}

	// 拼接配置文件路径
	return homeDir + "/.docker/config.json", nil
}

func (receiver RemoveAccount) getDarwinConfigFilePath() string {
	// 获取当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	// 拼接配置文件路径
	return homeDir + "/.docker/config.json"
}
