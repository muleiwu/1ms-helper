package linux

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type RemoveAccount struct {
}

func (receiver RemoveAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.RunInternal(cmd, args)
}

// RunInternal 内部执行方法，跳过Docker检查
func (receiver RemoveAccount) RunInternal(cmd *cobra.Command, args []string) {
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
	confirmed := axon.Confirm(fmt.Sprintf("<warn>确认要移除所有 %d 个已配置的账号?  </>", len(configuredRegistries)), false)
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

// writeConfig 写入配置文件，支持多路径写入
func (receiver RemoveAccount) writeConfig(config map[string]any) error {
	_, writePaths, err := receiver.getConfigFilePaths()
	if err != nil {
		return fmt.Errorf("获取配置文件路径失败: %s", err.Error())
	}

	// 序列化配置数据
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置数据失败: %s", err.Error())
	}

	// 写入所有路径
	var writeErrors []string
	successCount := 0

	for _, path := range writePaths {
		// 确保目录存在
		if err := receiver.ensureDirectoryExists(path); err != nil {
			writeErrors = append(writeErrors, fmt.Sprintf("创建目录 %s 失败: %s", filepath.Dir(path), err.Error()))
			continue
		}

		// 写入文件
		err = os.WriteFile(path, data, 0644)
		if err != nil {
			writeErrors = append(writeErrors, fmt.Sprintf("写入配置文件 %s 失败: %s", path, err.Error()))
			continue
		}

		successCount++
		color.Success.Printf("✓ 配置已写入: %s\n", path)
	}

	// 如果有写入错误但至少有一个成功，显示警告
	if len(writeErrors) > 0 {
		if successCount > 0 {
			color.Warn.Println("部分配置文件写入失败:")
			for _, errMsg := range writeErrors {
				color.Warn.Printf("  - %s\n", errMsg)
			}
			// 至少有一个成功，不返回错误
			return nil
		} else {
			// 所有写入都失败
			return fmt.Errorf("配置文件写入失败:\n%s", strings.Join(writeErrors, "\n"))
		}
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

// readConfig 读取配置文件，支持多路径读取和合并
func (receiver RemoveAccount) readConfig() (map[string]any, error) {
	readPaths, _, err := receiver.getConfigFilePaths()
	if err != nil {
		return nil, err
	}

	config := map[string]any{}

	// 如果没有需要读取的路径（两个配置都不存在），返回空配置
	if len(readPaths) == 0 {
		return config, nil
	}

	// 读取并合并所有路径的配置
	for i, path := range readPaths {
		// 判断文件是否存在
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, fmt.Errorf("无法访问配置文件 %s: %v", path, err)
		}

		// 读取文件内容
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取配置文件 %s 失败: %v", path, err)
		}

		// 解析配置文件内容
		var tmpConfig map[string]any
		if err := json.Unmarshal(data, &tmpConfig); err != nil {
			return nil, fmt.Errorf("解析配置文件 %s 失败: %v", path, err)
		}

		// 如果是第一个配置，直接使用
		if i == 0 {
			config = tmpConfig
			continue
		}

		// 合并配置：以第一个配置（标准路径）为准，合并 auths
		receiver.mergeConfig(&config, tmpConfig)
	}

	return config, nil
}

// mergeConfig 合并两个配置，将 src 的 auths 合并到 dst
// 如果有相同的 registry，保留 dst 中的配置
func (receiver RemoveAccount) mergeConfig(dst *map[string]any, src map[string]any) {
	// 获取 dst 的 auths
	dstAuths, dstOk := (*dst)["auths"].(map[string]any)
	if !dstOk {
		dstAuths = map[string]any{}
	}

	// 获取 src 的 auths
	srcAuths, srcOk := src["auths"].(map[string]any)
	if !srcOk {
		return
	}

	// 合并 auths，dst 中不存在的 registry 从 src 中添加
	for registry, auth := range srcAuths {
		if _, exists := dstAuths[registry]; !exists {
			dstAuths[registry] = auth
			color.Debug.Printf("从备用路径合并凭据: %s\n", registry)
		}
	}

	(*dst)["auths"] = dstAuths
}

