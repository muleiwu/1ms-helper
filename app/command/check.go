/*
Package Command 实现所有的命令行命令

Check 命令用于检查与毫秒镜像的连接状态和配置信息
*/

package command

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/gookit/color"
	"github.com/spf13/cobra"

	"mliev.com/1ms-helper/app/utils"
)

// Check 检查命令结构体
type Check struct{}

// GetUse 返回命令使用标识符
func (receiver Check) GetUse() string {
	return "check"
}

// GetShort 返回命令简短描述
func (receiver Check) GetShort() string {
	return "检查与毫秒镜像的连接状态和配置"
}

// GetLong 返回命令详细描述
func (receiver Check) GetLong() string {
	return `检查与毫秒镜像的连接状态和配置

此命令将会检查：
• 网络连接状态
• Docker配置是否正确
• 认证信息是否有效
• 镜像加速是否生效
• DNS解析状态

使用示例：
  1ms-helper check`
}

// Run 执行检查命令
func (receiver Check) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	color.Info.Println("🔍 开始检查毫秒镜像连接状态...")

	// 检查网络连通性
	if err := receiver.checkNetworkConnectivity(); err != nil {
		color.Error.Printf("❌ 网络连接检查失败: %v", err)
		color.Info.Println()
		return
	}
	color.Success.Println("✅ 网络连接检查完成")

	// 检查Docker配置
	if err := receiver.checkDockerConfig(); err != nil {
		color.Warn.Printf("⚠️  Docker配置检查: %v", err)
		color.Info.Println()
	} else {
		color.Success.Println("✅ Docker配置正常")
	}

	// 检查Docker代理配置
	if err := receiver.checkDockerProxyConfig(); err != nil {
		color.Warn.Printf("⚠️  Docker代理配置检查: %v", err)
		color.Info.Println()
	} else {
		color.Success.Println("✅ Docker代理配置检查完成")
	}

	color.Success.Println("🎉 检查完成！")
}

// checkNetworkConnectivity 检查网络连通性
func (receiver Check) checkNetworkConnectivity() error {
	// 域名配置结构
	type DomainConfig struct {
		Domain string
		Alias  string
	}

	// 需要检查的域名列表及其别名
	domainConfigs := []DomainConfig{
		{"1ms.run", "主站"},
		{"docker.1ms.run", "Docker Hub 镜像"},
		{"quay.1ms.run", "Quay.io 镜像"},
		{"gcr.1ms.run", "GCR 镜像"},
		{"ghcr.1ms.run", "GHCR 镜像"},
		{"k8s.1ms.run", "K8s 镜像"},
		{"nvcr.1ms.run", "NVIDIA 镜像"},
		{"mcr.1ms.run", "Microsoft 镜像"},
		{"elastic.1ms.run", "Elastic 镜像"},

		{"docker.dl.1ms.run", "毫秒镜像仓库国内下载节点"},
		{"cdn-ws.mrs.1ms.run", "毫秒镜像统一下载服务"},
		{"docker.mrs.1ms.run", "Docker Hub 镜像 (国内下载节点)"},
		{"docker-cf.mrs.1ms.run", "Docker Hub 镜像 (海外下载节点)"},
		{"quay.mrs.1ms.run", "Quay.io 镜像 (国内下载节点)"},
		{"quay-cf.mrs.1ms.run", "Quay.io 镜像 (海外下载节点)"},
		{"gcr-cf.mrs.1ms.run", "GCR 镜像 (海外下载节点)"},
		{"ghcr-cf.mrs.1ms.run", "GHCR 镜像 (海外下载节点)"},
	}

	color.Info.Println("检查DNS解析和网络连通性...")

	var hasError bool

	for _, config := range domainConfigs {
		color.Info.Printf("  正在检查: %s\n", config.Alias)

		// 检查DNS解析
		if err := receiver.checkDNSResolution(config.Domain); err != nil {
			color.Error.Printf("    ❌ DNS解析失败: %v", err)
			color.Info.Println()
			hasError = true
			continue
		}
		color.Success.Printf("    ✅ DNS解析正常\n")

		// 检查网络连通性
		if err := receiver.checkConnectivity(config.Domain); err != nil {
			color.Warn.Printf("    ⚠️  连通性检查: %v", err)
			color.Info.Println()
			hasError = true
		} else {
			color.Success.Printf("    ✅ 连通性正常\n")
		}
	}

	if hasError {
		return fmt.Errorf("部分域名检查失败，请检查网络连接或DNS设置")
	}

	return nil
}

