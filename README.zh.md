# Codex Switch

[[English README](README.md)] | 中文

一个强大的命令行工具，用于管理多套 Codex 配置档（Profile），并在不同的 AI 编码环境之间无缝切换。

## ✨ 特性

- 🔧 配置档管理：创建、编辑、复制、重命名、删除配置
- 📋 模板系统：内置模板，快速新建配置，支持模板复制和重命名操作
- 🔄 导入/导出：使用 `.cxs` 文件分享配置，可选择排除敏感信息
- 🧪 配置测试：验证 API 连通性并测试配置
- 📝 交互式 CLI：带提示、校验和颜色输出
- 🌐 Web 界面：在 http://localhost:13500 可视化管理
- 🔒 安全配置：导出时可选择排除敏感数据
- 📊 历史与状态：记录变更历史、使用记录和当前状态
- 🌍 跨平台：支持 macOS、Linux、Windows
- ⚡ 实际变更：直接应用到 `~/.codex/` 配置文件
- 🎨 VSCode 集成：切换配置时自动同步 VSCode 设置

## 📦 安装

### 使用 npm（推荐）

```bash
npm install -g codex-switch
```

### 使用 Go

```bash
go install github.com/hobee/codex-switch@latest
```

### 从源码安装

```bash
git clone https://github.com/hobee/codex-switch.git
cd codex-switch
npm run build
npm install -g .
```

## 🚀 快速开始

1. 初始化配置目录：
   ```bash
   codex-switch init
   ```

2. 创建你的第一个配置：
   ```bash
   codex-switch new my-development-profile --interactive
   ```

3. 切换到该配置：
   ```bash
   codex-switch use my-development-profile
   ```

4. 列出所有配置：
   ```bash
   codex-switch list --verbose
   ```

5. 启动 Web 界面（可选）：
   ```bash
   codex-switch web
   ```

6. 测试你的配置：
   ```bash
   codex-switch test
   ```

## 📚 命令参考

### Web 界面

#### `codex-switch web`
启动本地 Web 服务用于可视化管理配置。

```bash
# 默认端口 13500 启动
codex-switch web

# 自定义端口
codex-switch web --port 9090

# 自定义主机地址
codex-switch web --host 0.0.0.0 --port 8080

# 启动时不自动打开浏览器
codex-switch web --no-browser

# 开启调试模式
codex-switch web --debug
```

功能：
- 可视化创建与编辑配置
- 一键切换配置
- 配置校验与测试
- 导入/导出
- 实时预览配置

### 核心配置管理

#### `codex-switch new [profile-name]`
创建一个新的配置档，支持完整配置项。

```bash
# 交互式创建
codex-switch new --interactive

# 指定名称与描述
codex-switch new work-env --description "Work environment settings"

# 使用内置模板
codex-switch new prod-config --template production

# 指定模型与生成参数
codex-switch new test-profile --model gpt-4 --temperature 0.5 --max-tokens 4096

# 创建空配置（手动填写）
codex-switch new empty-profile --empty
```

可用选项：
- `-d, --description`：配置描述
- `-t, --template`：模板（basic、advanced、development、production、creative、conservative）
- `-e, --empty`：创建空配置
- `-i, --interactive`：强制交互式配置
- `-m, --model`：AI 模型（gpt-3.5-turbo、gpt-4、gpt-4-turbo、gpt-5 等）
- `--api-key`：OpenAI API Key
- `--base-url`：API Base URL（默认：https://api.openai.com/v1）
- `--max-tokens`：最大 Token（1-4096）
- `--temperature`：创造性（0.0-2.0）
- `--tags`：以逗号分隔的标签

#### `codex-switch use [profile-name]`
切换到指定配置，并实际应用到本机环境。

```bash
# 切换到指定配置
codex-switch use work-env

# 交互式从可用配置中选择
codex-switch use

# 强制交互（显示并默认选中“当前配置”）
codex-switch use -i

# 跳过 VSCode 设置更新
codex-switch use my-profile --skip-vscode
```

切换将会：
- 更新 `~/.codex/auth.json`（API 凭证）
- 更新 `~/.codex/config.toml`（模型与参数）
 - 同步 VSCode 设置（除非使用 `--skip-vscode`）
 - 更新当前激活配置状态
 - 在交互模式（`-i` 或无参）下，选择器会标注并默认选中“当前配置”

