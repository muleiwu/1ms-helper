/*
Package utils 提供 Podman 相关的工具函数

本包整合了 Podman 配置、检测、状态检查等公共功能，
支持 Linux 和 macOS 平台的 Podman 镜像加速配置。
*/

package utils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/gookit/color"
	Dto "mliev.com/1ms-helper/app/dto"
)

// PodmanUtils Podman 工具类结构体
type PodmanUtils struct{}

// 1ms 镜像加速地址
const PodmanMirrorURL = "docker.1ms.run"

// 系统级配置文件路径
const SystemRegistriesConfPath = "/etc/containers/registries.conf"

// DetectPodmanInstalled 检测 Podman 是否安装
func (p PodmanUtils) DetectPodmanInstalled() bool {
	_, err := exec.LookPath("podman")
	return err == nil
}

// GetPodmanVersion 获取 Podman 版本信息
func (p PodmanUtils) GetPodmanVersion() (string, error) {
	cmd := exec.Command("podman", "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("获取 Podman 版本失败: %v", err)
	}

	// 解析版本字符串，格式通常为 "podman version 4.5.0"
	versionStr := strings.TrimSpace(string(output))
	parts := strings.Fields(versionStr)
	if len(parts) >= 3 {
		return parts[2], nil
	}
	if len(parts) >= 1 {
		// 尝试返回最后一个部分作为版本号
		return parts[len(parts)-1], nil
	}

	return versionStr, nil
}

// IsRunningAsRoot 检查是否以 root 权限运行
func (p PodmanUtils) IsRunningAsRoot() bool {
	return os.Getuid() == 0
}

// GetConfigFilePath 获取配置文件路径
// 根据权限级别返回系统级或用户级路径
// root 权限返回 /etc/containers/registries.conf
// 非 root 权限返回 ~/.config/containers/registries.conf
func (p PodmanUtils) GetConfigFilePath() (string, error) {
	if p.IsRunningAsRoot() {
		return SystemRegistriesConfPath, nil
	}

	// 用户级配置路径
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %v", err)
	}

	return filepath.Join(homeDir, ".config", "containers", "registries.conf"), nil
}

// GetUserConfigFilePath 获取用户级配置文件路径
func (p PodmanUtils) GetUserConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %v", err)
	}

	return filepath.Join(homeDir, ".config", "containers", "registries.conf"), nil
}

// GetSystemConfigFilePath 获取系统级配置文件路径
func (p PodmanUtils) GetSystemConfigFilePath() string {
	return SystemRegistriesConfPath
}

// EnsureConfigDirectory 确保配置目录存在
// 如果目录不存在，则创建目录，权限为 0755
func (p PodmanUtils) EnsureConfigDirectory(configPath string) error {
	dir := filepath.Dir(configPath)

	// 检查目录是否存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		color.Notice.Printf("创建配置目录: %s\n", dir)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建配置目录失败: %v", err)
		}
	}

	return nil
}

