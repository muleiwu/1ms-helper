package command

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"os/user"

	"github.com/go-resty/resty/v2"
	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigAccount struct {
}

// DeviceAuthPollResponse 设备授权轮询响应
type DeviceAuthPollResponse struct {
	Code int `json:"code"`
	Data struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Token   string `json:"token"`
	} `json:"data"`
	Msg string `json:"msg"`
}

// DeviceAuthRequestResponse 设备授权请求响应
type DeviceAuthRequestResponse struct {
	Code int `json:"code"`
	Data struct {
		Code          string `json:"code"`
		Status        string `json:"status"`
		DeviceName    string `json:"device_name"`
		DeviceInfo    string `json:"device_info"`
		RequestedAt   string `json:"requested_at"`
		ExpiresAt     string `json:"expires_at"`
		ApprovalExpAt string `json:"approval_exp_at"`
	} `json:"data"`
	Msg string `json:"msg"`
}

// DockerSecretResponse Docker 密钥创建响应
type DockerSecretResponse struct {
	Code int `json:"code"`
	Data struct {
		ID        int    `json:"id"`
		UserID    int    `json:"user_id"`
		Secret    string `json:"secret"`
		Status    int    `json:"status"`
		Remark    string `json:"remark"`
		CreatedAt string `json:"created_at"`
	} `json:"data"`
	Message string `json:"message"`
	Msg     string `json:"msg"`
}

func (receiver ConfigAccount) GetUse() string {
	return "config:account"
}

func (receiver ConfigAccount) GetShort() string {
	return "配置毫秒镜像账号"
}

func (receiver ConfigAccount) GetLong() string {
	return "帮助你快速配置所有的毫秒支持的docker代理仓库的镜像地址"
}

func (receiver ConfigAccount) Run(cmd *cobra.Command, args []string) {
	// 检查Docker v2 API协议支持
	dockerUtils := utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigAccount) runInternal(cmd *cobra.Command, args []string) {
	//color.Info.Println(receiver.GetUse())

	question := axon.Confirm("<warn>您确认已经在毫秒镜像注册账号?</>", true)

	if !question {
		color.Error.Println("请先注册账号，网址：https://1ms.run")
		os.Exit(1)
	}

	var secret string

	// 执行设备授权流程
	token, err := receiver.deviceAuthFlow()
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

		// 创建 Docker 密钥
		secret, err = receiver.createDockerSecret(token)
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
		//return errors.New("无法将 auths 转换为 map[string]any")
		auths = map[string]any{}
	}

	_, is = auths["https://index.docker.io/v1/"]

	if is {
		color.Warn.Println("已经配置过 docker.io 的账号")
	} else {
		color.Warn.Println("未配置过 docker.io 的账号")
	}

	color.Comment.Println("是否将 docker.io 的账号位置配置成毫秒镜像的账号?")
	color.Comment.Println("为什么这么做? 见: https://www.mliev.com/docs/1ms.run/docker-login/linux#%E8%BF%9B%E9%98%B6%E6%95%99%E7%A8%8B")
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

	// Go判断文件是否存在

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

	//{
	//        "docker.1ms.run": {
	//            "auth": "=="
	//        },
	//        "https://index.docker.io/v1/": {
	//            "auth": "=="
	//        }
	//    }
	// 解析配置文件内容
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return config, nil

}

func (receiver ConfigAccount) getConfigFilePath() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return receiver.getWindowsConfigFilePath()
	case "darwin":
		return receiver.getDarwinConfigFilePath()
	case "linux":
		return receiver.getLinuxConfigFilePath()
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver ConfigAccount) getWindowsConfigFilePath() (string, error) {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json", nil
}

func (receiver ConfigAccount) getLinuxConfigFilePath() (string, error) {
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

func (receiver ConfigAccount) getDarwinConfigFilePath() (string, error) {
	// 获取当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// 拼接配置文件路径
	return homeDir + "/.docker/config.json", nil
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

// getDeviceName 获取设备主机名
func (receiver ConfigAccount) getDeviceName() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "Unknown Device"
	}
	return hostname
}

// getDeviceInfo 获取设备系统信息
func (receiver ConfigAccount) getDeviceInfo() string {
	return fmt.Sprintf("%s %s", runtime.GOOS, runtime.GOARCH)
}

// generateSecureKey 生成一个32字节的随机密钥（hex编码后为64字符）
func (receiver ConfigAccount) generateSecureKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成随机密钥失败: %v", err)
	}
	return hex.EncodeToString(bytes), nil
}

// deviceAuthFlow 执行设备授权流程
func (receiver ConfigAccount) deviceAuthFlow() (string, error) {
	// 提示用户访问网站生成授权码
	color.Notice.Println("=== 设备授权登录 ===")
	color.Info.Println("请按照以下步骤完成授权：")
	color.Info.Println("1. 访问网站: https://1ms.run/user?menu=10")
	color.Info.Println("2. 登录您的账号并生成授权码")
	color.Info.Println("3. 在下方输入生成的 8 位授权码")
	color.Info.Println("")

	// 获取用户输入的授权码
	code := axon.Question("请输入授权码: ", "")
	if code == "" {
		return "", errors.New("授权码不能为空")
	}

	// 验证授权码格式（8位数字）
	if len(code) != 8 {
		return "", errors.New("授权码必须是 8 位数字")
	}

	// 生成随机安全密钥，用于防止其他客户端API请求授权
	secureKey, err := receiver.generateSecureKey()
	if err != nil {
		return "", fmt.Errorf("生成安全密钥失败: %v", err)
	}

	// 获取设备信息
	deviceName := receiver.getDeviceName()
	deviceInfo := receiver.getDeviceInfo()

	// 请求授权
	color.Notice.Println("正在提交授权请求...")
	err = receiver.requestDeviceAuth(code, deviceName, deviceInfo, secureKey)
	if err != nil {
		return "", fmt.Errorf("请求授权失败: %v", err)
	}

	color.Success.Println("授权请求已提交!")
	color.Info.Println("请在网页上批准此设备的授权请求")
	color.Notice.Println("等待授权中，请稍候...")

	// 轮询授权结果
	token, err := receiver.pollDeviceAuth(code, secureKey)
	if err != nil {
		return "", fmt.Errorf("授权失败: %v", err)
	}

	return token, nil
}

