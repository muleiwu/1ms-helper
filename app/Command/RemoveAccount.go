package Command

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/Lib"
	"mliev.com/1ms-helper/app/Utils"
)

type RemoveAccount struct {
}

func (receiver RemoveAccount) GetUse() string {
	return "remove:account"
}

func (receiver RemoveAccount) GetShort() string {
	return "移除毫秒镜像账号配置"
}

func (receiver RemoveAccount) GetLong() string {
	return "帮助你快速移除所有已配置的毫秒支持的docker代理仓库的镜像账号"
}

func (receiver RemoveAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := Utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查
func (receiver RemoveAccount) runInternal(cmd *cobra.Command, args []string) {
	color.Info.Println("正在检查当前配置的账号信息...")

	config, err := receiver.readConfig()
	if err != nil {
		color.Error.Println(fmt.Sprintf("配置文件读取失败: %s", err.Error()))
		os.Exit(1)
	}

	auths, ok := config["auths"].(map[string]any)
	if !ok {
		color.Warn.Println("未找到任何账号配置")
		return
	}

	// 定义所有可能配置的镜像仓库
	registries := []struct {
		key  string
		name string
	}{
		//{"https://index.docker.io/v1/", "Docker Hub"},
		{"docker.1ms.run", "Docker Container Registry For 毫秒镜像"},
		{"ghcr.1ms.run", "GitHub Container Registry For 毫秒镜像"},
		{"gcr.1ms.run", "Google Container Registry For 毫秒镜像"},
		{"nvcr.1ms.run", "NVIDIA Container Registry For 毫秒镜像"},
		{"quay.1ms.run", "Quay.io Container Registry For 毫秒镜像"},
		{"elastic.1ms.run", "Elastic Docker Registry For 毫秒镜像"},
		{"mcr.1ms.run", "Microsoft Container Registry For 毫秒镜像"},
		{"k8s.1ms.run", "Kubernetes Registry For 毫秒镜像"},
	}

	// 检查哪些仓库已配置
	configuredRegistries := []struct {
		key  string
		name string
	}{}

	for _, registry := range registries {
		if _, exists := auths[registry.key]; exists {
			configuredRegistries = append(configuredRegistries, registry)
		}
	}

	if len(configuredRegistries) == 0 {
		color.Success.Println("未找到任何已配置的镜像仓库账号")
		return
	}

	// 显示已配置的账号
	color.Notice.Println("发现以下已配置的镜像仓库账号:")
	for i, registry := range configuredRegistries {
		color.Comment.Printf("  %d. %s (%s)\n", i+1, registry.name, registry.key)
	}

	// 确认是否要移除
	confirmed := Lib.Ask{}.ConfirmationQuestion(fmt.Sprintf("<warn>确认要移除所有 %d 个已配置的账号? [y/n] </>", len(configuredRegistries)), false)
	if !confirmed {
		color.Info.Println("操作已取消")
		return
	}

	// 移除账号配置
	removedCount := 0
	for _, registry := range configuredRegistries {
		delete(auths, registry.key)
		removedCount++
		color.Success.Printf("已移除 %s (%s)\n", registry.name, registry.key)

		if registry.key == "docker.1ms.run" {
			if configInfo, exists := auths["https://index.docker.io/v1/"]; exists {
				// 类型断言为 map[string]any
				if dockerHubConfig, ok := configInfo.(map[string]any); ok {
					if dockerHubAuth, authExists := dockerHubConfig["auth"]; authExists {
						// 获取当前 docker.1ms.run 的 auth 值
						if dockerMsConfig, ok := auths["docker.1ms.run"].(map[string]any); ok {
							if dockerMsAuth, authExists := dockerMsConfig["auth"]; authExists {
								// 比较两个 auth 值是否一致
								if dockerHubAuth == dockerMsAuth {
									delete(auths, "https://index.docker.io/v1/")
									// removedCount++
									// color.Success.Printf("已移除 Docker Hub (%s) - auth值与毫秒镜像一致\n", "https://index.docker.io/v1/")
								}
							}
						}
					}
				}
			}
		}
	}

	// 如果auths为空，保留空的auths对象
	config["auths"] = auths

	// 保存配置
	err = receiver.writeConfig(config)
	if err != nil {
		color.Error.Println(fmt.Sprintf("配置文件写入失败: %s", err.Error()))
		os.Exit(1)
	}

	color.Success.Printf("成功移除 %d 个镜像仓库账号配置\n", removedCount)
}

func (receiver RemoveAccount) writeConfig(config map[string]any) error {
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

func (receiver RemoveAccount) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (receiver RemoveAccount) readConfig() (map[string]any, error) {
	path, err := receiver.getConfigFilePath()
	if err != nil {
		return nil, err
	}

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

	// 解析配置文件内容
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return config, nil
}

func (receiver RemoveAccount) getConfigFilePath() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return receiver.getWindowsConfigFilePath()
	case "darwin":
		return receiver.getDarwinConfigFilePath()
	case "linux":
		return receiver.getLinuxConfigFilePath()
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver RemoveAccount) getWindowsConfigFilePath() (string, error) {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json", nil
}

func (receiver RemoveAccount) getLinuxConfigFilePath() (string, error) {
	// 尝试多种方法获取用户主目录
	homeDir, err := receiver.getLinuxUserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %s", err.Error())
	}

	// 检测Docker安装方式并返回对应的配置文件路径
	isSnapDocker, err := Utils.Utils{}.IsSnapDocker()
	if err != nil {
		color.Warn.Println(fmt.Sprintf("检测Snap Docker安装状态失败: %s\n提示: 这可能是因为系统不支持snap或权限不足", err.Error()))
	}

	var configPath string
	if isSnapDocker {
		configPath = fmt.Sprintf("%s/snap/docker/current/.docker/config.json", homeDir)
		color.Info.Printf("检测到Snap安装的Docker，使用配置路径: %s\n", configPath)
	} else {
		configPath = homeDir + "/.docker/config.json"
		color.Info.Printf("使用标准Docker配置路径: %s\n", configPath)
	}

	return configPath, nil
}