#### `codex-switch list`
列出所有配置，支持详细信息。

```bash
# 基本列表
codex-switch list

# 带创建时间与描述等详细信息
codex-switch list --verbose

# 仅显示当前激活配置
codex-switch list --current

# 简写形式
codex-switch ls -v
```

#### `codex-switch current`
显示当前激活配置的信息。

```bash
# 显示当前配置详情
codex-switch current

# 仅显示名称
codex-switch current --name-only

# 显示完整配置内容
codex-switch current --verbose
```

### 配置操作

#### `codex-switch view [profile-name]`
查看配置详情。

```bash
# 查看指定配置
codex-switch view my-profile

# 以 YAML 格式显示
codex-switch view my-profile --yaml

# 仅显示配置部分
codex-switch view my-profile --config-only
```

#### `codex-switch edit [profile-name]`
使用默认编辑器编辑配置。

```bash
# 使用默认编辑器编辑
codex-switch edit my-profile

# 指定编辑器
codex-switch edit my-profile --editor nano
```

#### `codex-switch cp <source> <destination>`
复制一个已有配置或模板，创建一个新配置或模板。

**配置档操作：**
```bash
# 复制配置
codex-switch cp work-env staging

# 目标已存在则强制覆盖
codex-switch cp dev prod --force

# 交互选择源（显示并默认选中"当前配置"）
codex-switch cp -i

# 无参交互（先选源，再输入新名称）
codex-switch cp
```

**模板操作：**
```bash
# 从内置模板复制到自定义模板
codex-switch cp -t default my-custom-template

# 复制模板并使用默认命名（copy-of-{源名}）
codex-switch cp -t default

# 交互式模板选择和命名
codex-switch cp -t

# 强制覆盖已存在的模板
codex-switch cp -t my-template updated-template --force

# 在自定义模板间复制
codex-switch cp -t my-template team-template
```

**模板复制特性：**
- ✅ 从内置模板复制到自定义模板
- ✅ 在自定义模板间复制
- ✅ 交互选择时内置模板标注"(built-in)"
- ✅ 默认目标命名：copy-of-{源名}
- ✅ 内置模板保护（不能覆盖内置模板）
- ✅ `--force` 强制覆盖自定义模板

#### `codex-switch mv <old-name> <new-name>`
重命名已有配置或模板。

**配置档操作：**
```bash
# 重命名
codex-switch mv old-name new-name

# 目标已存在则强制覆盖
codex-switch mv development prod --force

# 交互选择源（显示并默认选中"当前配置"）
codex-switch mv -i

# 无参交互（先选源，再输入新名称）
codex-switch mv
```

**模板操作：**
```bash
# 重命名自定义模板
codex-switch mv -t my-template my-updated-template

# 交互式模板选择（仅显示自定义模板）
codex-switch mv -t

# 交互式选择指定源模板
codex-switch mv -t my-template

# 强制覆盖重命名
codex-switch mv -t old-template existing-name --force
```

**模板重命名特性：**
- ✅ 仅可重命名自定义模板（内置模板受保护）
- ✅ 交互选择仅显示自定义模板
- ✅ 不可重命名为内置模板名称
- ✅ `--force` 强制覆盖已存在的自定义模板
- ✅ YAML 内容的 name 字段自动更新
- ⚠️ **注意**：内置模板（如"default"）无法重命名

#### `codex-switch rm <profile-name>`
删除配置（不可恢复）。

```bash
# 交互确认删除
codex-switch rm old-profile

# 强制删除（跳过确认）
codex-switch rm unused-profile --force

# 无参交互选择（显示并默认选中“当前配置”）
codex-switch rm

# 始终进行确认提示（不强制弹出选择器）
codex-switch rm -i my-profile
```

安全特性：
- 交互确认避免误删
- 删除“当前激活配置”时明确告警
- 删除前提供配置信息
- 提示重要配置的备份建议

### 导入/导出

#### `codex-switch export <profile-name> [output-file]`
将配置导出为可分享格式。

