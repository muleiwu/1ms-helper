# 贡献指南

感谢您对 1ms-helper 项目的关注！我们欢迎任何形式的贡献。

## 🚀 快速开始

### 前置要求

- Go 1.23.4 或更高版本
- Git
- Make（可选，但推荐）

### 开发环境设置

1. **Fork 并克隆仓库**
   ```bash
   git clone https://cnb.cool/mliev/1ms.run/1ms-helper.git
   cd 1ms-helper
   ```

2. **安装依赖**
   ```bash
   make deps
   # 或者
   go mod tidy
   ```

3. **运行项目**
   ```bash
   make run
   # 或者
   go run main.go
   ```

4. **构建项目**
   ```bash
   make build
   # 或者
   go build -o bin/1ms-helper main.go
   ```

## 📝 贡献方式

### 报告问题

- 使用 [GitHub Issues](https://github.com/mliev/1ms-helper/issues) 报告 bug
- 在提交问题前，请先搜索现有的 issue 避免重复
- 使用清晰的标题和详细的描述
- 包含复现步骤、期望行为和实际行为
- 提供系统信息（操作系统、Go版本等）

### 提交代码

1. **创建分支**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **编写代码**
   - 遵循项目的代码风格
   - 添加必要的注释
   - 编写或更新相关测试

3. **测试代码**
   ```bash
   make test
   make fmt
   make lint
   ```

4. **提交更改**
   ```bash
   git add .
   git commit -m "feat: add new feature description"
   ```

5. **推送分支**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **创建 Pull Request**
   - 使用清晰的标题和描述
   - 引用相关的 issue 编号
   - 描述更改的内容和原因

## 📋 代码规范

### Go 代码风格

- 使用 `gofmt` 格式化代码
- 遵循 [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- 使用有意义的变量和函数名
- 添加适当的注释，特别是对公共函数和复杂逻辑

### 提交信息规范

使用 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/v1.0.0/) 格式：

```
<类型>[可选 范围]: <描述>

[可选 正文]

[可选 脚注]
```

类型包括：
- `feat`: 新功能
- `fix`: 修复 bug
- `docs`: 文档更新
- `style`: 代码格式（不影响功能）
- `refactor`: 重构代码
- `test`: 测试相关
- `chore`: 构建过程或辅助工具的变动

示例：
```
feat: add new mirror configuration for gcr.io
fix: resolve docker config detection issue
docs: update installation instructions
```

### 项目结构

```
1ms-helper/
├── app/                    # 应用核心代码
│   ├── Command/           # 命令实现
│   ├── Dto/               # 数据传输对象
│   ├── Interfaces/        # 接口定义
│   ├── Lib/              # 公共库
│   └── Utils/            # 工具类
├── cmd/                   # 命令行入口
├── config/               # 配置管理
├── docs/                 # 文档（如果需要）
├── test/                 # 测试文件
└── scripts/              # 脚本文件（如果需要）
```

### 添加新命令

1. 在 `app/Command/` 目录下创建新的命令文件
2. 实现 `Interfaces.Command` 接口
3. 在 `config/config.go` 中注册新命令
4. 添加相应的测试文件
5. 更新文档

示例：
```go
package Command

import (
    "github.com/spf13/cobra"
)

type YourCommand struct{}

func (receiver YourCommand) GetUse() string {
    return "your-command"
}

func (receiver YourCommand) GetShort() string {
    return "命令简短描述"
}

func (receiver YourCommand) GetLong() string {
    return "命令详细描述"
}

func (receiver YourCommand) Run(cmd *cobra.Command, args []string) {
    // 实现命令逻辑
}
```

## 🔧 开发工具

推荐的开发工具和插件：

- **IDE**: VS Code 或 GoLand
- **Go 插件**: 
  - VS Code: Go extension
  - GoLand: 内置 Go 支持
- **代码检查**: golangci-lint
- **热重载**: air（可选）

### 有用的 Make 命令

```bash
make help          # 显示所有可用命令
make build         # 构建项目
make test          # 运行测试
make fmt           # 格式化代码
make lint          # 代码检查
make clean         # 清理构建文件
make dev           # 开发模式（需要 air）
```

## 📚 测试

- 为新功能编写单元测试
- 确保所有测试通过：`make test`
- 添加集成测试（如果适用）
- 测试文件命名：`*_test.go`

## 📖 文档

- 更新 README.md（如果功能影响用户使用）
- 更新 CHANGELOG.md
- 为新的公共函数添加 godoc 注释
- 更新相关的使用示例

## 🎯 发布流程

1. 更新版本号
2. 更新 CHANGELOG.md
3. 创建 tag：`git tag v1.x.x`
4. 推送 tag：`git push origin v1.x.x`
5. GitHub Actions 会自动构建和发布

## 🤝 社区

- 参与 [GitHub Discussions](https://cnb.cool/mliev/1ms.run/1ms-helper/-/issues)
- 关注项目动态
- 帮助回答其他用户的问题


---

再次感谢您的贡献！如果有任何问题，请随时通过 issue 或 discussion 联系我们。 