package linux

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigK8s struct{}

// K8sRegistryConfig K8s仓库配置
type K8sRegistryConfig struct {
	Name      string // 仓库名称，如 docker.io
	Server    string // 服务器地址
	MirrorURL string // 镜像加速地址
	IsFree    bool   // 是否免费
	DirName   string // 目录名称（用于 certs.d）
}

// Kubernetes生态的仓库配置（优化顺序，K8s核心仓库优先）
var k8sRegistryConfigs = []K8sRegistryConfig{
	// K8s 核心仓库（高优先级）
	{Name: "registry.k8s.io", Server: "https://registry.k8s.io", MirrorURL: "https://k8s.1ms.run", IsFree: false, DirName: "registry.k8s.io"},
	{Name: "k8s.gcr.io", Server: "https://k8s.gcr.io", MirrorURL: "https://k8s.1ms.run", IsFree: false, DirName: "k8s.gcr.io"},

	// 常用免费仓库
	{Name: "docker.io", Server: "https://registry-1.docker.io", MirrorURL: "https://docker.1ms.run", IsFree: true, DirName: "docker.io"},
	{Name: "ghcr.io", Server: "https://ghcr.io", MirrorURL: "https://ghcr.1ms.run", IsFree: true, DirName: "ghcr.io"},

	// 常用付费仓库
	{Name: "quay.io", Server: "https://quay.io", MirrorURL: "https://quay.1ms.run", IsFree: false, DirName: "quay.io"},
	{Name: "gcr.io", Server: "https://gcr.io", MirrorURL: "https://gcr.1ms.run", IsFree: false, DirName: "gcr.io"},

	// 云服务商仓库
	{Name: "nvcr.io", Server: "https://nvcr.io", MirrorURL: "https://nvcr.1ms.run", IsFree: false, DirName: "nvcr.io"},
	{Name: "mcr.microsoft.com", Server: "https://mcr.microsoft.com", MirrorURL: "https://mcr.1ms.run", IsFree: false, DirName: "mcr.microsoft.com"},
	{Name: "docker.elastic.co", Server: "https://docker.elastic.co", MirrorURL: "https://elastic.1ms.run", IsFree: false, DirName: "docker.elastic.co"},
}

func (receiver ConfigK8s) Run(cmd *cobra.Command, args []string) {
	receiver.RunInternal(cmd, args)
}