```bash
# 导出为默认文件名（profile-name.cxs）
codex-switch export my-profile

# 导出到指定文件
codex-switch export my-config ~/exports/my-config.cxs

# 导出时包含敏感数据
codex-switch export my-profile --include-secrets

# 以 YAML 格式导出
codex-switch export my-profile config.yaml --format yaml

# 自定义导出（示例）
codex-switch export shared-profile --exclude-secrets --format cxs
```

#### `codex-switch import <file-path> [profile-name]`
从导出文件导入配置。

```bash
# 使用导出时的名称导入
codex-switch import shared-config.cxs

# 指定新名称导入
codex-switch import shared-config.cxs team-config

# 覆盖已有配置
codex-switch import shared-config.cxs existing-name --force

# 冲突时自动重命名
codex-switch import config.cxs --rename
```

### 配置测试

#### `codex-switch test [profile-name]`
测试配置与 API 连通性。

```bash
# 测试当前激活配置
codex-switch test

# 测试指定配置
codex-switch test my-profile

# 详细输出与调试
codex-switch test my-config --verbose

# 测试所有配置
codex-switch test --all

# 自定义超时
codex-switch test my-profile --timeout 60
```

## 🗂️ 配置存储结构

所有配置存放在 `~/.codex-switch/`：

```
~/.codex-switch/
├── profiles/              # 独立配置文件（.yaml）
│   ├── my-config.yaml
│   └── work-config.yaml
├── templates/             # 内置与自定义模板
│   └── default.yaml
├── state.yaml            # 当前激活配置与应用状态
├── config.yaml           # 全局应用设置
└── history.yaml          # 命令与使用历史
```

### 配置文件 Schema

每个配置包含完整的配置项：

```yaml
name: work-environment
description: "Work environment with standard settings"
created_at: 2024-01-15T14:30:00Z
updated_at: 2024-01-15T16:45:00Z
tags:
  - work
  - standard
config:
  # 核心 API 配置
  api_key: "sk-your-api-key-here"
  base_url: "https://api.openai.com/v1"
  model: "gpt-5"
  
  # 生成参数
  max_tokens: 4096
  temperature: 0.8
  top_p: 0.95
  frequency_penalty: 0.1
  presence_penalty: 0.1
  
  # 输出配置
  log_level: "debug"
  output_format: "json"
```

### 工作区集成

```yaml
  # 工作区集成
  workspace_settings:
    editor: "vscode"
    auto_format: true
    syntax_highlighting: true
  
  # 插件配置
  plugin_configuration:
    vscode_config:
      chatgpt.apiBase: "https://api.openai.com/v1"
      chatgpt.config:
        preferred_auth_method: "apikey"
        model: "gpt-4"
        temperature: 0.8
```

### 内置模板

内置默认模板可用于快速创建配置，并支持完整的模板管理：

| 模板 | 适用场景 | 关键特性 |
|------|----------|----------|
| **default** | 通用用途 | 适合常见场景的标准设置 |

#### 模板管理操作

**复制模板：**
- 从内置模板复制创建自定义变体
- 在自定义模板间复制用于不同场景
- 内置模板受保护，不会被覆盖
- 交互选择时显示内置模板标识

**重命名模板：**
- 仅可重命名自定义模板（内置模板受保护）
- 不可重命名为内置模板名称
- YAML 内容自动更新
- 交互选择仅显示自定义模板

**模板保护规则：**
- ✅ 从内置模板（如"default"）复制到自定义名称
- ❌ 重命名内置模板
- ❌ 覆盖内置模板
- ❌ 重命名为内置模板名称  
- ✅ 对自定义模板的所有操作（需确认/强制标志）

## 🎯 使用示例

### 模板管理工作流

```bash
# 从内置模板创建自定义模板
codex-switch cp -t default my-work-template

# 从自定义模板创建配置
codex-switch new work-profile --template my-work-template

# 创建模板的变体
codex-switch cp -t my-work-template my-personal-template
codex-switch cp -t my-work-template team-shared-template

# 重命名模板便于管理
codex-switch mv -t my-personal-template personal-dev-template
codex-switch mv -t team-shared-template team-standard-template

# 交互式模板管理
codex-switch cp -t    # 选择源并输入目标名称
codex-switch mv -t    # 选择自定义模板进行重命名
```

### 基础工作流