// ConfigFileExists 检查配置文件是否存在
func (p PodmanUtils) ConfigFileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ParseRegistriesConf 解析 registries.conf 文件
// 如果文件不存在，返回一个带有默认值的空配置
// 如果解析失败，返回错误
func (p PodmanUtils) ParseRegistriesConf(path string) (*Dto.RegistriesConfig, error) {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// 文件不存在，返回默认配置
		color.Notice.Printf("配置文件不存在: %s，将创建新配置\n", path)
		return &Dto.RegistriesConfig{
			UnqualifiedSearchRegistries: []string{"docker.io"},
			Registries:                  []Dto.Registry{},
		}, nil
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析 TOML 配置
	var config Dto.RegistriesConfig
	if _, err := toml.Decode(string(content), &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return &config, nil
}

// WriteRegistriesConf 写入 registries.conf 文件
// 在写入前会创建备份文件
// 如果写入失败，会尝试恢复备份
func (p PodmanUtils) WriteRegistriesConf(path string, config *Dto.RegistriesConfig) error {
	// 确保配置目录存在
	if err := p.EnsureConfigDirectory(path); err != nil {
		return err
	}

	// 如果文件存在，先创建备份
	var backupPath string
	if p.ConfigFileExists(path) {
		var err error
		backupPath, err = p.CreateBackup(path)
		if err != nil {
			return fmt.Errorf("创建备份失败: %v", err)
		}
		color.Notice.Printf("已创建备份文件: %s\n", backupPath)
	}

	// 序列化配置为 TOML 格式
	var buf strings.Builder
	encoder := toml.NewEncoder(&buf)
	if err := encoder.Encode(config); err != nil {
		// 写入失败，尝试恢复备份
		if backupPath != "" {
			if restoreErr := p.RestoreBackup(backupPath, path); restoreErr != nil {
				return fmt.Errorf("序列化配置失败: %v，且恢复备份失败: %v", err, restoreErr)
			}
		}
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(path, []byte(buf.String()), 0644); err != nil {
		// 写入失败，尝试恢复备份
		if backupPath != "" {
			if restoreErr := p.RestoreBackup(backupPath, path); restoreErr != nil {
				return fmt.Errorf("写入配置文件失败: %v，且恢复备份失败: %v", err, restoreErr)
			}
			color.Notice.Println("写入失败，已恢复备份")
		}
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// CreateBackup 创建配置文件备份
// 备份文件名格式: {原文件名}.backup.{时间戳}
// 返回备份文件路径
func (p PodmanUtils) CreateBackup(path string) (string, error) {
	// 检查原文件是否存在
	if !p.ConfigFileExists(path) {
		return "", fmt.Errorf("原文件不存在: %s", path)
	}

	// 读取原文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取原文件失败: %v", err)
	}

	// 生成备份文件名
	timestamp := time.Now().Format("20060102150405")
	backupPath := fmt.Sprintf("%s.backup.%s", path, timestamp)

	// 写入备份文件
	if err := os.WriteFile(backupPath, content, 0644); err != nil {
		return "", fmt.Errorf("写入备份文件失败: %v", err)
	}

	return backupPath, nil
}

// RestoreBackup 从备份恢复配置文件
// 将备份文件内容复制回原文件
func (p PodmanUtils) RestoreBackup(backupPath, originalPath string) error {
	// 检查备份文件是否存在
	if !p.ConfigFileExists(backupPath) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}

	// 读取备份文件内容
	content, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("读取备份文件失败: %v", err)
	}

	// 写入原文件
	if err := os.WriteFile(originalPath, content, 0644); err != nil {
		return fmt.Errorf("恢复配置文件失败: %v", err)
	}

	color.Success.Printf("已从备份恢复配置文件: %s\n", originalPath)
	return nil
}

// AddMirror 添加镜像加速配置
// 将指定的镜像 URL 添加到 docker.io registry 的镜像列表首位
// 如果镜像已存在，则不重复添加
// 保留现有的镜像配置
func (p PodmanUtils) AddMirror(config *Dto.RegistriesConfig, mirrorURL string) *Dto.RegistriesConfig {
	if config == nil {
		config = &Dto.RegistriesConfig{
			UnqualifiedSearchRegistries: []string{"docker.io"},
			Registries:                  []Dto.Registry{},
		}
	}

	// 查找 docker.io registry
	dockerIOIndex := -1
	for i, reg := range config.Registries {
		if reg.Prefix == "docker.io" || reg.Location == "docker.io" {
			dockerIOIndex = i
			break
		}
	}

	// 如果 docker.io registry 不存在，创建一个新的
	if dockerIOIndex == -1 {
		newRegistry := Dto.Registry{
			Prefix:   "docker.io",
			Location: "docker.io",
			Mirrors:  []Dto.Mirror{},
		}
		config.Registries = append(config.Registries, newRegistry)
		dockerIOIndex = len(config.Registries) - 1
	}

	// 检查镜像是否已存在
	for _, mirror := range config.Registries[dockerIOIndex].Mirrors {
		if mirror.Location == mirrorURL {
			// 镜像已存在，不重复添加
			return config
		}
	}

	// 创建新的镜像配置
	newMirror := Dto.Mirror{
		Location: mirrorURL,
		Insecure: false,
	}

	// 将新镜像添加到列表首位
	existingMirrors := config.Registries[dockerIOIndex].Mirrors
	config.Registries[dockerIOIndex].Mirrors = append([]Dto.Mirror{newMirror}, existingMirrors...)

	return config
}

// RemoveMirror 移除指定的镜像加速配置
// 只移除指定的镜像 URL，保留其他镜像配置
func (p PodmanUtils) RemoveMirror(config *Dto.RegistriesConfig, mirrorURL string) *Dto.RegistriesConfig {
	if config == nil {
		return config
	}

	// 遍历所有 registry，查找并移除指定的镜像
	for i := range config.Registries {
		var newMirrors []Dto.Mirror
		for _, mirror := range config.Registries[i].Mirrors {
			if mirror.Location != mirrorURL {
				newMirrors = append(newMirrors, mirror)
			}
		}
		config.Registries[i].Mirrors = newMirrors
	}

	return config
}

// HasMirror 检查是否已配置指定镜像
// 在所有 registry 中查找指定的镜像 URL
func (p PodmanUtils) HasMirror(config *Dto.RegistriesConfig, mirrorURL string) bool {
	if config == nil {
		return false
	}

	for _, reg := range config.Registries {
		for _, mirror := range reg.Mirrors {
			if mirror.Location == mirrorURL {
				return true
			}
		}
	}

	return false
}

// ValidateConfig 验证配置文件语法
// 检查配置文件是否为有效的 TOML 格式
// 返回 nil 表示配置有效，否则返回错误信息
func (p PodmanUtils) ValidateConfig(path string) error {
	// 检查文件是否存在
	if !p.ConfigFileExists(path) {
		return fmt.Errorf("配置文件不存在: %s", path)
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 尝试解析 TOML 配置
	var config Dto.RegistriesConfig
	if _, err := toml.Decode(string(content), &config); err != nil {
		return fmt.Errorf("TOML 语法错误: %v", err)
	}

	return nil
}

// ValidateConfigContent 验证配置内容的 TOML 语法
// 接受配置内容字符串，检查是否为有效的 TOML 格式
// 返回 nil 表示配置有效，否则返回错误信息
func (p PodmanUtils) ValidateConfigContent(content string) error {
	var config Dto.RegistriesConfig
	if _, err := toml.Decode(content, &config); err != nil {
		return fmt.Errorf("TOML 语法错误: %v", err)
	}
	return nil
}

// ==================== Auth.json 相关功能 ====================

// GetAuthFilePath 获取 auth.json 文件路径
// 优先级: $REGISTRY_AUTH_FILE > /run/containers/$UID/auth.json > ~/.config/containers/auth.json
// Root 模式默认路径: /run/containers/0/auth.json
// Rootless 模式默认路径: ~/.config/containers/auth.json
func (p PodmanUtils) GetAuthFilePath() (string, error) {
	// 1. 检查环境变量 $REGISTRY_AUTH_FILE
	if envPath := os.Getenv("REGISTRY_AUTH_FILE"); envPath != "" {
		return envPath, nil
	}

	// 2. 根据权限级别选择路径
	if p.IsRunningAsRoot() {
		// Root 模式: /run/containers/0/auth.json
		return "/run/containers/0/auth.json", nil
	}

	// 3. Rootless 模式: ~/.config/containers/auth.json
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %v", err)
	}

	return filepath.Join(homeDir, ".config", "containers", "auth.json"), nil
}

// GetUserAuthFilePath 获取用户级 auth.json 文件路径
func (p PodmanUtils) GetUserAuthFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %v", err)
	}

	return filepath.Join(homeDir, ".config", "containers", "auth.json"), nil
}

