/*
Package Utils 提供Docker相关的工具函数

本包整合了Docker配置、重启、状态检查等公共功能，
避免在多个文件中重复相同的代码。
*/

package utils

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
)

// DockerUtils Docker工具类结构体
type DockerUtils struct {
}

// Command 执行系统命令并返回输出
func (receiver DockerUtils) Command(name string, arg ...string) []byte {
	command := exec.Command(name, arg...)
	out, err := command.Output()
	if err != nil {
		color.Error.Println(err.Error())
	}
	return out
}

// GetDockerServiceType 检测Docker服务管理方式
// 返回: "snap", "service", "systemctl"
func (receiver DockerUtils) GetDockerServiceType() string {
	utils := Utils{}

	// 首先检查是否为snap安装
	if isSnap, _ := utils.IsSnapDocker(); isSnap {
		return "snap"
	}

	// 检查是否为Ubuntu系统
	if utils.IsRunningOnUbuntu() {
		// 检查systemctl是否可用且Docker服务存在
		if _, err := exec.LookPath("systemctl"); err == nil {
			// 检查docker服务是否存在于systemd中
			if out, err := exec.Command("systemctl", "list-unit-files", "docker.service").Output(); err == nil {
				if strings.Contains(string(out), "docker.service") {
					return "systemctl"
				}
			}
		}

		// 检查service命令是否可用
		if _, err := exec.LookPath("service"); err == nil {
			// 检查docker服务是否存在
			if out, err := exec.Command("service", "--status-all").Output(); err == nil {
				if strings.Contains(string(out), "docker") {
					return "service"
				}
			}
		}

		// 默认尝试systemctl（对于较新的Ubuntu版本）
		return "systemctl"
	}

	// 非Ubuntu系统，默认使用systemctl
	return "systemctl"
}

// CheckDockerStatus 检查Docker状态
// DetectDockerInstalled 检测Docker是否安装（仅检测安装，不检查运行状态）
func (receiver DockerUtils) DetectDockerInstalled() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

func (receiver DockerUtils) CheckDockerStatus() error {
	// 检查Docker是否安装
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("Docker未安装或不在PATH中")
	}

	// 检查Docker daemon是否运行，设置10秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "info")
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("docker命令执行超时，请检查Docker服务是否正常运行")
		}
		return fmt.Errorf("docker daemon未运行，请启动Docker服务")
	}

	return nil
}

// ReloadDocker 重新加载Docker配置并重启服务
// 统一的Docker重启功能，支持不同的服务管理方式
func (receiver DockerUtils) ReloadDocker() {
	is := axon.Confirm("是否重新加载Docker配置文件（重启Docker）以便生效配置？", true)

	if !is {
		color.Warn.Println("未重新加载Docker，请手动执行以下命令以便生效！！！")
		receiver.showManualCommands()
		return
	}

	color.Notice.Println("即将重新加载Docker配置，并且重启Docker")

	// 获取Docker服务管理方式
	serviceType := receiver.GetDockerServiceType()
	receiver.restartDockerByServiceType(serviceType)

	// 验证Docker重启后状态
	receiver.verifyDockerStatus()
}

// showManualCommands 显示手动重启Docker的命令
func (receiver DockerUtils) showManualCommands() {
	serviceType := receiver.GetDockerServiceType()
	switch serviceType {
	case "snap":
		color.Warn.Println("systemctl daemon-reload && systemctl restart snap.docker.dockerd")
	case "service":
		color.Warn.Println("service docker restart")
	default: // systemctl
		color.Warn.Println("systemctl daemon-reload && systemctl restart docker")
	}
}

// restartDockerByServiceType 根据服务类型重启Docker
func (receiver DockerUtils) restartDockerByServiceType(serviceType string) {
	switch serviceType {
	case "snap":
		receiver.restartSnapDocker()
	case "service":
		receiver.restartServiceDocker()
	default: // systemctl
		receiver.restartSystemctlDocker()
	}
}

