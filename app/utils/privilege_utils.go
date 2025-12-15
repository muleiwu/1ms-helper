/*
Package Utils 提供权限检查和提权相关的工具函数

本包实现跨平台的权限检查、Docker 安装方式检测、以及自动 sudo 提权功能。
支持标准 Docker 安装和 Snap Docker 安装的特殊处理。
*/

package utils

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"
	"syscall"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
)

// 环境变量，用于标记程序已经通过 sudo 提权执行
const elevatedEnvVar = "1MS_HELPER_ELEVATED"

// PermissionStatus 权限状态结构
type PermissionStatus struct {
	IsRoot         bool     // 是否 root
	InDockerGroup  bool     // 是否在 docker 组
	IsSnap         bool     // 是否 Snap 安装的 Docker
	NeedsElevation bool     // 是否需要提权
	ConfigPath     string   // Docker daemon 配置文件路径
	Reasons        []string // 需要权限的原因列表
}

// PrivilegeUtils 权限检查工具类
type PrivilegeUtils struct{}

// IsRoot 检查是否为 root (Linux/macOS) 或管理员 (Windows)
func (p PrivilegeUtils) IsRoot() bool {
	switch runtime.GOOS {
	case "windows":
		// Windows 上检查是否为管理员
		return p.isWindowsAdmin()
	default:
		// Linux/macOS 检查 UID
		return os.Getuid() == 0
	}
}

// isWindowsAdmin 检查 Windows 上是否为管理员
func (p PrivilegeUtils) isWindowsAdmin() bool {
	// 尝试执行需要管理员权限的操作来判断
	cmd := exec.Command("net", "session")
	err := cmd.Run()
	return err == nil
}

// IsInDockerGroup 检查用户是否在 docker 组 (Linux)
func (p PrivilegeUtils) IsInDockerGroup() bool {
	if runtime.GOOS != "linux" {
		return false
	}

	// 获取当前用户
	currentUser, err := user.Current()
	if err != nil {
		return false
	}

	// 获取用户所属的所有组
	groups, err := currentUser.GroupIds()
	if err != nil {
		return false
	}

	// 检查每个组的名称
	for _, gid := range groups {
		group, err := user.LookupGroupId(gid)
		if err != nil {
			continue
		}
		if group.Name == "docker" {
			return true
		}
	}

	return false
}

// CanAccessDockerSocket 检查 Docker socket 访问权限
func (p PrivilegeUtils) CanAccessDockerSocket() bool {
	socketPaths := []string{
		"/var/run/docker.sock",             // 标准路径
		"/run/docker.sock",                 // 某些发行版
		"/var/snap/docker/common/var.sock", // Snap
	}

	for _, path := range socketPaths {
		if _, err := os.Stat(path); err == nil {
			// 文件存在，尝试检查访问权限
			file, err := os.OpenFile(path, os.O_RDONLY, 0)
			if err == nil {
				file.Close()
				return true
			}
		}
	}

	return false
}

// GetDockerConfigPath 获取 Docker daemon 配置文件路径，支持标准安装和 Snap 安装
func (p PrivilegeUtils) GetDockerConfigPath() string {
	utils := Utils{}
	isSnap, _ := utils.IsSnapDocker()

	if isSnap {
		return "/var/snap/docker/current/config/daemon.json"
	}

	switch runtime.GOOS {
	case "linux":
		return "/etc/docker/daemon.json"
	case "darwin":
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return homeDir + "/.docker/daemon.json"
	case "windows":
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return homeDir + "\\.docker\\daemon.json"
	default:
		return ""
	}
}

// CheckPermissions 综合检查权限状态
func (p PrivilegeUtils) CheckPermissions() PermissionStatus {
	switch runtime.GOOS {
	case "linux":
		return p.checkLinuxPermissions()
	case "darwin":
		return p.checkDarwinPermissions()
	case "windows":
		return p.checkWindowsPermissions()
	default:
		return PermissionStatus{NeedsElevation: false}
	}
}

// checkLinuxPermissions Linux 权限检查
func (p PrivilegeUtils) checkLinuxPermissions() PermissionStatus {
	status := PermissionStatus{}

	// 1. 检查是否 root
	status.IsRoot = os.Getuid() == 0
	if status.IsRoot {
		return status // root 权限充足，无需提权
	}

	// 2. 检查 Docker 安装方式（复用现有 IsSnapDocker）
	utils := Utils{}
	status.IsSnap, _ = utils.IsSnapDocker()

	// 3. 检查 docker 组
	status.InDockerGroup = p.IsInDockerGroup()

	// 4. 确定配置文件路径
	if status.IsSnap {
		status.ConfigPath = "/var/snap/docker/current/config/daemon.json"
	} else {
		status.ConfigPath = "/etc/docker/daemon.json"
	}

	// 5. 判断是否需要提权
	// 修改配置文件和重启服务都需要 root 权限
	status.NeedsElevation = true
	status.Reasons = []string{
		"修改 Docker 配置文件 (" + status.ConfigPath + ")",
		"重启 Docker 服务",
	}

	// 检查是否有 K3s/K8s (这些也需要 root 权限)
	k3sUtils := K3sUtils{}
	k8sUtils := K8sUtils{}
	if k3sUtils.DetectK3sInstalled() {
		status.Reasons = append(status.Reasons, "配置 K3s 镜像加速")
	}
	if k8sUtils.DetectK8sInstalled() {
		status.Reasons = append(status.Reasons, "配置 K8s 镜像加速")
	}

	return status
}

