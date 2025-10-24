# 更新日志

所有对本项目的重要更改都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [未发布]

### 新增
- **K3s 支持** - 新增 `config:k3s` 命令，支持 K3s 镜像加速一键配置
  - 自动检测节点类型（主节点/从节点）
  - 交互式选择免费/付费镜像仓库
  - 配置完成后自动重启服务
  - 配置文件：`/etc/rancher/k3s/registries.yaml`
- K3s 配置文档（K3S_CONFIGURATION.md）
- K3s 配置示例文件（examples/k3s-registries-example.yaml）
- K3s 工具类（app/utils/k3s_utils.go）
- 项目代码结构优化和重构
- 完善的README.md文档
- MIT许可证文件
- Makefile构建脚本
- .gitignore文件优化
- 代码注释和文档完善

### 改进
- 更新 README 文档，添加 K3s 和 Containerd 使用说明
- 优化命令行界面和用户体验
- 改进错误处理和日志输出
- 统一代码风格和格式

### 修复
- 修复已知的代码质量问题

## [1.0.0] - 2024-XX-XX

### 新增
- 初始版本发布
- 基本的Docker镜像加速配置功能
- 支持多种镜像仓库配置
- 账号认证管理功能
- 跨平台支持（Linux、macOS、Windows、Synology）
- 连接状态检查功能
- 一键配置功能

---

## 版本说明

- `新增` - 新功能
- `改进` - 对现有功能的改进
- `修复` - 问题修复
- `移除` - 移除的功能
- `安全` - 安全相关的修复
- `废弃` - 即将移除的功能 