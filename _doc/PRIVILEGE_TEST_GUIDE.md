# 权限检查和自动提权功能测试指南

本文档详细说明如何测试权限检查和 sudo 自动提权功能。

## 功能概述

新增的权限检查功能会在程序启动时自动检查：

1. 当前用户是否为 root
2. 用户是否在 docker 组中（Linux）
3. Docker 安装方式（标准安装 vs Snap 安装）
4. 配置文件写入权限
5. 是否需要提权来执行操作

如果检测到需要 root 权限，程序会提示用户是否使用 sudo 提权，用户同意后程序会自动使用 sudo 重新执行。

## 测试环境准备

### 1. 编译项目

```bash
cd /path/to/1ms-helper
make build
# 或
go build -o bin/1ms-helper .
```

### 2. 准备测试用户

为了全面测试，建议准备以下测试场景：

| 场景 | 用户类型 | docker 组 | 预期行为 |
|------|---------|----------|---------|
| 场景 1 | root | N/A | 直接通过，不提示提权 |
| 场景 2 | 普通用户 | 在组中 | 提示提权（配置文件需要 root） |
| 场景 3 | 普通用户 | 不在组中 | 提示加入 docker 组 + 提权 |

## 自动测试脚本

运行自动测试脚本：

```bash
cd test
./privilege_test.sh
```

该脚本会：
- 检测当前用户环境
- 显示 Docker 安装信息
- 执行相应的测试场景
- 提供手动测试指南

## 手动测试步骤

### 场景 1: Root 用户测试

**测试目的**: 验证 root 用户运行时不会提示提权

**步骤**:
```bash
sudo su
cd /path/to/1ms-helper
./bin/1ms-helper check
```

**预期结果**:
```
欢迎使用毫秒镜像配置助手...
（免责声明）
...
🔍 正在检查权限...
✅ 权限检查通过
🔍 开始检查毫秒镜像连接状态...
```

**验证点**:
- ✅ 不显示权限不足的警告
- ✅ 不提示使用 sudo
- ✅ 直接执行命令

---

### 场景 2: 普通用户（在 docker 组）测试

**测试目的**: 验证在 docker 组但无 root 权限时的提权流程

**准备**:
```bash
# 确保用户在 docker 组中
sudo usermod -aG docker $USER
# 重新登录使组成员生效
exit
# 重新登录后验证
groups | grep docker
```

**步骤**:
```bash
./bin/1ms-helper check
```

**预期结果**:
```
欢迎使用毫秒镜像配置助手...
（免责声明）
...
🔍 正在检查权限...

⚠️ 当前用户不是 root，部分功能需要管理员权限：
   • 修改 Docker 配置文件 (/etc/docker/daemon.json)
   • 重启 Docker 服务

是否使用 sudo 提权继续？ [Y/n]
```

**测试分支 A: 用户选择 Y (同意提权)**
```
🔄 正在使用 sudo 重新执行程序...
[sudo] password for user: 
（输入密码后程序使用 sudo 重新执行）
```

**验证点**:
- ✅ 显示需要权限的原因
- ✅ 不显示 docker 组的提示（因为已在组中）
- ✅ sudo 重新执行后程序正常运行
- ✅ 不会无限循环提权

**测试分支 B: 用户选择 n (拒绝提权)**
```
❌ 用户取消提权操作
提示：您可以手动使用 sudo 运行此程序：
  sudo ./bin/1ms-helper check
```

**验证点**:
- ✅ 程序退出
- ✅ 显示手动运行的提示

---

### 场景 3: 普通用户（不在 docker 组）测试

**测试目的**: 验证用户不在 docker 组时的完整提示

**准备**:
```bash
# 确保用户不在 docker 组中
sudo gpasswd -d $USER docker
# 重新登录
exit
# 重新登录后验证
groups | grep docker  # 应该没有输出
```

**步骤**:
```bash
./bin/1ms-helper check
```

**预期结果**:
```
🔍 正在检查权限...

⚠️ 当前用户不是 root，部分功能需要管理员权限：
   • 修改 Docker 配置文件 (/etc/docker/daemon.json)
   • 重启 Docker 服务

💡 检测到您不在 docker 用户组中
   可以执行以下命令加入 docker 组（需重新登录生效）：
   sudo usermod -aG docker yourusername
   注意：加入 docker 组后，仍需 root 权限来修改配置文件和重启服务

是否使用 sudo 提权继续？ [Y/n]
```

**验证点**:
- ✅ 显示权限不足的具体原因
- ✅ 显示加入 docker 组的提示
- ✅ 显示正确的用户名
- ✅ 说明即使加入 docker 组仍需 root 权限

---

### 场景 4: Snap Docker 环境测试

**测试目的**: 验证 Snap 安装的 Docker 的特殊处理

**准备**:
```bash
# 安装 Snap Docker（如果还没有）
sudo snap install docker

# 验证 Snap Docker
snap list | grep docker
```