// getLinuxUserHomeDir 获取Linux用户主目录的多种方法
func (receiver RemoveAccount) getLinuxUserHomeDir() (string, error) {
	var homeDir string
	var lastErr error

	// 方法1: 使用环境变量 $HOME (最常用和可靠的方法)
	if homeDir = os.Getenv("HOME"); homeDir != "" {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("$HOME环境变量指向的目录不存在或不可访问: %s", homeDir)
		}
	}

	// 方法2: 使用Go标准库方法
	if homeDir, err := os.UserHomeDir(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("os.UserHomeDir()返回的目录不存在或不可访问: %s", homeDir)
		}
	} else {
		lastErr = fmt.Errorf("os.UserHomeDir()调用失败: %v", err)
	}

	// 方法3: 通过当前用户信息获取
	if homeDir, err := receiver.getHomeDirFromUser(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("用户信息获取的主目录不存在或不可访问: %s", homeDir)
		}
	} else {
		lastErr = fmt.Errorf("通过用户信息获取主目录失败: %v", err)
	}

	// 方法4: 通过解析/etc/passwd文件获取（最后的备用方案）
	if homeDir, err := receiver.getHomeDirFromPasswd(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("/etc/passwd中的主目录不存在或不可访问: %s", homeDir)
		}
	} else {
		lastErr = fmt.Errorf("解析/etc/passwd文件失败: %v", err)
	}

	// 所有方法都失败了，返回详细的错误信息
	return "", fmt.Errorf(`无法获取用户主目录，已尝试以下方法均失败:
1. 环境变量 $HOME
2. Go标准库 os.UserHomeDir()
3. 系统用户信息查询
4. 解析 /etc/passwd 文件

最后一个错误: %v

故障排除建议:
- 检查 $HOME 环境变量是否正确设置: echo $HOME
- 确认当前用户有权限访问主目录
- 检查文件系统是否正常挂载
- 确认系统用户配置正常: id $(whoami)`, lastErr)
}

func (receiver RemoveAccount) getDarwinConfigFilePath() (string, error) {
	// 获取当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// 拼接配置文件路径
	return homeDir + "/.docker/config.json", nil
}

// getHomeDirFromUser 通过系统用户信息获取主目录
func (receiver RemoveAccount) getHomeDirFromUser() (string, error) {
	// 获取当前用户信息
	currentUser, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("获取当前用户信息失败: %v", err)
	}

	if currentUser.HomeDir == "" {
		return "", fmt.Errorf("用户信息中主目录为空")
	}

	return currentUser.HomeDir, nil
}

// getHomeDirFromPasswd 通过解析/etc/passwd文件获取主目录
func (receiver RemoveAccount) getHomeDirFromPasswd() (string, error) {
	// 获取当前用户ID
	currentUser, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("获取当前用户信息失败: %v", err)
	}

	// 读取/etc/passwd文件
	content, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return "", fmt.Errorf("读取/etc/passwd文件失败: %v", err)
	}

	// 解析文件内容，查找当前用户的条目
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		// passwd文件格式: username:password:uid:gid:gecos:home:shell
		fields := strings.Split(line, ":")
		if len(fields) >= 6 {
			// 检查用户名或UID是否匹配
			if fields[0] == currentUser.Username || fields[2] == currentUser.Uid {
				homeDir := fields[5]
				if homeDir == "" {
					return "", fmt.Errorf("在/etc/passwd中找到用户 %s，但主目录字段为空", currentUser.Username)
				}
				return homeDir, nil
			}
		}
	}

	return "", fmt.Errorf("在/etc/passwd中未找到用户 %s (UID: %s)", currentUser.Username, currentUser.Uid)
}
