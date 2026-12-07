# Gowin

[English](README.md) | **简体中文**

一个轻量级、单二进制的 AI Agent 工作台：连接任意模型对话、让模型真正调用工具、记住你、检索你自己的 Markdown 知识库、加载技能与插件，还能把任务拆分给并行子智能体——全部集成在一个内嵌 Web GUI 中，**零第三方依赖**。

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![平台](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)]()
[![依赖](https://img.shields.io/badge/dependencies-none-brightgreen)]()
[![许可证](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

---

## 目录

- [Gowin 是什么](#gowin-是什么)
- [功能特性](#功能特性)
- [快速开始](#快速开始)
- [从源码构建](#从源码构建)
- [配置](#配置)
- [使用指南](#使用指南)
  - [1. 添加提供商 Key](#1-添加提供商-key)
  - [2. 选择模型](#2-选择模型)
  - [3. 对话、附件与思考](#3-对话附件与思考)
  - [4. 内置工具](#4-内置工具)
  - [5. 技能（`@`）](#5-技能)
  - [6. 蜂群（`/swarm`）](#6-蜂群swarm)
  - [7. 排队提示词与立即引导](#7-排队提示词与立即引导)
  - [8. 记忆](#8-记忆)
  - [9. 知识库](#9-知识库)
  - [10. 插件](#10-插件)
  - [11. 分支与历史](#11-分支与历史)
- [文件与数据布局](#文件与数据布局)
- [扩展点](#扩展点)
- [安全说明](#安全说明)
- [常见问题](#常见问题)
- [参与贡献](#参与贡献)
- [许可证](#许可证)

---

## Gowin 是什么

Gowin 是一个**本地优先的 AI Agent 运行时**。它在你的机器上启动一个小型 Go 服务器（`127.0.0.1:8787`）并提供浏览器界面。你带上自己的 API Key 连接任意 OpenAI 兼容或 Anthropic 模型；Gowin 则给模型装上"手"：

- 在你机器上读写文件、执行 Shell 命令；
- 联网搜索；
- 跨会话记住关于你的稳定事实；
- 基于你自己的 Markdown 知识库（Obsidian 笔记等）回答；
- 遵循可复用的技能指令；
- 把大任务拆分给并行子智能体。

服务器、HTML/CSS/JS、代码高亮、数学公式渲染——全部嵌入同一个可执行文件。状态是启动目录下的纯 JSON/Markdown 文件。不需要 Node、Python、数据库或 Docker。

## 功能特性

**模型与提供商**

- 支持 OpenAI 兼容协议与 Anthropic 原生协议。
- 内置 **22 个提供商预设**：DeepSeek、OpenAI、Anthropic、Google Gemini、OpenRouter、Groq、Mistral、xAI、Together、Cerebras、Perplexity、DeepInfra、Fireworks、SiliconFlow、MiniMax、Novita、阿里通义千问、Moonshot Kimi、智谱 GLM、Ollama、LM Studio、vLLM——外加 **Custom** 接入任意端点（含自建服务）。
- **多 API Key 管理**：一个列表保存所有 Key，一键切换当前使用的 Key。
- **模型发现**：按当前 Key 调用提供商 `/models` 接口拉取可选模型；每个 Key 记住自己上次使用的模型。
- 每条消息可调思考等级（低/中/高），流式回复。

**Agent 与工具**

- 流式 Agent 循环，支持工具调用（每轮最多 24 次工具往返）。
- 内置工具：文件读/写/列目录、原生 Shell（`run_shell`）、`run_cmd`、PowerShell（`run_powershell`）、`web_fetch`、`web_search`（可开关）、`save_memory`。
- **自定义工具**：用 JSON 定义 Shell 工具（`tools.json` 或界面中编辑），支持 `{{arg}}` 模板、跨平台 Shell。
- 跨平台命令执行：Windows 用 `cmd.exe`，macOS/Linux 用 `sh`，PowerShell 缺失时回退 `pwsh`。

**记忆与知识**

- 记忆持久化在 `memory.md`；每轮只注入最相关的条目（相关性评分、条数上限）——上下文紧凑、避免污染。
- **知识库**：导入 Markdown 文件夹、单个 `.md` 文件，或 `.zip` / `.tar.gz` 压缩包。每个知识库有一份索引；提问先过总索引，命中则**询问后才注入**；也可用 `问题 |知识库名` 强制指定。

**扩展能力**

两套彼此独立的扩展机制——区别详见 [PLUGINS.md](PLUGINS.md)：

- **插件**——扩展 **Gowin 本身**，面向社区开发者（类似 DSH 插件）。插件通过
  `plugins/<名称>/plugin.json` 贡献新工具和/或内置技能；每个已安装插件在左侧
  **🔌 插件** 面板中带开关，可随时启停。
- **技能**（`@名称`）——给 **AI** 的指令集，存放在 `skills/`。在输入框用
  `@名称` 调用；在左侧 **🧩 技能** 面板管理。

**工作流与界面**

- **蜂群模式**（`/swarm`）：规划 → 并行工人 → 监控补救 → 验收汇总，每个工人的实时活动可视化。
- **排队提示词**：Agent 工作期间新提示词暂存在输入框上方——可编辑、删除，或**立即引导**（取代当前任务）。
- **会话树**：从任意消息分叉、切换分支、删除子树；右键会话可重命名。
- 右侧会话总览，可跳转到任意轮次。
- Markdown 渲染：标题、表格、代码块（语法高亮 + 复制按钮）、KaTeX 数学公式、安全链接处理。
- 附件：图片（多模态）与文本文件，支持 `＋` 按钮或拖拽。
- 完整多语言：English / 简体中文 / 繁體中文 / 日本語（助手优先用界面语言回复）。
- Apple 风格界面，支持明暗主题。

## 快速开始

Gowin 为各平台提供单文件可执行程序，无需安装。

| 平台 | 文件 |
| --- | --- |
| Windows x64 | `gowin.exe` |
| Linux x86_64 | `gowin-linux-amd64` |
| Linux ARM64 | `gowin-linux-arm64` |
| macOS Apple Silicon | `gowin-darwin-arm64` |
| macOS Intel | `gowin-darwin-amd64` |

请在**你希望 Gowin 工作的目录**中启动（该目录将成为它的状态目录）：

**Windows**

```powershell
.\gowin.exe
```

**macOS**（Apple Silicon 为例，Intel 用 `gowin-darwin-amd64`）

```bash
chmod +x gowin-darwin-arm64
./gowin-darwin-arm64
```

若首次启动被 Gatekeeper 拦截（"无法验证开发者"）：右键文件 → **打开**，或执行：

```bash
xattr -d com.apple.quarantine ./gowin-darwin-arm64
```

**Linux**

```bash
chmod +x gowin-linux-amd64
./gowin-linux-amd64
```

无桌面环境（服务器）：加 `-no-browser` 启动，然后在任意浏览器访问打印出的地址：

```bash
./gowin-linux-amd64 -no-browser
# -> http://127.0.0.1:8787/
# 局域网访问：./gowin-linux-amd64 -no-browser -addr 0.0.0.0:8787
```

首次启动后打开 **Settings → Provider** 添加 API Key、选择模型即可开始对话。`Ctrl+C` 停止。

### 命令行参数

| 参数 | 默认值 | 含义 |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8787` | 监听地址 |
| `-config` | `gowin.json` | 配置文件 |
| `-data` | `gowin-data.json` | 会话存储 |
| `-tools` | `tools.json` | 自定义工具文件 |
| `-skills` | `skills` | 技能目录 |
| `-plugins` | `plugins` | 插件目录 |
| `-memory` | `memory.md` | 记忆文件 |
| `-kb` | `knowledge` | 知识库目录 |
| `-log` | `gowin.log` | 日志文件 |
| `-workdir` | `.` | 工具工作目录 |
| `-no-browser` | `false` | 不自动打开浏览器 |

## 从源码构建

需要 **Go 1.27+**（仅标准库，无外部依赖）。

```bash
git clone <your-repo-url> && cd gowin
go build -o gowin .
```

交叉编译（纯 Go，无 CGO）：

```bash
GOOS=linux  GOARCH=amd64 go build -o gowin-linux-amd64 .
GOOS=linux  GOARCH=arm64 go build -o gowin-linux-arm64 .
GOOS=darwin GOARCH=arm64 go build -o gowin-darwin-arm64 .
GOOS=darwin GOARCH=amd64 go build -o gowin-darwin-amd64 .
GOOS=windows GOARCH=amd64 go build -o gowin.exe .
```

运行测试：

```bash
go test ./...
```

## 配置

全部可在界面 **Settings** 中修改，保存在 `gowin.json`：

| 字段 | 含义 |
| --- | --- |
| `provider` / `protocol` / `base_url` / `model` | 当前使用的端点 |
| `api_key` | 当前 Key（与 Key 列表保持同步） |
| `keys` | 保存的 Key 列表：`{name, provider, protocol, base_url, api_key, model}` |
| `active_key` | 当前选中的 Key 名称 |
| `max_tokens` | 最大输出 token 数（默认 32768） |
| `system_prompt` | 可编辑的系统提示词 |
| `reasoning_effort` | `low` / `medium` / `high` |
| `language` | 界面语言：`en`、`zh-CN`、`zh-TW`、`ja` |
| `memory_enabled` / `memory_max` | 记忆注入开关与条数上限 |
| `kb_ask` | 使用知识库前先询问 |
| `search_enabled` | 是否提供 `web_search` 工具 |
| `swarm_workers` / `swarm_timeout` | 蜂群并发数与单工人超时 |

环境变量覆盖（最高优先级）：`LLM_API_KEY`、`LLM_BASE_URL`、`LLM_MODEL`、`LLM_PROTOCOL`。

## 使用指南

### 1. 添加提供商 Key

**Settings → Provider → Add a provider key**：

1. 给 Key 起个名字（如 `deepseek-work`）；
2. 选择预设（OpenRouter、Groq、Ollama……）或 **Custom** 接入任意 OpenAI 兼容端点（Base URL 会自动填充）；
3. 粘贴 API Key（本地服务无需鉴权可留空）；
4. 点 **Fetch models** 拉取该提供商的模型列表，选择默认模型；
5. **Save** 后，Key 出现在 **API Keys** 列表；点 **Use** 设为当前使用（显示"使用中"），不需要的 Key 可删除。

### 2. 选择模型

输入框旁的模型下拉框显示当前 Key 拉取到的模型列表（拉取失败则回退预设建议）。切换 Key 会自动恢复该 Key 上次使用的模型。选 **Custom…** 可手输任意模型 ID。

### 3. 对话、附件与思考

- **Enter** 发送，**Shift+Enter** 换行。
- **＋** 可添加图片（以多模态内容发送）或文本文件；也可直接拖拽到窗口任意位置。
- **Think** 开关控制是否显示推理过程；等级下拉（低/中/高）控制发送给模型的推理强度。
- 回复流式渲染，支持 Markdown（表格、代码、公式）。

### 4. 内置工具

| 工具 | 作用 |
| --- | --- |
| `read_file` / `write_file` / `list_dir` | 在工作目录（或绝对路径）读写文件、列目录 |
| `run_shell` | 原生 Shell：Windows 用 `cmd.exe`，macOS/Linux 用 `sh` |
| `run_cmd` | 同 `run_shell`（保留兼容） |
| `run_powershell` | Windows PowerShell，其他平台用 `pwsh` |
| `web_fetch` | 抓取 HTTP(S) 网页文本 |
| `web_search` | DuckDuckGo 搜索（前 8 条），可在设置中关闭 |
| `save_memory` | 保存一条持久记忆 |

工具返回内容上限 1 MB，避免撑爆上下文。

### 5. 技能

技能是给 **AI** 的 Markdown 指令集，存放在 `skills/`（`SKILL.md` 带一小段
frontmatter）。在输入框输入 **`@`** 会自动补全技能名；选中后该技能的指令会注入
当轮系统提示词。左侧 **🧩 技能** 面板可新建、编辑、删除技能。（技能不是 Gowin
的扩展——那属于[插件](#10-插件)。）

### 6. 蜂群（`/swarm`）

在消息前加 `/swarm` 即以蜂群模式执行：

1. 规划器把任务拆成多个可并行子任务；
2. 工人以隔离上下文并发执行；
3. 监控器补救卡住的工人；
4. 验收智能体汇总并补齐缺失。

每个工人的实时思考/工具活动按卡片展示（可展开）。并发数与超时在 **Settings → General** 调整。

### 7. 排队提示词与立即引导

Agent 工作期间再次发送提示词，不会丢失，而是暂存在输入框上方的队列中。每条可：

- **编辑**（✎，取回输入框修改）；
- **删除**（✕）；
- **立即引导**——取消当前任务并立即发送该提示词（被取代的运行不会写入会话）。

当前任务完成后，队列中的下一条会自动发送。

### 8. 记忆

模型可通过 `save_memory` 保存稳定事实（当你让它"记住…"，或它学到你的稳定偏好时）。每轮只注入最相关的条目，条数上限由 `memory_max` 控制（默认 5）；**Settings → Preference** 中的开关可整体关闭注入。

`memory.md` 格式（每行一条）：

```markdown
- [偏好] 用户喜欢简洁的回复
- [事实] 项目是一个本地 AI 助手工作台
- [教训] Windows 下命令输出要处理 GBK 编码
```

也可在 Settings → Preference 中直接查看/编辑。

### 9. 知识库

打开左侧 **📚 Knowledge** 面板：

- **导入**：输入本地文件夹路径（递归复制其中的 Markdown），或**拖拽** `.md` 文件 / `.zip` / `.tar.gz` 压缩包——自动建目录、自动解压；
- 每个知识库生成索引 `knowledge/<名称>/index.md`：可手写，也可点一次 **AI generate index** 自动生成，随时可编辑；
- 同一面板可删除知识库。

**助手如何使用**：每个问题先与「所有知识库索引」比对；若某个库可能相关，助手会先问"是否使用知识库 X？"——确认后才注入索引与相关文档。想跳过询问，可在消息末尾追加库名强制指定：

```
构建怎么配置？ |my-kb
```

索引格式：

```markdown
# 索引: <名称>
> 摘要: 一句话概括本知识库

## 主题
- **<主题名>** — 关键词: k1, k2, k3
  - 适用问题: 什么问题可以查这里
  - 文档: docs/a.md, docs/b.md
```

可在 Settings → Preference 关闭"使用知识库前先询问"。

### 10. 插件

插件是扩展 **Gowin 本身** 的机制——面向社区的扩展面，类似 DeepSeek Harness
（DSH）插件。插件存放在 `plugins/<名称>/plugin.json`，可贡献新工具（模型可调用的
能力）和/或内置技能。

已安装插件列在左侧 **🔌 插件** 面板，每个带一个开关，可即时启停（状态保存在
`plugins-state.json`）。清单 schema、工具 schema、插件与技能的区别及扩展点详见
[PLUGINS.md](PLUGINS.md)。

### 11. 分支与历史

会话是树形结构。悬停消息点 **⤴ branch here** 即可从此分叉；用 ◀ ▶ 切换分支；同一处可删除该消息及其子树。右键侧栏会话可重命名。右侧总览列出各轮次并可跳转。

## 文件与数据布局

以下文件都生成在你启动 Gowin 的目录：

| 路径 | 用途 |
| --- | --- |
| `gowin.json` | 配置（含 API Key，请勿外传） |
| `gowin-data.json` | 会话数据（树结构） |
| `gowin.log` | 请求/Agent 日志 |
| `memory.md` | 持久记忆 |
| `knowledge/<名称>/` | 知识库：`docs/**/*.md` + `index.md` |
| `skills/<名称>/SKILL.md` | 技能 |
| `plugins/<名称>/plugin.json` | 插件 |
| `plugins-state.json` | 插件启停状态 |
| `tools.json` | 自定义工具 |

## 扩展点

- **插件** — 扩展 Gowin 本身（工具 + 内置技能）于一个清单，可开关；面向社区的扩展面；
- **技能** — 给 AI 的 Markdown 指令，`@` 调用；
- **自定义工具** — 独立的 Shell 模板 JSON 工具定义；
- **HTTP API** — 本地 JSON 接口（`/api/config`、`/api/keys`、`/api/plugins`、`/api/kb`、`/api/memory`、`/api/conversations`、`/api/skills`、`/api/tools` 等）。

schema 与插件/技能的区别详见 [PLUGINS.md](PLUGINS.md)。

## 安全说明

- Gowin 默认只监听 **localhost**。修改 `-addr` 会将服务暴露到网络——它没有鉴权层，仅在可信网络中这样做。
- Shell 工具以**你的用户权限**运行，请留意模型执行了什么。
- `gowin.json` 以明文保存 API Key（应用会设为 `0600` 权限）。请勿将其提交到版本库或打包外发。
- `web_fetch` 仅允许 `http://` 与 `https://` 链接。

## 常见问题

| 现象 | 处理 |
| --- | --- |
| 浏览器没有自动打开 | 手动访问 `http://127.0.0.1:8787/`；无桌面环境请用 `-no-browser` |
| 提示 "streaming unsupported" | 代理缓冲了 SSE，改用直连地址 |
| 端口被占用 | `-addr 127.0.0.1:8788`（或任意空闲端口） |
| macOS 提示"无法验证开发者" | 右键 → 打开，或 `xattr -d com.apple.quarantine <文件>` |
| Linux 提示 `Permission denied` | `chmod +x gowin-linux-amd64` |
| 模型列表为空 | 检查 Key 与 Base URL，重新点 **Fetch models**；也可用 Custom… 手输模型 ID |
| Windows 命令输出乱码 | Gowin 会自动解码 GBK；若工具输出二进制内容，改用 `web_fetch`/文件方式 |
| 工具结果看起来被截断 | 工具返回上限 1 MB，用于保护上下文 |
| 「AI 生成索引」一直转圈 / 对话一直不结束（第三方中转） | 中转返回 200 后只发错误对象或干脆不再发数据；现在会在数秒内带着服务商的原始报错中止，按提示检查 Base URL、Key 和模型 |

## 参与贡献

欢迎提交 Issue 与 Pull Request。提交前请运行 `go vet ./...` 与 `go test ./...`。

## 许可证

[MIT](LICENSE)
