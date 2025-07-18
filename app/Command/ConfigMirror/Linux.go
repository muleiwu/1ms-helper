package ConfigMirror

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/Lib"
	"mliev.com/1ms-helper/app/Utils"
)

type Linux struct {
}

func (receiver Linux) Run(cmd *cobra.Command, args []string) {

	path, err := receiver.getConfigFilePath()
	if err != nil {
		color.Errorln("文件不存在，路径：%s", path)
		return
	}

	color.Notice.Println("配置文件路径：", path)

	config, err := receiver.readConfig()

	if err != nil {
		config = make(map[string]any)
		config["log-level"] = "error"
		color.Error.Printf("读取配置文件失败: %v\n", err)

		is := Lib.Ask{}.ConfirmationQuestion("<warn>是否继续强行配置，且覆盖原配置文件？</>，默认:n [y/n] ", false)
		if !is {
			return
		}
	}

	registryMirrors, ok := config["registry-mirrors"].([]interface{})
	if !ok {
		//color.Warn.Println("配置文件中的 registry-mirrors 格式不正确，应为 []string 类型")
		//color.Warn.Printf("配置文件中的 registry-mirrors 数据是 %+v\n", config)
		//color.Warn.Printf("配置文件中的 registry-mirrors 数据类型 %T\n", config["registry-mirrors"])
		//color.Warn.Printf("配置文件中的 registry-mirrors 数据是 %+v\n", config["registry-mirrors"])
		registryMirrors = []interface{}{}
	}

	mirrorURL := "https://docker.1ms.run"
	fmt.Printf("%+v\n", registryMirrors)
	if receiver.containsMirror(mirrorURL, registryMirrors) {
		if registryMirrors[0].(string) == mirrorURL {
			color.Success.Println("您已经配置过毫秒镜像")
			receiver.reloadDocker()
			return
		}

		is := Lib.Ask{}.ConfirmationQuestion("检测到【毫秒镜像】不在首位，是否设置为首位加速？，默认:y [y/n] ", true)
		if !is {
			color.Warn.Println("配置已结束！！！")
			receiver.reloadDocker()
			return
		}

		registryMirrors = append([]any{mirrorURL}, receiver.removeMirror(mirrorURL, registryMirrors)...)
		config["registry-mirrors"] = registryMirrors

	} else {
		registryMirrors = append([]any{mirrorURL}, registryMirrors...)
		config["registry-mirrors"] = registryMirrors
	}

	// Docker DNS 配置检查
	receiver.checkAndFixDockerDNS(config)

	err = receiver.writeConfig(config)
	if err != nil {
		color.Error.Println("配置文件写入失败，" + err.Error())
		return
	}
	color.Success.Println("配置完成")

	receiver.reloadDocker()
}

func (receiver Linux) Command(name string, arg ...string) []byte {
	command := exec.Command(name, arg...)
	out, err := command.Output()
	if err != nil {
		color.Error.Println(err.Error())
	}

	return out
}

// Helper functions
func (receiver Linux) containsMirror(url string, mirrors []any) bool {
	for _, mirror := range mirrors {
		if mirror.(string) == url {
			return true
		}
	}
	return false
}

func (receiver Linux) reloadDocker() {

	is := Lib.Ask{}.ConfirmationQuestion("是否重新加载Docker配置文件（重启Docker）已便生效配置？，默认:n [y/n] ", false)

	if !is {
		color.Warn.Println("未重新加载启动Docker，请手动执行以下命令以便生效！！！")

		// 根据系统类型显示相应的手动命令
		serviceType := receiver.getDockerServiceType()
		switch serviceType {
		case "snap":
			color.Warn.Println("systemctl daemon-reload && systemctl restart snap.docker.dockerd")
		case "service":
			color.Warn.Println("service docker restart")
		default: // systemctl
			color.Warn.Println("systemctl daemon-reload && systemctl restart docker")
		}
		return
	}

	color.Notice.Println("即将重新加载Docker配置，并且重启Docker")

	// 获取Docker服务管理方式
	serviceType := receiver.getDockerServiceType()

	switch serviceType {
	case "snap":
		color.Notice.Println("检测到Docker通过Snap安装")
		color.Notice.Println("执行：systemctl daemon-reload ...")
		command := receiver.Command("systemctl", "daemon-reload")
		fmt.Println(string(command))

		color.Notice.Println("执行：systemctl restart snap.docker.dockerd ...")
		command = receiver.Command("systemctl", "restart", "snap.docker.dockerd")
		fmt.Println(string(command))
		// 延迟一秒再继续，不要太快否则会提示错误，虽然没问题，但是用户可能不这么认为
		time.Sleep(1 * time.Second)

	case "service":
		color.Notice.Println("检测到Ubuntu系统，使用service命令管理Docker")
		color.Notice.Println("执行：service docker restart ...")
		command := receiver.Command("service", "docker", "restart")
		fmt.Println(string(command))

	default: // systemctl
		color.Notice.Println("使用systemctl管理Docker服务")
		color.Notice.Println("执行：systemctl daemon-reload ...")
		command := receiver.Command("systemctl", "daemon-reload")
		fmt.Println(string(command))

		color.Notice.Println("执行：systemctl restart docker ...")
		command = receiver.Command("systemctl", "restart", "docker")
		fmt.Println(string(command))
	}

	color.Notice.Println("执行：docker info ...")
	command := receiver.Command("docker", "info")
	fmt.Println(string(command))
}

