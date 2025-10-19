package windows

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/spf13/cobra"
	"mliev.com/1ms-helper/app/command/linux"
	"mliev.com/1ms-helper/app/utils"
)

type ConfigAccount struct {
	linux.ConfigAccount
}

func (receiver ConfigAccount) Run(cmd *cobra.Command, args []string) {
	receiver.ConfigAccount.Run(cmd, args)
}

func (receiver ConfigAccount) RunInternal(cmd *cobra.Command, args []string) {
	question := axon.Confirm("<warn>您确认已经在毫秒镜像注册账号?</>", true)

	if !question {
		color.Error.Println("请先注册账号，网址：https://1ms.run")
		os.Exit(1)
	}

	var secret string

	// 使用父类的设备授权流程
	token, err := receiver.ConfigAccount.DeviceAuthFlow()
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
		secret, err = receiver.ConfigAccount.CreateDockerSecret(token)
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

	// 调用自己的 configureRegistries（支持凭据助手）
	err = receiver.configureRegistries(account, password)
	if err != nil {
		color.Error.Println(fmt.Sprintf("配置失败: %s", err.Error()))
		os.Exit(1)
	}
}

// configureRegistries 配置镜像仓库（重写以支持凭据助手）
func (receiver ConfigAccount) configureRegistries(account, password string) error {
	config, err := receiver.readConfig()
	if err != nil {
		return fmt.Errorf("配置文件读取失败: %s", err.Error())
	}

	// 检查是否使用凭据助手
	credHelper := utils.CredentialHelperUtils{}
	hasCredsStore, credsStore := credHelper.HasCredsStore(config)

	if hasCredsStore {
		color.Info.Printf("🔐 检测到 credsStore 配置: %s\n", credsStore)
		color.Notice.Println("将使用系统安全存储（Windows Credential Manager）保存凭据")

		// 尝试使用凭据助手
		err := receiver.configureWithCredentialHelper(account, password, credsStore, config)
		if err != nil {
			color.Warn.Printf("⚠️  凭据助手配置失败: %v\n", err)
			color.Warn.Println("将降级到直接写入配置文件的方式")

			useFallback := axon.Confirm("是否使用传统方式（直接写入配置文件）？", true)
			if !useFallback {
				return fmt.Errorf("用户取消配置")
			}

			// 降级到传统方式
			return receiver.configureWithDirectWrite(account, password, config)
		}

		color.Success.Println("✅ 凭据已安全存储到 Windows Credential Manager")
		return nil
	}

	// 没有 credsStore，使用传统方式
	color.Info.Println("未检测到 credsStore 配置，使用传统方式配置")
	return receiver.configureWithDirectWrite(account, password, config)
}

// configureWithCredentialHelper 使用凭据助手配置
func (receiver ConfigAccount) configureWithCredentialHelper(account, password, credsStore string, config map[string]any) error {
	credHelper := utils.CredentialHelperUtils{}

	// 获取凭据助手路径
	helperPath := credHelper.GetCredentialHelperPath(credsStore)
	color.Debug.Printf("凭据助手路径: %s\n", helperPath)

	// 测试凭据助手是否可用
	if err := credHelper.TestCredentialHelper(helperPath); err != nil {
		return fmt.Errorf("凭据助手测试失败: %v", err)
	}

	color.Success.Println("✅ 凭据助手可用")

	// 获取需要配置的仓库列表
	registries := receiver.getRegistriesToConfigure(config)

	// 对每个仓库存储凭据
	for _, registry := range registries {

		if registry == "https://index.docker.io/v1/" {
			err := credHelper.StoreCredential(helperPath, registry, account, password)
			if err != nil {
				return fmt.Errorf("配置仓库 docker.io 失败: %v", err)
			}
			continue
		}

		color.Notice.Printf("正在配置仓库: %s\n", registry)

		err := credHelper.StoreCredential(helperPath, registry, account, password)
		if err != nil {
			return fmt.Errorf("配置仓库 %s 失败: %v", registry, err)
		}

		color.Success.Printf("✅ %s 配置成功\n", registry)
	}

	return nil
}