// RunInternal 内部执行方法
func (receiver ConfigK8s) RunInternal(cmd *cobra.Command, args []string) {
	color.Info.Println("🚀 开始配置 Kubernetes 集群镜像加速...")

	// 检测Kubernetes集群
	k8sUtils := utils.K8sUtils{}
	if !k8sUtils.DetectK8sInstalled() {
		color.Warn.Println("\n⚠️  未检测到标准Kubernetes集群")
		color.Info.Println("此命令适用于使用 kubeadm 创建的 Kubernetes 集群")
		color.Comment.Println("\n如果您使用的是：")
		color.Comment.Println("  • K3s - 请使用 'config:k3s' 命令")
		color.Comment.Println("  • Docker Desktop - 请使用 'config:mirror' 命令")
		color.Comment.Println("\n如果确定是 Kubernetes 集群，可以继续配置 Containerd...")

		shouldContinue := axon.Confirm("是否继续配置 Containerd？", false)
		if !shouldContinue {
			return
		}
	} else {
		// 显示集群信息
		if version, err := k8sUtils.GetK8sVersion(); err == nil {
			color.Success.Printf("检测到 Kubernetes 集群，版本: %s\n", version)
		} else {
			color.Success.Println("检测到 Kubernetes 集群")
		}

		// 检测节点角色
		if role := k8sUtils.DetectK8sNodeRole(); role != "" {
			color.Info.Printf("节点角色: %s\n", role)

			// 如果是 Control Plane 节点，给出警告
			if strings.Contains(strings.ToLower(role), "control-plane") || strings.Contains(strings.ToLower(role), "master") {
				color.Warn.Println("\n⚠️  检测到这是 Control Plane 节点")
				color.Comment.Println("重启服务可能会短暂影响集群调度，建议在维护窗口执行")
			}
		}

		// 多节点提示
		color.Notice.Println("\n💡 提示：如果是多节点集群，需要在每个节点上分别执行此命令")
	}

	// 检测Containerd版本
	containerdUtils := utils.ContainerdUtils{}
	version, err := containerdUtils.GetContainerdVersion()
	if err != nil {
		color.Error.Printf("获取Containerd版本失败: %v\n", err)
		color.Warn.Println("提示: 请确保以root权限运行此命令")
		return
	}

	color.Success.Printf("检测到 Containerd 版本: %s\n", version)

	// 判断版本
	isModern := containerdUtils.IsVersionGTE(version, "1.5.0")
	if isModern {
		color.Info.Println("将使用新版配置方式（hosts.toml）")
		color.Comment.Println("提示: Containerd >= 1.5 支持热加载，配置后30秒内自动生效")
	} else {
		color.Info.Println("将使用旧版配置方式（config.toml mirrors）")
		color.Comment.Println("提示: 配置完成后需要重启 containerd 服务")
	}

	// 询问是否配置免费镜像
	configureFree := axon.Confirm("是否配置免费镜像加速（docker.io, ghcr.io）？", true)

	// 询问是否配置付费镜像
	configurePaid := axon.Confirm("是否配置付费镜像加速（registry.k8s.io, gcr.io, quay.io等）？", false)

	// 如果都不配置，退出
	if !configureFree && !configurePaid {
		color.Warn.Println("未选择任何配置项，退出")
		return
	}

	// 获取认证密钥（如果需要配置付费镜像）
	var secret string
	if configurePaid {
		// 确认账号
		hasAccount := axon.Confirm("<warn>您确认已经在毫秒镜像注册账号?</>", true)
		if !hasAccount {
			color.Error.Println("请先注册账号，网址：https://1ms.run")
			return
		}

		// 执行认证流程
		authUtils := utils.AuthUtils{}
		deviceInfo := "Linux-Kubernetes"
		secret, err = authUtils.AuthenticateAndGetSecret(deviceInfo)
		if err != nil {
			color.Error.Printf("认证失败: %v\n", err)
			return
		}
		color.Success.Println("认证成功！")
	}

	// 收集要配置的仓库
	var registriesToConfig []K8sRegistryConfig

	// 添加免费镜像
	if configureFree {
		for _, reg := range k8sRegistryConfigs {
			if reg.IsFree {
				registriesToConfig = append(registriesToConfig, reg)
			}
		}
	}

	// 添加付费镜像（让用户选择）
	if configurePaid {
		color.Info.Println("\n请选择要配置的付费镜像仓库：")
		for _, reg := range k8sRegistryConfigs {
			if !reg.IsFree {
				shouldConfig := axon.Confirm(fmt.Sprintf("是否加速 %s ？", reg.Name), true)
				if shouldConfig {
					registriesToConfig = append(registriesToConfig, reg)
				}
			}
		}
	}

	if len(registriesToConfig) == 0 {
		color.Warn.Println("未选择任何仓库，退出")
		return
	}

	// 根据版本执行不同的配置
	if isModern {
		err = receiver.configureModern(registriesToConfig, secret)
	} else {
		err = receiver.configureLegacy(registriesToConfig, secret)
	}

	if err != nil {
		color.Error.Printf("配置失败: %v\n", err)
		return
	}

	color.Success.Println("\n✅ Containerd 配置完成！")

	// 询问是否重启 kubelet
	if k8sUtils.DetectK8sInstalled() {
		color.Info.Println("\n重启服务建议：")
		color.Comment.Println("  • Containerd 已配置（新版本会自动加载，旧版本已重启）")
		color.Comment.Println("  • 建议重启 kubelet 以确保配置完全生效")

		shouldRestartKubelet := axon.Confirm("\n是否重启 kubelet 服务？", true)
		if shouldRestartKubelet {
			color.Info.Println("\n正在重启 kubelet 服务...")
			if err := k8sUtils.RestartKubelet(); err != nil {
				color.Error.Printf("重启 kubelet 失败: %v\n", err)
				color.Warn.Println("请手动执行: sudo systemctl restart kubelet")
			} else {
				color.Success.Println("kubelet 服务重启成功！")
			}
		} else {
			color.Info.Println("\n提示：稍后可手动重启 kubelet:")
			color.Comment.Println("  sudo systemctl restart kubelet")
		}
	}

	// 提供测试建议
	color.Info.Println("\n验证配置：")
	if configureFree {
		color.Comment.Println("  crictl pull docker.io/library/redis:7-alpine")
	}
	if configurePaid {
		color.Comment.Println("  crictl pull registry.k8s.io/pause:3.9")
	}
	color.Comment.Println("\n或在集群中创建 Pod 测试镜像拉取速度")
}

