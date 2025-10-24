package linux

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigK3s struct{}

// K3sRegistryConfig K3s仓库配置
type K3sRegistryConfig struct {
	Name      string // 仓库名称，如 docker.io
	MirrorURL string // 镜像加速地址
	IsFree    bool   // 是否免费
}

// K3s支持的仓库配置
var k3sRegistryConfigs = []K3sRegistryConfig{
	{Name: "docker.io", MirrorURL: "https://docker.1ms.run", IsFree: true},
	{Name: "ghcr.io", MirrorURL: "https://ghcr.1ms.run", IsFree: true},
	{Name: "k8s.gcr.io", MirrorURL: "https://k8s.1ms.run", IsFree: false},
	{Name: "gcr.io", MirrorURL: "https://gcr.1ms.run", IsFree: false},
	{Name: "nvcr.io", MirrorURL: "https://nvcr.1ms.run", IsFree: false},
	{Name: "quay.io", MirrorURL: "https://quay.1ms.run", IsFree: false},
	{Name: "mcr.microsoft.com", MirrorURL: "https://mcr.1ms.run", IsFree: false},
	{Name: "docker.elastic.co", MirrorURL: "https://elastic.1ms.run", IsFree: false},
}

func (receiver ConfigK3s) Run(cmd *cobra.Command, args []string) {
	receiver.RunInternal(cmd, args)
}

// RunInternal 内部执行方法
func (receiver ConfigK3s) RunInternal(cmd *cobra.Command, args []string) {
	color.Info.Println("🚀 开始配置 K3s 镜像加速...")

	// 检测节点类型
	k3sUtils := utils.K3sUtils{}
	nodeType, err := k3sUtils.GetK3sNodeType()
	if err != nil {
		color.Error.Printf("检测节点类型失败: %v\n", err)
		color.Warn.Println("提示: 请确保以root权限运行此命令")
		return
	}

	nodeTypeName := k3sUtils.GetNodeTypeName(nodeType)
	color.Success.Printf("检测到 K3s 节点类型: %s\n", nodeTypeName)

	// 获取版本信息（可选）
	if version, err := k3sUtils.GetK3sVersion(); err == nil {
		color.Info.Printf("K3s 版本: %s\n", version)
	}

	// 询问是否配置免费镜像
	configureFree := axon.Confirm("是否配置免费镜像加速（docker.io, ghcr.io）？", true)

	// 询问是否配置付费镜像
	configurePaid := axon.Confirm("是否配置付费镜像加速（gcr.io, k8s.gcr.io, nvcr.io等）？", false)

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
		deviceInfo := fmt.Sprintf("Linux-K3s-%s", nodeType)
		secret, err = authUtils.AuthenticateAndGetSecret(deviceInfo)
		if err != nil {
			color.Error.Printf("认证失败: %v\n", err)
			return
		}
		color.Success.Println("认证成功！")
	}

	// 收集要配置的仓库
	var registriesToConfig []K3sRegistryConfig

	// 添加免费镜像
	if configureFree {
		for _, reg := range k3sRegistryConfigs {
			if reg.IsFree {
				registriesToConfig = append(registriesToConfig, reg)
			}
		}
	}

	// 添加付费镜像（让用户选择）
	if configurePaid {
		color.Info.Println("\n请选择要配置的付费镜像仓库：")
		for _, reg := range k3sRegistryConfigs {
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

	// 生成并写入配置
	err = receiver.writeRegistriesYaml(registriesToConfig, secret)
	if err != nil {
		color.Error.Printf("配置失败: %v\n", err)
		return
	}

	color.Success.Println("\n✅ 配置完成！")

	// 重启K3s服务使配置生效
	color.Info.Println("\n正在重启 K3s 服务使配置生效...")
	if err := k3sUtils.RestartK3s(nodeType); err != nil {
		color.Error.Printf("重启服务失败: %v\n", err)
		color.Warn.Println("\n请手动重启 K3s 服务：")
		if nodeType == utils.K3sNodeTypeServer {
			color.Comment.Println("  sudo systemctl restart k3s")
		} else {
			color.Comment.Println("  sudo systemctl restart k3s-agent")
		}
		return
	}

	color.Success.Println("K3s 服务重启成功！")

	// 提供测试建议
	color.Info.Println("\n验证配置：")
	if configureFree {
		color.Comment.Println("  crictl pull docker.io/library/redis:7-alpine")
	}
	if configurePaid {
		color.Comment.Println("  crictl pull k8s.gcr.io/pause:3.9")
	}
}

// writeRegistriesYaml 写入K3s registries.yaml配置文件
func (receiver ConfigK3s) writeRegistriesYaml(registries []K3sRegistryConfig, secret string) error {
	color.Info.Println("\n📝 开始生成 registries.yaml...")

	configPath := "/etc/rancher/k3s/registries.yaml"
	configDir := filepath.Dir(configPath)

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 备份原配置（如果存在）
	if _, err := os.Stat(configPath); err == nil {
		backupPath := configPath + ".backup"
		content, err := os.ReadFile(configPath)
		if err == nil {
			if err := os.WriteFile(backupPath, content, 0644); err != nil {
				color.Warn.Printf("备份配置文件失败: %v\n", err)
			} else {
				color.Info.Printf("已备份原配置到: %s\n", backupPath)
			}
		}
	}

	// 生成YAML内容
	yamlContent := receiver.generateRegistriesYaml(registries, secret)

	// 写入配置文件
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	color.Success.Printf("配置已写入: %s\n", configPath)
	return nil
}

// generateRegistriesYaml 生成registries.yaml内容
func (receiver ConfigK3s) generateRegistriesYaml(registries []K3sRegistryConfig, secret string) string {
	var sb strings.Builder

	// 写入mirrors段落
	sb.WriteString("mirrors:\n")
	for _, reg := range registries {
		sb.WriteString(fmt.Sprintf("  \"%s\":\n", reg.Name))
		sb.WriteString("    endpoint:\n")
		sb.WriteString(fmt.Sprintf("      - \"%s\"\n", reg.MirrorURL))
	}

	// 如果有付费镜像，写入configs段落
	hasPaidRegistry := false
	for _, reg := range registries {
		if !reg.IsFree {
			hasPaidRegistry = true
			break
		}
	}

	if hasPaidRegistry && secret != "" {
		sb.WriteString("\nconfigs:\n")

		// 为每个镜像地址添加认证配置
		// 注意：K3s的configs是按照endpoint的域名来配置的
		configuredDomains := make(map[string]bool)

		for _, reg := range registries {
			if !reg.IsFree {
				// 从MirrorURL提取域名（去掉https://）
				domain := strings.TrimPrefix(reg.MirrorURL, "https://")
				domain = strings.TrimPrefix(domain, "http://")

				// 避免重复配置相同的域名
				if configuredDomains[domain] {
					continue
				}
				configuredDomains[domain] = true

				sb.WriteString(fmt.Sprintf("  \"%s\":\n", domain))
				sb.WriteString("    auth:\n")
				sb.WriteString("      username: \"1ms\"\n")
				sb.WriteString(fmt.Sprintf("      password: \"%s\"\n", secret))
			}
		}
	}

	return sb.String()
}