// restartSnapDocker 重启Snap安装的Docker
func (receiver DockerUtils) restartSnapDocker() {
	color.Notice.Println("检测到Docker通过Snap安装")

	color.Notice.Println("执行：systemctl daemon-reload ...")
	command := receiver.Command("systemctl", "daemon-reload")
	fmt.Println(string(command))

	color.Notice.Println("执行：systemctl restart snap.docker.dockerd ...")
	command = receiver.Command("systemctl", "restart", "snap.docker.dockerd")
	fmt.Println(string(command))

	// 延迟一秒再继续，避免太快导致的错误提示
	time.Sleep(1 * time.Second)
}

// restartServiceDocker 使用service命令重启Docker
func (receiver DockerUtils) restartServiceDocker() {
	color.Notice.Println("检测到Ubuntu系统，使用service命令管理Docker")
	color.Notice.Println("执行：service docker restart ...")
	command := receiver.Command("service", "docker", "restart")
	fmt.Println(string(command))
}

// restartSystemctlDocker 使用systemctl重启Docker
func (receiver DockerUtils) restartSystemctlDocker() {
	color.Notice.Println("使用systemctl管理Docker服务")

	color.Notice.Println("执行：systemctl daemon-reload ...")
	command := receiver.Command("systemctl", "daemon-reload")
	fmt.Println(string(command))

	color.Notice.Println("执行：systemctl restart docker ...")
	command = receiver.Command("systemctl", "restart", "docker")
	fmt.Println(string(command))
}

// verifyDockerStatus 验证Docker重启后的状态
func (receiver DockerUtils) verifyDockerStatus() {
	color.Notice.Println("验证Docker服务状态...")
	color.Notice.Println("执行：docker info ...")
	command := receiver.Command("docker", "info")

	if len(command) > 0 {
		color.Success.Println("✅ Docker服务重启成功")
	} else {
		color.Warn.Println("⚠️  Docker服务状态检查失败，请手动验证")
	}
}

// ReloadDockerAfterDNSConfig DNS配置完成后重启Docker的专用方法
func (receiver DockerUtils) ReloadDockerAfterDNSConfig() {
	color.Notice.Println("\n🔄 DNS配置已更新，需要重启Docker服务使配置生效")

	is := axon.Confirm("是否立即重启Docker服务以使DNS配置生效？", true)
	if !is {
		color.Warn.Println("⚠️  DNS配置已保存，但需要手动重启Docker服务才能生效")
		receiver.showManualCommands()
		color.Notice.Println("重启后，建议运行 'docker pull alpine:latest' 测试DNS配置是否生效")
		return
	}

	color.Notice.Println("正在重启Docker服务...")
	serviceType := receiver.GetDockerServiceType()
	receiver.restartDockerByServiceType(serviceType)

	// 验证重启后状态
	receiver.verifyDockerStatus()

	// 建议进行DNS配置验证
	color.Success.Println("✅ Docker服务重启完成")
	color.Notice.Println("💡 建议运行以下命令验证DNS配置:")
	color.Notice.Println("   docker pull alpine:latest")
	color.Notice.Println("   或执行: 1ms-helper dns:check")
}

// TestDockerPull 测试Docker镜像拉取功能
func (receiver DockerUtils) TestDockerPull(testImage string) (bool, string) {
	color.Notice.Printf("正在测试拉取镜像: %s\n", testImage)

	cmd := exec.Command("timeout", "30", "docker", "pull", testImage)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return false, string(output)
	}

	return true, string(output)
}

// CleanupTestImage 清理测试镜像
func (receiver DockerUtils) CleanupTestImage(imageName string) {
	color.Notice.Printf("清理测试镜像: %s\n", imageName)
	exec.Command("docker", "rmi", imageName).Run()
}