func (receiver Linux) removeMirror(url string, mirrors []any) []any {
	var result []any
	for _, mirror := range mirrors {
		if mirror != url {
			result = append(result, mirror)
		}
	}
	return result
}

func (receiver Linux) writeConfig(config map[string]any) error {
	configFilePath, err := receiver.getConfigFilePath()
	if err != nil {
		return fmt.Errorf("获取配置文件路径失败: %s", err.Error())
	}

	if err := receiver.ensureDirectoryExists(configFilePath); err != nil {
		return fmt.Errorf("创建目录失败: %s", err.Error())
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置数据失败: %s", err.Error())
	}

	err = os.WriteFile(configFilePath, data, 0644)
	if err != nil {
		return fmt.Errorf("写入配置文件失败: %s", err.Error())
	}

	return nil
}

func (receiver Linux) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (receiver Linux) readConfig() (map[string]any, error) {
	path, err := receiver.getConfigFilePath()
	if err != nil {
		return nil, err
	}

	// Go判断文件是否存在

	config := map[string]any{}

	// 判断文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		color.Warnf("文件不存在，路径：%s", path)
		return config, nil
	} else if err != nil {
		return nil, fmt.Errorf("无法访问配置文件 %s: %v", path, err)
	}

	// 如果文件存在，继续读取文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析配置文件内容
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	//fmt.Printf("读取文件内容：%+v\n", config)
	return config, nil

}

func (receiver Linux) getConfigFilePath() (string, error) {
	switch runtime.GOOS {
	case "linux":
		return receiver.getLinuxConfigFilePath(), nil
	//case "windows":
	//case "darwin":
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver Linux) getLinuxConfigFilePath() string {

	output := receiver.Command("bash", "-c", "ps aux | grep dockerd | grep -v grep")

	command := ""
	lines := strings.Split(string(output), "\n") // 按行分割
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue // 跳过空行
		}

		// 按空格分割字段
		fields := strings.Fields(line)
		if len(fields) < 11 {
			fmt.Println("Unexpected format:", line)
			continue
		}

		// 提取命令及参数（从第11个字段开始）
		command = strings.Join(fields[10:], " ")
		break
	}

	parseCommand := receiver.parseCommand(command)

	if _, ok := parseCommand["config-file"]; ok {
		return parseCommand["config-file"]
	}

	return "/etc/docker/daemon.json"
}

func (receiver Linux) parseCommand(command string) map[string]string {
	// 初始化结果存储
	params := make(map[string]string)

	// 分割命令字符串
	parts := strings.Fields(command)

	// 第一个部分是程序路径
	if len(parts) > 0 {
		params["program"] = parts[0]
	}

	// 解析参数部分
	for i := 1; i < len(parts); i++ {
		part := parts[i]
		if strings.HasPrefix(part, "--") {
			// 如果参数是以 "--" 开头的，解析为键值对
			if strings.Contains(part, "=") {
				keyValue := strings.SplitN(part[2:], "=", 2) // 去掉 "--" 并分割
				params[keyValue[0]] = keyValue[1]
			} else {
				// 如果参数没有值（例如 --flag），将值设为空字符串
				params[part[2:]] = ""
			}
		} else if strings.HasPrefix(part, "-") {
			// 如果参数是以 "-" 开头的（短参数）
			params[part[1:]] = ""
		} else {
			// 处理非参数部分，例如位置参数
			params[fmt.Sprintf("arg%d", i)] = part
		}
	}

	return params
}

