# Crush 中文版 🦐🔥

> 一款炫酷的、终端优先的 AI 软件开发助手 — **中文优化版**

Crush 是一个终端优先的 AI 开发助手。这是社区中文版，在原版基础上增加了中文界面和国内 AI 模型支持。

[English README](README.md) | [中文文档](README.zh.md)

## ✨ 特性

- 🤖 **多模型支持** — 支持 OpenAI、Anthropic、Google Gemini、DeepSeek、通义千问、Kimi、智谱 GLM 等
- 💻 **终端原生 TUI** — 使用 Bubble Tea 框架构建的炫酷终端界面
- 🔧 **内置工具链** — 文件编辑、代码搜索、bash 执行、git 操作等
- 📦 **MCP 支持** — 支持 MCP (Model Context Protocol) 服务器扩展
- 🏗️ **LSP 集成** — 自动检测项目语言并配置 LSP 服务器
- 🧠 **项目初始化** — 自动分析项目结构并生成上下文文件
- 🔐 **完善的权限系统** — 精细化控制 AI 可执行的操作

## 🚀 快速开始

### 前提条件

- Go 1.22+
- 一个 AI 模型的 API Key

### 安装

```bash
# 克隆仓库
git clone https://github.com/charmbracelet/crush.git
cd crush

# 编译
go build -o crush .

# 可选：安装到系统路径
sudo mv crush /usr/local/bin/
```

### 初次使用

```bash
# 启动交互式模式
crush

# 运行单次提示
crush run "给我介绍一下这个项目"

# 从标准输入读取
cat main.go | crush run "分析这段代码"
```

首次启动时，Crush 会引导你设置 AI 提供商和模型密钥。

## 🔧 配置国内模型

Crush 通过 OpenAI 兼容接口支持国内主流 AI 模型。详见 [国内模型配置指南](docs/providers.zh.md)。

支持的模型：

| 提供商 | API 接口 | 推荐模型 |
|---------|----------|---------|
| **DeepSeek** | `https://api.deepseek.com/v1` | `deepseek-chat`, `deepseek-reasoner` |
| **通义千问** | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus`, `qwen-max`, `qwen-turbo` |
| **Kimi** | `https://api.moonshot.cn/v1` | `moonshot-v1-128k` |
| **智谱 GLM** | `https://open.bigmodel.cn/api/paas/v4` | `glm-4-plus`, `glm-4-air` |

### 配置示例

在 `crush.json` 中添加：

```json
{
  "providers": {
    "deepseek": {
      "api_key": "$DEEPSEEK_API_KEY",
      "base_url": "https://api.deepseek.com/v1",
      "type": "openai",
      "models": [
        { "id": "deepseek-chat", "name": "DeepSeek V3" },
        { "id": "deepseek-reasoner", "name": "DeepSeek R1", "can_reason": true }
      ]
    }
  },
  "models": {
    "large": { "model": "deepseek-chat", "provider": "deepseek" }
  }
}
```

## 📖 使用方法

### 交互模式

```bash
crush
```

启动后，你会进入一个终端聊天界面，可以直接与 AI 对话。

### 非交互模式

```bash
# 单次提问
crush run "解释一下这个项目的架构"

# 配合管道使用
cat data.json | crush run "分析这些数据并生成报告"

# 重定向输出到文件
crush run "为这个项目生成 README" > README.md

# 继续上一次会话
crush --continue

# 指定会话继续
crush --session {session-id}
```

### 命令行选项

```bash
crush --help            # 显示帮助
crush --debug           # 调试模式
crush --cwd /path       # 指定工作目录
crush --yolo            # 自动接受所有权限
crush -m gpt-4o         # 指定模型
```

### 会话管理

```bash
crush session list      # 列出所有会话
crush session show <id> # 查看会话详情
crush session last      # 查看最近会话
crush session delete <id>  # 删除会话
crush session rename <id> <title>  # 重命名会话
```

### 提供商与模型

```bash
crush models            # 列出所有可用模型
crush login             # 登录 Hyper
crush login copilot     # 登录 GitHub Copilot
crush logout            # 注销
crush update-providers  # 更新提供商列表
```

### 其他命令

```bash
crush dirs              # 显示配置和数据目录
crush projects          # 列出项目目录
crush logs              # 查看日志
crush stats             # 使用统计
crush server            # 启动 Crush 服务器
```

## 📋 crush.json 配置

Crush 使用 JSON 配置文件。可以通过 TUI 界面设置，也可以直接编辑配置文件。

### 配置优先级

1. `.crush.json` (项目本地，隐藏)
2. `crush.json` (项目本地)
3. `$HOME/.config/crush/crush.json` (全局)

### 常用配置项

```jsonc
{
  "$schema": "https://charm.land/crush.json",
  "models": {
    "large": { "model": "...", "provider": "..." },
    "small": { "model": "...", "provider": "..." }
  },
  "providers": {
    "provider-name": {
      "api_key": "$API_KEY_ENV",
      "base_url": "https://api.example.com/v1",
      "type": "openai",
      "models": [...]
    }
  },
  "mcp": {
    "server-name": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "."],
      "type": "stdio"
    }
  },
  "options": {
    "context_paths": ["AGENTS.md", "CLAUDE.md"]
  }
}
```

## 🛠️ 内置技能

Crush 内置了以下技能（Skills），AI 可以自动调用：

- **crush-config** — Crush 配置帮助
- **crush-hooks** — 编写、配置和调试钩子
- **jq** — JSON 处理工具

## 🔄 故障排除

### 中文显示问题

如果终端中文字符显示异常：

1. 确保终端支持 UTF-8 编码
2. 安装中文字体（如 Noto Sans CJK）
3. 设置 `LANG=zh_CN.UTF-8`

### API 连接问题

```bash
# 测试 API 连接
curl https://api.deepseek.com/v1/models \
  -H "Authorization: Bearer $DEEPSEEK_API_KEY"
```

## 📝 致谢

- [Charmbracelet / Crush](https://github.com/charmbracelet/crush) — 原版项目
- 所有贡献者和支持者

## 📄 许可

MIT License - 详见 [LICENSE.md](LICENSE.md)