// IsDNSRelatedError 检查错误信息是否与DNS相关
func (receiver DockerUtils) IsDNSRelatedError(errorOutput string) bool {
	dnsErrorKeywords := []string{
		"no such host",
		"name resolution failed",
		"temporary failure in name resolution",
		"could not resolve host",
		"dns lookup failed",
		"name or service not known",
		"network is unreachable",
		"dial tcp: lookup",
		"resolve host",
	}

	errorLower := strings.ToLower(errorOutput)
	for _, keyword := range dnsErrorKeywords {
		if strings.Contains(errorLower, keyword) {
			return true
		}
	}
	return false
}

// CheckDockerV2APISupport 检查Docker是否支持v2 API协议
func (receiver DockerUtils) CheckDockerV2APISupport() (bool, string, error) {
	// 首先检查Docker是否安装和运行
	if err := receiver.CheckDockerStatus(); err != nil {
		return false, "", err
	}

	// 检查Docker版本信息，设置10秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "version", "--format", "{{.Server.APIVersion}}")
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return false, "", fmt.Errorf("获取Docker版本信息超时，请检查Docker服务状态")
		}
		return false, "", fmt.Errorf("无法获取Docker API版本信息: %v", err)
	}

	apiVersion := strings.TrimSpace(string(output))

	// 解析API版本，检查是否支持v2协议
	// Docker API v2协议通常从1.24版本开始完全支持
	// 对于Registry API v2，从Docker 1.6+开始支持，对应API版本1.18+
	isSupported := receiver.isAPIVersionSupported(apiVersion)

	return isSupported, apiVersion, nil
}

// isAPIVersionSupported 检查API版本是否支持v2协议
func (receiver DockerUtils) isAPIVersionSupported(apiVersion string) bool {
	// API版本格式通常是 "1.xx"
	if len(apiVersion) < 4 {
		return false
	}

	// 提取版本号
	if !strings.HasPrefix(apiVersion, "1.") {
		// 如果不是1.x格式，可能是更新的版本格式，假设支持
		return true
	}

	// 解析小版本号
	minorVersionStr := apiVersion[2:]
	var minorVersion int
	if _, err := fmt.Sscanf(minorVersionStr, "%d", &minorVersion); err != nil {
		// 解析失败，保守假设不支持
		return false
	}

	// Docker Registry API v2需要Docker Engine API 1.18+
	// Docker Engine API 1.24+对v2协议支持更完善
	return minorVersion >= 24
}

// PromptDockerUpgrade 提示用户升级Docker
func (receiver DockerUtils) PromptDockerUpgrade(currentVersion string) {
	color.Warn.Println("⚠️  检测到Docker版本过低，不完全支持Docker Registry API v2协议")
	color.Info.Printf("当前Docker API版本: %s\n", currentVersion)
	color.Info.Println("推荐使用Docker API版本 1.24+ 以获得最佳兼容性")

	color.Notice.Println("\n🔧 升级建议:")
	color.Info.Println("1. 手动升级Docker（推荐）:")
	color.Info.Println("   • 访问 https://docs.docker.com/engine/install/")
	color.Info.Println("   • 按照官方文档为您的系统升级Docker")

	color.Info.Println("\n2. 卸载重装Docker:")
	color.Info.Println("   • 备份现有的Docker镜像和容器")
	color.Info.Println("   • 卸载当前Docker版本")
	color.Info.Println("   • 重新安装最新版本的Docker")

	color.Info.Println("\n3. 如果使用包管理器安装:")
	utils := Utils{}
	if utils.IsRunningOnUbuntu() {
		color.Info.Println("   Ubuntu/Debian系统:")
		color.Info.Println("   sudo apt update && sudo apt upgrade docker-ce docker-ce-cli")
		color.Info.Println("   或者添加Docker官方源后重新安装")
	} else {
		color.Info.Println("   请使用对应发行版的包管理器升级Docker")
		color.Info.Println("   或参考Docker官方文档进行升级")
	}

	color.Warn.Println("\n注意事项:")
	color.Warn.Println("• 升级前建议备份重要的容器和数据")
	color.Warn.Println("• 某些功能可能在旧版本Docker中无法正常工作")
	color.Warn.Println("• 升级后需要重启Docker服务")

	color.Notice.Println("\n💡 您可以选择继续使用当前版本，但可能会遇到兼容性问题")
}