```bash
# 新建并使用配置
codex-switch new work-env --template default --interactive
codex-switch use work-env

# 测试配置
codex-switch test work-env --verbose

# 创建一个变体
codex-switch cp work-env personal-env
codex-switch edit personal-env  # 调整设置

# 导出分享
codex-switch export work-env team-config.cxs --exclude-secrets
```

### 多环境管理

```bash
# 创建不同环境的配置
codex-switch new local-dev --template default --model gpt-3.5-turbo
codex-switch new staging --template default --model gpt-4
codex-switch new production --template default --model gpt-4

# 快速切换环境
codex-switch use local-dev    # 本地开发
codex-switch use staging      # 预发测试
codex-switch use production   # 生产部署

# 查看当前环境
codex-switch current --name-only
```

### 团队配置分享

```bash
# 团队负责人导出标准配置
codex-switch export team-standard team-config.cxs --exclude-secrets

# 团队成员导入并个性化
codex-switch import team-config.cxs my-team-config
codex-switch edit my-team-config  # 填写个人 API Key 与偏好
codex-switch use my-team-config
```

### 配置导出与分享

```bash
# 批量导出用于分享
codex-switch list --verbose
codex-switch export profile1 shared/profile1.cxs --include-secrets
codex-switch export profile2 shared/profile2.cxs --include-secrets

# 在新机器上导入
codex-switch init
codex-switch import shared/profile1.cxs
codex-switch import shared/profile2.cxs
codex-switch use profile1
```

## 🔧 进阶配置

### 自定义模板

在 `~/.codex-switch/templates/` 下创建自定义模板：

```yaml
# ~/.codex-switch/templates/my-custom.yaml
name: "custom-template"
description: "My custom configuration template"
config:
  model: "gpt-4"
  temperature: 0.9
  max_tokens: 2048
```

使用自定义模板：
```bash
codex-switch new my-profile --template default
```

### VSCode 集成

切换配置时会自动管理 VSCode 设置：

- 更新 `chatgpt.apiBase`
- 设定 `chatgpt.config`（模型与偏好）
- 选择合适的认证方式
- 兼容工作区级设置

禁用 VSCode 集成：
```bash
codex-switch use my-profile --skip-vscode
```

### 环境变量

通过环境变量设置默认值：

```bash
export CODEX_SWITCH_API_KEY="your-default-api-key"
export CODEX_SWITCH_BASE_URL="https://your-custom-endpoint.com"
export CODEX_SWITCH_MODEL="your-preferred-model"
```

## 🔍 API 参考

### 配置字段

| 字段 | 类型 | 范围/选项 | 说明 | 默认值 |
|------|------|-----------|------|--------|
| `api_key` | string | - | OpenAI API Key | - |
| `base_url` | string | URL | API 端点地址 | https://api.openai.com/v1 |
| `model` | string | 模型名 | AI 模型标识 | gpt-5 |
| `max_tokens` | integer | 1-4096 | 生成的最大 Token 数 | 2048 |
| `temperature` | float | 0.0-2.0 | 创造性/随机性 | 0.7 |
| `top_p` | float | 0.0-1.0 | 核采样参数 | 1.0 |
| `frequency_penalty` | float | -2.0-2.0 | 频率惩罚 | 0.0 |
| `presence_penalty` | float | -2.0-2.0 | 存在惩罚 | 0.0 |
| `log_level` | string | debug/info/warn/error | 日志级别 | info |
| `output_format` | string | json/text | 输出格式 | json |

## 🐛 故障排查

### 常见问题与解决方案

#### 1. 找不到配置
```bash
# 查看可用配置
codex-switch list

# 目录缺失时进行初始化
codex-switch init

# 检查名称拼写
codex-switch list --verbose
```

#### 2. API 连接失败
```bash
# 详细输出测试配置
codex-switch test my-profile --verbose

# 检查 API Key 与地址
codex-switch view my-profile --config-only

# 检查网络连通性
curl -I https://api.openai.com/v1/models
```

#### 3. Web 界面问题
```bash
# 查看端口是否被占用
lsof -i :13500

# 使用其他端口
codex-switch web --port 8080

# 查看 Web 日志
codex-switch web --debug

# 通过不同主机访问
codex-switch web --host 0.0.0.0 --port 13500
```

