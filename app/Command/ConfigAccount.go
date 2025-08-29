package Command

import (
	"encoding/base64"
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
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/Lib"
	"mliev.com/1ms-helper/app/Utils"
)

type ConfigAccount struct {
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
	dockerUtils := Utils.DockerUtils{}
	if !dockerUtils.ValidateDockerV2Support() {
		return
	}

	receiver.runInternal(cmd, args)
}

// runInternal 内部执行方法，跳过Docker检查（用于Config命令调用）
func (receiver ConfigAccount) runInternal(cmd *cobra.Command, args []string) {
	//color.Info.Println(receiver.GetUse())

	question := Lib.Ask{}.ConfirmationQuestion("<warn>您确认已经在毫秒镜像注册账号? 默认:n [y/n] </>", false)

	if question == false {
		color.Error.Println("请先注册账号，网址：https://1ms.run")
		os.Exit(1)
	}

	account := Lib.Ask{}.PhoneNumber("请输入您的账号: ", "")
	password := Lib.Ask{}.Password("请输入您的密码: ", "")
	if account == "" || password == "" {
		color.Error.Println("账号或密码不能为空")
		os.Exit(1)
	}

	color.Notice.Println("正在验证账号信息，请稍候...")
	err := receiver.testLogin(account, password)
	if err != nil {
		color.Error.Println(fmt.Sprintf("配置失败: %s", err.Error()))
		os.Exit(1)
	}
}

