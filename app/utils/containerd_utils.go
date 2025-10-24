/*
Package utils 提供Containerd相关的工具函数

本包包含Containerd版本检测、安装检测、服务重启等实用工具函数。
*/

package utils

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/gookit/color"
)

// ContainerdUtils Containerd工具类结构体
type ContainerdUtils struct{}

// DetectContainerdInstalled 检测Containerd是否安装
func (receiver ContainerdUtils) DetectContainerdInstalled() bool {
	// 尝试查找containerd命令
	_, err := exec.LookPath("containerd")
	if err != nil {
		return false
	}
	return true
}

// GetContainerdVersion 获取Containerd版本
// 返回版本字符串（如 "1.6.20"）和错误信息
func (receiver ContainerdUtils) GetContainerdVersion() (string, error) {
	cmd := exec.Command("containerd", "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("执行 containerd --version 失败: %v", err)
	}

	// 解析版本输出
	// 格式通常为: containerd github.com/containerd/containerd v1.6.20 2c0f...
	// 或: containerd containerd.io 1.6.20 2c0f...
	versionStr := strings.TrimSpace(string(output))

	// 使用正则表达式提取版本号
	re := regexp.MustCompile(`v?(\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(versionStr)
	if len(matches) < 2 {
		return "", fmt.Errorf("无法解析版本信息: %s", versionStr)
	}

	version := matches[1]
	return version, nil
}

// CompareVersion 比较两个版本号
// 返回: 1 如果 version > target, 0 如果相等, -1 如果 version < target
func (receiver ContainerdUtils) CompareVersion(version, target string) (int, error) {
	// 解析版本号
	v1Parts, err := parseVersionParts(version)
	if err != nil {
		return 0, fmt.Errorf("解析版本 %s 失败: %v", version, err)
	}

	v2Parts, err := parseVersionParts(target)
	if err != nil {
		return 0, fmt.Errorf("解析版本 %s 失败: %v", target, err)
	}

	// 逐部分比较
	for i := 0; i < 3; i++ {
		if v1Parts[i] > v2Parts[i] {
			return 1, nil
		} else if v1Parts[i] < v2Parts[i] {
			return -1, nil
		}
	}

	return 0, nil
}

// parseVersionParts 解析版本号为 [major, minor, patch]
func parseVersionParts(version string) ([3]int, error) {
	// 移除可能的 'v' 前缀
	version = strings.TrimPrefix(version, "v")

	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return [3]int{}, fmt.Errorf("版本号格式错误: %s", version)
	}

	var result [3]int
	for i, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil {
			return [3]int{}, fmt.Errorf("版本号部分 %s 不是数字", part)
		}
		result[i] = num
	}

	return result, nil
}

// IsVersionGTE 判断版本是否大于等于目标版本
// 例如: IsVersionGTE("1.6.0", "1.5.0") 返回 true
func (receiver ContainerdUtils) IsVersionGTE(version, target string) bool {
	cmp, err := receiver.CompareVersion(version, target)
	if err != nil {
		color.Warn.Printf("版本比较失败: %v\n", err)
		return false
	}
	return cmp >= 0
}

// RestartContainerd 重启Containerd服务
func (receiver ContainerdUtils) RestartContainerd() error {
	color.Notice.Println("正在重启 containerd 服务...")

	// 尝试使用 systemctl
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "restart", "containerd")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("重启 containerd 服务失败: %v", err)
		}
		color.Success.Println("containerd 服务重启成功")
		return nil
	}

	// 尝试使用 service
	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.Command("service", "containerd", "restart")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("重启 containerd 服务失败: %v", err)
		}
		color.Success.Println("containerd 服务重启成功")
		return nil
	}

	return fmt.Errorf("无法找到服务管理工具（systemctl 或 service）")
}

// CheckContainerdStatus 检查Containerd服务状态
func (receiver ContainerdUtils) CheckContainerdStatus() error {
	// 尝试使用 systemctl
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "status", "containerd")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("containerd 服务未运行: %v\n%s", err, string(output))
		}
		return nil
	}

	// 尝试使用 service
	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.Command("service", "containerd", "status")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("containerd 服务未运行: %v", err)
		}
		return nil
	}

	return fmt.Errorf("无法检查服务状态（systemctl 或 service 不可用）")
}
