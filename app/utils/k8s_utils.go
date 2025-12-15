/*
Package utils 提供Kubernetes相关的工具函数

本包包含Kubernetes集群检测、节点角色识别、版本检测、kubelet服务管理等实用工具函数。
*/

package utils

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/gookit/color"
)

// K8sUtils Kubernetes工具类结构体
type K8sUtils struct{}

// DetectK8sInstalled 检测是否为标准Kubernetes集群
// 通过检查 /etc/kubernetes 目录和 kubectl 命令来判断
func (receiver K8sUtils) DetectK8sInstalled() bool {
	// 方法1: 检查 /etc/kubernetes 目录（kubeadm创建的集群特征）
	if _, err := os.Stat("/etc/kubernetes"); err == nil {
		return true
	}

	// 方法2: 检查 kubelet 服务
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "list-unit-files", "kubelet.service")
		output, err := cmd.Output()
		if err == nil && strings.Contains(string(output), "kubelet.service") {
			return true
		}
	}

	// 方法3: 检查 kubectl 命令（可能存在但不一定是本地集群）
	if _, err := exec.LookPath("kubectl"); err == nil {
		// 进一步检查是否有本地配置
		cmd := exec.Command("kubectl", "version", "--client", "--short")
		if err := cmd.Run(); err == nil {
			return true
		}
	}

	return false
}

// DetectK8sNodeRole 检测Kubernetes节点角色
// 返回节点角色字符串（如 "Control Plane", "Worker", "Unknown"）
func (receiver K8sUtils) DetectK8sNodeRole() string {
	// 方法1: 检查 /etc/kubernetes/manifests 目录（Control Plane 特征）
	if _, err := os.Stat("/etc/kubernetes/manifests"); err == nil {
		// 检查是否有 kube-apiserver 等组件的 manifest
		files := []string{
			"/etc/kubernetes/manifests/kube-apiserver.yaml",
			"/etc/kubernetes/manifests/kube-controller-manager.yaml",
			"/etc/kubernetes/manifests/kube-scheduler.yaml",
		}

		controlPlaneComponents := 0
		for _, file := range files {
			if _, err := os.Stat(file); err == nil {
				controlPlaneComponents++
			}
		}

		// 如果有至少2个控制平面组件，认为是 Control Plane 节点
		if controlPlaneComponents >= 2 {
			return "Control Plane"
		}
	}

	// 方法2: 使用 kubectl 检查节点角色
	if _, err := exec.LookPath("kubectl"); err == nil {
		cmd := exec.Command("kubectl", "get", "nodes", "--no-headers")
		output, err := cmd.Output()
		if err == nil {
			lines := strings.Split(strings.TrimSpace(string(output)), "\n")
			for _, line := range lines {
				// 检查是否包含当前主机名
				hostname, _ := os.Hostname()
				if strings.Contains(line, hostname) {
					// 提取角色信息
					fields := strings.Fields(line)
					if len(fields) >= 3 {
						role := fields[2]
						if strings.Contains(strings.ToLower(role), "control-plane") ||
							strings.Contains(strings.ToLower(role), "master") {
							return "Control Plane"
						} else if role == "<none>" || strings.Contains(strings.ToLower(role), "worker") {
							return "Worker"
						}
						return role
					}
				}
			}
		}
	}

	// 方法3: 检查进程（检查是否运行了 kube-apiserver）
	cmd := exec.Command("sh", "-c", "ps aux | grep kube-apiserver | grep -v grep")
	output, err := cmd.Output()
	if err == nil && len(strings.TrimSpace(string(output))) > 0 {
		return "Control Plane"
	}

	// 如果检测到 kubelet 但不是 Control Plane，可能是 Worker
	cmd = exec.Command("sh", "-c", "ps aux | grep kubelet | grep -v grep")
	output, err = cmd.Output()
	if err == nil && len(strings.TrimSpace(string(output))) > 0 {
		return "Worker"
	}

	return "Unknown"
}

