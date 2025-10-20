package mirror

import (
	"os/exec"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"mliev.com/1ms-helper/app/utils"
)

// DockerConfigWriter 接口定义了配置写入和Docker重启的方法
type DockerConfigWriter interface {
	WriteConfig(config map[string]any) error
	ReloadDocker()
}

// DNSManager DNS管理器
type DNSManager struct{}

// CheckAndFixDockerDNS 检查并修复Docker DNS配置
func (dm DNSManager) CheckAndFixDockerDNS(config map[string]any, writer DockerConfigWriter) {
	color.Notice.Println("🔍 检查Docker DNS配置...")

	// 获取当前DNS配置
	dnsServers := dm.GetCurrentDNSConfig(config)

	if len(dnsServers) == 0 {
		color.Warn.Println("⚠️  Docker未配置DNS服务器，将使用系统默认DNS")

		// 测试系统DNS是否能正常解析Docker相关域名
		if !dm.TestDNSResolution("docker.1ms.run") {
			color.Error.Println("❌ 系统DNS无法解析Docker镜像域名")
			dm.suggestDNSFix(config, writer)
			return
		}
		color.Success.Println("✅ 系统DNS解析正常")
		return
	}

	color.Info.Printf("当前DNS服务器: %v\n", dnsServers)

	// 测试每个DNS服务器的连通性
	workingDNS := []string{}
	for _, dns := range dnsServers {
		if dm.TestDNSServerConnectivity(dns) {
			workingDNS = append(workingDNS, dns)
			color.Success.Printf("✅ DNS服务器 %s 连接正常\n", dns)
		} else {
			color.Warn.Printf("⚠️  DNS服务器 %s 连接异常\n", dns)
		}
	}

	if len(workingDNS) == 0 {
		color.Error.Println("❌ 所有配置的DNS服务器都无法连接")
		dm.suggestDNSFix(config, writer)
	} else if len(workingDNS) < len(dnsServers) {
		color.Warn.Println("⚠️  部分DNS服务器无法连接，建议优化配置")
		dm.suggestDNSOptimization(config, workingDNS, writer)
	} else {
		// 测试DNS解析Docker相关域名
		if !dm.TestDockerDomainResolution() {
			color.Error.Println("❌ DNS无法解析Docker镜像域名")
			dm.suggestDNSFix(config, writer)
		} else {
			color.Success.Println("✅ Docker DNS配置正常")
		}
	}
}

// GetCurrentDNSConfig 获取当前Docker DNS配置
func (dm DNSManager) GetCurrentDNSConfig(config map[string]any) []string {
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

// TestDNSServerConnectivity 测试DNS服务器连通性
func (dm DNSManager) TestDNSServerConnectivity(dnsServer string) bool {
	// 使用nslookup或dig测试DNS服务器
	cmd := exec.Command("timeout", "5", "nslookup", "1ms.run", dnsServer)
	err := cmd.Run()
	return err == nil
}

// TestDNSResolution 测试域名解析
func (dm DNSManager) TestDNSResolution(domain string) bool {
	cmd := exec.Command("timeout", "5", "nslookup", domain)
	err := cmd.Run()
	return err == nil
}

// TestDockerDomainResolution 测试Docker相关域名解析
func (dm DNSManager) TestDockerDomainResolution() bool {
	testDomains := []string{
		"docker.1ms.run",
		"ghcr.1ms.run",
		"gcr.1ms.run",
		"registry-1.docker.io",
	}

	for _, domain := range testDomains {
		if !dm.TestDNSResolution(domain) {
			color.Warn.Printf("⚠️  无法解析域名: %s\n", domain)
			return false
		}
	}
	return true
}

// suggestDNSFix 建议DNS修复方案
func (dm DNSManager) suggestDNSFix(config map[string]any, writer DockerConfigWriter) {
	color.Notice.Println("\n🔧 DNS问题修复建议:")

	// 推荐的DNS服务器
	recommendedDNS := []string{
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
		dm.applyDNSFix(config, recommendedDNS, writer)
	} else {
		color.Notice.Println("请手动在 daemon.json 中添加以下配置:")
		color.Notice.Println(`"dns": ["223.5.5.5", "114.114.114.114", "8.8.8.8"]`)
	}
}

// suggestDNSOptimization 建议DNS优化
func (dm DNSManager) suggestDNSOptimization(config map[string]any, workingDNS []string, writer DockerConfigWriter) {
	color.Notice.Println("\n🔧 DNS配置优化建议:")
	color.Info.Printf("检测到以下DNS服务器工作正常: %v\n", workingDNS)

	is := axon.Confirm("是否移除无法连接的DNS服务器，只保留工作正常的？", true)
	if is {
		dm.optimizeDNSConfig(config, workingDNS, writer)
	}
}

// applyDNSFix 应用DNS修复
func (dm DNSManager) applyDNSFix(config map[string]any, recommendedDNS []string, writer DockerConfigWriter) {
	// 测试推荐的DNS服务器，选择可用的
	workingDNS := []string{}

	color.Notice.Println("测试推荐的DNS服务器...")
	for _, dns := range recommendedDNS {
		if dm.TestDNSServerConnectivity(dns) {
			workingDNS = append(workingDNS, dns)
			color.Success.Printf("✅ %s 可用\n", dns)

			// 最多保留3个DNS服务器
			if len(workingDNS) >= 3 {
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
		if err := writer.WriteConfig(config); err != nil {
			color.Error.Printf("❌ 写入配置失败: %v\n", err)
		} else {
			color.Success.Println("✅ DNS配置已保存到Docker配置文件")
			// DNS配置完成后使用专用重启方法
			dockerUtils := utils.DockerUtils{}
			dockerUtils.ReloadDockerAfterDNSConfig()
		}
	} else {
		color.Error.Println("❌ 所有推荐的DNS服务器都不可用，请检查网络连接")
	}
}

// optimizeDNSConfig 优化DNS配置
func (dm DNSManager) optimizeDNSConfig(config map[string]any, workingDNS []string, writer DockerConfigWriter) {
	if len(workingDNS) > 0 {
		// 转换为interface{}切片
		dnsInterface := make([]interface{}, len(workingDNS))
		for i, dns := range workingDNS {
			dnsInterface[i] = dns
		}

		config["dns"] = dnsInterface
		color.Success.Printf("✅ 已优化DNS配置，保留: %v\n", workingDNS)

		// 写入配置文件
		if err := writer.WriteConfig(config); err != nil {
			color.Error.Printf("❌ 写入配置失败: %v\n", err)
		} else {
			color.Success.Println("✅ 优化后的DNS配置已保存")
			// DNS配置完成后使用专用重启方法
			dockerUtils := utils.DockerUtils{}
			dockerUtils.ReloadDockerAfterDNSConfig()
		}
	}
}