// ValidateDockerV2Support 验证Docker v2 API支持，如果不支持则给出提示
// 返回 true 表示可以继续执行，false 表示应该停止
func (receiver DockerUtils) ValidateDockerV2Support() bool {
	supported, version, err := receiver.CheckDockerV2APISupport()

	if err != nil {
		color.Error.Printf("❌ Docker版本检查失败: %v", err)
		color.Info.Println()
		return false
	}

	if !supported {
		receiver.PromptDockerUpgrade(version)

		// 询问用户是否继续
		return axon.Confirm("是否仍要继续执行命令？（可能会遇到兼容性问题）", false)
	}

	// 版本支持，静默通过检查
	return true
}

// RestartDockerDesktop 重启 Docker Desktop（macOS 和 Windows）
func (receiver DockerUtils) RestartDockerDesktop() {
	is := axon.Confirm("是否重新启动 Docker Desktop 以便生效配置？", true)

	if !is {
		color.Warn.Println("未重新启动 Docker Desktop，请手动重启以便生效！！！")
		receiver.showDockerDesktopRestartInstructions()
		return
	}

	color.Notice.Println("即将重新启动 Docker Desktop...")

	var err error
	switch runtime.GOOS {
	case "darwin":
		err = receiver.restartDockerDesktopMacOS()
	case "windows":
		err = receiver.restartDockerDesktopWindows()
	default:
		color.Error.Println("❌ 不支持的操作系统")
		return
	}

	if err != nil {
		color.Error.Printf("❌ 重启 Docker Desktop 失败: %v\n", err)
		receiver.showDockerDesktopRestartInstructions()
		return
	}

	color.Success.Println("✅ Docker Desktop 重启命令已执行")
	color.Notice.Println("等待 Docker Desktop 启动...")

	// 等待 Docker 服务就绪
	receiver.waitForDockerReady()
}

// restartDockerDesktopMacOS 重启 macOS 上的 Docker Desktop
func (receiver DockerUtils) restartDockerDesktopMacOS() error {
	color.Notice.Println("执行: 退出 Docker Desktop...")

	// 1. 退出 Docker Desktop
	cmd := exec.Command("osascript", "-e", "quit app \"Docker\"")
	if err := cmd.Run(); err != nil {
		// 忽略退出错误，因为 Docker 可能已经关闭
		color.Warn.Printf("⚠️  退出命令执行异常（可能 Docker 已关闭）: %v\n", err)
	}

	// 2. 等待 3 秒确保完全退出
	color.Notice.Println("等待 Docker Desktop 完全退出...")
	time.Sleep(3 * time.Second)

	// 3. 重新启动 Docker Desktop
	color.Notice.Println("执行: 启动 Docker Desktop...")
	cmd = exec.Command("open", "-a", "Docker")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("启动 Docker Desktop 失败: %v", err)
	}

	return nil
}