// GetRootAuthFilePath 获取 Root 模式 auth.json 文件路径
func (p PodmanUtils) GetRootAuthFilePath() string {
	return "/run/containers/0/auth.json"
}

// EnsureAuthDirectory 确保 auth.json 目录存在
// 如果目录不存在，则创建目录，权限为 0700
func (p PodmanUtils) EnsureAuthDirectory(authPath string) error {
	dir := filepath.Dir(authPath)

	// 检查目录是否存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		color.Notice.Printf("创建认证目录: %s\n", dir)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("创建认证目录失败: %v", err)
		}
	}

	return nil
}

// AuthFileExists 检查 auth.json 文件是否存在
func (p PodmanUtils) AuthFileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ==================== Auth.json 解析和写入功能 ====================

// AuthConfig auth.json 配置结构
// 用于解析和序列化 Podman 的认证配置文件
type AuthConfig struct {
	Auths map[string]AuthEntry `json:"auths"`
}

// AuthEntry 单个仓库的认证条目
type AuthEntry struct {
	Auth string `json:"auth"`
}

// ParseAuthJson 解析 auth.json 文件
// 如果文件不存在，返回一个带有默认值的空配置
// 如果解析失败，返回错误
func (p PodmanUtils) ParseAuthJson(path string) (*AuthConfig, error) {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// 文件不存在，返回默认配置
		color.Notice.Printf("认证文件不存在: %s，将创建新配置\n", path)
		return &AuthConfig{
			Auths: make(map[string]AuthEntry),
		}, nil
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取认证文件失败: %v", err)
	}

	// 解析 JSON 配置
	var config AuthConfig
	if err := json.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("解析认证文件失败: %v", err)
	}

	// 确保 Auths map 已初始化
	if config.Auths == nil {
		config.Auths = make(map[string]AuthEntry)
	}

	return &config, nil
}

