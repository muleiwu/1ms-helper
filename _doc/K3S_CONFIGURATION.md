# K3s 镜像加速配置功能

## 功能概述

为 1ms-helper 添加了 K3s 容器镜像加速的一键配置功能，支持：

- ✅ 自动检测 K3s 节点类型（主节点 k3s/从节点 k3s-agent）
- ✅ 交互式选择免费/付费镜像仓库
- ✅ 自动认证和配置付费镜像
- ✅ 支持配置热加载，无需重启服务
- ✅ 自动备份原有配置

## 使用方法

### 基本用法

```bash
# 配置 K3s 镜像加速
sudo 1ms-helper config:k3s
```

### 使用流程

1. **节点检测**：自动识别当前节点类型（主节点或从节点）
2. **选择镜像类型**：
   - 免费镜像：docker.io, ghcr.io
   - 付费镜像：gcr.io, k8s.gcr.io, nvcr.io, quay.io, mcr.microsoft.com, docker.elastic.co
3. **认证**：如果选择付费镜像，需要进行设备认证
4. **生成配置**：自动生成 `/etc/rancher/k3s/registries.yaml`
5. **重启服务**：自动重启 K3s 服务使配置生效

## 配置文件

配置文件位置：`/etc/rancher/k3s/registries.yaml`

### 配置示例

```yaml
mirrors:
  "docker.io":
    endpoint:
      - "https://docker.1ms.run"
  "ghcr.io":
    endpoint:
      - "https://ghcr.1ms.run"
  "k8s.gcr.io":
    endpoint:
      - "https://k8s.1ms.run"
  "gcr.io":
    endpoint:
      - "https://gcr.1ms.run"

configs:
  "docker.1ms.run":
    auth:
      username: "1ms"
      password: "your_secret_key"
  "k8s.1ms.run":
    auth:
      username: "1ms"
      password: "your_secret_key"
  "gcr.1ms.run":
    auth:
      username: "1ms"
      password: "your_secret_key"
```

## 支持的镜像仓库

### 免费镜像
- docker.io → https://docker.1ms.run
- ghcr.io → https://ghcr.1ms.run

### 付费镜像（需要认证）
- k8s.gcr.io → https://k8s.1ms.run
- gcr.io → https://gcr.1ms.run
- nvcr.io → https://nvcr.1ms.run
- quay.io → https://quay.1ms.run
- mcr.microsoft.com → https://mcr.1ms.run
- docker.elastic.co → https://elastic.1ms.run

## 测试配置

### 测试免费镜像

```bash
crictl pull docker.io/library/redis:7-alpine
crictl pull ghcr.io/example/image:latest
```

### 测试付费镜像

```bash
crictl pull k8s.gcr.io/pause:3.9
crictl pull gcr.io/google-containers/nginx:latest
```

## 技术实现

### 文件结构

```
app/
├── utils/
│   └── k3s_utils.go          # K3s 工具类
├── command/
│   ├── config_k3s.go         # 通用命令入口
│   └── linux/
│       └── config_k3s.go     # Linux 平台实现
config/
└── config.go                 # 命令注册
```

### 核心功能

1. **节点类型检测** (`k3s_utils.go`)
   - 通过 systemctl 检测服务：k3s.service / k3s-agent.service
   - 通过进程检测：ps aux | grep k3s

2. **配置生成** (`linux/config_k3s.go`)
   - 手动拼接 YAML 字符串（无需额外依赖）
   - 分别生成 mirrors 和 configs 段落
   - 自动添加认证信息

3. **认证流程** (复用现有 `utils.AuthUtils`)
   - 设备认证
   - 获取 secret 密钥
   - 配置到 YAML 中

## 注意事项

1. **权限要求**：需要 root 权限才能写入 `/etc/rancher/k3s/` 目录
2. **备份配置**：原配置会自动备份到 `registries.yaml.backup`
3. **服务重启**：配置完成后会自动重启 K3s 服务（主节点重启 k3s，从节点重启 k3s-agent）
4. **节点类型**：主节点和从节点使用相同的配置文件路径

## 故障排查

### 如果配置未生效

1. 检查配置文件是否正确生成：
   ```bash
   cat /etc/rancher/k3s/registries.yaml
   ```

2. 检查 K3s 服务状态：
   ```bash
   # 主节点
   systemctl status k3s
   
   # 从节点
   systemctl status k3s-agent
   ```

3. 查看 K3s 日志：
   ```bash
   # 主节点
   journalctl -u k3s -f
   
   # 从节点
   journalctl -u k3s-agent -f
   ```

4. 手动重启 K3s 服务：
   ```bash
   # 主节点
   sudo systemctl restart k3s
   
   # 从节点
   sudo systemctl restart k3s-agent
   ```

## 参考资源

- K3s 官方文档：https://docs.k3s.io/installation/private-registry
- 1ms.run 官网：https://1ms.run
- 1ms.run 文档：https://n3.ink/1ms-doc