// configureModern 配置新版本（>= 1.5）使用 hosts.toml
func (receiver ConfigK8s) configureModern(registries []K8sRegistryConfig, secret string) error {
	color.Info.Println("\n📝 开始配置 hosts.toml...")

	// 配置文件路径
	configPath := "/etc/containerd/config.toml"
	defaultCertsDir := "/etc/containerd/certs.d"

	// 1. 检查并确保 config.toml 中有 config_path 配置，返回实际使用的路径
	certsDir, err := receiver.ensureConfigPath(configPath, defaultCertsDir)
	if err != nil {
		return fmt.Errorf("配置 config_path 失败: %v", err)
	}

	// 2. 创建 certs.d 目录
	if err := os.MkdirAll(certsDir, 0755); err != nil {
		return fmt.Errorf("创建目录 %s 失败: %v", certsDir, err)
	}

	// 3. 为每个仓库创建 hosts.toml
	for _, reg := range registries {
		registryDir := filepath.Join(certsDir, reg.DirName)
		if err := os.MkdirAll(registryDir, 0755); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %v", registryDir, err)
		}

		hostsFile := filepath.Join(registryDir, "hosts.toml")
		content := receiver.generateHostsToml(reg, secret)

		if err := os.WriteFile(hostsFile, []byte(content), 0644); err != nil {
			return fmt.Errorf("写入文件 %s 失败: %v", hostsFile, err)
		}

		color.Success.Printf("  ✓ 配置 %s\n", reg.Name)
	}

	color.Info.Println("\n提示: 配置将在30秒内自动生效（无需重启服务）")
	return nil
}

// configureLegacy 配置旧版本（< 1.5）使用 config.toml mirrors
func (receiver ConfigK8s) configureLegacy(registries []K8sRegistryConfig, secret string) error {
	color.Info.Println("\n📝 开始配置 config.toml mirrors...")

	configPath := "/etc/containerd/config.toml"

	// 读取现有配置
	content, err := os.ReadFile(configPath)
	if err != nil {
		// 如果文件不存在，创建基础配置
		if os.IsNotExist(err) {
			content = []byte(receiver.generateDefaultConfig())
		} else {
			return fmt.Errorf("读取配置文件失败: %v", err)
		}
	}

	// 备份原配置
	backupPath := configPath + ".backup"
	if err := os.WriteFile(backupPath, content, 0644); err != nil {
		color.Warn.Printf("备份配置文件失败: %v\n", err)
	} else {
		color.Info.Printf("已备份原配置到: %s\n", backupPath)
	}

	// 解析并修改配置
	configStr := string(content)

	// 确保有 registry.mirrors 段
	if !strings.Contains(configStr, "[plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors]") {
		// 添加 mirrors 段
		if strings.Contains(configStr, "[plugins.\"io.containerd.grpc.v1.cri\".registry]") {
			// 在 registry 段后添加
			configStr = strings.Replace(configStr,
				"[plugins.\"io.containerd.grpc.v1.cri\".registry]",
				"[plugins.\"io.containerd.grpc.v1.cri\".registry]\n  [plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors]",
				1)
		} else {
			// 在文件末尾添加
			configStr += "\n\n[plugins.\"io.containerd.grpc.v1.cri\".registry]\n  [plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors]\n"
		}
	}

	// 为每个仓库添加镜像配置
	for _, reg := range registries {
		mirrorSection := fmt.Sprintf("\n    [plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors.\"%s\"]\n      endpoint = [\"%s\"]",
			reg.Name, reg.MirrorURL)

		// 检查是否已存在该仓库的配置
		mirrorKey := fmt.Sprintf("[plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors.\"%s\"]", reg.Name)
		if strings.Contains(configStr, mirrorKey) {
			color.Warn.Printf("  ! %s 已存在配置，跳过\n", reg.Name)
			continue
		}

		// 在 mirrors 段后添加
		configStr = strings.Replace(configStr,
			"[plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors]",
			"[plugins.\"io.containerd.grpc.v1.cri\".registry.mirrors]"+mirrorSection,
			1)

		color.Success.Printf("  ✓ 配置 %s\n", reg.Name)
	}

	// 写回配置文件
	if err := os.WriteFile(configPath, []byte(configStr), 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	// 重启服务
	color.Info.Println("\n正在重启 containerd 服务...")
	containerdUtils := utils.ContainerdUtils{}
	if err := containerdUtils.RestartContainerd(); err != nil {
		color.Error.Printf("重启服务失败: %v\n", err)
		color.Warn.Println("请手动执行: sudo systemctl restart containerd")
		return err
	}

	return nil
}

// generateHostsToml 生成 hosts.toml 内容
func (receiver ConfigK8s) generateHostsToml(reg K8sRegistryConfig, secret string) string {
	var sb strings.Builder

	// 写入 server 配置
	sb.WriteString(fmt.Sprintf("server = \"%s\"\n\n", reg.Server))

	// 写入镜像配置
	sb.WriteString(fmt.Sprintf("[host.\"%s\"]\n", reg.MirrorURL))
	sb.WriteString("  capabilities = [\"pull\", \"resolve\"]\n")

	// 如果有认证信息（付费镜像），添加 header
	if !reg.IsFree && secret != "" {
		auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("1ms:%s", secret)))
		sb.WriteString(fmt.Sprintf("  [host.\"%s\".header]\n", reg.MirrorURL))
		sb.WriteString(fmt.Sprintf("    authorization = \"Basic %s\"\n", auth))
	}

	return sb.String()
}