// restartDockerDesktopWindows 重启 Windows 上的 Docker Desktop
func (receiver DockerUtils) restartDockerDesktopWindows() error {
	color.Notice.Println("执行: 关闭 Docker Desktop...")

	// 1. 关闭 Docker Desktop 进程
	cmd := exec.Command("taskkill", "/F", "/IM", "Docker Desktop.exe")
	if err := cmd.Run(); err != nil {
		// 忽略关闭错误，因为 Docker Desktop 可能已经关闭
		color.Warn.Printf("⚠️  关闭命令执行异常（可能 Docker Desktop 已关闭）: %v\n", err)
	}

	// 2. 停止 Docker 服务（确保配置更改能够生效）
	color.Notice.Println("停止 Docker 服务...")
	cmd = exec.Command("powershell", "-Command", "Stop-Service -Name 'com.docker.service' -Force -ErrorAction SilentlyContinue")
	if err := cmd.Run(); err != nil {
		color.Warn.Printf("⚠️  停止服务命令执行异常: %v\n", err)
	}

	// 3. 等待服务完全停止
	color.Notice.Println("等待 Docker 服务完全停止...")
	time.Sleep(5 * time.Second)

	// 4. 启动 Docker 服务
	color.Notice.Println("启动 Docker 服务...")
	cmd = exec.Command("powershell", "-Command", "Start-Service -Name 'com.docker.service'")
	if err := cmd.Run(); err != nil {
		color.Warn.Printf("⚠️  服务启动失败: %v\n", err)
		color.Notice.Println("将继续尝试启动 Docker Desktop UI...")
	}

	// 5. 尝试找到并启动 Docker Desktop UI
	color.Notice.Println("启动 Docker Desktop...")

	// 尝试常见的安装路径
	paths := []string{
		"C:\\Program Files\\Docker\\Docker\\Docker Desktop.exe",
		os.Getenv("ProgramFiles") + "\\Docker\\Docker\\Docker Desktop.exe",
		os.Getenv("ProgramFiles(x86)") + "\\Docker\\Docker\\Docker Desktop.exe",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			color.Notice.Printf("找到 Docker Desktop: %s\n", path)
			cmd := exec.Command(path)
			if err := cmd.Start(); err != nil {
				return fmt.Errorf("启动 Docker Desktop 失败: %v", err)
			}
			return nil
		}
	}

	return fmt.Errorf("未找到 Docker Desktop 安装路径")
}

// showDockerDesktopRestartInstructions 显示手动重启 Docker Desktop 的说明
func (receiver DockerUtils) showDockerDesktopRestartInstructions() {
	color.Notice.Println("\n手动重启 Docker Desktop 步骤：")

	switch runtime.GOOS {
	case "darwin":
		color.Info.Println("macOS:")
		color.Info.Println("1. 点击顶部菜单栏的 Docker 图标")
		color.Info.Println("2. 选择 'Quit Docker Desktop'")
		color.Info.Println("3. 从应用程序文件夹重新打开 Docker Desktop")
		color.Info.Println("")
		color.Info.Println("或在终端执行：")
		color.Comment.Println("osascript -e 'quit app \"Docker\"' && open -a Docker")
	case "windows":
		color.Info.Println("Windows:")
		color.Info.Println("1. 右键点击系统托盘的 Docker 图标")
		color.Info.Println("2. 选择 'Quit Docker Desktop'")
		color.Info.Println("3. 从开始菜单重新打开 Docker Desktop")
		color.Info.Println("")
		color.Info.Println("或在 PowerShell 中执行：")
		color.Comment.Println("taskkill /F /IM \"Docker Desktop.exe\"")
		color.Comment.Println("Stop-Service -Name 'com.docker.service' -Force")
		color.Comment.Println("Start-Service -Name 'com.docker.service'")
		color.Comment.Println("Start-Process \"$env:ProgramFiles\\Docker\\Docker\\Docker Desktop.exe\"")
	}
}

// waitForDockerReady 等待 Docker 服务就绪
func (receiver DockerUtils) waitForDockerReady() {
	maxRetries := 30 // 最多等待 30 次，每次 2 秒，共 60 秒
	retryInterval := 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		time.Sleep(retryInterval)

		// 尝试执行 docker info
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, "docker", "info")
		err := cmd.Run()
		cancel()

		if err == nil {
			color.Success.Println("✅ Docker 服务已就绪")
			// 验证配置
			receiver.verifyDockerStatus()
			return
		}

		if i%5 == 0 && i > 0 {
			color.Notice.Printf("仍在等待 Docker 服务启动... (%d/%d)\n", i, maxRetries)
		}
	}

	color.Warn.Println("⚠️  等待超时，Docker 服务可能需要更长时间启动")
	color.Notice.Println("请手动检查 Docker Desktop 是否正常运行")
	color.Notice.Println("您可以执行 'docker info' 来验证 Docker 服务状态")
}
