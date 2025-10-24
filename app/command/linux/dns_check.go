package linux

import (
	"os/exec"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

// DNSCheck DNS检查和修复命令结构体
type DNSCheck struct{}

// GetUse 返回命令使用标识符
func (receiver DNSCheck) GetUse() string {
	return "dns:check"
}

// GetShort 返回命令简短描述
func (receiver DNSCheck) GetShort() string {
	return "检查和修复Docker DNS配置问题"
}

// GetLong 返回命令详细描述
func (receiver DNSCheck) GetLong() string {
	return `检查和修复Docker DNS配置问题

此命令将会检查：
• Docker daemon.json中的DNS配置
• DNS服务器连通性测试
• Docker相关域名解析能力
• 自动修复DNS配置问题

支持的功能：
• 智能检测DNS问题类型
• 自动配置可用的DNS服务器
• 优化现有DNS配置
• 提供详细的修复建议

使用示例：
  1ms-helper dns:check`
}

// Run 执行DNS检查和修复命令
func (receiver DNSCheck) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	color.Info.Println("🔍 开始Docker DNS配置检查...")

	// 使用统一的Docker工具类检查状态
	if err := dockerUtils.CheckDockerStatus(); err != nil {
		color.Error.Printf("❌ Docker状态检查失败: %v\n", err)
		return
	}
	color.Success.Println("✅ Docker状态正常")

	// 创建Linux DNS检查器实例
	linuxChecker := ConfigMirror{}

	// 读取当前Docker配置
	config, err := linuxChecker.ReadConfig()
	if err != nil {
		color.Error.Printf("❌ 读取Docker配置失败: %v\n", err)
		color.Notice.Println("建议检查Docker配置文件权限或重新安装Docker")
		return
	}

	color.Notice.Println("📋 当前Docker配置读取成功")

	// 执行DNS配置检查和修复
	receiver.performDNSCheck(linuxChecker, config, dockerUtils)

	color.Success.Println("🎉 DNS配置检查完成！")
}

// performDNSCheck 执行DNS配置检查
func (receiver DNSCheck) performDNSCheck(checker ConfigMirror, config map[string]any, dockerUtils utils.DockerUtils) {
	color.Notice.Println("🔍 开始DNS配置检查...")

	// 获取当前DNS配置
	dnsServers := receiver.getCurrentDNSConfig(config)

	if len(dnsServers) == 0 {
		color.Warn.Println("⚠️  Docker未配置DNS服务器，将使用系统默认DNS")

		// 测试系统DNS是否能正常解析Docker相关域名
		if !receiver.testDNSResolution("docker.1ms.run") {
			color.Error.Println("❌ 系统DNS无法解析Docker镜像域名")
			receiver.suggestDNSFix(checker, config, dockerUtils)
			return
		}
		color.Success.Println("✅ 系统DNS解析正常")

		// 即使系统DNS正常，也询问是否需要为Docker配置专用DNS
		receiver.askForDockerDNSConfig(checker, config, dockerUtils)

		// 即使DNS配置正常，也进行Docker实际拉取测试
		receiver.performDockerPullTest(dockerUtils)
		return
	}

	color.Info.Printf("当前DNS服务器: %v\n", dnsServers)

	// 测试每个DNS服务器的连通性
	workingDNS := []string{}
	for _, dns := range dnsServers {
		if receiver.testDNSServerConnectivity(dns) {
			workingDNS = append(workingDNS, dns)
			color.Success.Printf("✅ DNS服务器 %s 连接正常\n", dns)
		} else {
			color.Warn.Printf("⚠️  DNS服务器 %s 连接异常\n", dns)
		}
	}

	if len(workingDNS) == 0 {
		color.Error.Println("❌ 所有配置的DNS服务器都无法连接")
		receiver.suggestDNSFix(checker, config, dockerUtils)
	} else if len(workingDNS) < len(dnsServers) {
		color.Warn.Println("⚠️  部分DNS服务器无法连接，建议优化配置")
		receiver.suggestDNSOptimization(checker, config, workingDNS, dockerUtils)
	} else {
		// 测试DNS解析Docker相关域名
		if !receiver.testDockerDomainResolution() {
			color.Error.Println("❌ DNS无法解析Docker镜像域名")
			receiver.suggestDNSFix(checker, config, dockerUtils)
		} else {
			color.Success.Println("✅ Docker DNS配置正常")
		}
	}

	// 即使DNS配置正常，也进行Docker实际拉取测试
	receiver.performDockerPullTest(dockerUtils)
}