// extractConfigPath 从 containerd 配置中提取 config_path 值
func (receiver ConfigK8s) extractConfigPath(configPath string) (string, error) {
	content, err := os.ReadFile(configPath)
	if err != nil {
		return "", err
	}

	var config map[string]interface{}
	if _, err := toml.Decode(string(content), &config); err != nil {
		return "", err
	}

	// 导航到 plugins."io.containerd.grpc.v1.cri".registry.config_path
	plugins, ok := config["plugins"].(map[string]interface{})
	if !ok {
		return "", nil
	}
	cri, ok := plugins["io.containerd.grpc.v1.cri"].(map[string]interface{})
	if !ok {
		return "", nil
	}
	registry, ok := cri["registry"].(map[string]interface{})
	if !ok {
		return "", nil
	}
	configPathValue, ok := registry["config_path"].(string)
	if !ok {
		return "", nil
	}
	return configPathValue, nil
}

// ensureConfigPath 确保 config.toml 中有 config_path 配置，返回实际使用的路径
func (receiver ConfigK8s) ensureConfigPath(configPath, defaultCertsDir string) (string, error) {
	// 读取配置文件
	content, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// 如果文件不存在，创建基础配置
			content = []byte(receiver.generateDefaultConfig())
		} else {
			return "", fmt.Errorf("读取配置文件失败: %v", err)
		}
	}

	configStr := string(content)

	// 尝试从配置文件中提取已配置的 config_path
	existingPath, _ := receiver.extractConfigPath(configPath)
	if existingPath != "" {
		existingPath = strings.TrimSpace(existingPath)
		// 检查目录是否存在
		if info, statErr := os.Stat(existingPath); statErr == nil && info.IsDir() {
			color.Success.Printf("config_path 已配置: %s\n", existingPath)
			return existingPath, nil
		} else if os.IsNotExist(statErr) {
			// 目录不存在，自动创建
			color.Warn.Printf("config_path 目录不存在: %s，将自动创建\n", existingPath)
			if mkErr := os.MkdirAll(existingPath, 0755); mkErr != nil {
				return "", fmt.Errorf("创建目录 %s 失败: %v", existingPath, mkErr)
			}
			color.Success.Printf("已创建目录: %s\n", existingPath)
			return existingPath, nil
		}
	}
	// 如果 config_path 为空或解析失败，继续执行后续配置逻辑

	// 备份原配置
	backupPath := configPath + ".backup"
	if err := os.WriteFile(backupPath, content, 0644); err != nil {
		color.Warn.Printf("备份配置文件失败: %v\n", err)
	} else {
		color.Info.Printf("已备份原配置到: %s\n", backupPath)
	}

	// 添加 config_path（使用默认路径）
	if strings.Contains(configStr, "[plugins.\"io.containerd.grpc.v1.cri\".registry]") {
		// 在 registry 段后添加
		configStr = strings.Replace(configStr,
			"[plugins.\"io.containerd.grpc.v1.cri\".registry]",
			fmt.Sprintf("[plugins.\"io.containerd.grpc.v1.cri\".registry]\n  config_path = \"%s\"", defaultCertsDir),
			1)
	} else {
		// 在文件末尾添加
		configStr += fmt.Sprintf("\n\n[plugins.\"io.containerd.grpc.v1.cri\".registry]\n  config_path = \"%s\"\n", defaultCertsDir)
	}

	// 写回配置文件
	if err := os.WriteFile(configPath, []byte(configStr), 0644); err != nil {
		return "", fmt.Errorf("写入配置文件失败: %v", err)
	}

	color.Success.Printf("已添加 config_path 配置: %s\n", defaultCertsDir)

	// 需要重启服务使 config_path 生效
	color.Info.Println("正在重启 containerd 服务（使 config_path 生效）...")
	containerdUtils := utils.ContainerdUtils{}
	if err := containerdUtils.RestartContainerd(); err != nil {
		color.Warn.Printf("重启服务失败: %v\n", err)
		color.Warn.Println("请手动执行: sudo systemctl restart containerd")
	}

	return defaultCertsDir, nil
}

// generateDefaultConfig 生成默认的 containerd 配置
func (receiver ConfigK8s) generateDefaultConfig() string {
	return `# Containerd配置文件
# 由 1ms-helper 自动生成（用于Kubernetes集群）

version = 2

[plugins."io.containerd.grpc.v1.cri"]
  [plugins."io.containerd.grpc.v1.cri".registry]
    config_path = "/etc/containerd/certs.d"
`
}