// checkDarwinPermissions macOS 权限检查
func (p PrivilegeUtils) checkDarwinPermissions() PermissionStatus {
	status := PermissionStatus{}

	// macOS 上的 Docker Desktop 通常不需要 root 权限
	// 配置文件在用户目录下
	status.IsRoot = os.Getuid() == 0
	status.NeedsElevation = false // Docker Desktop 通常不需要 sudo

	homeDir, err := os.UserHomeDir()
	if err == nil {
		status.ConfigPath = homeDir + "/.docker/daemon.json"
	}

	return status
}

// checkWindowsPermissions Windows 权限检查
func (p PrivilegeUtils) checkWindowsPermissions() PermissionStatus {
	status := PermissionStatus{}

	status.IsRoot = p.isWindowsAdmin()

	// Windows 上可能需要管理员权限来重启 Docker 服务
	if !status.IsRoot {
		status.NeedsElevation = true
		status.Reasons = []string{
			"重启 Docker Desktop 服务",
			"修改 Docker 配置",
		}
	}

	return status
}

// CheckAndElevateIfNeeded 综合权限检查并在需要时提示提权
// 返回 true 表示可以继续执行，false 表示应该退出
func (p PrivilegeUtils) CheckAndElevateIfNeeded() bool {
	// 检查是否已经通过提权执行
	if os.Getenv(elevatedEnvVar) == "1" {
		return true
	}

	// macOS 和 Windows 暂时不强制要求提权，返回 true 继续执行
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		return true
	}

	// Linux 系统进行权限检查
	if runtime.GOOS != "linux" {
		return true
	}

	color.Info.Println("🔍 正在检查权限...")

	status := p.CheckPermissions()

	// 如果是 root，直接通过
	if status.IsRoot {
		color.Success.Println("✅ 权限检查通过")
		return true
	}

	// 显示权限状态信息
	p.displayPermissionStatus(status)

	// 询问是否提权
	color.Info.Println()
	confirmed := axon.Confirm("是否使用 sudo 提权继续？", true)

	if !confirmed {
		color.Warn.Println("\n❌ 用户取消提权操作")
		color.Info.Println("提示：您可以手动使用 sudo 运行此程序：")
		color.Comment.Printf("  sudo %s\n", strings.Join(os.Args, " "))
		return false
	}

	// 尝试使用 sudo 重新执行
	color.Info.Println("\n🔄 正在使用 sudo 重新执行程序...")

	// 设置环境变量，防止无限循环
	os.Setenv(elevatedEnvVar, "1")

	err := p.ReExecWithSudo()
	if err != nil {
		color.Error.Printf("❌ 提权失败: %v\n", err)
		color.Info.Println("请手动使用 sudo 运行此程序")
		return false
	}

	// 如果 ReExecWithSudo 成功，进程会被替换，不会执行到这里
	return false
}

// displayPermissionStatus 显示权限状态信息
func (p PrivilegeUtils) displayPermissionStatus(status PermissionStatus) {
	color.Info.Println()

	// Snap 安装特殊提示
	if status.IsSnap {
		color.Notice.Println("ℹ️  检测到 Docker 通过 Snap 安装")
		color.Comment.Printf("   配置文件路径: %s\n", status.ConfigPath)
		color.Info.Println()
	}

	// 显示权限状态
	if !status.IsRoot {
		color.Warn.Println("⚠️  当前用户不是 root，部分功能需要管理员权限：")
		for _, reason := range status.Reasons {
			color.Comment.Printf("   • %s\n", reason)
		}
	}

	// docker 组提示
	if !status.InDockerGroup && !status.IsSnap {
		color.Info.Println()
		color.Notice.Println("💡 检测到您不在 docker 用户组中")
		color.Comment.Println("   可以执行以下命令加入 docker 组（需重新登录生效）：")
		currentUser, err := user.Current()
		if err == nil {
			color.Cyan.Printf("   sudo usermod -aG docker %s\n", currentUser.Username)
		} else {
			color.Cyan.Println("   sudo usermod -aG docker $USER")
		}
		color.Comment.Println("   注意：加入 docker 组后，仍需 root 权限来修改配置文件和重启服务")
	}
}

// ReExecWithSudo 使用 sudo 重新执行当前程序
func (p PrivilegeUtils) ReExecWithSudo() error {
	// 获取当前可执行文件路径
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取可执行文件路径失败: %v", err)
	}

	// 构建完整的命令参数
	args := append([]string{executable}, os.Args[1:]...)

	// 准备环境变量
	env := os.Environ()
	// 添加标记环境变量
	env = append(env, elevatedEnvVar+"=1")

	// 查找 sudo 路径
	sudoPath, err := exec.LookPath("sudo")
	if err != nil {
		return fmt.Errorf("未找到 sudo 命令: %v", err)
	}

	// 使用 syscall.Exec 替换当前进程
	// 这样可以保持原有的终端会话和用户交互
	err = syscall.Exec(sudoPath, append([]string{"sudo"}, args...), env)
	if err != nil {
		return fmt.Errorf("执行 sudo 失败: %v", err)
	}

	return nil
}
