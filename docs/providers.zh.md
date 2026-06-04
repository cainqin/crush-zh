# 国内 AI 模型提供商配置指南

Crush 支持通过 OpenAI 兼容接口对接国内主流 AI 模型提供商。以下是通过 `crush.json` 配置各国内模型的方法。

## 快速开始

创建或编辑 `~/.config/crush/crush.json`（全局配置）或项目目录下的 `crush.json`（项目配置），添加以下内容：

### DeepSeek（深度求索）

```json
{
  "providers": {
    "deepseek": {
      "name": "DeepSeek",
      "api_key": "$DEEPSEEK_API_KEY",
      "base_url": "https://api.deepseek.com/v1",
      "type": "openai",
      "models": [
        {
          "id": "deepseek-chat",
          "name": "DeepSeek V3",
          "context_window": 65536,
          "default_max_tokens": 8192
        },
        {
          "id": "deepseek-reasoner",
          "name": "DeepSeek R1",
          "context_window": 65536,
          "default_max_tokens": 8192,
          "can_reason": true
        }
      ]
    }
  }
}
```

### 通义千问（阿里云 Qwen）

```json
{
  "providers": {
    "qwen": {
      "name": "通义千问",
      "api_key": "$QWEN_API_KEY",
      "base_url": "https://dashscope.aliyuncs.com/compatible-mode/v1",
      "type": "openai",
      "models": [
        {
          "id": "qwen-plus",
          "name": "Qwen Plus",
          "context_window": 131072,
          "default_max_tokens": 8192
        },
        {
          "id": "qwen-max",
          "name": "Qwen Max",
          "context_window": 32768,
          "default_max_tokens": 8192
        },
        {
          "id": "qwen-turbo",
          "name": "Qwen Turbo",
          "context_window": 1048576,
          "default_max_tokens": 8192
        }
      ]
    }
  }
}
```

### Kimi（月之暗面 Moonshot）

```json
{
  "providers": {
    "kimi": {
      "name": "Kimi",
      "api_key": "$KIMI_API_KEY",
      "base_url": "https://api.moonshot.cn/v1",
      "type": "openai",
      "models": [
        {
          "id": "moonshot-v1-8k",
          "name": "Kimi 8K",
          "context_window": 8192
        },
        {
          "id": "moonshot-v1-32k",
          "name": "Kimi 32K",
          "context_window": 32768
        },
        {
          "id": "moonshot-v1-128k",
          "name": "Kimi 128K",
          "context_window": 131072
        }
      ]
    }
  }
}
```

### 智谱 GLM

```json
{
  "providers": {
    "zhipu": {
      "name": "智谱 GLM",
      "api_key": "$ZHIPU_API_KEY",
      "base_url": "https://open.bigmodel.cn/api/paas/v4",
      "type": "openai",
      "models": [
        {
          "id": "glm-4-plus",
          "name": "GLM-4 Plus",
          "context_window": 131072,
          "default_max_tokens": 4096
        },
        {
          "id": "glm-4-air",
          "name": "GLM-4 Air",
          "context_window": 131072,
          "default_max_tokens": 4096
        },
        {
          "id": "glm-4-flash",
          "name": "GLM-4 Flash",
          "context_window": 131072,
          "default_max_tokens": 4096
        }
      ]
    }
  }
}
```

## 完整配置示例

将所有国内模型配置整合到一起的完整示例：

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
      "name": "DeepSeek",
      "api_key": "$DEEPSEEK_API_KEY",
      "base_url": "https://api.deepseek.com/v1",
      "type": "openai",
      "models": [
        {
          "id": "deepseek-chat",
          "name": "DeepSeek V3",
          "context_window": 65536,
          "default_max_tokens": 8192
        },
        {
          "id": "deepseek-reasoner",
          "name": "DeepSeek R1",
          "context_window": 65536,
          "default_max_tokens": 8192,
          "can_reason": true
        }
      ]
    },
    "qwen": {
      "name": "通义千问",
      "api_key": "$QWEN_API_KEY",
      "base_url": "https://dashscope.aliyuncs.com/compatible-mode/v1",
      "type": "openai",
      "models": [
        {
          "id": "qwen-plus",
          "name": "Qwen Plus",
          "context_window": 131072,
          "default_max_tokens": 8192
        },
        {
          "id": "qwen-max",
          "name": "Qwen Max",
          "context_window": 32768,
          "default_max_tokens": 8192
        },
        {
          "id": "qwen-turbo",
          "name": "Qwen Turbo",
          "context_window": 1048576,
          "default_max_tokens": 8192
        }
      ]
    },
    "kimi": {
      "name": "Kimi",
      "api_key": "$KIMI_API_KEY",
      "base_url": "https://api.moonshot.cn/v1",
      "type": "openai",
      "models": [
        {
          "id": "moonshot-v1-8k",
          "name": "Kimi 8K",
          "context_window": 8192
        },
        {
          "id": "moonshot-v1-32k",
          "name": "Kimi 32K",
          "context_window": 32768
        },
        {
          "id": "moonshot-v1-128k",
          "name": "Kimi 128K",
          "context_window": 131072
        }
      ]
    },
    "zhipu": {
      "name": "智谱 GLM",
      "api_key": "$ZHIPU_API_KEY",
      "base_url": "https://open.bigmodel.cn/api/paas/v4",
      "type": "openai",
      "models": [
        {
          "id": "glm-4-plus",
          "name": "GLM-4 Plus",
          "context_window": 131072,
          "default_max_tokens": 4096
        },
        {
          "id": "glm-4-air",
          "name": "GLM-4 Air",
          "context_window": 131072,
          "default_max_tokens": 4096
        },
        {
          "id": "glm-4-flash",
          "name": "GLM-4 Flash",
          "context_window": 131072,
          "default_max_tokens": 4096
        }
      ]
    }
  }
}
```

## 环境变量设置

在 `~/.bashrc` 或 `~/.zshrc` 中添加：

```bash
# DeepSeek API Key
export DEEPSEEK_API_KEY="sk-your-deepseek-api-key"

# 通义千问 API Key
export QWEN_API_KEY="sk-your-qwen-api-key"

# Kimi API Key
export KIMI_API_KEY="sk-your-kimi-api-key"

# 智谱 API Key
export ZHIPU_API_KEY="your-zhipu-api-key"
```

然后执行 `source ~/.bashrc` 使配置生效。

## 选择模型为默认

启动 Crush 后，按 `Ctrl+P` 打开命令面板，选择"切换模型"，然后从列表中选择你配置的国内模型即可。

也可以在 `crush.json` 中直接指定默认模型：

```json
{
  "models": {
    "large": {
      "model": "deepseek-chat",
      "provider": "deepseek"
    },
    "small": {
      "model": "qwen-turbo",
      "provider": "qwen"
    }
  }
}
```

`large` 用于复杂任务（代码生成、深度分析），`small` 用于简单任务（文件查看、git 操作等）。