// GetK8sVersion 获取Kubernetes版本
// 返回版本字符串（如 "v1.28.5"）和错误信息
func (receiver K8sUtils) GetK8sVersion() (string, error) {
	// 方法1: 使用 kubectl 获取版本
	if _, err := exec.LookPath("kubectl"); err == nil {
		cmd := exec.Command("kubectl", "version", "--client", "--short")
		output, err := cmd.Output()
		if err == nil {
			// 解析版本输出
			versionStr := strings.TrimSpace(string(output))
			// 格式通常为: Client Version: v1.28.5 或直接 v1.28.5
			if strings.Contains(versionStr, "v1.") {
				// 提取版本号
				parts := strings.Fields(versionStr)
				for _, part := range parts {
					if strings.HasPrefix(part, "v1.") {
						return part, nil
					}
				}
			}
			return versionStr, nil
		}
	}

	// 方法2: 使用 kubelet 获取版本
	if _, err := exec.LookPath("kubelet"); err == nil {
		cmd := exec.Command("kubelet", "--version")
		output, err := cmd.Output()
		if err == nil {
			// 解析版本输出
			// 格式通常为: Kubernetes v1.28.5
			versionStr := strings.TrimSpace(string(output))
			if strings.Contains(versionStr, "v1.") {
				parts := strings.Fields(versionStr)
				for _, part := range parts {
					if strings.HasPrefix(part, "v1.") {
						return part, nil
					}
				}
			}
			return versionStr, nil
		}
	}

	// 方法3: 从 /etc/kubernetes 目录中读取版本信息
	// kubeadm 会在配置文件中记录版本
	configFiles := []string{
		"/etc/kubernetes/admin.conf",
		"/etc/kubernetes/kubelet.conf",
	}

	for _, configFile := range configFiles {
		if content, err := os.ReadFile(configFile); err == nil {
			contentStr := string(content)
			// 查找版本信息（YAML 中的 version 字段）
			lines := strings.Split(contentStr, "\n")
			for _, line := range lines {
				if strings.Contains(line, "server:") && strings.Contains(line, "https://") {
					// 找到了 API server 地址，但不包含版本
					continue
				}
			}
		}
	}

	return "", fmt.Errorf("无法获取Kubernetes版本")
}

// RestartKubelet 重启kubelet服务
func (receiver K8sUtils) RestartKubelet() error {
	color.Notice.Println("正在重启 kubelet 服务...")

	// 尝试使用 systemctl
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "restart", "kubelet")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("重启 kubelet 服务失败: %v", err)
		}
		color.Success.Println("kubelet 服务重启成功")
		return nil
	}

	// 尝试使用 service
	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.Command("service", "kubelet", "restart")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("重启 kubelet 服务失败: %v", err)
		}
		color.Success.Println("kubelet 服务重启成功")
		return nil
	}

	return fmt.Errorf("无法找到服务管理工具（systemctl 或 service）")
}

// CheckKubeletStatus 检查kubelet服务状态
func (receiver K8sUtils) CheckKubeletStatus() error {
	// 尝试使用 systemctl
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "status", "kubelet")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("kubelet 服务未运行: %v\n%s", err, string(output))
		}
		return nil
	}

	// 尝试使用 service
	if _, err := exec.LookPath("service"); err == nil {
		cmd := exec.Command("service", "kubelet", "status")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("kubelet 服务未运行: %v", err)
		}
		return nil
	}

	return fmt.Errorf("无法检查服务状态（systemctl 或 service 不可用）")
}

// IsKubeletRunning 检查kubelet是否正在运行
func (receiver K8sUtils) IsKubeletRunning() bool {
	// 使用 systemctl 检查
	if _, err := exec.LookPath("systemctl"); err == nil {
		cmd := exec.Command("systemctl", "is-active", "kubelet")
		output, err := cmd.Output()
		if err == nil && strings.TrimSpace(string(output)) == "active" {
			return true
		}
	}

	// 使用进程检查
	cmd := exec.Command("sh", "-c", "ps aux | grep kubelet | grep -v grep")
	output, err := cmd.Output()
	return err == nil && len(strings.TrimSpace(string(output))) > 0
}