// 以下方法重用ConfigMirror.Linux中的DNS检查逻辑
func (receiver DNSCheck) getCurrentDNSConfig(config map[string]any) []string {
	dnsInterface, exists := config["dns"]
	if !exists {
		return []string{}
	}

	dnsArray, ok := dnsInterface.([]interface{})
	if !ok {
		return []string{}
	}

	dnsServers := make([]string, 0, len(dnsArray))
	for _, dns := range dnsArray {
		if dnsStr, ok := dns.(string); ok {
			dnsServers = append(dnsServers, dnsStr)
		}
	}

	return dnsServers
}

func (receiver DNSCheck) testDNSServerConnectivity(dnsServer string) bool {
	cmd := exec.Command("timeout", "5", "nslookup", "1ms.run", dnsServer)
	err := cmd.Run()
	return err == nil
}

func (receiver DNSCheck) testDNSResolution(domain string) bool {
	cmd := exec.Command("timeout", "5", "nslookup", domain)
	err := cmd.Run()
	return err == nil
}

func (receiver DNSCheck) testDockerDomainResolution() bool {
	testDomains := []string{
		"docker.1ms.run",
		"ghcr.1ms.run",
		"gcr.1ms.run",
		"registry-1.docker.io",
	}

	for _, domain := range testDomains {
		if !receiver.testDNSResolution(domain) {
			color.Warn.Printf("⚠️  无法解析域名: %s\n", domain)
			return false
		}
	}
	return true
}

func (receiver DNSCheck) suggestDNSFix(checker ConfigMirror, config map[string]any, dockerUtils utils.DockerUtils) {
	color.Notice.Println("\n🔧 DNS问题修复建议:")

	// 推荐的DNS服务器
	recommendedDNS := []string{
		"119.29.29.29",    // 腾讯云DNS
		"223.5.5.5",       // 阿里DNS
		"114.114.114.114", // 114DNS
		"8.8.8.8",         // Google DNS
		"1.1.1.1",         // Cloudflare DNS
	}

	color.Info.Println("推荐配置以下DNS服务器（按优先级排序）:")
	for i, dns := range recommendedDNS {
		color.Info.Printf("%d. %s\n", i+1, dns)
	}

	is := axon.Confirm("是否自动配置推荐的DNS服务器？", true)
	if is {
		receiver.applyDNSFix(checker, config, recommendedDNS, dockerUtils)
	} else {
		color.Notice.Println("请手动在 daemon.json 中添加以下配置:")
		color.Notice.Println(`"dns": ["119.29.29.29", "223.5.5.5", "114.114.114.114", "8.8.8.8", "1.1.1.1"]`)
	}
}

func (receiver DNSCheck) suggestDNSOptimization(checker ConfigMirror, config map[string]any, workingDNS []string, dockerUtils utils.DockerUtils) {
	color.Notice.Println("\n🔧 DNS配置优化建议:")
	color.Info.Printf("检测到以下DNS服务器工作正常: %v\n", workingDNS)

	is := axon.Confirm("是否移除无法连接的DNS服务器，只保留工作正常的？", true)
	if is {
		receiver.optimizeDNSConfig(checker, config, workingDNS, dockerUtils)
	}
}

func (receiver DNSCheck) applyDNSFix(checker ConfigMirror, config map[string]any, recommendedDNS []string, dockerUtils utils.DockerUtils) {
	workingDNS := []string{}

	color.Notice.Println("测试推荐的DNS服务器...")
	for _, dns := range recommendedDNS {
		if receiver.testDNSServerConnectivity(dns) {
			workingDNS = append(workingDNS, dns)
			color.Success.Printf("✅ %s 可用\n", dns)

			// 最多保留3个DNS服务器
			if len(workingDNS) >= 6 {
				break
			}
		} else {
			color.Warn.Printf("⚠️  %s 不可用\n", dns)
		}
	}

	if len(workingDNS) > 0 {
		// 转换为interface{}切片
		dnsInterface := make([]interface{}, len(workingDNS))
		for i, dns := range workingDNS {
			dnsInterface[i] = dns
		}

		config["dns"] = dnsInterface
		color.Success.Printf("✅ 已配置DNS服务器: %v\n", workingDNS)

		// 写入配置文件
		if err := checker.WriteConfig(config); err != nil {
			color.Error.Printf("❌ 写入配置失败: %v\n", err)
		} else {
			color.Success.Println("✅ DNS配置已保存到Docker配置文件")
			// 使用专用的DNS配置后重启方法
			dockerUtils.ReloadDockerAfterDNSConfig()
		}
	} else {
		color.Warn.Println("⚠️  所有推荐的DNS服务器连接测试都失败")
		color.Notice.Println("\n💡 提示:")
		color.Info.Println("在某些环境中（如WSL、特殊网络环境），DNS连接测试可能会误报失败，")
		color.Info.Println("但实际DNS解析功能是正常的。")

		is := axon.Confirm("是否跳过DNS配置，使用当前网络配置？", true)
		if is {
			color.Notice.Println("已跳过DNS配置，将使用系统默认DNS")
			return
		}

		is = axon.Confirm("是否仍然强制配置推荐的DNS服务器（即使测试失败）？", false)
		if is {
			// 强制配置所有推荐的DNS
			dnsInterface := make([]interface{}, len(recommendedDNS))
			for i, dns := range recommendedDNS {
				dnsInterface[i] = dns
			}

			config["dns"] = dnsInterface
			color.Success.Printf("✅ 已强制配置DNS服务器: %v\n", recommendedDNS)

			// 写入配置文件
			if err := checker.WriteConfig(config); err != nil {
				color.Error.Printf("❌ 写入配置失败: %v\n", err)
			} else {
				color.Success.Println("✅ DNS配置已保存到Docker配置文件")
				color.Notice.Println("如果Docker使用出现问题，可以运行 dns:check 命令重新检查")
				// 使用专用的DNS配置后重启方法
				dockerUtils.ReloadDockerAfterDNSConfig()
			}
		} else {
			color.Notice.Println("已取消DNS配置")
		}
	}
}

