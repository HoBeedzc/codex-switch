# Codex Switch

[[English README](README.md)] | 中文

一个强大的命令行工具，用于管理多套 Codex 配置档（Profile），并在不同的 AI 编码环境之间无缝切换。

## ✨ 特性

- 🔧 配置档管理：创建、编辑、复制、重命名、删除配置
- 📋 模板系统：内置模板，快速新建配置，支持模板复制和重命名操作
- 🔄 导入/导出：使用 `.cxs` 文件分享配置，可选择排除敏感信息
- 🧪 **配置测试**：综合测试（连通性&认证、模型可用性、端到端）并自动备份/恢复配置
- 📝 交互式 CLI：带提示、校验和颜色输出
- 🌐 Web 界面：在 http://localhost:13500 可视化管理
- 🔒 安全配置：导出时可选择排除敏感数据
- 📊 历史与状态：记录变更历史、使用记录和当前状态
- 🌍 跨平台：支持 macOS、Linux、Windows
- ⚡ 实际变更：直接应用到 `~/.codex/` 配置文件

## 📦 安装

### 使用 npm（推荐）

```bash
npm install -g @hobeeliu/codex-switch
```

### 使用 Go

```bash
go install github.com/HoBeedzc/codex-switch@latest
```

### 从源码安装

```bash
git clone https://github.com/HoBeedzc/codex-switch.git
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

**功能：**
- 可视化创建与编辑配置
- 一键切换配置
- 综合测试（连通性&认证、模型可用性、端到端）
- 支持拖放的导入/导出功能
- 实时预览配置
- 使用分析和健康指标仪表板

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
- `--base-url`：API Base URL（默认：https://api.codex.com/v1）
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

# 强制交互（显示并默认选中"当前配置"）
codex-switch use -i

# 使用空模式（清除所有配置以便 OAuth 登录）
codex-switch use --empty

# 空模式并启动 Codex
codex-switch use -e -l
```

切换将会：
- 更新 `~/.codex/auth.json`（API 凭证）
- 更新 `~/.codex/config.toml`（模型与参数）

**空模式功能：**
- `--empty` 或 `-e`：清除所有 Codex 配置
- 删除 `~/.codex/auth.json` 和 `~/.codex/config.toml` 文件
- 允许在 Codex CLI 中使用 OpenAI OAuth 登录
- 在交互模式中可选择"Empty Mode"选项
- 更新当前激活配置状态
- 在交互模式（`-i` 或无参）下，选择器会标注并默认选中"当前配置"

#### `codex-switch list`
列出配置或模板，可显示详细信息。

```bash
# 基本列表
codex-switch list

# 带创建时间与描述等详细信息
codex-switch list --verbose

# 仅显示当前激活配置
codex-switch list --current

# 简写形式
codex-switch ls -v

# 列出模板（包含内置与自定义）
codex-switch list --template

# 模板详单（包含模型与标签）
codex-switch list -t -v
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

#### `codex-switch view [name]`
查看配置或模板详情。

```bash
# 查看指定配置
codex-switch view my-profile

# 以 YAML 格式显示（原始文件）
codex-switch view my-profile --raw

# 查看模板详情
codex-switch view -t default

# 以 YAML 显示模板内容
codex-switch view -t default --raw

# 交互式选择模板查看
codex-switch view -t -i
```

#### `codex-switch edit [profile-name]`
使用默认编辑器编辑配置。

```bash
# 使用默认编辑器编辑
codex-switch edit my-profile

# 编辑当前活跃配置并立即生效
codex-switch edit --current
codex-switch edit -c

# 指定编辑器
codex-switch edit my-profile --editor nano

# 编辑模板而非配置
codex-switch edit --template my-template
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
全面测试配置，包括 API 连通性、认证、模型可用性和端到端测试。

**测试阶段：**
1. **连通性 & 认证测试**：验证 API 端点和 API 密钥有效性（调用 `GET {BaseURL}/models`）
2. **模型可用性测试**：检查指定模型是否存在（调用 `GET {BaseURL}/models/{model}`，警告级别 - 404 可接受）
3. **端到端测试**：执行真实的 `codex exec "hi"` 验证完整功能

**重要说明：**
- 未配置 API Key：仅执行连通性测试（HEAD 请求到 BaseURL），跳过认证和端到端测试
- 端到端测试需要本地安装 codex CLI（未安装时自动跳过）
- 测试会临时写入 `~/.codex/auth.json` 和 `~/.codex/config.toml`，完成后自动恢复原配置（异常中断可能残留临时配置）

```bash
# 交互式模式 - 选择要测试的配置
codex-switch test

# 测试指定配置
codex-switch test my-profile

# 详细输出，显示命令执行过程和响应内容
codex-switch test my-config --verbose

# 按顺序测试所有配置
codex-switch test --all

# 测试当前激活的配置
codex-switch test --current

# 自定义超时时间（默认：30 秒）
codex-switch test my-profile --timeout 60

# 失败重试机制
codex-switch test my-profile --retry 3      # 失败时重试 3 次
codex-switch test my-profile --retry -1     # 无限重试直到成功
codex-switch test my-profile --retry 0      # 不重试（默认）
```

**特性：**
- 测试期间自动备份和恢复配置
- API 密钥自动脱敏（测试输出中掩码显示；Web API 显示前 8 + 后 4 位；CLI 列表/查看显示前 4 + 后 4 位）
- codex CLI 未安装时优雅处理
- 实时追踪每个测试阶段的耗时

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
  base_url: "https://api.codex.com/v1"
  model: "gpt-5"
  model_reasoning_effort: "medium"
  disable_response_storage: false
  requires_openai_auth: false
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

## 🔍 API 参考

### 配置字段

| 字段 | 类型 | 范围/选项 | 说明 | 默认值 |
|------|------|-----------|------|--------|
| `api_key` | string | - | OpenAI API Key | - |
| `base_url` | string | URL | API 端点地址 | https://api.codex.com/v1 |
| `model` | string | 模型名 | AI 模型标识 | gpt-5 |
| `model_reasoning_effort` | string | low/medium/high | 模型推理强度 | medium |
| `disable_response_storage` | boolean | true/false | 禁用响应存储 | false |
| `requires_openai_auth` | boolean | true/false | 是否需要 OpenAI 认证 | false |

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

# 检查网络连通性（测试使用 HEAD 到 base_url，然后 GET 到 /models）
curl -I https://api.codex.com/v1  # HEAD 请求到 base_url
curl https://api.codex.com/v1/models  # GET 请求用于认证测试

# 注意：某些服务器可能不支持 HEAD 请求
# 如果 HEAD 失败，可尝试 GET 验证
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

#### 4. 权限错误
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
git clone https://github.com/HoBeedzc/codex-switch.git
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

- 📚 文档：[Documentation](https://github.com/HoBeedzc/codex-switch#readme)
- 🐛 问题追踪：[Issues](https://github.com/HoBeedzc/codex-switch/issues)
- 💬 讨论区：[Discussions](https://github.com/HoBeedzc/codex-switch/discussions)
- 📧 邮件支持：[Email:Hobee.Liu@gmail.com](mailto:Hobee.Liu@gmail.com)

---

为 AI 开发者社区而作 ❤️