// WriteAuthJson 写入 auth.json 文件
// 在写入前会创建备份文件
// 如果写入失败，会尝试恢复备份
// 文件权限设置为 0600
func (p PodmanUtils) WriteAuthJson(path string, config *AuthConfig) error {
	// 确保认证目录存在
	if err := p.EnsureAuthDirectory(path); err != nil {
		return err
	}

	// 如果文件存在，先创建备份
	var backupPath string
	if p.AuthFileExists(path) {
		var err error
		backupPath, err = p.CreateAuthBackup(path)
		if err != nil {
			return fmt.Errorf("创建备份失败: %v", err)
		}
		color.Notice.Printf("已创建备份文件: %s\n", backupPath)
	}

	// 序列化配置为 JSON 格式
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		// 序列化失败，尝试恢复备份
		if backupPath != "" {
			if restoreErr := p.RestoreAuthBackup(backupPath, path); restoreErr != nil {
				return fmt.Errorf("序列化配置失败: %v，且恢复备份失败: %v", err, restoreErr)
			}
		}
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	// 写入文件，权限为 0600
	if err := os.WriteFile(path, data, 0600); err != nil {
		// 写入失败，尝试恢复备份
		if backupPath != "" {
			if restoreErr := p.RestoreAuthBackup(backupPath, path); restoreErr != nil {
				return fmt.Errorf("写入认证文件失败: %v，且恢复备份失败: %v", err, restoreErr)
			}
			color.Notice.Println("写入失败，已恢复备份")
		}
		return fmt.Errorf("写入认证文件失败: %v", err)
	}

	return nil
}

// CreateAuthBackup 创建 auth.json 备份
// 备份文件名格式: {原文件名}.backup.{时间戳}
// 返回备份文件路径
func (p PodmanUtils) CreateAuthBackup(path string) (string, error) {
	// 检查原文件是否存在
	if !p.AuthFileExists(path) {
		return "", fmt.Errorf("原文件不存在: %s", path)
	}

	// 读取原文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取原文件失败: %v", err)
	}

	// 生成备份文件名
	timestamp := time.Now().Format("20060102150405")
	backupPath := fmt.Sprintf("%s.backup.%s", path, timestamp)

	// 写入备份文件，保持原文件权限 0600
	if err := os.WriteFile(backupPath, content, 0600); err != nil {
		return "", fmt.Errorf("写入备份文件失败: %v", err)
	}

	return backupPath, nil
}