**步骤**:
```bash
./bin/1ms-helper check
```

**预期结果**:
```
🔍 正在检查权限...

ℹ️ 检测到 Docker 通过 Snap 安装
   配置文件路径: /var/snap/docker/current/config/daemon.json

⚠️ 当前用户不是 root，部分功能需要管理员权限：
   • 修改 Snap Docker 配置文件
   • 重启 Docker 服务 (snap.docker.dockerd)

是否使用 sudo 提权继续？ [Y/n]
```

**验证点**:
- ✅ 正确识别 Snap 安装
- ✅ 显示正确的 Snap 配置文件路径
- ✅ 提示信息包含 Snap 特定内容

---

### 场景 5: 防止无限循环测试

**测试目的**: 验证 sudo 重新执行后不会再次提权

**步骤**:
```bash
# 直接使用 sudo 运行
sudo ./bin/1ms-helper check
```

**预期结果**:
```
欢迎使用毫秒镜像配置助手...
（免责声明）
...
🔍 正在检查权限...
✅ 权限检查通过
（程序继续执行，不再提示提权）
```

**验证点**:
- ✅ 不会再次显示权限检查提示
- ✅ 直接执行命令
- ✅ 环境变量 `1MS_HELPER_ELEVATED=1` 生效

---

### 场景 6: 配置命令完整流程测试

**测试目的**: 验证在实际配置命令中的权限检查

**步骤**:
```bash
# 以普通用户身份运行配置命令
./bin/1ms-helper config
```

**预期流程**:
1. 显示免责声明 → 用户接受
2. 权限检查 → 提示需要提权 → 用户同意
3. sudo 重新执行 → 输入密码
4. 程序继续执行配置流程

**验证点**:
- ✅ 免责声明只显示一次
- ✅ 权限检查只执行一次
- ✅ sudo 提权后配置命令正常执行

---

## macOS 和 Windows 测试

### macOS

在 macOS 上，Docker Desktop 通常不需要 root 权限：

```bash
./bin/1ms-helper check
```

**预期**: 直接通过权限检查，不提示提权

### Windows

在 Windows 上需要管理员权限：

```powershell
# 以管理员身份运行 PowerShell
.\bin\1ms-helper.exe check
```

**预期**: 
- 管理员运行：直接通过
- 非管理员运行：提示需要管理员权限（但不会自动提权，需要手动以管理员身份运行）

---

## 问题排查

### 1. sudo 提权后程序无法找到

**症状**: 提权后显示 "command not found"

**原因**: sudo 的 PATH 环境变量可能不包含当前目录

**解决**:
```bash
# 使用绝对路径
sudo /path/to/1ms-helper check

# 或安装到系统路径
sudo make install
sudo 1ms-helper check
```

### 2. 无限循环提权

**症状**: 程序不断提示需要提权

**排查**:
```bash
# 检查环境变量是否正确传递
sudo -E ./bin/1ms-helper check

# 或手动设置环境变量测试
sudo 1MS_HELPER_ELEVATED=1 ./bin/1ms-helper check
```

### 3. Snap Docker 路径不正确

**症状**: 提示配置文件路径错误

**验证**:
```bash
# 检查 Snap Docker 配置路径
ls -la /var/snap/docker/current/config/

# 验证 IsSnapDocker 检测
snap list | grep docker
```

---

## 测试检查清单

完成所有测试后，请确认以下各项：

- [ ] Root 用户运行时直接通过
- [ ] 普通用户运行时正确提示提权
- [ ] docker 组检测准确
- [ ] Snap Docker 正确识别
- [ ] 配置文件路径正确
- [ ] 用户同意提权后 sudo 正常执行
- [ ] 用户拒绝提权后程序正常退出
- [ ] sudo 执行后不会无限循环
- [ ] 所有提示信息清晰准确
- [ ] macOS 不强制要求 root
- [ ] Windows 正确检测管理员权限

---

## 测试报告模板

测试完成后，请填写以下信息：

```
测试日期: ____________________
测试环境:
  - 操作系统: ________________
  - Docker 版本: _____________
  - 安装方式: □ 标准安装  □ Snap 安装
  - 当前用户: ________________
  - 是否在 docker 组: □ 是  □ 否

测试结果:
  场景 1 (Root): □ 通过  □ 失败
  场景 2 (docker 组): □ 通过  □ 失败
  场景 3 (非 docker 组): □ 通过  □ 失败
  场景 4 (Snap): □ 通过  □ 失败  □ 不适用
  场景 5 (防循环): □ 通过  □ 失败
  场景 6 (完整流程): □ 通过  □ 失败

问题记录:
__________________________________________
__________________________________________
__________________________________________
```

---

## 相关文件

- 权限检查实现: `app/utils/privilege_utils.go`
- 入口调用: `cmd/cmd.go`
- 自动测试脚本: `test/privilege_test.sh`