func (receiver DNSCheck) optimizeDNSConfig(checker ConfigMirror, config map[string]any, workingDNS []string, dockerUtils utils.DockerUtils) {
	if len(workingDNS) > 0 {
		// 转换为interface{}切片
		dnsInterface := make([]interface{}, len(workingDNS))
		for i, dns := range workingDNS {
			dnsInterface[i] = dns
		}

		config["dns"] = dnsInterface
		color.Success.Printf("✅ 已优化DNS配置，保留: %v\n", workingDNS)

		// 写入配置文件
		if err := checker.WriteConfig(config); err != nil {
			color.Error.Printf("❌ 写入配置失败: %v\n", err)
		} else {
			color.Success.Println("✅ 优化后的DNS配置已保存")
			// 使用专用的DNS配置后重启方法
			dockerUtils.ReloadDockerAfterDNSConfig()
		}
	}
}

// askForDockerDNSConfig 询问用户是否需要为Docker配置专用DNS
func (receiver DNSCheck) askForDockerDNSConfig(checker ConfigMirror, config map[string]any, dockerUtils utils.DockerUtils) {
	color.Notice.Println("\n💡 重要提示:")
	color.Info.Println("虽然系统DNS解析正常，但Docker可能仍会遇到DNS解析问题，")
	color.Info.Println("特别是在容器内部访问外部服务或拉取镜像时。")
	color.Info.Println("建议为Docker daemon单独配置可靠的DNS服务器。")

	is := axon.Confirm("是否为Docker配置专用DNS服务器以确保稳定性？", true)
	if is {
		receiver.suggestDNSFix(checker, config, dockerUtils)
	} else {
		color.Notice.Println("如果后续Docker使用中遇到DNS解析问题，可重新运行此命令进行配置。")
	}
}

// performDockerPullTest 执行Docker实际拉取测试
func (receiver DNSCheck) performDockerPullTest(dockerUtils utils.DockerUtils) {
	color.Notice.Println("\n🧪 进行Docker实际拉取测试...")
	color.Info.Println("有些情况下，DNS解析测试通过，但Docker拉取镜像时仍可能失败。")

	is := axon.Confirm("是否执行Docker镜像拉取测试来验证DNS配置？", true)
	if !is {
		color.Notice.Println("跳过Docker拉取测试")
		return
	}

	// 使用一个小的测试镜像进行拉取测试
	testImage := "docker.1ms.run/alpine:latest"
	success, output := dockerUtils.TestDockerPull(testImage)

	if !success {
		color.Error.Println("❌ Docker镜像拉取测试失败")
		color.Error.Printf("错误输出: %s\n", output)

		// 检查是否是DNS相关错误
		if dockerUtils.IsDNSRelatedError(output) {
			color.Warn.Println("⚠️  检测到DNS解析相关错误")
			color.Notice.Println("建议配置Docker专用DNS服务器来解决此问题")

			is := axon.Confirm("是否现在配置Docker DNS服务器？", true)
			if is {
				// 需要重新读取配置和创建checker
				linuxChecker := ConfigMirror{}
				config, err := linuxChecker.ReadConfig()
				if err == nil {
					receiver.suggestDNSFix(linuxChecker, config, dockerUtils)
				} else {
					color.Error.Printf("读取配置失败: %v\n", err)
				}
			}
		} else {
			color.Notice.Println("此错误可能不是DNS相关问题，请检查Docker服务状态和网络连接。")
		}
	} else {
		color.Success.Println("✅ Docker镜像拉取测试成功")
		color.Notice.Println("DNS配置工作正常，Docker可以正常拉取镜像")

		// 清理测试镜像
		dockerUtils.CleanupTestImage(testImage)
	}
}
