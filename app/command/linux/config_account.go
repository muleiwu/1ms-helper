package linux

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigAccount struct{}

func (receiver ConfigAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.RunInternal(cmd, args)
}

// RunInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigAccount) RunInternal(cmd *cobra.Command, args []string) {
	question := axon.Confirm("<warn>您确认已经在毫秒镜像注册账号?</>", true)

	if !question {
		color.Error.Println("请先注册账号，网址：https://1ms.run")
		os.Exit(1)
	}

	var secret string

	// 使用 AuthUtils 执行设备授权流程
	authUtils := utils.AuthUtils{}
	deviceInfo := receiver.getDeviceInfo()
	token, err := authUtils.DeviceAuthFlow(deviceInfo)
	if err != nil {
		color.Error.Println(fmt.Sprintf("设备授权失败: %s", err.Error()))
		color.Warn.Println("")
		color.Warn.Println("=== 手动输入密钥 ===")
		color.Notice.Println("您可以选择手动输入密钥来继续配置")
		color.Info.Println("1. 访问: https://1ms.run/user?menu=9")
		color.Info.Println("2. 登录您的账号并新增一个密钥")
		color.Info.Println("3. 复制生成的密钥并在下方输入")
		color.Info.Println("")

		useManual := axon.Confirm("是否手动输入密钥？", true)
		if !useManual {
			os.Exit(1)
		}

		secret = axon.Question("请输入密钥: ", "")
		secret = strings.TrimSpace(secret)
		if secret == "" {
			color.Error.Println("密钥不能为空")
			os.Exit(1)
		}

		color.Success.Println("密钥已输入!")
	} else {
		color.Success.Println("设备授权成功!")
		color.Notice.Println("正在创建密钥...")

		// 使用 AuthUtils 创建 Docker 密钥
		secret, err = authUtils.CreateDockerSecret(token, deviceInfo)
		if err != nil {
			color.Error.Println(fmt.Sprintf("创建密钥失败: %s", err.Error()))
			color.Warn.Println("")
			color.Warn.Println("=== 手动输入密钥 ===")
			color.Notice.Println("您可以选择手动输入密钥来继续配置")
			color.Info.Println("1. 访问: https://1ms.run/user?menu=9")
			color.Info.Println("2. 登录您的账号并新增一个密钥")
			color.Info.Println("3. 复制生成的密钥并在下方输入")
			color.Info.Println("")

			useManual := axon.Confirm("是否手动输入密钥？", true)
			if !useManual {
				os.Exit(1)
			}

			secret = axon.Question("请输入密钥: ", "")
			secret = strings.TrimSpace(secret)
			if secret == "" {
				color.Error.Println("密钥不能为空")
				os.Exit(1)
			}

			color.Success.Println("密钥已输入!")
		} else {
			color.Success.Println("密钥创建成功!")
		}
	}

	// 使用 "1ms" 作为账号，密钥作为密码
	account := "1ms"
	password := secret

	// 继续原有的配置流程
	err = receiver.configureRegistries(account, password)
	if err != nil {
		color.Error.Println(fmt.Sprintf("配置失败: %s", err.Error()))
		os.Exit(1)
	}
}

// configureRegistries 配置镜像仓库
func (receiver ConfigAccount) configureRegistries(account, password string) error {
	config, err := receiver.readConfig()
	if err != nil {
		return fmt.Errorf("配置文件读取失败: %s", err.Error())
	}

	auths, is := config["auths"].(map[string]any)
	if !is {
		auths = map[string]any{}
	}

	_, is = auths["https://index.docker.io/v1/"]

	if is {
		color.Warn.Println("已经配置过 docker.io 的账号")
	} else {
		color.Warn.Println("未配置过 docker.io 的账号")
	}

	color.Comment.Println("是否将 docker.io 的账号位置配置成毫秒镜像的账号?")
	color.Comment.Println("为什么这么做? 见: https://n3.ink/TXK9")
	color.Comment.Println("能在无前缀时候走VIP加速通道！！！")

	is = axon.Confirm("强烈建议输入y", false)
	if is {
		config = receiver.addAccountConfig(account, password, "https://index.docker.io/v1/", config)
	}

	is = axon.Confirm("是否加速 ghcr.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【ghcr.io】替换成【ghcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "ghcr.1ms.run", config)
	}

	is = axon.Confirm("是否加速 gcr.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【gcr.io】替换成【gcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "gcr.1ms.run", config)
	}

	is = axon.Confirm("是否加速 nvcr.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【nvcr.io】替换成【nvcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "nvcr.1ms.run", config)
	}

	is = axon.Confirm("是否加速 quay.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【quay.io】替换成【quay.1ms.run】")
		config = receiver.addAccountConfig(account, password, "quay.1ms.run", config)
	}

	is = axon.Confirm("是否加速 docker.elastic.co ？", true)
	if is {
		color.Notice.Println("使用方法：将【docker.elastic.co】替换成【elastic.1ms.run】")
		config = receiver.addAccountConfig(account, password, "elastic.1ms.run", config)
	}

	is = axon.Confirm("是否加速 mcr.microsoft.com ？", true)
	if is {
		color.Notice.Println("使用方法：将【mcr.microsoft.com】替换成【mcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "mcr.1ms.run", config)
	}

	is = axon.Confirm("是否加速 registry.k8s.io ？", true)
	if is {
		color.Notice.Println("使用方法：将【registry.k8s.io】替换成【k8s.1ms.run】")
		config = receiver.addAccountConfig(account, password, "k8s.1ms.run", config)
	}

	_, is = auths["docker.1ms.run"]

	if is {
		color.Warn.Println("已经配置过毫秒镜像的账号!!!")
		is = axon.Confirm("是否覆盖账号配置", true)
		if is {
			config = receiver.addAccountConfig(account, password, "docker.1ms.run", config)
		}

	} else {
		config = receiver.addAccountConfig(account, password, "docker.1ms.run", config)
	}

	err = receiver.writeConfig(config)
	if err != nil {
		return fmt.Errorf("配置文件写入失败: %s", err.Error())
	}

	color.Success.Println("账号配置成功")
	color.Warnln("请注意，如果您没有配置镜像，直接使用可能还有问题")
	return nil
}