// fileExists 检查文件是否存在
func (receiver RemoveAccount) fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// getConfigFilePaths 获取需要处理的配置文件路径
// 返回: (读取路径列表, 写入路径列表, error)
func (receiver RemoveAccount) getConfigFilePaths() ([]string, []string, error) {
	homeDir, err := receiver.getLinuxUserHomeDir()
	if err != nil {
		return nil, nil, fmt.Errorf("获取用户主目录失败: %s", err.Error())
	}

	standardPath := homeDir + "/.docker/config.json"

	// 检测是否为 Snap Docker
	isSnapDocker, err := utils.Utils{}.IsSnapDocker()
	if err != nil {
		color.Warn.Println(fmt.Sprintf("检测Snap Docker安装状态失败: %s\n提示: 这可能是因为系统不支持snap或权限不足", err.Error()))
	}

	if !isSnapDocker {
		color.Info.Printf("使用标准Docker配置路径: %s\n", standardPath)
		return []string{standardPath}, []string{standardPath}, nil
	}

	snapPath := fmt.Sprintf("%s/snap/docker/current/.docker/config.json", homeDir)

	standardExists := receiver.fileExists(standardPath)
	snapExists := receiver.fileExists(snapPath)

	switch {
	case standardExists && !snapExists:
		// 只有标准路径存在
		color.Info.Printf("检测到Snap Docker，标准路径配置已存在: %s\n", standardPath)
		return []string{standardPath}, []string{standardPath}, nil
	case !standardExists && snapExists:
		// 只有 Snap 路径存在
		color.Info.Printf("检测到Snap Docker，Snap路径配置已存在: %s\n", snapPath)
		return []string{snapPath}, []string{snapPath}, nil
	case standardExists && snapExists:
		// 两个都存在，需要合并后双写
		color.Info.Printf("检测到Snap Docker，两个路径配置都存在，将合并配置\n")
		color.Info.Printf("  - 标准路径: %s\n", standardPath)
		color.Info.Printf("  - Snap路径: %s\n", snapPath)
		return []string{standardPath, snapPath}, []string{standardPath, snapPath}, nil
	default:
		// 两个都不存在，双写
		color.Info.Printf("检测到Snap Docker，配置文件不存在，将同时写入两个路径以确保兼容性\n")
		color.Info.Printf("  - 标准路径: %s\n", standardPath)
		color.Info.Printf("  - Snap路径: %s\n", snapPath)
		return nil, []string{standardPath, snapPath}, nil
	}
}

// getConfigFilePath 获取配置文件路径（已废弃，保留用于兼容性）
// 新代码应使用 getConfigFilePaths()
func (receiver RemoveAccount) getConfigFilePath() (string, error) {
	readPaths, _, err := receiver.getConfigFilePaths()
	if err != nil {
		return "", err
	}
	if len(readPaths) > 0 {
		return readPaths[0], nil
	}
	// 返回标准路径作为默认值
	homeDir, err := receiver.getLinuxUserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %s", err.Error())
	}
	return homeDir + "/.docker/config.json", nil
}

// getLinuxUserHomeDir 获取Linux用户主目录的多种方法
func (receiver RemoveAccount) getLinuxUserHomeDir() (string, error) {
	var homeDir string

	// 方法1: 使用环境变量 $HOME (最常用和可靠的方法)
	if homeDir = os.Getenv("HOME"); homeDir != "" {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		}
	}

	// 方法2: 使用Go标准库方法
	if tmpHomeDir, err := os.UserHomeDir(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(tmpHomeDir); err == nil && info.IsDir() {
			return tmpHomeDir, nil
		}
	}

	// 方法3: 通过当前用户信息获取
	if tmpHomeDir, err := receiver.getHomeDirFromUser(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(tmpHomeDir); err == nil && info.IsDir() {
			return tmpHomeDir, nil
		}
	}

	// 方法4: 通过解析/etc/passwd文件获取（最后的备用方案）
	if tmpHomeDir, err := receiver.getHomeDirFromPasswd(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(tmpHomeDir); err == nil && info.IsDir() {
			return tmpHomeDir, nil
		}
	}

	// 所有方法都失败了，返回详细的错误信息
	return "", fmt.Errorf(`无法获取用户主目录，已尝试以下方法均失败:
1. 环境变量 $HOME
2. Go标准库 os.UserHomeDir()
3. 系统用户信息查询
4. 解析 /etc/passwd 文件

故障排除建议:
- 检查 $HOME 环境变量是否正确设置: echo $HOME
- 确认当前用户有权限访问主目录
- 检查文件系统是否正常挂载
- 确认系统用户配置正常: id $(whoami)`)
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
