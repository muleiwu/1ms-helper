/*
Package utils 提供 Docker 凭据助手相关的工具函数

本包实现了与 Docker credential helpers 的交互功能，
支持通过凭据助手程序（如 docker-credential-desktop、docker-credential-osxkeychain）
将凭据安全地存储到系统安全区（macOS Keychain、Windows Credential Manager）。
*/

package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/gookit/color"
)

// CredentialHelperUtils 凭据助手工具类
type CredentialHelperUtils struct{}

// CredentialPayload 凭据助手的输入格式
type CredentialPayload struct {
	ServerURL string `json:"ServerURL"`
	Username  string `json:"Username"`
	Secret    string `json:"Secret"`
}

// HasCredsStore 检查配置中是否有 credsStore 字段
func (receiver CredentialHelperUtils) HasCredsStore(config map[string]any) (bool, string) {
	if credsStore, ok := config["credsStore"].(string); ok && credsStore != "" {
		return true, credsStore
	}
	return false, ""
}

// GetCredentialHelperPath 获取凭据助手程序的完整路径
// 返回凭据助手程序路径，格式: docker-credential-{credsStore}
func (receiver CredentialHelperUtils) GetCredentialHelperPath(credsStore string) string {
	helperName := fmt.Sprintf("docker-credential-%s", credsStore)

	// Windows 平台需要添加 .exe 后缀
	if runtime.GOOS == "windows" {
		helperName += ".exe"
	}

	// 尝试查找凭据助手程序的完整路径
	path, err := exec.LookPath(helperName)
	if err != nil {
		// 如果在 PATH 中找不到，返回程序名称（可能在 Docker 安装目录中）
		return helperName
	}

	return path
}

// TestCredentialHelper 测试凭据助手是否可用
// 通过调用 version 命令来测试
func (receiver CredentialHelperUtils) TestCredentialHelper(helperPath string) error {
	cmd := exec.Command(helperPath, "version")
	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("凭据助手不可用: %v (输出: %s)", err, string(output))
	}

	//color.Debug.Printf("凭据助手版本: %s\n", strings.TrimSpace(string(output)))
	return nil
}

// StoreCredential 使用凭据助手存储凭据
// 调用 docker-credential-{helper} store 命令
func (receiver CredentialHelperUtils) StoreCredential(helperPath, serverURL, username, secret string) error {
	// 准备输入数据
	payload := CredentialPayload{
		ServerURL: serverURL,
		Username:  username,
		Secret:    secret,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化凭据数据失败: %v", err)
	}

	// 调用凭据助手的 store 命令
	cmd := exec.Command(helperPath, "store")
	cmd.Stdin = bytes.NewReader(jsonData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("存储凭据失败: %v (stderr: %s, stdout: %s)",
			err, stderr.String(), stdout.String())
	}

	// 检查是否有错误输出
	if stderr.Len() > 0 {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			color.Warn.Printf("凭据助手警告: %s\n", errMsg)
		}
	}

	return nil
}

// GetCredential 从凭据助手获取凭据（用于测试）
// 调用 docker-credential-{helper} get 命令
func (receiver CredentialHelperUtils) GetCredential(helperPath, serverURL string) (username, secret string, err error) {
	cmd := exec.Command(helperPath, "get")
	cmd.Stdin = strings.NewReader(serverURL)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		return "", "", fmt.Errorf("获取凭据失败: %v (stderr: %s)", err, stderr.String())
	}

	// 解析返回的 JSON
	var result struct {
		Username string `json:"Username"`
		Secret   string `json:"Secret"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return "", "", fmt.Errorf("解析凭据数据失败: %v", err)
	}

	return result.Username, result.Secret, nil
}

// EraseCredential 从凭据助手删除凭据
// 调用 docker-credential-{helper} erase 命令
func (receiver CredentialHelperUtils) EraseCredential(helperPath, serverURL string) error {
	cmd := exec.Command(helperPath, "erase")
	cmd.Stdin = strings.NewReader(serverURL)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("删除凭据失败: %v (stderr: %s)", err, stderr.String())
	}

	return nil
}

// ListCredentials 列出所有存储的凭据（用于调试）
// 调用 docker-credential-{helper} list 命令
func (receiver CredentialHelperUtils) ListCredentials(helperPath string) (map[string]string, error) {
	cmd := exec.Command(helperPath, "list")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("列出凭据失败: %v (stderr: %s)", err, stderr.String())
	}

	// 解析返回的 JSON
	var result map[string]string
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return nil, fmt.Errorf("解析凭据列表失败: %v", err)
	}

	return result, nil
}
