/*
Package utils 提供认证相关的工具函数

本包包含设备授权、密钥创建等认证相关的实用工具函数。
*/

package utils

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/gookit/color"
	"github.com/muleiwu/axon"
)

// AuthUtils 认证工具类结构体
type AuthUtils struct{}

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

// generateSecureKey 生成一个32字节的随机密钥（hex编码后为64字符）
func (receiver AuthUtils) generateSecureKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成随机密钥失败: %v", err)
	}
	return hex.EncodeToString(bytes), nil
}

// getDeviceName 获取设备主机名
func (receiver AuthUtils) getDeviceName() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "Unknown Device"
	}
	return hostname
}

// DeviceAuthFlow 执行设备授权流程
// deviceInfo: 设备系统信息（如 "Linux", "macOS", "Windows"）
// 返回: 授权token和错误信息
func (receiver AuthUtils) DeviceAuthFlow(deviceInfo string) (string, error) {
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
		return "", fmt.Errorf("授权码不能为空")
	}

	// 验证授权码格式（8位数字）
	if len(code) != 8 {
		return "", fmt.Errorf("授权码必须是 8 位数字")
	}

	// 生成随机安全密钥，用于防止其他客户端API请求授权
	secureKey, err := receiver.generateSecureKey()
	if err != nil {
		return "", fmt.Errorf("生成安全密钥失败: %v", err)
	}

	// 获取设备信息
	deviceName := receiver.getDeviceName()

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
func (receiver AuthUtils) requestDeviceAuth(code, deviceName, deviceInfo, secureKey string) error {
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
func (receiver AuthUtils) pollDeviceAuth(code, secureKey string) (string, error) {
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

// CreateDockerSecret 创建 Docker 密钥
// token: 授权token
// deviceInfo: 设备系统信息（如 "Linux", "macOS", "Windows"）
// 返回: 密钥和错误信息
func (receiver AuthUtils) CreateDockerSecret(token string, deviceInfo string) (string, error) {
	client := resty.New()
	client.SetTimeout(30 * time.Second)

	// 获取设备信息
	deviceName := receiver.getDeviceName()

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

// AuthenticateAndGetSecret 执行完整的认证流程并获取密钥
// 包括设备授权、创建密钥，以及失败后的手动输入密钥流程
// deviceInfo: 设备系统信息（如 "Linux", "macOS", "Windows"）
// 返回: 密钥和错误信息
func (receiver AuthUtils) AuthenticateAndGetSecret(deviceInfo string) (string, error) {
	var secret string

	// 尝试设备授权流程
	token, err := receiver.DeviceAuthFlow(deviceInfo)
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
			return "", fmt.Errorf("用户取消了手动输入密钥")
		}

		secret = axon.Question("请输入密钥: ", "")
		secret = strings.TrimSpace(secret)
		if secret == "" {
			return "", fmt.Errorf("密钥不能为空")
		}

		color.Success.Println("密钥已输入!")
		return secret, nil
	}

	// 设备授权成功，尝试创建密钥
	color.Success.Println("设备授权成功!")
	color.Notice.Println("正在创建密钥...")

	secret, err = receiver.CreateDockerSecret(token, deviceInfo)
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
			return "", fmt.Errorf("用户取消了手动输入密钥")
		}

		secret = axon.Question("请输入密钥: ", "")
		secret = strings.TrimSpace(secret)
		if secret == "" {
			return "", fmt.Errorf("密钥不能为空")
		}

		color.Success.Println("密钥已输入!")
		return secret, nil
	}

	color.Success.Println("密钥创建成功!")
	return secret, nil
}
