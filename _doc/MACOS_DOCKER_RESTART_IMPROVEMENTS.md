# macOS Docker Desktop 重启流程改进总结

## 改进日期
2025年10月24日

## 改进目标
优化 macOS 平台上 Docker Desktop 重启流程，确保 daemon.json 配置修改后能够正确重启并加载配置，失败时返回明确错误给用户手动处理。

## 已完成的改进

### 1. 新增进程状态检查函数

#### `checkDockerDesktopRunning()`
- 功能：检查 Docker Desktop 相关进程是否在运行
- 检测进程：Docker、com.docker.backend、com.docker.hyperkit
- 改进点：提供精确的进程状态检测，替代盲目等待

#### `waitForDockerDesktopExit(maxWaitSeconds int)`
- 功能：轮询等待 Docker Desktop 进程完全退出，最多等待指定秒数
- 改进点：
  - 主动检查进程状态，而非固定等待
  - 每秒检查一次，每 5 秒输出进度提示
  - 超时返回明确错误

### 2. 新增强制终止函数

#### `killDockerDesktopProcessesMacOS()`
- 功能：强制终止所有 Docker 相关进程（作为后备方案）
- 终止的进程列表：
  - Docker（主应用）
  - com.docker.backend（后端服务）
  - com.docker.hyperkit（虚拟化引擎）
  - com.docker.vpnkit（网络服务）
  - docker（CLI）
  - dockerd（守护进程）
- 改进点：
  - 完整关闭所有 Docker 组件，确保干净重启
  - 对每个进程提供详细日志
  - 进程不存在不作为错误（正常情况）
  - 终止后验证进程是否真正退出

### 3. 重构 restartDockerDesktopMacOS 函数

#### 新的重启流程：
```
步骤 1: 检查 Docker Desktop 是否运行
   ↓
步骤 2: 执行优雅退出（osascript quit）
   ↓
步骤 3: 等待进程完全退出（最多 15 秒，主动轮询）
   ↓
步骤 4: 如果未退出，强制终止进程
   ↓
步骤 5: 确认所有进程已退出
   ↓
步骤 6: 启动 Docker Desktop
   ↓
步骤 7: 验证启动命令执行成功
```

#### 关键改进：
- **智能检测**：先检查 Docker 是否运行，避免不必要的操作
- **优雅退出优先**：使用 AppleScript 进行优雅退出
- **主动状态验证**：每个步骤都验证操作是否成功
- **降级处理**：优雅退出失败时自动使用强制终止
- **严格的错误处理**：关键步骤失败立即返回错误
- **合理的等待时间**：
  - 进程退出：最多 15 秒
  - 系统资源释放：1 秒
  - Docker 服务就绪：最多 60 秒（在 waitForDockerReady 中）
- **详细的进度提示**：每 5 秒显示进度

### 4. 改进 RestartDockerDesktop 主函数

#### 错误处理增强：
- 失败时显示更清晰的错误信息
- 提示用户"由于自动重启失败"
- 引导用户查看手动重启步骤
- 成功时明确提示"Docker Desktop 重启成功"
- 等待 Docker 服务完全就绪后再提示成功

## 技术优势

### 之前的问题：
1. ❌ 固定等待 3 秒，无法确保进程退出
2. ❌ 退出失败只警告但继续执行
3. ❌ 没有验证进程状态
4. ❌ 没有强制终止的后备方案
5. ❌ 用户反馈不够详细

### 现在的优势：
1. ✅ 主动轮询进程状态，确保真正退出
2. ✅ 优雅退出失败时自动降级到强制终止
3. ✅ 每个步骤都有状态验证
4. ✅ 多重保障机制（优雅退出 → 强制终止）
5. ✅ 清晰的进度提示和错误信息
6. ✅ daemon.json 配置确保被重新加载
7. ✅ 与 Windows 版本保持一致的用户体验

## 与 Windows 版本的对比

### 相同点：
- 都采用主动轮询替代固定等待
- 都有多重验证机制
- 都提供详细的进度反馈
- 都有降级处理方案
- 都有严格的错误处理

### 不同点：
| 特性 | macOS | Windows |
|------|-------|---------|
| 优雅退出方式 | AppleScript (osascript) | PowerShell Stop-Service |
| 强制终止方式 | pkill -9 | taskkill /F |
| 进程检测方式 | pgrep | Get-Service |
| 服务管理 | 应用级别 | 系统服务级别 |
| UI 启动方式 | open -a Docker | 直接启动可执行文件 |

## 测试建议

在 macOS 环境中测试以下场景：

### 场景 1：正常重启
- 前提：Docker Desktop 正常运行
- 预期：顺利完成所有步骤，配置生效

### 场景 2：Docker 已停止
- 前提：Docker Desktop 已手动退出
- 预期：检测到未运行，直接启动

### 场景 3：优雅退出失败
- 前提：Docker 进程卡住无法正常退出
- 预期：自动降级到强制终止，成功重启

### 场景 4：Docker 未安装
- 前提：系统未安装 Docker Desktop
- 预期：启动失败，返回明确错误信息

### 场景 5：有运行中的容器
- 前提：有多个容器正在运行
- 预期：有足够时间等待容器停止，Docker 正常重启

### 场景 6：进程清理不完全
- 前提：某些 Docker 进程无法终止
- 预期：返回错误，提示手动处理

## 相关文件

- `/app/utils/docker_utils.go` (第 420-547 行)
  - 新增 `checkDockerDesktopRunning()` 函数
  - 新增 `waitForDockerDesktopExit()` 函数
  - 新增 `killDockerDesktopProcessesMacOS()` 函数
  - 重构 `restartDockerDesktopMacOS()` 函数
- `/app/command/darwin/config_mirror.go` - 调用 Docker 重启的地方
- `/app/command/darwin/remove_mirror.go` - 调用 Docker 重启的地方

## 使用的 macOS 工具

1. **pgrep** - 查找进程
   - 用于检测 Docker 相关进程是否运行
   - 支持正则表达式匹配

2. **pkill** - 终止进程
   - 用于强制终止 Docker 进程
   - `-9` 参数表示 SIGKILL（强制终止）
   - `-f` 参数匹配完整命令行

3. **osascript** - AppleScript 执行器
   - 用于优雅退出 macOS 应用
   - 发送标准的退出事件给应用

4. **open** - macOS 应用启动器
   - 用于启动 Docker Desktop 应用
   - `-a` 参数指定应用名称

## 注意事项

1. **权限要求**：部分操作可能需要管理员权限
2. **等待时间**：Docker Desktop 启动可能需要 30-60 秒
3. **容器状态**：重启会停止所有运行中的容器
4. **系统版本**：在不同 macOS 版本上可能有细微差异
5. **进程名称**：Docker Desktop 更新可能改变进程名称

## 后续工作

- [x] 实现 macOS 进程检查函数
- [x] 改进 restartDockerDesktopMacOS 函数
- [x] 增强错误处理和用户反馈
- [ ] 在真实 macOS 环境中进行完整测试
- [ ] 收集用户反馈
- [ ] 根据实际情况调整超时时间
- [ ] 考虑添加重试机制（可选）

## 参考资料

- [Docker Desktop for Mac 官方文档](https://docs.docker.com/desktop/mac/)
- [macOS 进程管理](https://ss64.com/osx/)
- [Windows Docker Desktop 改进文档](WINDOWS_DOCKER_RESTART_IMPROVEMENTS.md)