func (receiver ConfigAccount) testLogin(account, password string) error {
	// 创建 resty 客户端
	client := resty.New()
	client.SetTimeout(30 * time.Second) // 设置30秒超时

	// 构建请求
	resp, err := client.R().
		SetBasicAuth(account, password).   // 设置 Basic Auth
		SetQueryParam("account", account). // 添加查询参数
		Get("https://1ms.run/openapi/v1/auth/token")

	if err != nil {
		// 检查是否是超时错误
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline") {
			return fmt.Errorf("网络请求超时，请检查网络连接或稍后重试")
		}
		// 检查是否是DNS解析错误
		if strings.Contains(err.Error(), "no such host") {
			return fmt.Errorf("无法连接到1ms.run服务器，请检查网络连接")
		}
		return fmt.Errorf("网络请求失败: %v", err)
	}

	// 获取响应体
	body := resp.Body()
	statusCode := resp.StatusCode()

	// 检查状态码
	if statusCode != 200 {
		switch statusCode {
		case 401:
			return fmt.Errorf("账号或密码错误，请检查后重试")
		case 403:
			return fmt.Errorf("账号被禁用或无权限访问")
		case 404:
			return fmt.Errorf("服务接口不存在，请联系技术支持")
		case 500:
			return fmt.Errorf("服务器内部错误，请稍后重试")
		case 503:
			return fmt.Errorf("服务暂时不可用，请稍后重试")
		default:
			return fmt.Errorf("登录验证失败 (状态码: %d): %s", statusCode, string(body))
		}
	}

	// 解析 JSON 响应
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("服务器响应格式错误: %v", err)
	}

	// 检查 token
	if token, ok := result["token"].(string); !ok || token == "" {
		// 检查是否有错误信息
		if errMsg, exists := result["message"].(string); exists && errMsg != "" {
			return fmt.Errorf("登录失败: %s", errMsg)
		}
		if errMsg, exists := result["error"].(string); exists && errMsg != "" {
			return fmt.Errorf("登录失败: %s", errMsg)
		}
		return fmt.Errorf("登录失败: 账号或密码错误")
	}

	config, err := receiver.readConfig()
	if err != nil {
		return errors.New(fmt.Sprintf("配置文件读取失败: %s", err.Error()))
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

	is = Lib.Ask{}.ConfirmationQuestion("强烈建议输入y，默认:n [y/n] ", false)
	if is {
		config = receiver.addAccountConfig(account, password, "https://index.docker.io/v1/", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 ghcr.io ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【ghcr.io】替换成【ghcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "ghcr.1ms.run", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 gcr.io ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【gcr.io】替换成【gcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "gcr.1ms.run", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 nvcr.io ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【nvcr.io】替换成【nvcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "nvcr.1ms.run", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 quay.io ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【quay.io】替换成【quay.1ms.run】")
		config = receiver.addAccountConfig(account, password, "quay.1ms.run", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 docker.elastic.co ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【docker.elastic.co】替换成【elastic.1ms.run】")
		config = receiver.addAccountConfig(account, password, "elastic.1ms.run", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 mcr.microsoft.com ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【mcr.microsoft.com】替换成【mcr.1ms.run】")
		config = receiver.addAccountConfig(account, password, "mcr.1ms.run", config)
	}

	is = Lib.Ask{}.ConfirmationQuestion("是否加速 registry.k8s.io ？默认:y [y/n] ", true)
	if is {
		color.Notice.Println("使用方法：将【registry.k8s.io】替换成【k8s.1ms.run】")
		config = receiver.addAccountConfig(account, password, "k8s.1ms.run", config)
	}

	_, is = auths["docker.1ms.run"]

	if is {
		color.Warn.Println("已经配置过毫秒镜像的账号!!!")
		is = Lib.Ask{}.ConfirmationQuestion("是否覆盖账号配置，默认:y [y/n] ", true)
		if is {
			config = receiver.addAccountConfig(account, password, "docker.1ms.run", config)
		}

	} else {
		config = receiver.addAccountConfig(account, password, "docker.1ms.run", config)
	}

	err = receiver.writeConfig(config)
	if err != nil {
		return errors.New(fmt.Sprintf("配置文件写入失败: %s", err.Error()))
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
	isSnapDocker, err := Utils.Utils{}.IsSnapDocker()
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
	var homeDir string
	var lastErr error

	// 方法1: 使用环境变量 $HOME (最常用和可靠的方法)
	if homeDir = os.Getenv("HOME"); homeDir != "" {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("$HOME环境变量指向的目录不存在或不可访问: %s", homeDir)
		}
	}

	// 方法2: 使用Go标准库方法
	if homeDir, err := os.UserHomeDir(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("os.UserHomeDir()返回的目录不存在或不可访问: %s", homeDir)
		}
	} else {
		lastErr = fmt.Errorf("os.UserHomeDir()调用失败: %v", err)
	}

	// 方法3: 通过当前用户信息获取
	if homeDir, err := receiver.getHomeDirFromUser(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("用户信息获取的主目录不存在或不可访问: %s", homeDir)
		}
	} else {
		lastErr = fmt.Errorf("通过用户信息获取主目录失败: %v", err)
	}

	// 方法4: 通过解析/etc/passwd文件获取（最后的备用方案）
	if homeDir, err := receiver.getHomeDirFromPasswd(); err == nil {
		// 验证目录是否存在且可访问
		if info, err := os.Stat(homeDir); err == nil && info.IsDir() {
			return homeDir, nil
		} else {
			lastErr = fmt.Errorf("/etc/passwd中的主目录不存在或不可访问: %s", homeDir)
		}
	} else {
		lastErr = fmt.Errorf("解析/etc/passwd文件失败: %v", err)
	}

	// 所有方法都失败了，返回详细的错误信息
	return "", fmt.Errorf(`无法获取用户主目录，已尝试以下方法均失败:
1. 环境变量 $HOME
2. Go标准库 os.UserHomeDir()
3. 系统用户信息查询
4. 解析 /etc/passwd 文件

最后一个错误: %v

故障排除建议:
- 检查 $HOME 环境变量是否正确设置: echo $HOME
- 确认当前用户有权限访问主目录
- 检查文件系统是否正常挂载
- 确认系统用户配置正常: id $(whoami)`, lastErr)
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
