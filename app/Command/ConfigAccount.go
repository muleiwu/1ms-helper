package Command

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"io/ioutil"
	"mliev.com/1ms-helper/app/Lib"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const (
	APIEndpoint = "https://1ms.run/openapi/v1/auth/token"
	DockerIOURL = "https://index.docker.io/v1/"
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
	color.Info.Println(receiver.GetUse())
	question := Lib.Ask{}.ConfirmationQuestion("<warn>您确认已经在毫秒镜像注册账号? 默认:n [y/n] </>", false)
	if !question {
		color.Error.Println("请先注册账号，网址：https://1ms.run")
		os.Exit(1)
	}
	account := Lib.Ask{}.Question("请输入您的账号: ", "")
	password := Lib.Ask{}.Question("请输入您的密码: ", "")
	if account == "" || password == "" {
		color.Error.Println("账号或密码不能为空")
		os.Exit(1)
	}
	err := receiver.testLogin(account, password)
	if err != nil {
		color.Error.Println(err.Error())
		os.Exit(1)
	}
}

func (receiver ConfigAccount) testLogin(account, password string) error {
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
		},
	}
	req, err := http.NewRequest("GET", APIEndpoint, nil)
	if err != nil {
		return fmt.Errorf("请求创建失败: %v", err)
	}
	auth := account + ":" + password
	basicAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(auth))
	req.Header.Add("Authorization", basicAuth)
	q := req.URL.Query()
	q.Add("account", account)
	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应体失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("请求失败，状态码 %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("解析JSON响应失败: %v", err)
	}

	token, ok := result["token"].(string)
	if !ok || token == "" {
		return errors.New("登录失败")
	}

	config, err := receiver.readConfig()
	if err != nil {
		return err
	}

	auths, is := config["auths"].(map[string]any)
	if !is {
		auths = map[string]any{}
	}

	_, is = auths[DockerIOURL]
	if is {
		color.Warn.Println("已经配置过 docker.io 的账号")
	} else {
		color.Warn.Println("未配置过 docker.io 的账号")
	}

	color.Info.Println("是否将 docker.io 的账号位置配置成毫秒镜像的账号?")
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

	var config map[string]any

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
		return receiver.getWindowsConfigFilePath(), nil
	case "darwin":
		return receiver.getDarwinConfigFilePath(), nil
	case "linux":
		return receiver.getLinuxConfigFilePath(), nil
	default:
		return "", errors.New("unsupported OS")
	}
}

func (receiver ConfigAccount) getWindowsConfigFilePath() string {
	// 获取windows当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)

	}
	// 拼接配置文件路径
	return homeDir + "\\.docker\\config.json"
}

func (receiver ConfigAccount) getLinuxConfigFilePath() string {
	// 获取当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	// 拼接配置文件路径
	return homeDir + "/.docker/config.json"
}

func (receiver ConfigAccount) getDarwinConfigFilePath() string {
	// 获取当前用户的主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	// 拼接配置文件路径
	return homeDir + "/.docker/config.json"
}
