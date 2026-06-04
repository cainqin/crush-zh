# Crush 中文使用指南

> Crush 使用教程 — 从入门到精通

## 目录

1. [安装与配置](#安装与配置)
2. [交互模式](#交互模式)
3. [非交互模式](#非交互模式)
4. [会话管理](#会话管理)
5. [配置详解](#配置详解)
6. [高级用法](#高级用法)
7. [常见问题](#常见问题)

## 安装与配置

### 编译安装

```bash
# 从源码编译
git clone https://github.com/charmbracelet/crush.git
cd crush
go build -o crush .
sudo mv crush /usr/local/bin/
```

### 首次启动

```bash
crush
```

首次启动时，Crush 会引导你完成以下步骤：

1. **选择 AI 提供商** — 选择你要使用的 AI 模型提供商
2. **输入 API 密钥** — 输入你的 API 密钥
3. **选择模型** — 为大任务和小任务分别选择模型
4. **项目初始化** — 选择是否初始化当前项目

### 配置国内模型

参考 [国内模型配置指南](providers.zh.md) 配置 DeepSeek、通义千问、Kimi 或智谱 GLM。

## 交互模式

启动后进入交互式聊天界面：

```bash
crush
```

### 常用快捷键

| 快捷键 | 功能 |
|--------|------|
| `Ctrl+P` | 打开命令面板 |
| `Ctrl+N` | 新建会话 |
| `Ctrl+S` | 切换侧边栏 |
| `Ctrl+Q` | 退出应用 |
| `Tab` | 切换焦点（输入框/结果区） |
| `↑/↓` | 浏览历史/选择 |
| `Ctrl+Y` | 确认选择 |
| `Esc` | 取消/关闭 |

### 命令面板

按 `Ctrl+P` 打开命令面板，可以快速执行：

- **切换模型** — 切换 AI 模型
- **切换大纲** — 切换界面布局
- **切换侧边栏** — 显示/隐藏侧边栏
- **修改密钥** — 修改当前提供商的 API 密钥

## 非交互模式

### 基本用法

```bash
# 单次提问
crush run "介绍一下这个项目的代码结构"

# 从文件输入
cat main.go | crush run "解释这段代码"

# 输出到文件
crush run "生成一个 Makefile" > Makefile

# 指定模型
crush run -m deepseek-chat "分析性能瓶颈"
```

### 高级选项

```bash
# 静默模式（隐藏加载动画）
crush run --quiet "..."

# 详细模式（显示日志）
crush run --verbose "..."

# 指定大模型/小模型
crush run -m gpt-4o --small-model gpt-4o-mini "..."

# 继续之前的会话
crush run --continue "根据上次的结果继续优化"

# 指定继续特定会话
crush run --session abc123 "接着上次的讨论"
```

## 会话管理

```bash
# 列出会话
crush session list
# 或
crush session ls

# 列出会话（JSON 格式，便于脚本处理）
crush session list --json

# 查看会话详情
crush session show <id>

# 查看最近会话
crush session last

# 删除会话
crush session delete <id>

# 重命名会话
crush session rename <id> "新标题"

# 继续指定会话（启动 TUI）
crush --session <id>

# 继续最近会话
crush --continue
```

## 配置详解

### 配置文件位置

- 全局配置：`~/.config/crush/crush.json`
- 全局数据：`~/.local/share/crush/`
- 项目配置：`./crush.json` 或 `./.crush.json`

### 完整配置示例

```json
{
  "$schema": "https://charm.land/crush.json",
  "models": {
    "large": {
      "model": "deepseek-chat",
      "provider": "deepseek"
    },
    "small": {
      "model": "qwen-turbo",
      "provider": "qwen"
    }
  },
  "providers": {
    "deepseek": {
      "api_key": "$DEEPSEEK_API_KEY",
      "base_url": "https://api.deepseek.com/v1",
      "type": "openai",
      "models": [
        {
          "id": "deepseek-chat",
          "name": "DeepSeek V3",
          "context_window": 65536
        }
      ]
    }
  },
  "mcp": {
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "."],
      "type": "stdio"
    }
  },
  "options": {
    "context_paths": ["AGENTS.md", "CLAUDE.md", "README.md"],
    "data_directory": ".crush"
  }
}
```

### 常用配置项

#### `providers` — AI 提供商

| 字段 | 说明 | 示例 |
|------|------|------|
| `api_key` | API 密钥（支持环境变量） | `$OPENAI_API_KEY` |
| `base_url` | API 接口地址 | `https://api.deepseek.com/v1` |
| `type` | 提供商类型 | `openai`, `anthropic`, `gemini` |
| `models` | 可用模型列表 | 见上 |

#### `models` — 默认模型选择

| 字段 | 说明 |
|------|------|
| `large` | 大型任务（编码、分析）使用的模型 |
| `small` | 小型任务（查看文件、shell）使用的模型 |

#### `mcp` — MCP 服务器

| 字段 | 说明 |
|------|------|
| `command` | 启动命令 |
| `args` | 命令行参数 |
| `type` | 连接类型（`stdio`/`sse`/`http`） |
| `disabled_tools` | 禁用某些工具 |
| `timeout` | 超时时间（秒） |

#### `options` — 全局选项

| 字段 | 说明 |
|------|------|
| `context_paths` | 上下文文件路径列表 |
| `skills_paths` | 技能目录路径列表 |
| `data_directory` | 数据目录 |
| `disable_provider_auto_update` | 禁用提供商自动更新 |
| `disable_metrics` | 禁用指标上报 |
| `debug` | 调试模式 |

## 高级用法

### 使用 MCP 服务器

MCP (Model Context Protocol) 允许 AI 访问外部工具和数据源：

```json
{
  "mcp": {
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"],
      "env": {
        "GITHUB_TOKEN": "$GITHUB_TOKEN"
      }
    }
  }
}
```

### LSP 配置

Crush 会自动检测项目语言并配置 LSP：

```json
{
  "lsp": {
    "gopls": {
      "command": "gopls",
      "filetypes": ["go"],
      "root_markers": ["go.mod"]
    },
    "typescript": {
      "command": "typescript-language-server",
      "args": ["--stdio"],
      "filetypes": ["ts", "tsx", "js", "jsx"],
      "root_markers": ["package.json", "tsconfig.json"]
    }
  }
}
```

### Hooks（钩子）

钩子可以在工具执行前后自动执行自定义脚本：

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "^bash$",
        "command": "./hooks/check-command.sh",
        "timeout": 10
      }
    ]
  }
}
```

## 常见问题

### Q: 如何获取 API Key？

- **DeepSeek**：访问 platform.deepseek.com 注册获取
- **通义千问**：访问 dashscope.aliyun.com 注册获取
- **Kimi**：访问 platform.moonshot.cn 注册获取
- **智谱 GLM**：访问 open.bigmodel.cn 注册获取

### Q: 终端中文显示乱码？

确保终端支持 UTF-8，并安装中文字体：

```bash
# Ubuntu/Debian
sudo apt install fonts-noto-cjk

# macOS
# 在 Terminal.app 设置中选择"使用 UTF-8"
```

### Q: 如何重置所有配置？

```bash
rm -rf ~/.config/crush ~/.local/share/crush
```

### Q: 如何卸载 Crush？

```bash
# 删除二进制文件
sudo rm /usr/local/bin/crush

# 删除配置和数据
rm -rf ~/.config/crush ~/.local/share/crush
```

### Q: 支持的模型类型有哪些？

Crush 支持以下模型类型：

- `openai` — OpenAI 及其兼容接口（DeepSeek、通义千问、Kimi、智谱等）
- `anthropic` — Anthropic Claude
- `gemini` — Google Gemini
- `azure` — Azure OpenAI
- `vertexai` — Google Vertex AI

---

> 更多信息请查看 [README.zh.md](../README.zh.md) 或 [国内模型配置指南](providers.zh.md)