#### 4. VSCode 集成问题
```bash
# 临时跳过 VSCode 集成
codex-switch use my-profile --skip-vscode

# 手动检查 VSCode 设置
code ~/.vscode/settings.json

# 切换配置后重启 VSCode
```

#### 5. 权限错误
```bash
# 检查目录权限
ls -la ~/.codex-switch/

# 修复权限
chmod 755 ~/.codex-switch/
chmod 644 ~/.codex-switch/*.yaml

# 需要时重新初始化
codex-switch init --force
```

#### 6. 配置损坏
```bash
# 列出所有配置
codex-switch list --verbose

# 从导出文件恢复
codex-switch import exported-file.cxs --force

# 重置为干净状态
rm -rf ~/.codex-switch/
codex-switch init
```

### 调试模式

开启更详细的输出便于定位问题：

```bash
# 完整调试输出
codex-switch test my-profile --verbose --timeout 120

# 查看完整配置
codex-switch view my-profile --yaml

# 检查当前状态
codex-switch current --verbose
```

### 日志分析

查看应用的状态与历史：

```bash
# 查看近期命令历史
cat ~/.codex-switch/history.yaml

# 查看当前应用状态
cat ~/.codex-switch/state.yaml

# 查看某个配置文件
cat ~/.codex-switch/profiles/my-profile.yaml
```

## 🤝 参与贡献

欢迎参与贡献！按以下步骤开始：

### 开发环境

```bash
# 克隆仓库
git clone https://github.com/hobee/codex-switch.git
cd codex-switch

# 安装 Go 依赖
go mod download

# 安装 Node.js 依赖（用于打包）
npm install

# 构建应用
npm run build

# 运行测试
npm test
```

### 构建与测试

```bash
# 当前平台构建
go build -o codex-switch .

# 多平台构建
npm run build

# Go 测试覆盖率
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 测试指定包
go test -v ./internal/config
go test -v ./internal/exporter
go test -v ./internal/importer
```

### 项目结构

```
codex-switch/
├── cmd/                   # CLI 命令实现
│   ├── root.go           # 根命令与版本
│   ├── list.go           # 列表
│   ├── new.go            # 新建
│   ├── use.go            # 切换
│   ├── view.go           # 查看
│   ├── edit.go           # 编辑
│   ├── cp.go, mv.go, rm.go # 配置操作
│   ├── import.go, export.go # 导入/导出
│   ├── test.go           # 配置测试
│   └── init.go           # 初始化
├── internal/             # 内部包
│   ├── config/           # 配置管理
│   ├── templates/        # 模板系统
│   ├── exporter/         # 导出
│   ├── importer/         # 导入
│   ├── tester/           # 测试
│   └── ui/               # 交互与输出
├── scripts/              # 构建与安装脚本
├── main.go               # 入口
├── package.json          # NPM 打包配置
└── go.mod               # Go Module 定义
```

### 贡献指南

1. Fork 本仓库
2. 创建功能分支（`git checkout -b feature/amazing-feature`）
3. 为新功能编写测试
4. 确保测试通过（`go test ./...`）
5. 更新相关文档
6. 提交更改（`git commit -m 'Add amazing feature'`）
7. 推送分支（`git push origin feature/amazing-feature`）
8. 提交 Pull Request

## 📄 许可证

本项目使用 MIT 许可证，详见 [LICENSE](LICENSE)。

## 🙏 致谢

- 借鉴了配置管理工具与 AI 开发流程的优秀实践
- 使用 [Cobra](https://github.com/spf13/cobra) 构建稳定的 CLI 体验
- 使用 [promptui](https://github.com/manifoldco/promptui) 提供交互式提示
- 使用 [color](https://github.com/fatih/color) 提供更好的终端输出
- 使用 [yaml.v3](https://gopkg.in/yaml.v3) 进行配置管理

## 📞 支持

- 📚 文档：[Documentation](https://github.com/hobee/codex-switch#readme)
- 🐛 问题追踪：[Issues](https://github.com/hobee/codex-switch/issues)
- 💬 讨论区：[Discussions](https://github.com/hobee/codex-switch/discussions)
- 📧 邮件支持：support@codex-switch.dev

---

为 AI 开发者社区而作 ❤️