// RestoreAuthBackup 从备份恢复 auth.json
// 将备份文件内容复制回原文件
func (p PodmanUtils) RestoreAuthBackup(backupPath, originalPath string) error {
	// 检查备份文件是否存在
	if !p.AuthFileExists(backupPath) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}

	// 读取备份文件内容
	content, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("读取备份文件失败: %v", err)
	}

	// 写入原文件，权限为 0600
	if err := os.WriteFile(originalPath, content, 0600); err != nil {
		return fmt.Errorf("恢复认证文件失败: %v", err)
	}

	color.Success.Printf("已从备份恢复认证文件: %s\n", originalPath)
	return nil
}

// ==================== 认证条目管理功能 ====================

// AddAuthEntry 添加认证条目
// 将 Base64(username:password) 写入 auths[registry].auth
// 如果 registry 已存在，则更新其认证信息
// 保留其他现有的认证条目
func (p PodmanUtils) AddAuthEntry(config *AuthConfig, registry, username, password string) *AuthConfig {
	if config == nil {
		config = &AuthConfig{
			Auths: make(map[string]AuthEntry),
		}
	}

	// 确保 Auths map 已初始化
	if config.Auths == nil {
		config.Auths = make(map[string]AuthEntry)
	}

	// 生成 Base64 编码的认证字符串
	authStr := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", username, password)))

	// 添加或更新认证条目
	config.Auths[registry] = AuthEntry{
		Auth: authStr,
	}

	return config
}

// RemoveAuthEntry 移除认证条目
// 只移除指定的 registry 条目，保留其他认证条目
func (p PodmanUtils) RemoveAuthEntry(config *AuthConfig, registry string) *AuthConfig {
	if config == nil || config.Auths == nil {
		return config
	}

	// 删除指定的 registry 条目
	delete(config.Auths, registry)

	return config
}

// HasAuthEntry 检查是否已配置指定仓库的认证
func (p PodmanUtils) HasAuthEntry(config *AuthConfig, registry string) bool {
	if config == nil || config.Auths == nil {
		return false
	}

	_, exists := config.Auths[registry]
	return exists
}

// GetAuthEntries 获取所有已配置的仓库列表
func (p PodmanUtils) GetAuthEntries(config *AuthConfig) []string {
	if config == nil || config.Auths == nil {
		return []string{}
	}

	registries := make([]string, 0, len(config.Auths))
	for registry := range config.Auths {
		registries = append(registries, registry)
	}

	return registries
}

// DecodeAuthEntry 解码认证条目
// 将 Base64 编码的认证字符串解码为 username 和 password
func (p PodmanUtils) DecodeAuthEntry(authStr string) (username, password string, err error) {
	decoded, err := base64.StdEncoding.DecodeString(authStr)
	if err != nil {
		return "", "", fmt.Errorf("解码认证信息失败: %v", err)
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("认证信息格式错误")
	}

	return parts[0], parts[1], nil
}

// Get1msRegistries 获取 1ms 相关的镜像仓库列表
// 返回与 Docker 账户配置保持一致的镜像仓库列表
func (p PodmanUtils) Get1msRegistries() []string {
	return []string{
		"docker.1ms.run",
		"ghcr.1ms.run",
		"gcr.1ms.run",
		"nvcr.1ms.run",
		"quay.1ms.run",
		"elastic.1ms.run",
		"mcr.1ms.run",
		"k8s.1ms.run",
	}
}

// Is1msRegistry 检查是否为 1ms 相关的镜像仓库
func (p PodmanUtils) Is1msRegistry(registry string) bool {
	for _, r := range p.Get1msRegistries() {
		if r == registry {
			return true
		}
	}
	return false
}