// requestDeviceAuth 请求设备授权
func (receiver ConfigAccount) requestDeviceAuth(code, deviceName, deviceInfo, secureKey string) error {
	client := resty.New()
	client.SetTimeout(30 * time.Second)

	resp, err := client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(map[string]string{
			"code":        code,
			"device_name": deviceName,
			"device_info": deviceInfo,
			"secure_key":  secureKey,
		}).
		Post("https://1ms.run/api/v1/auth/device/request")

	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline") {
			return fmt.Errorf("网络请求超时，请检查网络连接或稍后重试")
		}
		if strings.Contains(err.Error(), "no such host") {
			return fmt.Errorf("无法连接到1ms.run服务器，请检查网络连接")
		}
		return fmt.Errorf("网络请求失败: %v", err)
	}

	// 解析响应
	var result DeviceAuthRequestResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return fmt.Errorf("解析响应失败: %v", err)
	}

	// 检查响应码
	if result.Code != 0 {
		if result.Msg != "" {
			return fmt.Errorf("%s", result.Msg)
		}
		return fmt.Errorf("请求失败 (错误码: %d)", result.Code)
	}

	return nil
}

// pollDeviceAuth 轮询设备授权结果
func (receiver ConfigAccount) pollDeviceAuth(code, secureKey string) (string, error) {
	client := resty.New()
	client.SetTimeout(10 * time.Second)

	maxAttempts := 36 // 36 次 * 5 秒 = 180 秒
	for i := 0; i < maxAttempts; i++ {
		time.Sleep(5 * time.Second)

		resp, err := client.R().
			SetQueryParam("secure_key", secureKey).
			Get(fmt.Sprintf("https://1ms.run/api/v1/auth/device/poll/%s", code))

		if err != nil {
			// 网络错误，继续重试
			continue
		}

		// 解析响应
		var result DeviceAuthPollResponse
		if err := json.Unmarshal(resp.Body(), &result); err != nil {
			continue
		}

		// 检查响应码
		if result.Code != 0 {
			// 响应码不为0，可能是错误
			if result.Msg != "" {
				return "", fmt.Errorf("%s", result.Msg)
			}
			continue
		}

		// 根据状态处理
		switch result.Data.Status {
		case "approved":
			// 授权成功，获取 token
			if result.Data.Token != "" {
				return result.Data.Token, nil
			}
			return "", fmt.Errorf("授权成功但未获取到 token")

		case "rejected":
			return "", fmt.Errorf("授权被拒绝")

		case "pending", "requested":
			// 继续等待
			remaining := maxAttempts - i - 1
			if remaining > 0 && i%3 == 0 { // 每15秒显示一次提示
				color.Comment.Printf("仍在等待授权... (剩余约 %d 秒)\n", remaining*5)
			}
			continue

		case "expired":
			return "", fmt.Errorf("授权已过期")

		default:
			// 未知状态，继续等待
			if i > 30 { // 超过150秒后显示错误
				return "", fmt.Errorf("授权超时或已过期")
			}
			continue
		}
	}

	return "", fmt.Errorf("授权超时，请重试")
}

// createDockerSecret 创建 Docker 密钥
func (receiver ConfigAccount) createDockerSecret(token string) (string, error) {
	client := resty.New()
	client.SetTimeout(30 * time.Second)

	// 获取设备信息
	deviceName := receiver.getDeviceName()
	deviceInfo := receiver.getDeviceInfo()

	// 生成备注信息
	remark := fmt.Sprintf("CLI 设备授权 - %s(%s)", deviceName, deviceInfo)

	resp, err := client.R().
		SetHeader("Content-Type", "application/json").
		SetHeader("Authorization", fmt.Sprintf("Bearer %s", token)).
		SetBody(map[string]string{
			"remark": remark,
		}).
		Post("https://1ms.run/api/v1/user/docker-secret")

	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline") {
			return "", fmt.Errorf("网络请求超时，请检查网络连接或稍后重试")
		}
		if strings.Contains(err.Error(), "no such host") {
			return "", fmt.Errorf("无法连接到1ms.run服务器，请检查网络连接")
		}
		return "", fmt.Errorf("网络请求失败: %v", err)
	}

	// 解析响应获取密钥
	var result DockerSecretResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 检查响应码
	if result.Code != 200 && result.Code != 0 {
		if result.Msg != "" {
			return "", fmt.Errorf("创建密钥失败: %s", result.Msg)
		}
		if result.Message != "" {
			return "", fmt.Errorf("创建密钥失败: %s", result.Message)
		}
		return "", fmt.Errorf("创建密钥失败 (错误码: %d)", result.Code)
	}

	// 获取密钥
	if result.Data.Secret != "" {
		return result.Data.Secret, nil
	}

	return "", fmt.Errorf("响应中未找到密钥信息")
}
