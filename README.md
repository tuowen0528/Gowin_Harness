# Gowin

**English** | [简体中文](README.zh-CN.md)

A lightweight, single-binary AI agent workbench: chat with any model, let it
call real tools, remember things, search your own markdown knowledge bases,
load skills & plugins, and split work across parallel sub-agents — all in one
embedded web GUI with **zero third-party dependencies**.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)]()
[![Dependencies](https://img.shields.io/badge/dependencies-none-brightgreen)]()
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

---

## Table of contents

- [What is Gowin?](#what-is-gowin)
- [Features](#features)
- [Quick start](#quick-start)
- [Build from source](#build-from-source)
- [Configuration](#configuration)
- [Using Gowin](#using-gowin)
  - [1. Add a provider key](#1-add-a-provider-key)
  - [2. Pick a model](#2-pick-a-model)
  - [3. Chat, attachments and thinking](#3-chat-attachments-and-thinking)
  - [4. Built-in tools](#4-built-in-tools)
  - [5. Skills (`@`)](#5-skills-)
  - [6. Swarm (`/swarm`)](#6-swarm-swarm)
  - [7. Queued prompts and injection](#7-queued-prompts-and-injection)
  - [8. Memory](#8-memory)
  - [9. Knowledge bases](#9-knowledge-bases)
  - [10. Plugins](#10-plugins)
  - [11. Branches and history](#11-branches-and-history)
- [Files and data layout](#files-and-data-layout)
- [Extension points](#extension-points)
- [Security notes](#security-notes)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [License](#license)

---

## What is Gowin?

Gowin is a **local-first AI agent workbench**. It runs a small Go server on your
machine (`127.0.0.1:8787`) and serves a browser UI. You bring your own API key
for any OpenAI-compatible or Anthropic model; Gowin gives the model hands:

- read/write files and run shell commands on your machine,
- search the web,
- remember durable facts about you between sessions,
- answer from your own markdown knowledge bases (Obsidian vaults, notes…),
- follow reusable skill instructions,
- and fan a big task out to parallel sub-agents.

Everything — server, HTML/CSS/JS, syntax highlighting, math rendering — is
embedded into a single executable. State is plain JSON/Markdown in the folder
you start it from. No Node, no Python, no database, no Docker.

## Features

**Models & providers**

- OpenAI-compatible and Anthropic wire protocols.
- 22 built-in provider presets: DeepSeek, OpenAI, Anthropic, Google Gemini,
  OpenRouter, Groq, Mistral, xAI, Together, Cerebras, Perplexity, DeepInfra,
  Fireworks, SiliconFlow, MiniMax, Novita, Alibaba Qwen, Moonshot Kimi, Zhipu
  GLM, Ollama, LM Studio, vLLM — plus **Custom** for any endpoint (including
  self-hosted servers).
- **Multiple saved API keys** in one list; switch the active key with one click.
- **Model discovery**: fetch the model list from the provider's `/models`
  endpoint for the active key; each key remembers its last-used model.
- Per-message thinking level (low / medium / high) and streaming replies.

**Agent & tools**

- Streaming agent loop with tool calling (up to 24 rounds per turn).
- Built-in tools: file read/write/list, native shell (`run_shell`), `run_cmd`,
  PowerShell (`run_powershell`), `web_fetch`, `web_search` (toggleable),
  `save_memory`.
- **Custom tools**: define shell-backed tools as JSON (`tools.json` or in the
  GUI); templates with `{{arg}}` placeholders, cross-platform shells.
- Cross-platform shell execution: `cmd.exe` on Windows, `sh` on macOS/Linux,
  `pwsh` fallback for PowerShell.

**Memory & knowledge**

- Durable memory in `memory.md`; only the most relevant entries are injected
  per turn (relevance-scored, capped) — compact context, no pollution.
- **Knowledge bases**: import a folder of markdown, single `.md` files, or
  `.zip` / `.tar.gz` archives. Each base has an index; Gowin checks the master
  index first and **asks before injecting** a base, or you can force one with
  `question |kb-name`.

**Extensions**

Two separate extension mechanisms — see [PLUGINS.md](PLUGINS.md) for the full
distinction:

- **Plugins** — extensions **for Gowin itself**, built by community developers
  (like DSH plugins). A plugin contributes new tools and/or bundled skills via
  `plugins/<name>/plugin.json`; each installed plugin has an enable/disable
  switch in the left **🔌 Plugins** panel.
- **Skills** (`@name`) — instruction sets **for the AI**, stored in
  `skills/`. Invoked with `@name` in the composer; managed in the left
  **🧩 Skills** panel.

**Workflow & UI**

- **Swarm mode** (`/swarm`): plan → parallel workers → monitor rescue →
  acceptance, with a live per-worker activity view.
- **Queued prompts**: while the agent works, new prompts wait above the
  composer — edit, delete, or **inject now** (supersedes the running task).
- **Conversation trees**: branch from any message, switch branches, delete
  subtrees; right-click a conversation to rename it.
- Right-side conversation overview with jump-to-round.
- Markdown rendering: headings, tables, code blocks with syntax highlighting +
  copy button, KaTeX math, safe link handling.
- Attachments: images (multimodal) and text files via `+` or drag-and-drop.
- Full localization: English, 简体中文, 繁體中文, 日本語 (the assistant replies
  in the UI language first).
- Apple-style UI with light/dark themes.

## Quick start

Gowin ships as a single executable per platform — nothing to install.

| Platform | File |
| --- | --- |
| Windows x64 | `gowin.exe` |
| Linux x86_64 | `gowin-linux-amd64` |
| Linux ARM64 | `gowin-linux-arm64` |
| macOS Apple Silicon | `gowin-darwin-arm64` |
| macOS Intel | `gowin-darwin-amd64` |

Start it **from a folder you want Gowin to work in** (that folder becomes its
state directory):

**Windows**

```powershell
.\gowin.exe
```

**macOS** (Apple Silicon shown; use `gowin-darwin-amd64` on Intel)

```bash
chmod +x gowin-darwin-arm64
./gowin-darwin-arm64
```

If Gatekeeper blocks the first launch ("unidentified developer"), either
right-click the file → **Open**, or run:

```bash
xattr -d com.apple.quarantine ./gowin-darwin-arm64
```

**Linux**

```bash
chmod +x gowin-linux-amd64
./gowin-linux-amd64
```

Headless server (no browser): start with `-no-browser`, then open the printed
URL in any browser:

```bash
./gowin-linux-amd64 -no-browser
# -> http://127.0.0.1:8787/
# LAN access: ./gowin-linux-amd64 -no-browser -addr 0.0.0.0:8787
```

On first launch, open **Settings → Provider**, add your API key, pick a model,
and start chatting. Stop Gowin with `Ctrl+C`.

### Command-line flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8787` | Listen address |
| `-config` | `gowin.json` | Config file |
| `-data` | `gowin-data.json` | Conversation store |
| `-tools` | `tools.json` | Custom tools file |
| `-skills` | `skills` | Skills directory |
| `-plugins` | `plugins` | Plugins directory |
| `-memory` | `memory.md` | Memory file |
| `-kb` | `knowledge` | Knowledge bases directory |
| `-log` | `gowin.log` | Log file |
| `-workdir` | `.` | Working directory for tools |
| `-no-browser` | `false` | Don't open the browser |

## Build from source

Requires **Go 1.27+** (standard library only — no external modules).

```bash
git clone <your-repo-url> && cd gowin
go build -o gowin .
```

Cross-compile (pure Go, no CGO):

```bash
GOOS=linux  GOARCH=amd64 go build -o gowin-linux-amd64 .
GOOS=linux  GOARCH=arm64 go build -o gowin-linux-arm64 .
GOOS=darwin GOARCH=arm64 go build -o gowin-darwin-arm64 .
GOOS=darwin GOARCH=amd64 go build -o gowin-darwin-amd64 .
GOOS=windows GOARCH=amd64 go build -o gowin.exe .
```

Run the tests:

```bash
go test ./...
```

## Configuration

Everything is editable from **Settings** in the UI. Settings are stored in
`gowin.json`:

| Field | Meaning |
| --- | --- |
| `provider` / `protocol` / `base_url` / `model` | Active endpoint |
| `api_key` | Active key (kept in sync with the key list) |
| `keys` | Saved key list: `{name, provider, protocol, base_url, api_key, model}` |
| `active_key` | Name of the selected key |
| `max_tokens` | Max output tokens (default 32768) |
| `system_prompt` | Editable system prompt |
| `reasoning_effort` | `low` / `medium` / `high` |
| `language` | UI language: `en`, `zh-CN`, `zh-TW`, `ja` |
| `memory_enabled` / `memory_max` | Memory injection switch and cap |
| `kb_ask` | Ask before using a knowledge base |
| `search_enabled` | Expose the `web_search` tool |
| `swarm_workers` / `swarm_timeout` | Swarm concurrency and per-worker timeout |

Environment overrides (highest priority): `LLM_API_KEY`, `LLM_BASE_URL`,
`LLM_MODEL`, `LLM_PROTOCOL`.

## Using Gowin

### 1. Add a provider key

**Settings → Provider → Add a provider key**:

1. Give the key a name (e.g. `deepseek-work`).
2. Pick a preset (OpenRouter, Groq, Ollama, …) or **Custom** for any
   OpenAI-compatible endpoint. The Base URL is pre-filled from the preset.
3. Paste the API key (leave empty for local servers without auth).
4. Click **Fetch models** to load the provider's model list, pick a default.
5. **Save** — the key appears in the **API Keys** list. Click **Use** to make
   it active (marked "in use"); delete keys you no longer need.

### 2. Pick a model

The model dropdown next to the composer shows models fetched for the active
key (falls back to preset suggestions). Switching keys restores that key's
last model. Choose **Custom…** to type any model id.

### 3. Chat, attachments and thinking

- **Enter** sends, **Shift+Enter** inserts a newline.
- **＋** attaches images (sent as multimodal content) or text files;
  drag-and-drop anywhere also works.
- **Think** toggles reasoning display; the level dropdown (`low / medium /
  high`) controls the reasoning effort sent to the model.
- Replies stream in place and render markdown (tables, code, math).

### 4. Built-in tools

| Tool | What it does |
| --- | --- |
| `read_file` / `write_file` / `list_dir` | File operations in the working directory (or absolute paths) |
| `run_shell` | Native shell: `cmd.exe` (Windows) / `sh` (macOS, Linux) |
| `run_cmd` | Same as `run_shell` (kept for compatibility) |
| `run_powershell` | Windows PowerShell / `pwsh` elsewhere |
| `web_fetch` | Fetch an HTTP(S) URL as text |
| `web_search` | DuckDuckGo search (top 8 results); toggle in Settings |
| `save_memory` | Persist a durable memory |

Tool output is capped (1 MB) before it goes back to the model.

### 5. Skills (`@`)

Skills are markdown instruction sets **for the AI**, stored in `skills/` (a
`SKILL.md` with a small frontmatter block). Type **`@`** in the composer to
autocomplete skill names; the selected skill's instructions are injected into
the system prompt for that turn. Manage skills from the left **🧩 Skills**
panel: create, edit, delete. (Skills are *not* Gowin extensions — for that,
see [Plugins](#10-plugins).)

### 6. Swarm (`/swarm`)

Prefix a message with `/swarm` to run it as a swarm task:

1. a planner splits the task into parallel subtasks,
2. workers run concurrently with isolated contexts,
3. a monitor rescues stuck workers,
4. an acceptance agent consolidates and fills gaps.

Workers' live thinking/tool activity is shown per card (expandable). Tune
concurrency and timeout in **Settings → General**.

### 7. Queued prompts and injection

While the agent is working, sending another prompt queues it above the
composer instead of dropping it. Each queued prompt can be:

- **edited** (✎, moves it back into the input),
- **deleted** (✕),
- **injected now** — cancels the running task and sends this prompt
  immediately (the superseded run is not persisted).

When the current task finishes, the next queued prompt is sent automatically.

### 8. Memory

The model can save durable facts with `save_memory` (when you ask it to
remember something, or when it learns a stable preference). Each turn only the
most relevant entries are injected — capped by `memory_max` (default 5), and
the switch in **Settings → Preference** turns injection off entirely.

`memory.md` format, one entry per line:

```markdown
- [偏好] 用户喜欢简洁的回复
- [事实] 项目是一个本地 AI 助手工作台
- [教训] Windows 下命令输出要处理 GBK 编码
```

You can view/edit `memory.md` directly in Settings → Preference.

### 9. Knowledge bases

Open the left **📚 Knowledge** panel:

- **Import** by typing a local folder path (markdown files are copied
  recursively), or **drag & drop** `.md` files / `.zip` / `.tar.gz` archives —
  folders are created and archives extracted automatically.
- Each base gets an index (`knowledge/<name>/index.md`). Write it by hand or
  click **AI generate index** once; you can edit it anytime.
- Delete a base from the same panel.

**How the assistant uses it**: every question is first checked against the
master index of all bases. If one looks relevant, the assistant asks
"may I use knowledge base X?" — confirm to inject the index plus the relevant
documents. To skip the question, append the base name to your message:

```
How do I configure the build? |my-kb
```

Index format:

```markdown
# 索引: <name>
> 摘要: one-sentence summary

## 主题
- **<topic>** — 关键词: k1, k2, k3
  - 适用问题: what questions this covers
  - 文档: docs/a.md, docs/b.md
```

Disable the ask step in Settings → Preference (`Ask before using a knowledge
base`).

### 10. Plugins

Plugins are extensions **for Gowin itself** — the community-facing extension
surface, analogous to DeepSeek Harness (DSH) plugins. A plugin lives in
`plugins/<name>/plugin.json` and can contribute new tools (capabilities the
model can call) and/or bundled skills.

Installed plugins are listed in the left **🔌 Plugins** panel with a switch to
enable/disable each one instantly (state is stored in `plugins-state.json`).
The full manifest schema, tool schema, plugin-vs-skill distinction, and
extension points are documented in [PLUGINS.md](PLUGINS.md).

### 11. Branches and history

Conversations are trees. Hover a message and click **⤴ branch here** to fork;
switch between branches with ◀ ▶; delete a message and its subtree from the
same hover actions. Right-click a conversation in the sidebar to rename it.
The right-hand overview lists rounds and jumps to them.

## Files and data layout

Everything lives in the folder you start Gowin from:

| Path | Purpose |
| --- | --- |
| `gowin.json` | Configuration (contains your API keys — keep private) |
| `gowin-data.json` | Conversations (tree structure) |
| `gowin.log` | Request/agent log |
| `memory.md` | Durable memories |
| `knowledge/<name>/` | Knowledge base: `docs/**/*.md` + `index.md` |
| `skills/<name>/SKILL.md` | Skills |
| `plugins/<name>/plugin.json` | Plugins |
| `plugins-state.json` | Enabled/disabled plugin state |
| `tools.json` | Custom tools |

## Extension points

- **Plugins** — extensions for Gowin itself (tools + bundled skills) in one
  manifest, toggleable; the community-facing surface.
- **Skills** — markdown instructions for the AI, `@`-mentioned.
- **Custom tools** — standalone JSON tool definitions with shell templates.
- **HTTP API** — local JSON endpoints (`/api/config`, `/api/keys`,
  `/api/plugins`, `/api/kb`, `/api/memory`, `/api/conversations`,
  `/api/skills`, `/api/tools`, …).

See [PLUGINS.md](PLUGINS.md) for the schemas and the plugin-vs-skill
distinction.

## Security notes

- Gowin binds to **localhost** by default. Changing `-addr` exposes it to your
  network — there is no authentication layer, so only do that on trusted
  networks.
- Shell tools run with **your user's privileges**. Review what the model runs.
- `gowin.json` stores API keys in plain text (mode `0600` by the app). Keep it
  out of version control and archives.
- `web_fetch` only allows `http://` and `https://` URLs.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Browser didn't open | Open `http://127.0.0.1:8787/` manually; on headless systems use `-no-browser` |
| "streaming unsupported" | A proxy is buffering SSE; use the direct address |
| Port already in use | `-addr 127.0.0.1:8788` (or any free port) |
| macOS "unidentified developer" | Right-click → Open, or `xattr -d com.apple.quarantine <file>` |
| Linux `Permission denied` | `chmod +x gowin-linux-amd64` |
| Model list empty | Check the key/base URL, click **Fetch models** again; you can still type a model id via Custom… |
| Garbled command output (Windows) | Gowin decodes GBK automatically; if a tool prints binary, use `web_fetch`/files instead |
| "AI generate index" spins / chat never finishes (third-party relay) | The relay answered 200 and then sent an error object or went silent; Gowin now aborts with the provider's message within seconds — check the endpoint, key and model it names |
| A tool result looks truncated | Tool output is capped at 1 MB to protect the context |

## Contributing

Issues and pull requests are welcome. Please run `go vet ./...` and
`go test ./...` before submitting.

## License

[MIT](LICENSE)