// getDockerServiceType 检测Docker服务管理方式
// 返回: "snap", "service", "systemctl"
func (receiver Linux) getDockerServiceType() string {
	utils := Utils.Utils{}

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

// checkAndFixDockerDNS 检查并修复Docker DNS配置
func (receiver Linux) checkAndFixDockerDNS(config map[string]any) {
	color.Notice.Println("🔍 检查Docker DNS配置...")

	// 获取当前DNS配置
	dnsServers := receiver.getCurrentDNSConfig(config)

	if len(dnsServers) == 0 {
		color.Warn.Println("⚠️  Docker未配置DNS服务器，将使用系统默认DNS")

		// 测试系统DNS是否能正常解析Docker相关域名
		if !receiver.testDNSResolution("docker.1ms.run") {
			color.Error.Println("❌ 系统DNS无法解析Docker镜像域名")
			receiver.suggestDNSFix(config)
			return
		}
		color.Success.Println("✅ 系统DNS解析正常")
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
		receiver.suggestDNSFix(config)
	} else if len(workingDNS) < len(dnsServers) {
		color.Warn.Println("⚠️  部分DNS服务器无法连接，建议优化配置")
		receiver.suggestDNSOptimization(config, workingDNS)
	} else {
		// 测试DNS解析Docker相关域名
		if !receiver.testDockerDomainResolution() {
			color.Error.Println("❌ DNS无法解析Docker镜像域名")
			receiver.suggestDNSFix(config)
		} else {
			color.Success.Println("✅ Docker DNS配置正常")
		}
	}
}

// getCurrentDNSConfig 获取当前Docker DNS配置
func (receiver Linux) getCurrentDNSConfig(config map[string]any) []string {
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

// ReadConfig 导出版本的readConfig方法，供外部包调用
func (receiver Linux) ReadConfig() (map[string]any, error) {
	return receiver.readConfig()
}

// WriteConfig 导出版本的writeConfig方法，供外部包调用
func (receiver Linux) WriteConfig(config map[string]any) error {
	return receiver.writeConfig(config)
}

// testDNSServerConnectivity 测试DNS服务器连通性
func (receiver Linux) testDNSServerConnectivity(dnsServer string) bool {
	// 使用nslookup或dig测试DNS服务器
	cmd := exec.Command("timeout", "5", "nslookup", "1ms.run", dnsServer)
	err := cmd.Run()
	return err == nil
}

// testDNSResolution 测试域名解析
func (receiver Linux) testDNSResolution(domain string) bool {
	cmd := exec.Command("timeout", "5", "nslookup", domain)
	err := cmd.Run()
	return err == nil
}

// testDockerDomainResolution 测试Docker相关域名解析
func (receiver Linux) testDockerDomainResolution() bool {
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

// suggestDNSFix 建议DNS修复方案
func (receiver Linux) suggestDNSFix(config map[string]any) {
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

	is := Lib.Ask{}.ConfirmationQuestion("是否自动配置推荐的DNS服务器？默认:y [y/n] ", true)
	if is {
		receiver.applyDNSFix(config, recommendedDNS)
	} else {
		color.Notice.Println("请手动在 daemon.json 中添加以下配置:")
		color.Notice.Println(`"dns": ["223.5.5.5", "114.114.114.114", "8.8.8.8"]`)
	}
}

// suggestDNSOptimization 建议DNS优化
func (receiver Linux) suggestDNSOptimization(config map[string]any, workingDNS []string) {
	color.Notice.Println("\n🔧 DNS配置优化建议:")
	color.Info.Printf("检测到以下DNS服务器工作正常: %v\n", workingDNS)

	is := Lib.Ask{}.ConfirmationQuestion("是否移除无法连接的DNS服务器，只保留工作正常的？默认:y [y/n] ", true)
	if is {
		receiver.optimizeDNSConfig(config, workingDNS)
	}
}

// applyDNSFix 应用DNS修复
func (receiver Linux) applyDNSFix(config map[string]any, recommendedDNS []string) {
	// 测试推荐的DNS服务器，选择可用的
	workingDNS := []string{}

	color.Notice.Println("测试推荐的DNS服务器...")
	for _, dns := range recommendedDNS {
		if receiver.testDNSServerConnectivity(dns) {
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
	} else {
		color.Error.Println("❌ 所有推荐的DNS服务器都不可用，请检查网络连接")
	}
}

// optimizeDNSConfig 优化DNS配置
func (receiver Linux) optimizeDNSConfig(config map[string]any, workingDNS []string) {
	if len(workingDNS) > 0 {
		// 转换为interface{}切片
		dnsInterface := make([]interface{}, len(workingDNS))
		for i, dns := range workingDNS {
			dnsInterface[i] = dns
		}

		config["dns"] = dnsInterface
		color.Success.Printf("✅ 已优化DNS配置，保留: %v\n", workingDNS)
	}
}