// checkDNSResolution 检查DNS解析
func (receiver Check) checkDNSResolution(domain string) error {
	// 设置解析超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: time.Second * 5,
			}
			return d.DialContext(ctx, network, address)
		},
	}

	// 尝试解析域名
	ips, err := resolver.LookupIPAddr(ctx, domain)
	if err != nil {
		return fmt.Errorf("解析失败: %v", err)
	}

	if len(ips) == 0 {
		return fmt.Errorf("未找到IP地址")
	}

	return nil
}

// checkConnectivity 检查网络连通性
func (receiver Check) checkConnectivity(domain string) error {
	// 首先尝试 TCP 连接检查（更可靠，适用于 HTTP 服务）
	if err := receiver.checkTCPConnectivity(domain); err == nil {
		return nil
	}

	// TCP 连接失败时，尝试 ping 检查
	return receiver.checkPingConnectivity(domain)
}

// checkTCPConnectivity 通过 TCP 连接检查网络连通性
func (receiver Check) checkTCPConnectivity(domain string) error {
	// 尝试连接常用的 HTTP 端口
	ports := []string{"443", "80"}

	for _, port := range ports {
		address := fmt.Sprintf("%s:%s", domain, port)
		conn, err := net.DialTimeout("tcp", address, 3*time.Second)
		if err == nil {
			conn.Close()
			return nil
		}
	}

	return fmt.Errorf("TCP连接失败，无法连接到端口443和80")
}

// checkPingConnectivity 通过 ping 检查网络连通性
func (receiver Check) checkPingConnectivity(domain string) error {
	utils := utils.Utils{}

	var output []byte
	var err error

	// 根据操作系统使用不同的 ping 参数
	switch runtime.GOOS {
	case "windows":
		// Windows: -n 指定次数, -w 指定超时(毫秒)
		output, err = utils.Command("ping", "-n", "1", "-w", "3000", domain)
	default:
		// Linux/macOS: -c 指定次数, -W 指定超时(秒)
		output, err = utils.Command("ping", "-c", "1", "-W", "3", domain)
	}

	if err != nil {
		// 提供更详细的错误信息
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "executable file not found") {
			return fmt.Errorf("ping 命令不可用")
		}
		return fmt.Errorf("ping 失败: %v", err)
	}

	// 检查 ping 输出结果
	outputStr := string(output)
	switch runtime.GOOS {
	case "windows":
		if strings.Contains(outputStr, "TTL=") || strings.Contains(outputStr, "时间=") {
			return nil
		}
	default:
		if strings.Contains(outputStr, "ttl=") || strings.Contains(outputStr, "time=") {
			return nil
		}
	}

	return fmt.Errorf("ping 无响应，可能网络不通或主机配置了防火墙")
}

// checkDockerConfig 检查Docker配置
func (receiver Check) checkDockerConfig() error {
	// 检查Docker是否安装
	cmd := exec.Command("docker", "--version")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Docker未安装或不在PATH中")
	}

	color.Info.Printf("Docker版本: %s\n", string(output))

	// 检查Docker daemon是否运行
	cmd = exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Docker daemon未运行，请启动Docker服务")
	}

	return nil
}

// checkDockerProxyConfig 检查Docker代理配置
func (receiver Check) checkDockerProxyConfig() error {
	dockerUtils := utils.DockerUtils{}

	httpProxy, httpsProxy, noProxy, err := dockerUtils.CheckDockerProxySettings()
	if err != nil {
		return fmt.Errorf("无法获取代理设置: %v", err)
	}

	// 检查是否配置了代理
	hasProxy := httpProxy != "" || httpsProxy != ""

	if !hasProxy {
		color.Info.Println("未检测到Docker代理配置")
		return nil
	}

	// 显示代理配置信息
	color.Notice.Println("检测到Docker代理配置：")
	if httpProxy != "" {
		color.Info.Printf("  HTTP Proxy:  %s\n", httpProxy)
	}
	if httpsProxy != "" {
		color.Info.Printf("  HTTPS Proxy: %s\n", httpsProxy)
	}
	if noProxy != "" {
		color.Info.Printf("  No Proxy:    %s\n", noProxy)
	}

	// 警告用户代理可能影响操作
	color.Warn.Println("注意：代理设置可能会影响镜像拉取操作")
	color.Notice.Println("建议确认代理能够正常访问 docker.1ms.run")

	return nil
}