func (receiver ConfigAccount) addAccountConfig(account, password, key string, config map[string]any) map[string]any {
	auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", account, password)))

	auths, ok := config["auths"].(map[string]any)

	if !ok {
		auths = map[string]any{}
	}

	auths[key] = map[string]any{
		"auth": auth,
	}

	config["auths"] = auths

	return config
}

func (receiver ConfigAccount) writeConfig(config map[string]any) error {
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

func (receiver ConfigAccount) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (receiver ConfigAccount) readConfig() (map[string]any, error) {
	path, err := receiver.getConfigFilePath()
	if err != nil {
		return nil, err
	}

	config := map[string]any{}

	// 判断文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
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

	return config, nil
}

func (receiver ConfigAccount) getConfigFilePath() (string, error) {
	// 尝试多种方法获取用户主目录
	homeDir, err := receiver.getLinuxUserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %s", err.Error())
	}

	// 检测Docker安装方式并返回对应的配置文件路径
	isSnapDocker, err := utils.Utils{}.IsSnapDocker()
	if err != nil {
		color.Warn.Println(fmt.Sprintf("检测Snap Docker安装状态失败: %s\n提示: 这可能是因为系统不支持snap或权限不足", err.Error()))
	}

	var configPath string
	if isSnapDocker {
		configPath = fmt.Sprintf("%s/snap/docker/current/.docker/config.json", homeDir)
		color.Info.Printf("检测到Snap安装的Docker，使用配置路径: %s\n", configPath)
	} else {
		configPath = homeDir + "/.docker/config.json"
		color.Info.Printf("使用标准Docker配置路径: %s\n", configPath)
	}

	return configPath, nil
}

// getLinuxUserHomeDir 获取Linux用户主目录的多种方法
func (receiver ConfigAccount) getLinuxUserHomeDir() (string, error) {
	// 方法1: 使用环境变量 $HOME (最常用和可靠的方法)
	if homeDir := os.Getenv("HOME"); homeDir != "" {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		}
	}

	// 方法2: 使用Go标准库方法
	if tmpDir, err := os.UserHomeDir(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(tmpDir); err == nil && info.IsDir() {
			return tmpDir, nil
		}
	}

	// 方法3: 通过当前用户信息获取
	if tmpDir, err := receiver.getHomeDirFromUser(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(tmpDir); err == nil && info.IsDir() {
			return tmpDir, nil
		}
	}

	// 方法4: 通过解析/etc/passwd文件获取（最后的备用方案）
	if tmpDir, err := receiver.getHomeDirFromPasswd(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(tmpDir); err == nil && info.IsDir() {
			return tmpDir, nil
		}
	}

	// 所有方法都失败了，返回详细的错误信息
	return "", fmt.Errorf(`无法获取用户主目录，已尝试以下方法均失败:
1. 环境变量 $HOME
2. Go标准库 os.UserHomeDir()
3. 系统用户信息查询
4. 解析 /etc/passwd 文件

故障排除建议:
- 检查 $HOME 环境变量是否正确设置: echo $HOME
- 确认当前用户有权限访问主目录
- 检查文件系统是否正常挂载
- 确认系统用户配置正常: id $(whoami)`)
}

// getHomeDirFromUser 通过系统用户信息获取主目录
func (receiver ConfigAccount) getHomeDirFromUser() (string, error) {
	// 获取当前用户信息
	currentUser, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("获取当前用户信息失败: %v", err)
	}

	if currentUser.HomeDir == "" {
		return "", fmt.Errorf("用户信息中主目录为空")
	}

	return currentUser.HomeDir, nil
}

// getHomeDirFromPasswd 通过解析/etc/passwd文件获取主目录
func (receiver ConfigAccount) getHomeDirFromPasswd() (string, error) {
	// 获取当前用户ID
	currentUser, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("获取当前用户信息失败: %v", err)
	}

	// 读取/etc/passwd文件
	content, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return "", fmt.Errorf("读取/etc/passwd文件失败: %v", err)
	}

	// 解析文件内容，查找当前用户的条目
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		// passwd文件格式: username:password:uid:gid:gecos:home:shell
		fields := strings.Split(line, ":")
		if len(fields) >= 6 {
			// 检查用户名或UID是否匹配
			if fields[0] == currentUser.Username || fields[2] == currentUser.Uid {
				homeDir := fields[5]
				if homeDir == "" {
					return "", fmt.Errorf("在/etc/passwd中找到用户 %s，但主目录字段为空", currentUser.Username)
				}
				return homeDir, nil
			}
		}
	}

	return "", fmt.Errorf("在/etc/passwd中未找到用户 %s (UID: %s)", currentUser.Username, currentUser.Uid)
}

// getDeviceInfo 获取设备系统信息
func (receiver ConfigAccount) getDeviceInfo() string {
	return "Linux"
}