// configureWithDirectWrite 使用传统方式直接写入配置文件
func (receiver ConfigAccount) configureWithDirectWrite(account, password string, config map[string]any) error {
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

	err := receiver.writeConfig(config)
	if err != nil {
		return fmt.Errorf("配置文件写入失败: %s", err.Error())
	}

	color.Success.Println("账号配置成功")
	color.Warnln("请注意，如果您没有配置镜像，直接使用可能还有问题")
	return nil
}

// getRegistriesToConfigure 获取需要配置的仓库列表（根据用户选择）
func (receiver ConfigAccount) getRegistriesToConfigure(config map[string]any) []string {
	var registries []string

	auths, _ := config["auths"].(map[string]any)

	_, hasDockerHub := auths["https://index.docker.io/v1/"]
	if hasDockerHub {
		color.Warn.Println("已经配置过 docker.io 的账号")
	} else {
		color.Warn.Println("未配置过 docker.io 的账号")
	}

	color.Comment.Println("是否将 docker.io 的账号位置配置成毫秒镜像的账号?")
	color.Comment.Println("为什么这么做? 见: https://www.mliev.com/docs/1ms.run/docker-login/linux#%E8%BF%9B%E9%98%B6%E6%95%99%E7%A8%8B")
	color.Comment.Println("能在无前缀时候走VIP加速通道！！！")

	if axon.Confirm("强烈建议输入y", false) {
		registries = append(registries, "https://index.docker.io/v1/")
	}

	if axon.Confirm("是否加速 ghcr.io ？", true) {
		color.Notice.Println("使用方法：将【ghcr.io】替换成【ghcr.1ms.run】")
		registries = append(registries, "ghcr.1ms.run")
	}

	if axon.Confirm("是否加速 gcr.io ？", true) {
		color.Notice.Println("使用方法：将【gcr.io】替换成【gcr.1ms.run】")
		registries = append(registries, "gcr.1ms.run")
	}

	if axon.Confirm("是否加速 nvcr.io ？", true) {
		color.Notice.Println("使用方法：将【nvcr.io】替换成【nvcr.1ms.run】")
		registries = append(registries, "nvcr.1ms.run")
	}

	if axon.Confirm("是否加速 quay.io ？", true) {
		color.Notice.Println("使用方法：将【quay.io】替换成【quay.1ms.run】")
		registries = append(registries, "quay.1ms.run")
	}

	if axon.Confirm("是否加速 docker.elastic.co ？", true) {
		color.Notice.Println("使用方法：将【docker.elastic.co】替换成【elastic.1ms.run】")
		registries = append(registries, "elastic.1ms.run")
	}

	if axon.Confirm("是否加速 mcr.microsoft.com ？", true) {
		color.Notice.Println("使用方法：将【mcr.microsoft.com】替换成【mcr.1ms.run】")
		registries = append(registries, "mcr.1ms.run")
	}

	if axon.Confirm("是否加速 registry.k8s.io ？", true) {
		color.Notice.Println("使用方法：将【registry.k8s.io】替换成【k8s.1ms.run】")
		registries = append(registries, "k8s.1ms.run")
	}

	_, hasMainRegistry := auths["docker.1ms.run"]
	if hasMainRegistry {
		color.Warn.Println("已经配置过毫秒镜像的账号!!!")
		if axon.Confirm("是否覆盖账号配置", true) {
			registries = append(registries, "docker.1ms.run")
		}
	} else {
		registries = append(registries, "docker.1ms.run")
	}

	return registries
}

// addAccountConfig 添加账号配置（传统方式）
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

// readConfig 读取配置文件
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

// writeConfig 写入配置文件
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

// ensureDirectoryExists 确保目录存在
func (receiver ConfigAccount) ensureDirectoryExists(filePath string) error {
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (receiver ConfigAccount) getConfigFilePath() (string, error) {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json", nil
}

// getDeviceInfo 获取设备系统信息
func (receiver ConfigAccount) getDeviceInfo() string {
	return "Windows"
}
