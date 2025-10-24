/*
Package utils 提供K3s相关的工具函数

本包包含K3s安装检测、节点类型识别、版本检测等实用工具函数。
*/

package utils

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/gookit/color"
)

// K3sUtils K3s工具类结构体
type K3sUtils struct{}

// K3sNodeType K3s节点类型
type K3sNodeType string

const (
	K3sNodeTypeServer  K3sNodeType = "server"  // 主节点
	K3sNodeTypeAgent   K3sNodeType = "agent"   // 从节点
	K3sNodeTypeUnknown K3sNodeType = "unknown" // 未知
)

// DetectK3sInstalled 检测K3s是否安装
// 通过查找k3s或k3s-agent命令来判断
func (receiver K3sUtils) DetectK3sInstalled() bool {
	// 尝试查找k3s命令
	if _, err := exec.LookPath("k3s"); err == nil {
		return true
	}

	// 尝试查找k3s-agent命令
	if _, err := exec.LookPath("k3s-agent"); err == nil {
		return true
	}

	return false
}

// GetK3sNodeType 获取K3s节点类型（主节点/从节点）
// 返回节点类型和错误信息
func (receiver K3sUtils) GetK3sNodeType() (K3sNodeType, error) {
	// 方法1: 检查systemctl服务
	nodeType := receiver.detectNodeTypeBySystemctl()
	if nodeType != K3sNodeTypeUnknown {
		return nodeType, nil
	}

	// 方法2: 检查进程
	nodeType = receiver.detectNodeTypeByProcess()
	if nodeType != K3sNodeTypeUnknown {
		return nodeType, nil
	}

	return K3sNodeTypeUnknown, fmt.Errorf("无法确定K3s节点类型")
}

// detectNodeTypeBySystemctl 通过systemctl检测节点类型
func (receiver K3sUtils) detectNodeTypeBySystemctl() K3sNodeType {
	// 检查systemctl是否可用
	if _, err := exec.LookPath("systemctl"); err != nil {
		return K3sNodeTypeUnknown
	}

	// 检查k3s.service
	cmd := exec.Command("systemctl", "list-unit-files", "k3s.service")
	output, err := cmd.Output()
	if err == nil && strings.Contains(string(output), "k3s.service") {
		// 进一步检查服务状态
		statusCmd := exec.Command("systemctl", "is-active", "k3s.service")
		if statusOutput, _ := statusCmd.Output(); strings.TrimSpace(string(statusOutput)) == "active" {
			return K3sNodeTypeServer
		}
		// 即使未运行，只要服务存在就认为是server节点
		return K3sNodeTypeServer
	}

	// 检查k3s-agent.service
	cmd = exec.Command("systemctl", "list-unit-files", "k3s-agent.service")
	output, err = cmd.Output()
	if err == nil && strings.Contains(string(output), "k3s-agent.service") {
		// 进一步检查服务状态
		statusCmd := exec.Command("systemctl", "is-active", "k3s-agent.service")
		if statusOutput, _ := statusCmd.Output(); strings.TrimSpace(string(statusOutput)) == "active" {
			return K3sNodeTypeAgent
		}
		// 即使未运行，只要服务存在就认为是agent节点
		return K3sNodeTypeAgent
	}

	return K3sNodeTypeUnknown
}

// detectNodeTypeByProcess 通过进程检测节点类型
func (receiver K3sUtils) detectNodeTypeByProcess() K3sNodeType {
	// 检查进程中是否有k3s server
	cmd := exec.Command("sh", "-c", "ps aux | grep -E 'k3s\\s+server' | grep -v grep")
	output, err := cmd.Output()
	if err == nil && len(strings.TrimSpace(string(output))) > 0 {
		return K3sNodeTypeServer
	}

	// 检查进程中是否有k3s agent
	cmd = exec.Command("sh", "-c", "ps aux | grep -E 'k3s\\s+agent|k3s-agent' | grep -v grep")
	output, err = cmd.Output()
	if err == nil && len(strings.TrimSpace(string(output))) > 0 {
		return K3sNodeTypeAgent
	}

	return K3sNodeTypeUnknown
}

// GetK3sVersion 获取K3s版本
// 返回版本字符串（如 "v1.28.5+k3s1"）和错误信息
func (receiver K3sUtils) GetK3sVersion() (string, error) {
	// 尝试k3s命令
	cmd := exec.Command("k3s", "--version")
	output, err := cmd.Output()
	if err == nil {
		// 解析版本输出
		// 格式通常为: k3s version v1.28.5+k3s1 (2c0f...)
		versionStr := strings.TrimSpace(string(output))
		if strings.Contains(versionStr, "version") {
			parts := strings.Fields(versionStr)
			for i, part := range parts {
				if part == "version" && i+1 < len(parts) {
					return parts[i+1], nil
				}
			}
		}
		return versionStr, nil
	}

	// 尝试k3s-agent命令
	cmd = exec.Command("k3s-agent", "--version")
	output, err = cmd.Output()
	if err == nil {
		versionStr := strings.TrimSpace(string(output))
		if strings.Contains(versionStr, "version") {
			parts := strings.Fields(versionStr)
			for i, part := range parts {
				if part == "version" && i+1 < len(parts) {
					return parts[i+1], nil
				}
			}
		}
		return versionStr, nil
	}

	return "", fmt.Errorf("无法获取K3s版本")
}

// CheckRegistriesYamlPath 检查registries.yaml配置文件路径
// 返回配置文件是否存在
func (receiver K3sUtils) CheckRegistriesYamlPath() bool {
	// K3s的配置文件路径
	configPath := "/etc/rancher/k3s/registries.yaml"

	// 尝试读取文件（不需要完整读取，只检查是否可访问）
	cmd := exec.Command("test", "-f", configPath)
	err := cmd.Run()
	return err == nil
}

// GetNodeTypeName 获取节点类型的中文名称
func (receiver K3sUtils) GetNodeTypeName(nodeType K3sNodeType) string {
	switch nodeType {
	case K3sNodeTypeServer:
		return "主节点 (k3s server)"
	case K3sNodeTypeAgent:
		return "从节点 (k3s agent)"
	default:
		return "未知节点"
	}
}

// RestartK3s 重启K3s服务（根据节点类型）
func (receiver K3sUtils) RestartK3s(nodeType K3sNodeType) error {
	color.Notice.Println("正在重启 K3s 服务...")

	var serviceName string
	switch nodeType {
	case K3sNodeTypeServer:
		serviceName = "k3s"
	case K3sNodeTypeAgent:
		serviceName = "k3s-agent"
	default:
		return fmt.Errorf("未知的节点类型")
	}

	// 尝试使用 systemctl
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "restart", serviceName)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("重启 %s 服务失败: %v", serviceName, err)
		}
		color.Success.Printf("%s 服务重启成功\n", serviceName)
		return nil
	}

	// 尝试使用 service
	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.Command("service", serviceName, "restart")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("重启 %s 服务失败: %v", serviceName, err)
		}
		color.Success.Printf("%s 服务重启成功\n", serviceName)
		return nil
	}

	return fmt.Errorf("无法找到服务管理工具（systemctl 或 service）")
}
