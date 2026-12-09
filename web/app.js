"use strict";

/* ============================================================================
   Gowin — frontend
   ========================================================================== */

const $ = (id) => document.getElementById(id);
const messagesEl = $("messages");
const inputEl = $("input");
const sendBtn = $("send");
const newChatBtn = $("newChat");
const settingsBtn = $("settingsBtn");
const convListEl = $("convList");
const emptyState = $("emptyState");
const forkBar = $("forkBar");
const forkText = $("forkText");
const cancelFork = $("cancelFork");
const modelTag = $("modelTag");
const usageTag = $("usageTag");
const overlay = $("settingsOverlay");
const thinkToggle = $("thinkToggle");
const thinkLevel = $("thinkLevel");
const modelSelect = $("modelSelect");
const attachBtn = $("attachBtn");
const fileInput = $("fileInput");
const attachBar = $("attachBar");
const mentionMenu = $("mentionMenu");
const overviewList = $("overviewList");
const inputHighlight = $("inputHighlight");
const fnChat = $("fnChat");
const fnSkills = $("fnSkills");
const fnPlugins = $("fnPlugins");
const fnKb = $("fnKb");
const panelChat = $("panelChat");
const panelSkills = $("panelSkills");
const panelPlugins = $("panelPlugins");
const panelKb = $("panelKb");
const skillsPanelList = $("skillsPanelList");
const kbPanelList = $("kbPanelList");
const kbDrop = $("kbDrop");
const kbFileInput = $("kbFileInput");
const skillDrop = $("skillDrop");
const skillFileInput = $("skillFileInput");
const skillModal = $("skillModal");
const kbModal = $("kbModal");
const queueBar = $("queueBar");
const pluginsPanelList = $("pluginsPanelList");

/* ---------- i18n ---------------------------------------------------------- */
const I18N = {
  en: {
    newChat: "+ New chat", settings: "Settings", emptyState: "Start a new conversation to begin.",
    branchingFrom: "Branching from:", reset: "Reset", send: "Send", attach: "Add attachment",
    overview: "Overview", inputPlaceholder: "Ask anything… (Enter to send, Shift+Enter for newline)",
    tabGeneral: "General", tabPreference: "Preference", tabProvider: "Provider", tabSkills: "Skills",
    systemPrompt: "System prompt", maxTokens: "Max tokens", uiLanguage: "UI language",
    uiLanguageHint: "The assistant will reply in this language first.",
    provider: "Provider", baseUrl: "Base URL", protocol: "Protocol", apiKey: "API key",
    testConnection: "Test connection", customTools: "Custom tools (JSON)",
    customToolsHint: "Array of {name, description, parameters, shell, command}. Use {{arg}} placeholders; {{args}} is the full JSON.",
    installedSkills: "Installed skills", noSkills: "No skills installed. Add a SKILL.md under the skills/ directory.",
    save: "Save", cancel: "Cancel", custom: "Custom…", model: "Model",
    tool: "tool: ", thinking: "Thinking", thinkingDone: "Reasoning", branchHere: "⤴ branch here",
    activity: "Activity", detailArgs: "Arguments", detailResult: "Result",
    skillsHint: "Instructions for the AI. Invoked with @name in the composer.",
    skillDrop: "Drop a .md file or a .zip/.tar.gz skill package here to install",
    pluginsHint: "Extensions for Gowin itself, built by the community. Enable or disable each one.",
    maxIterations: "Max tool-calling rounds", maxIterationsHint: "How many tool-call rounds the agent may take per message. Raise it for long tasks.",
    rename: "Rename", delete: "Delete", deleteConv: "Delete this conversation?",
    deleteMsg: "Delete this message and its branch?", running: "running",
    renamePrompt: "New name:", error: "Error: ", low: "Low", medium: "Medium", high: "High",
    rounds: "rounds",
    chat: "Chat",
    apiKeys: "API Keys", addKey: "Add a provider key", keyName: "Key name",
    fetchModels: "Fetch models", use: "Use", inUse: "in use", noKeys: "No keys saved yet.",
    models: "models",
    injectNow: "Inject now", plugins: "Plugins", noPlugins: "No plugins installed.", edit: "Edit",
    kb: "Knowledge", kbName: "name", kbPath: "folder path", kbImport: "Import",
    kbIndex: "Index document (index.md)", kbGen: "AI generate index",
    kbIndexHint: "Index format: # 索引: name / > summary / ## topics (each with keywords, questions, docs).",
    kbUse: "Use", kbDeny: "Don't use", kbNoKb: "No knowledge bases yet. Import a folder of .md files.",
    kbDrop: "Drop .md files or a .zip/.tar.gz archive here to import",
    kbDocs: "{n} docs", kbNoIndex: "no index",
    skillNew: "New skill", skillEdit: "Skill", skillName: "Name", skillDesc: "Description", skillInstr: "Instructions",
    memoryEnabled: "Memory injection", memoryMax: "Memories injected per turn",
    kbAsk: "Ask before using a knowledge base", memoryEditor: "Memory file (memory.md)",
    searchEnabled: "Web search tool",
    contextWindow: "Context window (tokens)",
    contextWindowHint: "The model's total context window, e.g. 1000000 or 1M. History budget = window × threshold − output reserve (max_tokens, capped at ¼ of the window).",
    maxTokensHint: "Output cap per reply. Part of the context window, not the window itself.",
    invalidNumber: "Enter a number (k/M suffixes allowed):",
    contextMode: "Context management",
    ctxTrim: "Trim oldest", ctxSummarize: "Summarize (LLM)",
    contextThreshold: "Trim threshold (% of window)",
    ctxUsage: "ctx", ctxCache: "cache",
    memoryFormat: "One entry per line: - [偏好|事实|教训] content",
  },
  "zh-CN": {
    newChat: "+ 新建对话", settings: "设置", emptyState: "开始一个新对话。",
    branchingFrom: "分支自：", reset: "重置", send: "发送", attach: "添加附件",
    overview: "对话总览", inputPlaceholder: "输入内容…（Enter 发送，Shift+Enter 换行）",
    tabGeneral: "通用", tabPreference: "偏好", tabProvider: "提供商", tabSkills: "技能",
    systemPrompt: "系统提示词", maxTokens: "最大 token 数", uiLanguage: "界面语言",
    uiLanguageHint: "AI 会优先使用该语言回复。",
    provider: "提供商", baseUrl: "基础 URL", protocol: "协议", apiKey: "API 密钥",
    testConnection: "测试连接", customTools: "自定义工具（JSON）",
    customToolsHint: "{name, description, parameters, shell, command} 数组。用 {{arg}} 占位；{{args}} 是完整 JSON。",
    installedSkills: "已安装技能", noSkills: "尚未安装技能。在 skills/ 目录下添加 SKILL.md。",
    save: "保存", cancel: "取消", custom: "自定义…", model: "模型",
    tool: "工具：", thinking: "思考中", thinkingDone: "思考过程", branchHere: "⤴ 在此分支",
    activity: "活动", detailArgs: "参数", detailResult: "结果",
    skillsHint: "给 AI 的指令。在输入框用 @名称 调用。",
    skillDrop: "拖入 .md 文件或 .zip/.tar.gz 技能包以安装",
    pluginsHint: "扩展 Gowin 本身的社区插件。可逐个启用或停用。",
    maxIterations: "每轮最大工具调用轮数", maxIterationsHint: "Agent 每条消息可进行的工具调用轮数上限。长任务可调高。",
    rename: "重命名", delete: "删除", deleteConv: "删除此对话？",
    deleteMsg: "删除此消息及其分支？", running: "运行中",
    renamePrompt: "新名称：", error: "错误：", low: "低", medium: "中", high: "高",
    rounds: "轮",
    chat: "对话",
    apiKeys: "API Keys", addKey: "添加提供商 Key", keyName: "Key 名称",
    fetchModels: "获取模型列表", use: "使用", inUse: "使用中", noKeys: "还没有保存任何 Key。",
    models: "个模型",
    injectNow: "立即引导", plugins: "插件", noPlugins: "没有已安装的插件。", edit: "编辑",
    kb: "知识库", kbName: "名称", kbPath: "文件夹路径", kbImport: "导入",
    kbIndex: "索引文档（index.md）", kbGen: "AI 生成索引",
    kbIndexHint: "索引格式：# 索引: 名称 / > 摘要 / ## 主题（含关键词、适用问题、文档）。",
    kbUse: "使用", kbDeny: "不用", kbNoKb: "暂无知识库。导入一个包含 .md 文件的文件夹。",
    kbDrop: "拖入 .md 文件或 .zip/.tar.gz 压缩包到此处导入",
    kbDocs: "{n} 篇文档", kbNoIndex: "无索引",
    skillNew: "新建技能", skillEdit: "技能", skillName: "名称", skillDesc: "描述", skillInstr: "指令",
    memoryEnabled: "记忆注入", memoryMax: "每轮注入记忆条数",
    kbAsk: "使用知识库前先询问", memoryEditor: "记忆文件（memory.md）",
    searchEnabled: "网络搜索工具",
    contextWindow: "上下文窗口（token）",
    contextWindowHint: "模型的总上下文窗口，例如 1000000 或 1M。历史预算 = 窗口 × 阈值 − 输出预留（max_tokens，最多按窗口的 1/4 预留）。",
    maxTokensHint: "单次回复的输出上限，属于上下文窗口的一部分，不是窗口本身。",
    invalidNumber: "请填写有效数字（可带 k/M 后缀）：",
    contextMode: "上下文管理",
    ctxTrim: "裁剪最旧", ctxSummarize: "LLM 摘要",
    contextThreshold: "裁剪阈值（窗口百分比）",
    ctxUsage: "上下文", ctxCache: "缓存",
    memoryFormat: "每行一条：- [偏好|事实|教训] 内容",
  },
  "zh-TW": {
    newChat: "+ 新增對話", settings: "設定", emptyState: "開始一個新對話。",
    branchingFrom: "分支自：", reset: "重置", send: "傳送", attach: "加入附件",
    overview: "對話總覽", inputPlaceholder: "輸入內容…（Enter 傳送，Shift+Enter 換行）",
    tabGeneral: "一般", tabPreference: "偏好", tabProvider: "供應商", tabSkills: "技能",
    systemPrompt: "系統提示詞", maxTokens: "最大 token 數", uiLanguage: "介面語言",
    uiLanguageHint: "AI 會優先使用該語言回覆。",
    provider: "供應商", baseUrl: "基礎 URL", protocol: "協定", apiKey: "API 金鑰",
    testConnection: "測試連線", customTools: "自訂工具（JSON）",
    customToolsHint: "{name, description, parameters, shell, command} 陣列。用 {{arg}} 佔位；{{args}} 是完整 JSON。",
    installedSkills: "已安裝技能", noSkills: "尚未安裝技能。在 skills/ 目錄下新增 SKILL.md。",
    save: "儲存", cancel: "取消", custom: "自訂…", model: "模型",
    tool: "工具：", thinking: "思考中", thinkingDone: "思考過程", branchHere: "⤴ 在此分支",
    activity: "活動", detailArgs: "參數", detailResult: "結果",
    skillsHint: "給 AI 的指令。在輸入框用 @名稱 呼叫。",
    skillDrop: "拖入 .md 檔案或 .zip/.tar.gz 技能包以安裝",
    pluginsHint: "擴充 Gowin 本身的社群外掛。可逐個啟用或停用。",
    maxIterations: "每輪最大工具調用輪數", maxIterationsHint: "Agent 每則訊息可進行嘅工具調用輪數上限。長任務可調高。",
    rename: "重新命名", delete: "刪除", deleteConv: "刪除此對話？",
    deleteMsg: "刪除此訊息及其分支？", running: "執行中",
    renamePrompt: "新名稱：", error: "錯誤：", low: "低", medium: "中", high: "高",
    rounds: "輪",
    chat: "對話",
    apiKeys: "API Keys", addKey: "新增提供商 Key", keyName: "Key 名稱",
    fetchModels: "取得模型列表", use: "使用", inUse: "使用中", noKeys: "尚未儲存任何 Key。",
    models: "個模型",
    injectNow: "立即引導", plugins: "外掛", noPlugins: "沒有已安裝的外掛。", edit: "編輯",
    kb: "知識庫", kbName: "名稱", kbPath: "資料夾路徑", kbImport: "匯入",
    kbIndex: "索引文件（index.md）", kbGen: "AI 產生索引",
    kbIndexHint: "索引格式：# 索引: 名稱 / > 摘要 / ## 主題（含關鍵詞、適用問題、文件）。",
    kbUse: "使用", kbDeny: "不用", kbNoKb: "尚無知識庫。匯入一個包含 .md 檔案的資料夾。",
    kbDrop: "拖入 .md 檔案或 .zip/.tar.gz 壓縮檔到此處匯入",
    kbDocs: "{n} 篇文件", kbNoIndex: "無索引",
    skillNew: "新增技能", skillEdit: "技能", skillName: "名稱", skillDesc: "描述", skillInstr: "指令",
    memoryEnabled: "記憶注入", memoryMax: "每輪注入記憶條數",
    kbAsk: "使用知識庫前先詢問", memoryEditor: "記憶檔案（memory.md）",
    searchEnabled: "網路搜尋工具",
    contextWindow: "上下文視窗（token）",
    contextWindowHint: "模型的總上下文視窗，例如 1000000 或 1M。歷史預算 = 視窗 × 閾值 − 輸出預留（max_tokens，最多按視窗的 1/4 預留）。",
    maxTokensHint: "單次回覆的輸出上限，屬於上下文視窗的一部分，不是視窗本身。",
    invalidNumber: "請填寫有效數字（可帶 k/M 後綴）：",
    contextMode: "上下文管理",
    ctxTrim: "裁減最舊", ctxSummarize: "LLM 摘要",
    contextThreshold: "裁減閾值（視窗百分比）",
    ctxUsage: "上下文", ctxCache: "快取",
    memoryFormat: "每行一條：- [偏好|事實|教訓] 內容",
  },
  ja: {
    newChat: "+ 新しいチャット", settings: "設定", emptyState: "新しい会話を開始してください。",
    branchingFrom: "分岐元：", reset: "リセット", send: "送信", attach: "添付",
    overview: "概要", inputPlaceholder: "何でも入力…（Enter で送信、Shift+Enter で改行）",
    tabGeneral: "一般", tabPreference: "設定", tabProvider: "プロバイダ", tabSkills: "スキル",
    systemPrompt: "システムプロンプト", maxTokens: "最大トークン数", uiLanguage: "UI 言語",
    uiLanguageHint: "AI はこの言語で優先的に返答します。",
    provider: "プロバイダ", baseUrl: "ベース URL", protocol: "プロトコル", apiKey: "API キー",
    testConnection: "接続テスト", customTools: "カスタムツール（JSON）",
    customToolsHint: "{name, description, parameters, shell, command} の配列。{{arg}} プレースホルダー、{{args}} は全 JSON。",
    installedSkills: "インストール済みスキル", noSkills: "スキル未インストール。skills/ に SKILL.md を追加してください。",
    save: "保存", cancel: "キャンセル", custom: "カスタム…", model: "モデル",
    tool: "ツール：", thinking: "思考中", thinkingDone: "思考プロセス", branchHere: "⤴ ここで分岐",
    activity: "アクティビティ", detailArgs: "引数", detailResult: "結果",
    skillsHint: "AI への指示。入力欄で @名前 と入力して呼び出します。",
    skillDrop: ".md ファイルまたは .zip/.tar.gz スキルパッケージをドロップしてインストール",
    pluginsHint: "Gowin 本体を拡張するコミュニティプラグイン。個別に有効/無効できます。",
    maxIterations: "ツール呼び出しの最大ラウンド数", maxIterationsHint: "1メッセージあたりのツール呼び出しラウンド数の上限制限。長いタスクでは増やしてください。",
    rename: "名前を変更", delete: "削除", deleteConv: "この会話を削除しますか？",
    deleteMsg: "このメッセージと分岐を削除しますか？", running: "実行中",
    renamePrompt: "新しい名前：", error: "エラー：", low: "低", medium: "中", high: "高",
    rounds: "ターン",
    chat: "チャット",
    apiKeys: "API Keys", addKey: "プロバイダーキーを追加", keyName: "キー名",
    fetchModels: "モデル一覧を取得", use: "使用", inUse: "使用中", noKeys: "保存されたキーはありません。",
    models: "モデル",
    injectNow: "すぐに注入", plugins: "プラグイン", noPlugins: "インストール済みプラグインはありません。", edit: "編集",
    kb: "ナレッジベース", kbName: "名前", kbPath: "フォルダパス", kbImport: "インポート",
    kbIndex: "インデックス（index.md）", kbGen: "AI でインデックス生成",
    kbIndexHint: "索引形式：# 索引: 名前 / > 要約 / ## トピック（キーワード、質問、文書）。",
    kbUse: "使用する", kbDeny: "使用しない", kbNoKb: "ナレッジベースがありません。.md を含むフォルダをインポートしてください。",
    kbDrop: ".md ファイルまたは .zip/.tar.gz をドロップしてインポート",
    kbDocs: "{n} 件の文書", kbNoIndex: "インデックスなし",
    skillNew: "新しいスキル", skillEdit: "スキル", skillName: "名前", skillDesc: "説明", skillInstr: "指示",
    memoryEnabled: "メモリ注入", memoryMax: "ターンごとのメモリ注入数",
    kbAsk: "ナレッジベース使用前に確認", memoryEditor: "メモリファイル（memory.md）",
    searchEnabled: "Web検索ツール",
    contextWindow: "コンテキストウィンドウ（トークン）",
    contextWindowHint: "モデルの総コンテキストウィンドウ（例: 1000000 または 1M）。履歴予算 = ウィンドウ × 閾値 − 出力予約（max_tokens、ウィンドウの 1/4 まで）。",
    maxTokensHint: "1回の応答の出力上限。コンテキストウィンドウ自体ではありません。",
    invalidNumber: "有効な数値を入力してください（k/M 接尾辞可）：",
    contextMode: "コンテキスト管理",
    ctxTrim: "最古をCut", ctxSummarize: "LLM要約",
    contextThreshold: "Cut閾値（ウィンドウ％）",
    ctxUsage: "コンテキスト", ctxCache: "キャッシュ",
    memoryFormat: "1行1件：- [偏好|事實|教訓] 内容",
  },
};

let lang = "en";
function t(key) { return (I18N[lang] && I18N[lang][key]) || I18N.en[key] || key; }
function levelName(lvl) { return t(lvl) || lvl; }

const SWARM_LABELS = {
  en: { swarm: "Swarm", swarmWorkers: "Max workers", swarmTimeout: "Worker timeout (s)", swarmHint: "Type /swarm to split a task across parallel sub-agents, then review and consolidate.", planning: "Planning", working: "Working", monitoring: "Monitoring", accepting: "Accepting", thinkingNow: "thinking", toolNow: "tool", starting: "starting", stuckWait: "stuck — monitor taking over" },
  "zh-CN": { swarm: "蜂群", swarmWorkers: "最大子智能体数", swarmTimeout: "子智能体超时（秒）", swarmHint: "输入 /swarm 将任务拆分给多个并行子智能体，最后验收汇总。", planning: "规划中", working: "执行中", monitoring: "监控中", accepting: "验收中", thinkingNow: "思考", toolNow: "工具", starting: "开始工作", stuckWait: "已卡住 — 监控接管中" },
  "zh-TW": { swarm: "蜂群", swarmWorkers: "最大子智慧體數", swarmTimeout: "子智慧體逾時（秒）", swarmHint: "輸入 /swarm 將任務拆分給多個平行子智慧體，最後驗收彙總。", planning: "規劃中", working: "執行中", monitoring: "監控中", accepting: "驗收中", thinkingNow: "思考", toolNow: "工具", starting: "開始工作", stuckWait: "已卡住 — 監控接管中" },
  ja: { swarm: "スウォーム", swarmWorkers: "最大ワーカー数", swarmTimeout: "ワーカータイムアウト（秒）", swarmHint: "/swarm と入力するとタスクを複数の並列サブエージェントに分割し、最後に検収して統合します。", planning: "計画中", working: "実行中", monitoring: "監視中", accepting: "検収中", thinkingNow: "思考", toolNow: "ツール", starting: "開始", stuckWait: "停止 — 監視が引き継ぎ中" },
};
function st(key) { return (SWARM_LABELS[lang] && SWARM_LABELS[lang][key]) || SWARM_LABELS.en[key] || key; }
function applyI18n() {
  document.documentElement.lang = lang;
  document.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => { el.placeholder = t(el.dataset.i18nPlaceholder); });
  document.querySelectorAll("[data-i18n-title]").forEach((el) => { el.title = t(el.dataset.i18nTitle); });
  document.querySelectorAll("[data-swarm]").forEach((el) => { el.textContent = st(el.dataset.swarm); });
}

/* ---------- state --------------------------------------------------------- */
let conversations = [];
let currentConvId = null;
let conv = null;
let branchChoice = {};
let activePath = [];
let forkId = null;
let busy = false;
let providers = [];
let config = {};
let skills = [];
let thinkingOn = false;
let reasoningLevel = "medium";
let activeConvId = null;
let inflight = null;
let live = null;              // in-flight DOM refs for in-place streaming updates
let attachments = [];        // {name, type, media_type, data, content}
let pendingSkill = null;     // @-mentioned skill name

/* ---------- helpers ------------------------------------------------------- */
function rootId() {
  if (!conv) return null;
  for (const id in conv.nodes) if (!conv.nodes[id].parent) return id;
  return null;
}
function leafId() { return activePath.length ? activePath[activePath.length - 1] : null; }
function computePath() {
  if (!conv) return [];
  const path = [];
  let id = rootId();
  if (!id) return [];
  path.push(id);
  for (let g = 0; g < 10000; g++) {
    const children = conv.nodes[id].children || [];
    if (!children.length) break;
    let next = branchChoice[id];
    if (!children.includes(next)) next = children[0];
    id = next;
    path.push(id);
  }
  return path;
}
function truncate(s, n) {
  s = String(s || "").replace(/\s+/g, " ").trim();
  return s.length > n ? s.slice(0, n) + "…" : s;
}

// spinnerEl renders a rotating loader for in-progress states (no text dots).
function spinnerEl(cls) {
  const s = document.createElement("span");
  s.className = "spinner" + (cls ? " " + cls : "");
  return s;
}

/* ---------- Markdown rendering (minimal, DOM-based, XSS-safe) ------------ */
function copyLabel() { return { en: "Copy", "zh-CN": "复制", "zh-TW": "複製", ja: "コピー" }[lang] || "Copy"; }

function renderInline(text, parent) {
  const re = /(`[^`]+`)|(\*\*[^*\n]+\*\*)|(\*[^*\n]+\*)|(\$[^$\n]+\$)|(\[[^\]\n]+\]\([^)\s]+\))/g;
  let last = 0, m;
  while ((m = re.exec(text)) !== null) {
    if (m.index > last) parent.appendChild(document.createTextNode(text.slice(last, m.index)));
    const tok = m[0];
    if (tok.startsWith("`")) {
      const code = document.createElement("code");
      code.className = "md-code";
      code.textContent = tok.slice(1, -1);
      parent.appendChild(code);
    } else if (tok.startsWith("**")) {
      const el = document.createElement("strong");
      el.textContent = tok.slice(2, -2);
      parent.appendChild(el);
    } else if (tok.startsWith("*")) {
      const el = document.createElement("em");
      el.textContent = tok.slice(1, -1);
      parent.appendChild(el);
    } else if (tok.startsWith("$")) {
      const span = document.createElement("span");
      span.className = "math-inline";
      span.dataset.latex = tok.slice(1, -1);
      span.textContent = tok;
      parent.appendChild(span);
    } else {
      const a = document.createElement("a");
      const close = tok.indexOf("](");
      let href = tok.slice(close + 2, -1);
      // Only allow safe URL schemes (block javascript: etc.).
      if (!/^(https?:|mailto:|#|\/|\.\/|\.\.\/)/i.test(href)) href = "#";
      a.href = href;
      a.target = "_blank";
      a.rel = "noopener noreferrer";
      a.textContent = tok.slice(1, close);
      parent.appendChild(a);
    }
    last = m.index + tok.length;
  }
  if (last < text.length) parent.appendChild(document.createTextNode(text.slice(last)));
}

function renderMathIn(el) {
  if (!window.katex) return;
  el.querySelectorAll(".math-inline").forEach((span) => {
    try { katex.render(span.dataset.latex, span, { throwOnError: false }); } catch (e) {}
  });
  el.querySelectorAll(".math-block").forEach((div) => {
    try { katex.render(div.dataset.latex, div, { throwOnError: false, displayMode: true }); } catch (e) {}
  });
}

function codeBlock(code, lang) {
  const wrap = document.createElement("div");
  wrap.className = "code-block";
  const head = document.createElement("div");
  head.className = "code-head";
  const label = document.createElement("span");
  label.className = "code-lang";
  label.textContent = lang || "code";
  const btn = document.createElement("button");
  btn.className = "code-copy";
  btn.textContent = copyLabel();
  btn.addEventListener("click", () => {
    navigator.clipboard.writeText(code).then(() => { btn.textContent = "✓"; setTimeout(() => { btn.textContent = copyLabel(); }, 1500); }).catch(() => {});
  });
  head.appendChild(label); head.appendChild(btn);
  const pre = document.createElement("pre");
  const codeEl = document.createElement("code");
  if (lang) codeEl.className = "language-" + lang;
  codeEl.textContent = code;
  pre.appendChild(codeEl);
  wrap.appendChild(head); wrap.appendChild(pre);
  if (window.hljs) {
    try { if (lang && hljs.getLanguage(lang)) { hljs.highlightElement(codeEl); } else { hljs.highlightElement(codeEl); } } catch (e) {}
  }
  return wrap;
}

function isSpecialLine(l) {
  return /^\s*```/.test(l) || /^\s*\$\$/.test(l) || /^\s*(#{1,6})\s+/.test(l) ||
    /^\s*[-*+]\s+/.test(l) || /^\s*\d+\.\s+/.test(l) || /^\s*>/.test(l) ||
    /^\s*(---|\*\*\*)\s*$/.test(l) || /^\s*\|/.test(l);
}

function isTableSeparator(line) {
  const cells = splitCells(line);
  return cells.length > 0 && cells.every((c) => /^:?-{1,}:?$/.test(c));
}

function splitCells(row) {
  let s = String(row || "").trim();
  if (s.startsWith("|")) s = s.slice(1);
  if (s.endsWith("|")) s = s.slice(0, -1);
  return s.split("|").map((c) => c.trim());
}

// mdTable renders a GFM-style table (header row + separator + data rows).
function mdTable(rows) {
  const aligns = splitCells(rows[1]).map((c) => {
    if (c.startsWith(":") && c.endsWith(":")) return "center";
    if (c.endsWith(":")) return "right";
    return "left";
  });
  const table = document.createElement("table");
  table.className = "md-table";
  const thead = document.createElement("thead");
  const trh = document.createElement("tr");
  splitCells(rows[0]).forEach((cell, i) => {
    const th = document.createElement("th");
    if (aligns[i]) th.style.textAlign = aligns[i];
    renderInline(cell, th);
    trh.appendChild(th);
  });
  thead.appendChild(trh);
  table.appendChild(thead);
  const tbody = document.createElement("tbody");
  for (let r = 2; r < rows.length; r++) {
    const tr = document.createElement("tr");
    splitCells(rows[r]).forEach((cell, i) => {
      const td = document.createElement("td");
      if (aligns[i]) td.style.textAlign = aligns[i];
      renderInline(cell, td);
      tr.appendChild(td);
    });
    tbody.appendChild(tr);
  }
  table.appendChild(tbody);
  return table;
}

function renderMarkdown(md, container) {
  container.innerHTML = "";
  container.classList.add("md");
  const lines = String(md || "").split("\n");
  let i = 0;
  while (i < lines.length) {
    const line = lines[i];
    if (/^\s*```/.test(line)) {
      const lang = line.trim().slice(3).trim();
      const buf = [];
      i++;
      while (i < lines.length && !/^\s*```/.test(lines[i])) { buf.push(lines[i]); i++; }
      i++;
      container.appendChild(codeBlock(buf.join("\n"), lang));
      continue;
    }
    if (/^\s*\$\$/.test(line)) {
      const buf = [];
      i++;
      while (i < lines.length && !/\$\$/.test(lines[i])) { buf.push(lines[i]); i++; }
      i++;
      const div = document.createElement("div");
      div.className = "math-block";
      div.dataset.latex = buf.join("\n");
      div.textContent = buf.join("\n");
      container.appendChild(div);
      continue;
    }
    // GFM table: a header row followed by a separator row.
    if (/^\s*\|/.test(line) && i + 1 < lines.length && isTableSeparator(lines[i + 1])) {
      const rows = [];
      while (i < lines.length && /^\s*\|/.test(lines[i])) { rows.push(lines[i]); i++; }
      container.appendChild(mdTable(rows));
      continue;
    }
    const h = line.match(/^\s*(#{1,6})\s+(.*)$/);
    if (h) {
      const el = document.createElement("h" + h[1].length);
      el.className = "md-h";
      el.textContent = h[2];
      container.appendChild(el);
      i++;
      continue;
    }
    if (/^\s*(---|\*\*\*)\s*$/.test(line)) { container.appendChild(document.createElement("hr")); i++; continue; }
    if (/^\s*>/.test(line)) {
      const buf = [];
      while (i < lines.length && /^\s*>/.test(lines[i])) { buf.push(lines[i].replace(/^\s*>\s?/, "")); i++; }
      const bq = document.createElement("blockquote");
      const p = document.createElement("p");
      renderInline(buf.join(" "), p);
      bq.appendChild(p);
      container.appendChild(bq);
      continue;
    }
    if (/^\s*[-*+]\s+/.test(line)) {
      const ul = document.createElement("ul");
      ul.className = "md-list";
      while (i < lines.length && /^\s*[-*+]\s+/.test(lines[i])) {
        const li = document.createElement("li");
        renderInline(lines[i].replace(/^\s*[-*+]\s+/, ""), li);
        ul.appendChild(li);
        i++;
      }
      container.appendChild(ul);
      continue;
    }
    if (/^\s*\d+\.\s+/.test(line)) {
      const ol = document.createElement("ol");
      ol.className = "md-list";
      while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
        const li = document.createElement("li");
        renderInline(lines[i].replace(/^\s*\d+\.\s+/, ""), li);
        ol.appendChild(li);
        i++;
      }
      container.appendChild(ol);
      continue;
    }
    if (line.trim() === "") { i++; continue; }
    const buf = [line];
    i++;
    while (i < lines.length && lines[i].trim() !== "" && !isSpecialLine(lines[i])) { buf.push(lines[i]); i++; }
    const p = document.createElement("p");
    p.className = "md-p";
    renderInline(buf.join(" "), p);
    container.appendChild(p);
  }
  renderMathIn(container);
}

/* ---------- rendering ----------------------------------------------------- */
function renderSidebar() {
  convListEl.innerHTML = "";
  for (const c of conversations) {
    const li = document.createElement("li");
    li.className = "conv-item" + (c.id === currentConvId ? " active" : "");
    li.dataset.id = c.id;
    const title = document.createElement("span");
    title.className = "conv-title";
    title.textContent = c.title || "Untitled";
    li.appendChild(title);
    if (c.id === activeConvId && inflight && inflight.status === "running") {
      const sp = document.createElement("span");
      sp.className = "spinner";
      sp.title = t("running");
      li.appendChild(sp);
    }
    li.addEventListener("click", () => openConversation(c.id));
    li.addEventListener("contextmenu", (e) => { e.preventDefault(); showConvMenu(e.clientX, e.clientY, c); });
    convListEl.appendChild(li);
  }
}

function showConvMenu(x, y, c) {
  hideConvMenu();
  const m = document.createElement("div");
  m.className = "ctx-menu";
  m.id = "ctxMenu";
  const ren = document.createElement("button");
  ren.textContent = t("rename");
  ren.addEventListener("click", async () => {
    hideConvMenu();
    const name = prompt(t("renamePrompt"), c.title || "");
    if (name === null || name.trim() === "") return;
    await fetch(`/api/conversations/${c.id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title: name.trim() }),
    });
    await loadList();
  });
  const del = document.createElement("button");
  del.textContent = t("delete");
  del.addEventListener("click", async () => {
    hideConvMenu();
    if (!confirm(t("deleteConv"))) return;
    await fetch(`/api/conversations/${c.id}`, { method: "DELETE" });
    if (c.id === currentConvId) closeConversation();
    await loadList();
  });
  m.append(ren, del);
  document.body.appendChild(m);
  m.style.left = Math.min(x, window.innerWidth - 140) + "px";
  m.style.top = y + "px";
}
function hideConvMenu() { const m = $("ctxMenu"); if (m) m.remove(); }

function renderModelTag() {
  const p = providers.find((x) => x.id === config.provider);
  modelTag.textContent = (p ? p.name : config.provider || "custom") + " · " + (config.model || "?");
}

// The header stats line (context usage %, cache hit rate, generation speed)
// belongs to ONE conversation: every conversation keeps its own numbers, so
// switching conversations shows that conversation's stats instead of whatever
// ran last — and switching back restores them.
function emptyStats() {
  return { prompt: 0, cached: 0, completion: 0, ctxTokens: 0, ctxWindow: 0, ctxPct: 0, trimmed: 0, mode: "trim", speed: 0 };
}
const convStats = new Map(); // convId -> stats object

// statsFor returns (creating on demand) the stats slot of a conversation.
function statsFor(convId) {
  const id = convId || currentConvId || "";
  let s = convStats.get(id);
  if (!s) { s = emptyStats(); if (id) convStats.set(id, s); }
  return s;
}

function renderUsage(u, convId) {
  if (!u) return;
  const s = statsFor(convId);
  s.prompt = u.prompt_tokens || 0;
  s.cached = u.cached_tokens || 0;
  s.completion = u.completion_tokens || 0;
  renderUsageTag();
}

function renderContext(c, convId) {
  if (!c) return;
  const s = statsFor(convId);
  s.ctxTokens = c.tokens || 0;
  s.ctxWindow = c.window || 0;
  s.ctxPct = c.window > 0 ? Math.round((c.tokens / c.window) * 100) : 0;
  s.trimmed = c.trimmed || 0;
  s.mode = c.mode || "trim";
  renderUsageTag();
}

// renderUsageTag paints the stats of the conversation on screen.
function renderUsageTag() {
  if (!usageTag) return;
  const s = statsFor(currentConvId);
  const parts = [];
  if (s.ctxWindow > 0) {
    parts.push(`${t("ctxUsage")} ${fmtNum(s.ctxTokens)}/${fmtNum(s.ctxWindow)} (${s.ctxPct}%)`);
    if (s.trimmed > 0) parts.push(`−${s.trimmed} ${s.mode === "summarize" ? t("ctxSummarize") : t("ctxTrim")}`);
  }
  if (s.prompt > 0) {
    const rate = Math.round((s.cached / s.prompt) * 100);
    parts.push(`${t("ctxCache")} ${rate}%`);
  }
  if (s.speed > 0) parts.push(`${s.speed} tok/s`);
  if (!parts.length) { usageTag.classList.add("hidden"); usageTag.textContent = ""; return; }
  usageTag.textContent = parts.join(" · ");
  usageTag.title = `prompt ${s.prompt} (cached ${s.cached}) · completion ${s.completion}`;
  usageTag.classList.remove("hidden");
}

// refreshConvContext asks the server for the context usage of the open
// conversation branch, so the header is right as soon as a conversation is
// opened (a fresh page load has no run events to learn from).
async function refreshConvContext() {
  const convId = currentConvId;
  if (!convId) { renderUsageTag(); return; }
  // A running conversation reports its own (more accurate) numbers; only take
  // the window from the server then, so switching back to a live run does not
  // replace them with an estimate.
  const running = !!(inflight && inflight.convId === convId);
  try {
    const node = leafId();
    const url = `/api/conversations/${encodeURIComponent(convId)}/context` + (node ? `?node=${encodeURIComponent(node)}` : "");
    const c = await (await fetch(url)).json();
    if (currentConvId !== convId || !c) return;
    const s = statsFor(convId);
    if (running && s.ctxTokens > 0) {
      if (c.window) {
        s.ctxWindow = c.window;
        s.ctxPct = Math.round((s.ctxTokens / c.window) * 100);
      }
    } else if (c.window) {
      s.ctxTokens = c.tokens || 0;
      s.ctxWindow = c.window;
      s.ctxPct = Math.round((s.ctxTokens / c.window) * 100);
    }
    renderUsageTag();
  } catch (e) { /* header stats are best-effort */ }
}

function fmtNum(n) {
  if (n >= 1000000) return (n / 1000000).toFixed(1) + "M";
  if (n >= 1000) return (n / 1000).toFixed(1) + "k";
  return String(n);
}

// toolBlock renders one tool invocation as a collapsible block. File writes
// show a +added/-removed summary; the full content is in the detail view.
function toolBlock(step) {
  const div = document.createElement("details");
  div.className = "tool-block";
  const sum = document.createElement("summary");
  sum.className = "tool-label";
  const label = t("tool") + step.name;
  if (step.name === "write_file") {
    const p = parseWriteFileResult(step.result);
    if (p) {
      const stats = document.createElement("span");
      stats.className = "tool-stats";
      stats.textContent = `+${p.added} -${p.removed}`;
      stats.style.color = p.added ? "var(--success)" : "var(--label3)";
      sum.appendChild(stats);
      sum.appendChild(document.createTextNode(" " + label));
    } else {
      sum.textContent = label;
    }
  } else {
    sum.textContent = label;
  }
  div.appendChild(sum);
  const body = document.createElement("div");
  body.className = "tool-body";
  if (step.args) {
    const lab = document.createElement("div");
    lab.className = "tool-detail-label";
    lab.textContent = t("detailArgs");
    const a = document.createElement("pre");
    a.className = "tool-args";
    a.textContent = step.args;
    body.appendChild(lab);
    body.appendChild(a);
  }
  if (step.result) {
    const lab = document.createElement("div");
    lab.className = "tool-detail-label";
    lab.textContent = t("detailResult");
    const r = document.createElement("pre");
    r.className = "tool-result";
    r.textContent = step.result;
    body.appendChild(lab);
    body.appendChild(r);
  }
  div.appendChild(body);
  return div;
}

// parseWriteFileResult extracts {added, removed} from a write_file result
// string like "wrote 123 bytes to path (+5 -2)".
function parseWriteFileResult(result) {
  const m = String(result || "").match(/\+(\d+)\s+-(\d+)/);
  return m ? { added: parseInt(m[1], 10), removed: parseInt(m[2], 10) } : null;
}

// timelineBlock renders the interleaved activity timeline (thinking chunks and
// tool calls in chronological order).
function timelineBlock(timeline) {
  const det = document.createElement("details");
  det.className = "timeline";
  const sum = document.createElement("summary");
  const tools = timeline.filter((i) => i.kind === "tool").length;
  sum.textContent = `${t("activity")} · ${timeline.length}${tools ? " · " + t("tool") + tools : ""}`;
  det.appendChild(sum);
  const list = document.createElement("div");
  list.className = "timeline-list";
  for (const item of timeline) {
    if (item.kind === "thinking") {
      const div = document.createElement("div");
      div.className = "timeline-thinking";
      div.textContent = "💭 " + item.text;
      list.appendChild(div);
    } else if (item.kind === "tool" && item.step) {
      list.appendChild(toolBlock(item.step));
    }
  }
  det.appendChild(list);
  return det;
}

function renderMessages() {
  emptyState.style.display = activePath.length ? "none" : "block";
  messagesEl.innerHTML = "";

  activePath.forEach((id) => {
    const node = conv.nodes[id];
    const wrap = document.createElement("div");
    wrap.className = "msg-row";
    wrap.id = "node-" + id;

    if (node.role === "assistant" && node.timeline && node.timeline.length) {
      wrap.appendChild(timelineBlock(node.timeline));
    } else if (node.role === "assistant" && node.steps && node.steps.length) {
      // Fallback for old conversations without a timeline: collapsed tool blocks.
      const det = document.createElement("details");
      det.className = "timeline";
      const sum = document.createElement("summary");
      sum.textContent = t("activity") + " · " + node.steps.length;
      det.appendChild(sum);
      const list = document.createElement("div");
      list.className = "timeline-list";
      for (const s of node.steps) list.appendChild(toolBlock(s));
      det.appendChild(list);
      wrap.appendChild(det);
    }
    const msg = document.createElement("div");
    msg.className = "msg " + (node.role === "user" ? "user" : "assistant");
    if (id === forkId) msg.classList.add("fork");
    const bubble = document.createElement("div");
    bubble.className = "bubble";
    if (node.role === "assistant") renderMarkdown(node.content || "", bubble);
    else bubble.textContent = node.content || "";
    msg.appendChild(bubble);
    wrap.appendChild(msg);

    // Knowledge base confirmation buttons on the ask message.
    if (kbAsk && kbAsk.convId === currentConvId && kbAsk.assistantId === id) {
      const acts = document.createElement("div");
      acts.className = "kb-actions";
      const useBtn = document.createElement("button");
      useBtn.className = "primary";
      useBtn.textContent = t("kbUse") + "「" + kbAsk.kb + "」";
      useBtn.addEventListener("click", () => confirmKB("use"));
      const denyBtn = document.createElement("button");
      denyBtn.className = "ghost";
      denyBtn.textContent = t("kbDeny");
      denyBtn.addEventListener("click", () => confirmKB("deny"));
      acts.append(useBtn, denyBtn);
      wrap.appendChild(acts);
    }

    const meta = document.createElement("div");
    meta.className = "meta";
    const children = node.children || [];
    if (children.length > 1) {
      const cur = children.includes(branchChoice[id]) ? branchChoice[id] : children[0];
      const idx = children.indexOf(cur);
      const sw = document.createElement("span");
      sw.className = "branch-switch";
      const prev = document.createElement("button"); prev.textContent = "◀";
      prev.addEventListener("click", () => stepBranch(id, -1));
      const next = document.createElement("button"); next.textContent = "▶";
      next.addEventListener("click", () => stepBranch(id, 1));
      const lbl = document.createElement("span"); lbl.textContent = `${idx + 1}/${children.length}`;
      sw.append(prev, lbl, next);
      meta.appendChild(sw);
    }
    const fork = document.createElement("button");
    fork.textContent = t("branchHere");
    fork.addEventListener("click", () => { forkId = forkId === id ? null : id; render(); });
    meta.appendChild(fork);
    if (node.parent) {
      const del = document.createElement("button");
      del.textContent = "🗑";
      del.title = t("delete");
      del.addEventListener("click", async () => {
        if (!confirm(t("deleteMsg"))) return;
        await fetch(`/api/conversations/${currentConvId}/nodes/${id}`, { method: "DELETE" });
        await reloadConversation();
      });
      meta.appendChild(del);
    }
    wrap.appendChild(meta);
    messagesEl.appendChild(wrap);
  });

  // fork bar
  const leaf = leafId();
  if (forkId && forkId !== leaf && conv.nodes[forkId]) {
    forkBar.classList.remove("hidden");
    forkText.textContent = truncate(conv.nodes[forkId].content, 60);
  } else {
    forkBar.classList.add("hidden");
  }

  // In-flight partial exchange (record live refs for in-place streaming updates)
  live = null;
  if (inflight && activeConvId === currentConvId) {
    live = { assistantEl: null, statusBar: null, timelineEl: null, timelineSum: null, timelineList: null, swarmEl: null };
    if (inflight.userText) {
      const u = document.createElement("div"); u.className = "msg user";
      const ub = document.createElement("div"); ub.className = "bubble"; ub.textContent = inflight.userText;
      u.appendChild(ub); messagesEl.appendChild(u);
    }
    // Interleaved activity timeline: thinking chunks and tool calls in order.
    if (inflight.timeline && inflight.timeline.length) {
      const det = document.createElement("details");
      det.className = "timeline";
      det.open = !inflight.text;
      const sum = document.createElement("summary");
      sum.textContent = t("activity") + " · " + inflight.timeline.length;
      det.appendChild(sum);
      const list = document.createElement("div");
      list.className = "timeline-list";
      det.appendChild(list);
      messagesEl.appendChild(det);
      live.timelineEl = det; live.timelineSum = sum; live.timelineList = list;
      fillTimelineList(list, inflight.timeline);
    }
    if (inflight.swarm) {
      const det = swarmPanelEl(inflight.swarm);
      messagesEl.appendChild(det);
      live.swarmEl = det;
    }
    const msg = document.createElement("div"); msg.className = "msg assistant";
    // Persistent status bar above the bubble: always shows running state,
    // step count, elapsed time and generation speed — even while the body
    // already has streamed text (the agent is still working between rounds).
    const statusBar = document.createElement("div");
    statusBar.className = "status-bar";
    msg.appendChild(statusBar);
    const bubble = document.createElement("div"); bubble.className = "bubble";
    setBubbleStatus(bubble, inflight);
    renderStatusBar(statusBar, inflight);
    msg.appendChild(bubble); messagesEl.appendChild(msg);
    live.assistantEl = bubble;
    live.statusBar = statusBar;
  }

  scrollDown();
}

// Track whether the reader is at the bottom so streaming follows only then.
messagesEl.addEventListener("scroll", () => { stickToBottom = atBottom(); }, { passive: true });

// fillTimelineList renders (or re-renders) the live timeline items.
function fillTimelineList(list, timeline) {
  list.innerHTML = "";
  for (const item of timeline) {
    if (item.kind === "thinking") {
      const div = document.createElement("div");
      div.className = "timeline-thinking";
      div.textContent = "💭 " + item.text;
      list.appendChild(div);
    } else if (item.kind === "tool" && item.step) {
      list.appendChild(toolBlock(item.step));
    }
  }
}

function setBubbleStatus(bubble, inf) {
  if (inf.text) {
    bubble.classList.remove("streaming");
    renderMarkdown(inf.text, bubble);
  } else {
    bubble.classList.remove("md");
    // Only the placeholder lives here: elapsed time, step count and speed are
    // shown by the status bar above the bubble, so repeating them here printed
    // "运行中 · 15s" twice.
    bubble.textContent = t("running");
    bubble.classList.add("streaming");
  }
}

// fmtDuration renders seconds as "Xm Ys" (or "Xs" when under a minute).
function fmtDuration(sec) {
  if (sec < 60) return sec + "s";
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return m + "m " + s + "s";
}

// renderStatusBar keeps a persistent run-state line above the assistant
// bubble: step count, elapsed time and generation speed (tok/s). It stays
// visible even after the body starts streaming, so the user always sees that
// the agent is still working and how fast it is going.
function renderStatusBar(el, inf) {
  if (!el || !inf) return;
  const elapsed = inf.startedAt ? Math.floor((Date.now() - inf.startedAt) / 1000) : 0;
  const n = (inf.steps || []).length;
  const speed = elapsed > 0 && inf.tokensOut > 0 ? Math.round(inf.tokensOut / elapsed) : 0;
  const parts = [t("running")];
  if (n > 0) parts.push(n + " " + t("tool"));
  if (elapsed > 0) parts.push(fmtDuration(elapsed));
  if (speed > 0) parts.push(speed + " tok/s");
  el.textContent = parts.join(" · ");
  el.classList.remove("hidden");
}

// Swarm panel: shows phase and each worker's live activity.
function swarmPhaseLabel(phase) {
  const key = phase === "planning" || phase === "working" || phase === "monitoring" || phase === "accepting" ? phase : "starting";
  return st(key);
}

function swarmPanelEl(swarm) {
  const det = document.createElement("details");
  det.className = "swarm";
  det.open = true;
  const sum = document.createElement("summary");
  sum.textContent = "🐝 " + st("swarm") + " · " + ((swarm.subtasks || []).length) + " · " + swarmPhaseLabel(swarm.phase);
  det.appendChild(sum);
  const ul = document.createElement("ul");
  ul.className = "swarm-list";
  det.appendChild(ul);
  fillSwarmList(ul, swarm);
  return det;
}

function workerActivityLine(sts) {
  if (sts.state === "done") return truncate(sts.result || sts.text || "", 60);
  if (sts.state === "stuck") return st("stuckWait");
  if (sts.state === "monitor") return "⟳ " + st("monitoring");
  if (sts.state === "pending") return st("starting");
  const last = sts.last;
  if (!last) return st("starting");
  if (last.kind === "thinking") return "💭 " + st("thinkingNow") + ": " + truncate(last.text, 60);
  if (last.kind === "tool_start") return "🛠 " + st("toolNow") + ": " + last.text;
  if (last.kind === "tool_result") return "🛠 " + truncate(last.text, 60);
  return "✍️ " + truncate(last.text, 60);
}

function fillSwarmDetail(body, sts) {
  body.innerHTML = "";
  const timeline = sts.timeline || [];
  if (timeline.length) {
    for (const item of timeline) {
      if (item.kind === "thinking") {
        const sec = document.createElement("div");
        sec.className = "swarm-detail-section";
        const lab = document.createElement("div");
        lab.className = "swarm-detail-label";
        lab.textContent = "💭 " + st("thinkingNow");
        const pre = document.createElement("pre");
        pre.className = "swarm-detail-pre thinking-pre";
        pre.textContent = item.text;
        sec.appendChild(lab); sec.appendChild(pre);
        body.appendChild(sec);
      } else if (item.kind === "tool" && item.step) {
        const tl = item.step;
        const sec = document.createElement("div");
        sec.className = "swarm-detail-section";
        const lab = document.createElement("div");
        lab.className = "swarm-detail-label";
        lab.textContent = "🛠 " + st("toolNow") + ": " + tl.name;
        const pre = document.createElement("pre");
        pre.className = "swarm-detail-pre";
        if (tl.result) {
          pre.textContent = (tl.args ? tl.args + "\n" : "") + tl.result;
        } else {
          pre.textContent = tl.args ? tl.args + "\n" : "";
          pre.appendChild(spinnerEl("xs"));
        }
        sec.appendChild(lab); sec.appendChild(pre);
        body.appendChild(sec);
      }
    }
  } else if (sts.thinking) {
    // Fallback for old persisted shapes.
    const sec = document.createElement("div");
    sec.className = "swarm-detail-section";
    const lab = document.createElement("div");
    lab.className = "swarm-detail-label";
    lab.textContent = "💭 " + st("thinkingNow");
    const pre = document.createElement("pre");
    pre.className = "swarm-detail-pre thinking-pre";
    pre.textContent = sts.thinking;
    sec.appendChild(lab); sec.appendChild(pre);
    body.appendChild(sec);
  }
  for (const tl of (sts.tools || [])) {
    const sec = document.createElement("div");
    sec.className = "swarm-detail-section";
    const lab = document.createElement("div");
    lab.className = "swarm-detail-label";
    lab.textContent = "🛠 " + st("toolNow") + ": " + tl.name;
    const pre = document.createElement("pre");
    pre.className = "swarm-detail-pre";
    if (tl.result) {
      pre.textContent = (tl.args ? tl.args + "\n" : "") + tl.result;
    } else {
      pre.textContent = tl.args ? tl.args + "\n" : "";
      pre.appendChild(spinnerEl("xs"));
    }
    sec.appendChild(lab); sec.appendChild(pre);
    body.appendChild(sec);
  }
  if (sts.text) {
    const sec = document.createElement("div");
    sec.className = "swarm-detail-section";
    const lab = document.createElement("div");
    lab.className = "swarm-detail-label";
    lab.textContent = "✍️";
    const pre = document.createElement("pre");
    pre.className = "swarm-detail-pre";
    pre.textContent = sts.text;
    sec.appendChild(lab); sec.appendChild(pre);
    body.appendChild(sec);
  }
  if (!body.children.length) {
    const p = document.createElement("div");
    p.className = "swarm-detail-label";
    p.textContent = st("starting");
    body.appendChild(p);
  }
}

function fillSwarmList(ul, swarm) {
  if (!swarm.open) swarm.open = new Set();
  ul.innerHTML = "";
  for (const s of swarm.subtasks || []) {
    const sts = swarm.statuses[s.id] || { title: s.title, state: "pending" };
    const det = document.createElement("details");
    det.className = "swarm-item";
    det.open = swarm.open.has(s.id);
    const sum = document.createElement("summary");
    const dot = document.createElement("span");
    dot.className = "swarm-state " + sts.state;
    if (sts.state === "running") {
      dot.classList.add("spin");
      dot.textContent = "";
    } else {
      dot.textContent = sts.state === "done" ? "✓" : sts.state === "stuck" ? "!" : sts.state === "monitor" ? "⟳" : "·";
    }
    const title = document.createElement("span");
    title.className = "swarm-title";
    title.textContent = sts.title || s.title || s.id;
    const act = document.createElement("span");
    act.className = "swarm-activity";
    act.textContent = workerActivityLine(sts);
    sum.appendChild(dot); sum.appendChild(title); sum.appendChild(act);
    det.appendChild(sum);
    const body = document.createElement("div");
    body.className = "swarm-detail";
    fillSwarmDetail(body, sts);
    det.appendChild(body);
    det.addEventListener("toggle", () => { if (det.open) swarm.open.add(s.id); else swarm.open.delete(s.id); });
    ul.appendChild(det);
  }
  // Keep expanded running workers scrolled to their latest thinking.
  ul.querySelectorAll("details.swarm-item[open]").forEach((d) => {
    d.querySelectorAll(".thinking-pre").forEach((pre) => { pre.scrollTop = pre.scrollHeight; });
  });
}

// patchInflight updates the in-flight DOM in place (no full re-render), which
// keeps streaming smooth even for very long conversations.
function patchInflight() {
  if (!live || currentConvId !== activeConvId || !inflight) return;

  if (inflight.swarm && live.swarmEl) {
    live.swarmEl.querySelector("summary").textContent = "🐝 " + st("swarm") + " · " + ((inflight.swarm.subtasks || []).length) + " · " + swarmPhaseLabel(inflight.swarm.phase);
    fillSwarmList(live.swarmEl.querySelector(".swarm-list"), inflight.swarm);
  }

  // Update the live interleaved timeline (thinking chunks + tool calls).
  if (inflight.timeline && inflight.timeline.length) {
    if (!live.timelineEl) {
      const det = document.createElement("details");
      det.className = "timeline";
      det.open = !inflight.text;
      const sum = document.createElement("summary");
      const list = document.createElement("div");
      list.className = "timeline-list";
      det.appendChild(sum); det.appendChild(list);
      const anchor = live.assistantEl ? live.assistantEl.parentElement : null;
      messagesEl.insertBefore(det, anchor);
      live.timelineEl = det; live.timelineSum = sum; live.timelineList = list;
    }
    live.timelineSum.textContent = t("activity") + " · " + inflight.timeline.length;
    fillTimelineList(live.timelineList, inflight.timeline);
    live.timelineEl.open = !inflight.text;
  }

  if (live.assistantEl) setBubbleStatus(live.assistantEl, inflight);
  scrollDown();
}

// Elapsed-time ticker: refreshes the running bubble + status bar once per
// second so duration and generation speed count up live even between SSE
// chunks. It is keyed on the in-flight run, NOT on the live DOM refs: a
// conversation switch clears `live`, and stopping the ticker there froze the
// elapsed time for the rest of the run.
let elapsedTimer = null;
function startElapsedTimer() {
  if (elapsedTimer) return;
  elapsedTimer = setInterval(() => {
    if (!inflight) { stopElapsedTimer(); return; }
    if (live && live.statusBar) renderStatusBar(live.statusBar, inflight);
    updateSpeed();
  }, 1000);
}
function stopElapsedTimer() {
  if (elapsedTimer) { clearInterval(elapsedTimer); elapsedTimer = null; }
}

// updateSpeed recomputes tokens/second from the in-flight counters and pushes
// it into the shared header stats.
function updateSpeed() {
  if (!inflight || !inflight.startedAt) return;
  const elapsed = (Date.now() - inflight.startedAt) / 1000;
  const speed = elapsed > 0 && inflight.tokensOut > 0 ? Math.round(inflight.tokensOut / elapsed) : 0;
  inflight.tokPerSec = speed;
  // Record the speed on the conversation that is running, not on whichever
  // conversation happens to be on screen.
  statsFor(inflight.convId).speed = speed;
  renderUsageTag();
}

function renderOverview() {
  overviewList.innerHTML = "";
  if (!conv) return;
  let round = 0;
  for (const id of activePath) {
    const node = conv.nodes[id];
    if (node.role !== "user") continue;
    round++;
    const li = document.createElement("li");
    li.className = "ov-item";
    const num = document.createElement("span");
    num.className = "ov-num";
    num.textContent = round;
    const txt = document.createElement("span");
    txt.className = "ov-text";
    txt.textContent = truncate(node.content, 28);
    li.append(num, txt);
    li.addEventListener("click", () => jumpTo(id));
    overviewList.appendChild(li);
  }
}

function jumpTo(id) {
  const el = document.getElementById("node-" + id);
  if (!el) return;
  el.scrollIntoView({ behavior: "smooth", block: "start" });
  el.classList.remove("flash");
  void el.offsetWidth;
  el.classList.add("flash");
}

function stepBranch(nodeId, dir) {
  const children = conv.nodes[nodeId].children || [];
  if (children.length < 2) return;
  const cur = children.includes(branchChoice[nodeId]) ? branchChoice[nodeId] : children[0];
  branchChoice[nodeId] = children[(children.indexOf(cur) + dir + children.length) % children.length];
  forkId = null;
  render();
}

function render() {
  activePath = computePath();
  renderMessages();
  renderSidebar();
  renderOverview();
}

// Auto-scroll only while the user is "stuck" to the bottom. Streaming used to
// yank the view back down on every delta, so reading earlier messages while the
// agent worked was impossible.
let stickToBottom = true;
const BOTTOM_SLACK = 64; // px

function atBottom() {
  return messagesEl.scrollHeight - messagesEl.scrollTop - messagesEl.clientHeight <= BOTTOM_SLACK;
}

// scrollDown follows the stream while the user stays at the bottom; pass
// force=true to jump down regardless (opening a conversation).
function scrollDown(force) {
  if (!force && !stickToBottom) return;
  messagesEl.scrollTop = messagesEl.scrollHeight;
  stickToBottom = true;
}

/* ---------- data loading -------------------------------------------------- */
async function loadList() { conversations = await (await fetch("/api/conversations")).json(); renderSidebar(); }
async function loadProviders() { providers = await (await fetch("/api/providers")).json(); }
async function loadSkills() { skills = await (await fetch("/api/skills")).json(); renderSkillsList(); }
async function loadConfig() { config = await (await fetch("/api/config")).json(); lang = config.language || "en"; applyI18n(); renderModelTag(); }

function openConversation(id) {
  currentConvId = id;
  forkId = null;
  kbAsk = null;
  branchChoice = {};
  stickToBottom = true; // opening a conversation always starts at the bottom
  reloadConversation();
}
function closeConversation() {
  currentConvId = null; conv = null; activePath = []; forkId = null; branchChoice = {};
  stickToBottom = true;
  render();
  renderUsageTag();
}
async function reloadConversation() {
  if (!currentConvId) return;
  conv = await (await fetch(`/api/conversations/${currentConvId}`)).json();
  activePath = computePath();
  forkId = null;
  render();
  // Header stats are per conversation: show this one's usage right away.
  renderUsageTag();
  refreshConvContext();
}
async function createConversation() {
  const c = await (await fetch("/api/conversations", { method: "POST" })).json();
  conversations.unshift({ id: c.id, title: c.title, created_at: c.created_at, updated_at: c.updated_at });
  openConversation(c.id);
}

/* ---------- sending ------------------------------------------------------- */
function setBusy(on) {
  busy = on;
  sendBtn.disabled = on;
  inputEl.disabled = on;
  modelSelect.disabled = on;
  thinkToggle.disabled = on;
  attachBtn.disabled = on;
}

// Queued prompts: while the agent is working, new prompts wait here, can be
// edited or removed, and are sent automatically when the task finishes. They
// can also be injected immediately (which supersedes the running task).
let sendQueue = [];       // {text, attachments}
let pendingInject = null; // {text, attachments}
let currentAbort = null;  // AbortController of the in-flight request

async function send(opts = {}) {
  let text = opts.text !== undefined ? opts.text : inputEl.value.trim();
  const useAtts = opts.attachments !== undefined ? opts.attachments : attachments;

  // While the agent is working, queue the prompt instead of dropping it.
  if (busy) {
    if (text || useAtts.length) {
      sendQueue.push({ text, attachments: useAtts.slice() });
      if (opts.text === undefined) {
        inputEl.value = "";
        renderInputHighlight();
        attachments = [];
        renderAttachBar();
      }
      renderQueue();
      render();
    }
    return;
  }
  if (!text && !useAtts.length) return;
  if (!currentConvId) await createConversation();
  const convId = currentConvId;
  if (opts.text === undefined) {
    inputEl.value = "";
    renderInputHighlight();
  }

  // "/swarm" prefix enables swarm mode for this message.
  let swarm = false;
  if (/^\/swarm\b/.test(text)) {
    swarm = true;
    text = text.replace(/^\/swarm\b/, "").trim();
  }

  const parentId = forkId || leafId();
  const skill = pendingSkill;
  pendingSkill = null;

  inflight = { convId, userText: (swarm ? "/swarm " : "") + (text || "(attachment)"), text: "", thinking: "", steps: [], timeline: [], status: "running", startedAt: Date.now(), tokensOut: 0, tokPerSec: 0, swarm: swarm ? { task: text, phase: "starting", subtasks: [], statuses: {} } : null };
  activeConvId = convId;

  setBusy(true);
  startElapsedTimer();
  render();
  let shownError = false;
  let doneIds = null;
  let aborted = false;
  currentAbort = new AbortController();

  try {
    const resp = await fetch(`/api/conversations/${convId}/messages`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      signal: currentAbort.signal,
      body: JSON.stringify({
        parent_id: parentId,
        content: text,
        thinking: thinkingOn,
        reasoning_effort: reasoningLevel,
        swarm,
        skill,
        attachments: useAtts,
        kb: opts.kb || null,
        kb_confirm: opts.kbConfirm || null,
      }),
    });
    if (!resp.ok) {
      inflight.status = "error";
      inflight.text = t("error") + (await resp.text());
      if (currentConvId === convId) render();
      return;
    }
    const reader = resp.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let idx, changed = false;
      while ((idx = buf.indexOf("\n\n")) !== -1) {
        const raw = buf.slice(0, idx); buf = buf.slice(idx + 2);
        for (const line of raw.split("\n")) {
          if (!line.startsWith("data: ")) continue;
          const ev = JSON.parse(line.slice(6));
          if (ev.type === "thinking") {
            inflight.thinking += ev.text;
            const last = inflight.timeline[inflight.timeline.length - 1];
            if (last && last.kind === "thinking") last.text += ev.text;
            else inflight.timeline.push({ kind: "thinking", text: ev.text });
            changed = true;
          }
          else if (ev.type === "delta") { inflight.text += ev.text; inflight.tokensOut += Math.ceil(ev.text.length / 4); changed = true; }
          else if (ev.type === "tool_start") {
            const step = { name: ev.name, args: ev.arguments || "", result: "" };
            inflight.steps.push(step);
            inflight.timeline.push({ kind: "tool", step });
            changed = true;
          }
          else if (ev.type === "tool_result") {
            // Match by id via the last tool step without a result.
            for (let i = inflight.steps.length - 1; i >= 0; i--) {
              if (!inflight.steps[i].result) { inflight.steps[i].result = ev.result; break; }
            }
            changed = true;
          }
          else if (ev.type === "swarm_start" && inflight.swarm) { inflight.swarm.task = ev.data.task; changed = true; }
          else if (ev.type === "swarm_phase" && inflight.swarm) { inflight.swarm.phase = ev.data.phase; changed = true; }
          else if (ev.type === "swarm_plan" && inflight.swarm) {
            inflight.swarm.subtasks = ev.data.subtasks || [];
            for (const s of inflight.swarm.subtasks) {
              if (!inflight.swarm.statuses[s.id]) inflight.swarm.statuses[s.id] = { title: s.title, state: "pending", text: "", timeline: [], last: null };
            }
            changed = true;
          }
          else if (ev.type === "swarm_worker" && inflight.swarm) {
            const sts = inflight.swarm.statuses[ev.data.id] || (inflight.swarm.statuses[ev.data.id] = { title: ev.data.title, text: "", timeline: [], last: null });
            if (ev.data.title) sts.title = ev.data.title;
            sts.state = ev.data.state;
            if (ev.data.result !== undefined) sts.result = ev.data.result;
            changed = true;
          }
          else if (ev.type === "swarm_worker_activity" && inflight.swarm) {
            const sts = inflight.swarm.statuses[ev.data.id] || (inflight.swarm.statuses[ev.data.id] = { title: "", state: "running", text: "", timeline: [], last: null });
            if (ev.data.kind === "thinking") {
              const last = sts.timeline[sts.timeline.length - 1];
              if (last && last.kind === "thinking") last.text += ev.data.text;
              else sts.timeline.push({ kind: "thinking", text: ev.data.text });
              sts.last = { kind: "thinking", text: ev.data.text };
            }
            else if (ev.data.kind === "delta") { sts.text += ev.data.text; sts.last = { kind: "delta", text: sts.text }; }
            else if (ev.data.kind === "tool_start") { sts.timeline.push({ kind: "tool", step: { name: ev.data.name, args: ev.data.args, result: "" } }); sts.last = { kind: "tool_start", text: ev.data.name }; }
            else if (ev.data.kind === "tool_result") {
              for (let i = sts.timeline.length - 1; i >= 0; i--) {
                const it = sts.timeline[i];
                if (it.kind === "tool" && it.step && !it.step.result) { it.step.result = ev.data.result; break; }
              }
              sts.last = { kind: "tool_result", text: truncate(ev.data.result, 60) };
            }
            changed = true;
          }
          else if (ev.type === "usage") { renderUsage(ev.data, convId); if (inflight && ev.data && ev.data.completion_tokens) { inflight.tokensOut = ev.data.completion_tokens; } updateSpeed(); }
          else if (ev.type === "context") { renderContext(ev.data, convId); }
          else if (ev.type === "error") { shownError = true; inflight.status = "error"; inflight.text = (inflight.text || t("error")) + ev.message; changed = true; }
          else if (ev.type === "kb_ask") { kbAsk = { convId, kb: ev.data.kb, assistantId: null }; changed = true; }
          else if (ev.type === "done") { doneIds = ev; }
        }
      }
      if (changed && currentConvId === convId) patchInflight();
    }
    if (doneIds && doneIds.user_id) branchChoice[parentId] = doneIds.user_id;
    if (kbAsk && kbAsk.convId === convId && doneIds && doneIds.assistant_id) kbAsk.assistantId = doneIds.assistant_id;
    forkId = null;
  } catch (e) {
    if (e.name === "AbortError") {
      aborted = true;
    } else if (!inflight.text && !shownError) {
      inflight.status = "error";
      inflight.text = t("error") + e.message;
    }
    if (currentConvId === convId) patchInflight();
  } finally {
    setBusy(false);
    stopElapsedTimer();
    // The run is over: drop its speed from the header instead of leaving a
    // stale "N tok/s" next to the token counts.
    statsFor(convId).speed = 0;
    renderUsageTag();
    inflight = null;
    activeConvId = null;
    live = null;
    currentAbort = null;
    if (opts.attachments === undefined) {
      attachments = [];
      renderAttachBar();
    }
  }

  // Chain queued work: an injected prompt goes first, then the queue.
  if (pendingInject) {
    const p = pendingInject;
    pendingInject = null;
    renderQueue();
    await send({ text: p.text, attachments: p.attachments });
    return;
  }
  if (!aborted && sendQueue.length) {
    const n = sendQueue.shift();
    renderQueue();
    await send({ text: n.text, attachments: n.attachments });
    return;
  }
  try { await loadList(); await reloadConversation(); } catch (e) { /* ignore */ }
}

/* ---------- queued prompts ------------------------------------------------ */
function renderQueue() {
  queueBar.innerHTML = "";
  if (!sendQueue.length) {
    queueBar.classList.add("hidden");
    return;
  }
  queueBar.classList.remove("hidden");
  sendQueue.forEach((item, idx) => {
    const chip = document.createElement("div");
    chip.className = "queue-item";
    const txt = document.createElement("span");
    txt.className = "queue-text";
    txt.textContent = item.text || "(attachment)";
    txt.title = item.text;
    chip.appendChild(txt);
    const edit = document.createElement("button");
    edit.className = "icon-btn";
    edit.textContent = "✎";
    edit.title = t("edit");
    edit.addEventListener("click", () => editQueued(idx));
    const del = document.createElement("button");
    del.className = "icon-btn";
    del.textContent = "✕";
    del.title = t("delete");
    del.addEventListener("click", () => { sendQueue.splice(idx, 1); renderQueue(); });
    const inject = document.createElement("button");
    inject.className = "ghost inject";
    inject.textContent = t("injectNow");
    inject.addEventListener("click", () => injectQueued(idx));
    chip.append(txt, edit, del, inject);
    queueBar.appendChild(chip);
  });
}

function editQueued(idx) {
  const item = sendQueue.splice(idx, 1)[0];
  inputEl.value = item.text;
  attachments = item.attachments.slice();
  renderInputHighlight();
  renderAttachBar();
  renderQueue();
  render();
  inputEl.focus();
}

function injectQueued(idx) {
  const item = sendQueue.splice(idx, 1)[0];
  pendingInject = item;
  renderQueue();
  if (currentAbort) currentAbort.abort();
}

/* ---------- attachments --------------------------------------------------- */
function renderAttachBar() {
  attachBar.innerHTML = "";
  attachBar.classList.toggle("hidden", !attachments.length);
  for (const a of attachments) {
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.textContent = a.name;
    const x = document.createElement("button");
    x.textContent = "✕";
    x.addEventListener("click", () => { attachments = attachments.filter((v) => v !== a); renderAttachBar(); });
    chip.appendChild(x);
    attachBar.appendChild(chip);
  }
}

function readFiles(files) {
  for (const f of files) {
    const reader = new FileReader();
    if (f.type.startsWith("image/")) {
      reader.onload = () => {
        const dataUrl = reader.result;
        const comma = dataUrl.indexOf(",");
        attachments.push({ name: f.name, type: "image", media_type: f.type, data: dataUrl.slice(comma + 1) });
        renderAttachBar();
      };
      reader.readAsDataURL(f);
    } else {
      reader.onload = () => {
        attachments.push({ name: f.name, type: "text", content: String(reader.result || "") });
        renderAttachBar();
      };
      reader.readAsText(f);
    }
  }
}

/* ---------- @-mentions, /commands and input highlighting ----------------- */
const COMMANDS = [{ cmd: "/swarm", label: "swarm" }];

// Mention menu state: the items currently shown and the keyboard-highlighted
// one, so Up/Down/Enter/Tab behave like a normal completion popup instead of
// Enter sending a half-typed "@Ra" or "|Ra".
let mentionItems = [];
let mentionActive = -1;

function hideMentionMenu() {
  mentionMenu.classList.add("hidden");
  mentionItems = [];
  mentionActive = -1;
}

// setMentionItems fills the menu and wires the items to their pick handlers.
function setMentionItems(items) {
  mentionMenu.innerHTML = "";
  mentionItems = items;
  mentionActive = -1;
  items.forEach((it, i) => {
    const div = document.createElement("div");
    div.className = "mention-item";
    div.textContent = it.label;
    div.addEventListener("mousemove", () => setMentionActive(i, false));
    div.addEventListener("mousedown", (e) => { e.preventDefault(); it.pick(); });
    mentionMenu.appendChild(div);
  });
}

function setMentionActive(i, scroll) {
  if (!mentionItems.length) return;
  mentionActive = (i + mentionItems.length) % mentionItems.length;
  [...mentionMenu.children].forEach((el, n) => el.classList.toggle("active", n === mentionActive));
  if (scroll !== false) {
    const el = mentionMenu.children[mentionActive];
    if (el) el.scrollIntoView({ block: "nearest" });
  }
}

// showMenuAtInput parks the menu just above the composer input, clamped to the
// viewport so a long list can neither run off-screen nor be cut off.
function showMenuAtInput() {
  mentionMenu.classList.remove("hidden");
  const rect = inputEl.getBoundingClientRect();
  const w = mentionMenu.offsetWidth || 240;
  let left = Math.min(Math.max(8, rect.left), window.innerWidth - w - 8);
  let top = rect.top - mentionMenu.offsetHeight - 6;
  if (top < 8) top = Math.min(rect.bottom + 6, window.innerHeight - mentionMenu.offsetHeight - 8);
  mentionMenu.style.left = Math.round(left) + "px";
  mentionMenu.style.top = Math.round(top) + "px";
}

function updateCommandMenu() {
  const text = inputEl.value;
  const caret = inputEl.selectionStart;
  const before = text.slice(0, caret);

  // @ skill mention
  const am = before.match(/@([\w-]*)$/);
  if (am) {
    const q = am[1].toLowerCase();
    const matches = skills.filter((s) => s.name.toLowerCase().includes(q)).slice(0, 6);
    if (!matches.length) { hideMentionMenu(); return; }
    setMentionItems(matches.map((s) => ({
      label: "@" + s.name + " · " + (s.description || ""),
      pick: () => chooseSkill(s, am.index),
    })));
    showMenuAtInput();
    setMentionActive(0, false);
    return;
  }

  // / slash command (only at the start of the message)
  const cm = before.match(/^\/([\w-]*)$/);
  if (cm) {
    const q = cm[1].toLowerCase();
    const matches = COMMANDS.filter((c) => c.cmd.slice(1).startsWith(q));
    if (!matches.length) { hideMentionMenu(); return; }
    setMentionItems(matches.map((c) => ({
      label: c.cmd + " — " + st(c.label),
      pick: () => chooseCommand(c, 0),
    })));
    showMenuAtInput();
    setMentionActive(0, false);
    return;
  }

  // | knowledge base (suffix form)
  const km = before.match(/\|([\p{L}\p{N}_-]*)$/u);
  if (km) {
    if (!kbList.length) { hideMentionMenu(); return; }
    const q = km[1].toLowerCase();
    const matches = kbList.filter((k) => k.name.toLowerCase().includes(q)).slice(0, 8);
    if (!matches.length) { hideMentionMenu(); return; }
    setMentionItems(matches.map((k) => ({
      label: "|" + k.name + " — " + t("kbDocs").replace("{n}", k.docs),
      pick: () => chooseKB(k, km.index),
    })));
    showMenuAtInput();
    setMentionActive(0, false);
    return;
  }

  hideMentionMenu();
}

// menuKey handles keys while the mention menu is open. Returns true when the
// key was consumed (so Enter picks instead of sending).
function menuKey(e) {
  if (mentionMenu.classList.contains("hidden") || !mentionItems.length) return false;
  if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    const dir = e.key === "ArrowDown" ? 1 : -1;
    setMentionActive((mentionActive < 0 ? (dir > 0 ? 0 : -1) : mentionActive + dir), true);
    return true;
  }
  if (e.key === "Enter" || e.key === "Tab") {
    const it = mentionItems[mentionActive >= 0 ? mentionActive : 0];
    if (!it) return false;
    it.pick();
    return true;
  }
  if (e.key === "Escape") { hideMentionMenu(); return true; }
  return false;
}

// placeCaretAfter puts the caret right after a freshly inserted token.
function placeCaretAfter(pos) {
  inputEl.focus();
  inputEl.setSelectionRange(pos, pos);
}

function chooseKB(k, pipeIndex) {
  const text = inputEl.value;
  const caret = inputEl.selectionStart;
  // Replace only the partial "|xxx" being completed, keep the rest of the text,
  // and put the selector at the end: the server only honours a trailing "|kb",
  // so inserting it mid-sentence would silently do nothing.
  const head = (text.slice(0, pipeIndex) + text.slice(caret)).replace(/\s+$/, "");
  // Trailing space closes the menu: the "|kb" token is complete now.
  const insert = (head ? " " : "") + "|" + k.name + " ";
  inputEl.value = head + insert;
  hideMentionMenu();
  renderInputHighlight();
  placeCaretAfter(inputEl.value.length);
}

function chooseSkill(s, atIndex) {
  const text = inputEl.value;
  const insert = "@" + s.name + " ";
  const caret = inputEl.selectionStart;
  inputEl.value = text.slice(0, atIndex) + insert + text.slice(caret);
  pendingSkill = s.name;
  hideMentionMenu();
  renderInputHighlight();
  placeCaretAfter(atIndex + insert.length);
}

function chooseCommand(c, atIndex) {
  const text = inputEl.value;
  const insert = c.cmd + " ";
  const caret = inputEl.selectionStart;
  inputEl.value = text.slice(0, atIndex) + insert + text.slice(caret);
  hideMentionMenu();
  renderInputHighlight();
  placeCaretAfter(atIndex + insert.length);
}

// renderInputHighlight paints /command (light blue), @skill (light yellow) and
// |knowledge-base (light green) behind the transparent-background textarea.
//
// Only tokens that actually do something are painted: "/x" is a command only at
// the very start of the message, "@x" only when a skill with that name exists,
// "|x" only when a knowledge base with that name exists, and a token must start
// at a word boundary — so "/Users" in a path, "@b" in a@b.com, and "|x" inside
// ordinary text/code stay plain text instead of turning into misleading chips.
function renderInputHighlight() {
  const text = inputEl.value;
  inputHighlight.innerHTML = "";
  if (!text) { inputHighlight.appendChild(document.createTextNode(" ")); return; }

  const skillNames = new Set(skills.map((s) => s.name.toLowerCase()));
  const kbNames = new Set(kbList.map((k) => k.name.toLowerCase()));
  const cmdNames = COMMANDS.map((c) => c.cmd);

  const re = /(^|[\s(（[{,，;；:"'“])([/@|][\w\-\u4e00-\u9fa5]+)/g;
  let last = 0, m;
  while ((m = re.exec(text)) !== null) {
    const token = m[2];
    const tokenStart = m.index + m[1].length;
    let cls = "";
    if (token.startsWith("/")) {
      // Commands only act at the start of the message.
      if (tokenStart === 0 && cmdNames.some((c) => c === token || c.startsWith(token))) cls = "hl-cmd";
    } else if (token.startsWith("@")) {
      if (skillNames.has(token.slice(1).toLowerCase())) cls = "hl-skill";
    } else if (token.startsWith("|")) {
      if (kbNames.has(token.slice(1).toLowerCase())) cls = "hl-kb";
    }
    if (tokenStart > last) inputHighlight.appendChild(document.createTextNode(text.slice(last, tokenStart)));
    if (cls) {
      const span = document.createElement("span");
      span.className = cls;
      span.textContent = token;
      inputHighlight.appendChild(span);
    } else {
      inputHighlight.appendChild(document.createTextNode(token));
    }
    last = tokenStart + token.length;
  }
  if (last < text.length) inputHighlight.appendChild(document.createTextNode(text.slice(last)));
  inputHighlight.appendChild(document.createTextNode(" ")); // keep wrap in sync
}

/* ---------- composer model select ---------------------------------------- */
function fillModelSelect() {
  const p = providers.find((x) => x.id === config.provider);
  const list = (availableModels && availableModels.length) ? availableModels : ((p && p.models) || []);
  modelSelect.innerHTML = "";
  for (const m of list) {
    const o = document.createElement("option");
    o.value = m; o.textContent = m;
    modelSelect.appendChild(o);
  }
  const cur = config.model;
  if (cur && [...modelSelect.options].some((o) => o.value === cur)) {
    modelSelect.value = cur;
  } else if (cur) {
    const o = document.createElement("option");
    o.value = cur; o.textContent = cur;
    modelSelect.appendChild(o);
    modelSelect.value = cur;
  }
  const custom = document.createElement("option");
  custom.value = "__custom__"; custom.textContent = t("custom");
  modelSelect.appendChild(custom);
}

/* ---------- thinking controls -------------------------------------------- */
function fillThinkLevel() {
  thinkLevel.innerHTML = "";
  for (const v of ["low", "medium", "high"]) {
    const o = document.createElement("option");
    o.value = v; o.textContent = levelName(v);
    thinkLevel.appendChild(o);
  }
  thinkLevel.value = reasoningLevel;
}
function thinkLabel() {
  return { en: "Think", "zh-CN": "思考", "zh-TW": "思考", ja: "思考" }[lang] || "Think";
}
function updateThinkingUI() {
  thinkToggle.classList.toggle("on", thinkingOn);
  thinkToggle.textContent = thinkingOn ? thinkLabel() + "·" + levelName(reasoningLevel) : thinkLabel();
  thinkToggle.setAttribute("aria-pressed", thinkingOn ? "true" : "false");
  thinkLevel.classList.toggle("hidden", !thinkingOn);
}

/* ---------- settings ------------------------------------------------------ */
function fillProviderSelect() {
  const sel = $("cfgProvider");
  sel.innerHTML = "";
  for (const p of providers) {
    const o = document.createElement("option");
    o.value = p.id; o.textContent = p.name;
    sel.appendChild(o);
  }
}
async function openSettings() {
  config = await (await fetch("/api/config")).json();
  const tools = await (await fetch("/api/tools")).json();

  fillProviderSelect();
  $("cfgProvider").value = config.provider || "custom";
  $("cfgBase").value = config.base_url || "";
  $("cfgProtocol").value = config.protocol || "openai";
  $("cfgKey").value = config.api_key || "";
  $("cfgMaxTokens").value = config.max_tokens || 8192;
  $("cfgMaxIterations").value = config.max_iterations || 100;
  $("cfgSystem").value = config.system_prompt || "";
  $("cfgTools").value = JSON.stringify(tools, null, 2);
  $("cfgLanguage").value = config.language || "en";
  $("cfgSwarmWorkers").value = config.swarm_workers || 4;
  $("cfgSwarmTimeout").value = config.swarm_timeout || 300;
  setSwitch("cfgMemory", !!config.memory_enabled);
  $("cfgMemoryMax").value = config.memory_max || 5;
  setSwitch("cfgKbAsk", !!config.kb_ask);
  setSwitch("cfgSearch", !!config.search_enabled);
  $("cfgContextWindow").value = config.context_window || 32768;
  $("cfgContextMode").value = config.context_mode || "trim";
  $("cfgContextThreshold").value = config.context_threshold || 80;
  const mem = await (await fetch("/api/memory")).json();
  $("cfgMemoryEdit").value = mem.content || "";
  applyPreset($("cfgProvider").value);
  renderSkillsList();
  renderKeysList();
  fillKeyProviderSelect();
  switchTab("general");
  overlay.classList.remove("hidden");
}

function applyPreset(id) {
  const p = providers.find((x) => x.id === id);
  if (!p) return;
  $("cfgBase").value = p.base_url;
  $("cfgProtocol").value = p.protocol;
}

function renderSkillsList() {
  const list = $("skillsList");
  list.innerHTML = "";
  if (!skills.length) {
    const li = document.createElement("li");
    li.className = "hint";
    li.textContent = t("noSkills");
    list.appendChild(li);
    return;
  }
  for (const s of skills) {
    const li = document.createElement("li");
    li.className = "skill-item";
    li.textContent = "@" + s.name + (s.description ? " — " + s.description : "");
    list.appendChild(li);
  }
}

function switchTab(name) {
  document.querySelectorAll(".tab-btn").forEach((b) => b.classList.toggle("active", b.dataset.tab === name));
  document.querySelectorAll(".tab-pane").forEach((p) => p.classList.toggle("hidden", p.dataset.pane !== name));
}

/* ---------- Sidebar function switching ------------------------------------ */
let skillsPollTimer = null;
function switchFn(name) {
  fnChat.classList.toggle("active", name === "chat");
  fnSkills.classList.toggle("active", name === "skills");
  fnPlugins.classList.toggle("active", name === "plugins");
  fnKb.classList.toggle("active", name === "kb");
  panelChat.classList.toggle("hidden", name !== "chat");
  panelSkills.classList.toggle("hidden", name !== "skills");
  panelPlugins.classList.toggle("hidden", name !== "plugins");
  panelKb.classList.toggle("hidden", name !== "kb");
  if (name === "skills") { refreshSkills(); startSkillsPoll(); }
  else stopSkillsPoll();
  if (name === "plugins") refreshPlugins();
  if (name === "kb") refreshKB();
}

// startSkillsPoll refreshes the skill list every few seconds while the Skills
// panel is open, so skills added manually (dropped into the skills/ folder)
// appear without a restart.
function startSkillsPoll() {
  if (skillsPollTimer) return;
  skillsPollTimer = setInterval(() => {
    if (panelSkills.classList.contains("hidden")) { stopSkillsPoll(); return; }
    refreshSkills();
  }, 3000);
}
function stopSkillsPoll() {
  if (skillsPollTimer) { clearInterval(skillsPollTimer); skillsPollTimer = null; }
}

async function refreshSkills() {
  skills = await (await fetch("/api/skills")).json();
  renderSkillsPanel();
  renderSkillsList();
}

/* ---------- plugins panel ------------------------------------------------- */
async function refreshPlugins() {
  const list = await (await fetch("/api/plugins")).json();
  pluginsPanelList.innerHTML = "";
  if (!list.length) {
    const li = document.createElement("li");
    li.className = "hint";
    li.textContent = t("noPlugins");
    pluginsPanelList.appendChild(li);
    return;
  }
  for (const p of list) {
    const li = document.createElement("li");
    li.className = "side-item";
    const row = document.createElement("div");
    row.className = "side-item-row";
    const info = document.createElement("span");
    info.className = "side-item-info";
    const title = document.createElement("span");
    title.className = "side-item-title";
    title.textContent = p.name + (p.version ? " · " + p.version : "");
    const desc = document.createElement("span");
    desc.className = "side-item-desc";
    desc.textContent = (p.description || "") + (p.tools ? " · " + p.tools + " " + t("tool") : "") + (p.skills ? " · " + p.skills + " " + t("tabSkills") : "");
    info.appendChild(title);
    info.appendChild(desc);
    const sw = document.createElement("button");
    sw.type = "button";
    sw.className = "switch";
    sw.setAttribute("role", "switch");
    sw.setAttribute("aria-checked", p.enabled ? "true" : "false");
    sw.innerHTML = '<span class="knob"></span>';
    sw.addEventListener("click", async () => {
      const enabled = sw.getAttribute("aria-checked") !== "true";
      const r = await fetch(`/api/plugins/${encodeURIComponent(p.id)}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ enabled }),
      });
      if (r.ok) {
        sw.setAttribute("aria-checked", enabled ? "true" : "false");
        refreshSkills();
      }
    });
    row.appendChild(info);
    row.appendChild(sw);
    li.appendChild(row);
    pluginsPanelList.appendChild(li);
  }
}

function renderSkillsPanel() {
  skillsPanelList.innerHTML = "";
  if (!skills.length) {
    const li = document.createElement("li");
    li.className = "hint";
    li.textContent = t("noSkills");
    skillsPanelList.appendChild(li);
    return;
  }
  for (const s of skills) {
    const li = document.createElement("li");
    li.className = "side-item";
    const title = document.createElement("span");
    title.className = "side-item-title";
    title.textContent = "@" + s.name;
    const desc = document.createElement("span");
    desc.className = "side-item-desc";
    desc.textContent = s.description || "";
    li.appendChild(title);
    li.appendChild(desc);
    li.addEventListener("click", () => openSkillEditor(s.name));
    skillsPanelList.appendChild(li);
  }
}

async function openSkillEditor(name) {
  if (name) {
    const sk = await (await fetch(`/api/skills/${encodeURIComponent(name)}`)).json();
    $("skillName").value = sk.name || "";
    $("skillDesc").value = sk.description || "";
    $("skillInstr").value = sk.instructions || "";
  } else {
    $("skillName").value = "";
    $("skillDesc").value = "";
    $("skillInstr").value = "";
  }
  skillModal.classList.remove("hidden");
}

// installSkillFiles uploads dropped/picked .md files or archives to install a
// skill. The server extracts archives and reloads the skill list, so the new
// skill appears immediately without a restart.
async function installSkillFiles(files) {
  if (!files.length) return;
  const fd = new FormData();
  for (const f of files) fd.append("files", f, f.name);
  const r = await fetch("/api/skills/upload", { method: "POST", body: fd });
  const j = await r.json();
  if (r.ok) {
    await refreshSkills();
  } else {
    alert(t("error") + (j.error || ""));
  }
}

async function saveSkill() {
  const name = $("skillName").value.trim();
  if (!name) { alert(t("skillName")); return; }
  const r = await fetch("/api/skills", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, description: $("skillDesc").value.trim(), instructions: $("skillInstr").value }),
  });
  if (r.ok) {
    skillModal.classList.add("hidden");
    await refreshSkills();
  } else {
    alert(t("error") + (await r.text()));
  }
}

async function deleteSkill() {
  const name = $("skillName").value.trim();
  if (!name || !confirm(t("delete"))) return;
  await fetch(`/api/skills/${encodeURIComponent(name)}`, { method: "DELETE" });
  skillModal.classList.add("hidden");
  await refreshSkills();
}

/* ---------- Knowledge base panel ------------------------------------------- */
let kbList = [];
let kbCurrent = null;

async function refreshKB() {
  kbList = await (await fetch("/api/kb")).json();
  renderKBPanel();
}

function renderKBPanel() {
  kbPanelList.innerHTML = "";
  if (!kbList.length) {
    const li = document.createElement("li");
    li.className = "hint";
    li.textContent = t("kbNoKb");
    kbPanelList.appendChild(li);
    return;
  }
  for (const kb of kbList) {
    const li = document.createElement("li");
    li.className = "side-item";
    const title = document.createElement("span");
    title.className = "side-item-title";
    title.textContent = kb.name;
    const desc = document.createElement("span");
    desc.className = "side-item-desc";
    desc.textContent = t("kbDocs").replace("{n}", kb.docs) + (kb.has_index ? "" : " · " + t("kbNoIndex"));
    li.appendChild(title);
    li.appendChild(desc);
    li.addEventListener("click", () => openKBEditor(kb.name));
    kbPanelList.appendChild(li);
  }
}

async function importKB() {
  const name = $("kbName").value.trim();
  const path = $("kbPath").value.trim();
  if (!name || !path) return;
  const r = await fetch("/api/kb/import", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, path }),
  });
  const j = await r.json();
  if (r.ok) {
    $("kbName").value = "";
    $("kbPath").value = "";
    await refreshKB();
    openKBEditor(name);
  } else {
    alert(t("error") + (j.error || ""));
  }
}

// importKBFiles uploads dropped/picked .md files and archives to the server,
// which creates folders and extracts archives automatically.
async function importKBFiles(files) {
  if (!files.length) return;
  let name = $("kbName").value.trim();
  if (!name) {
    name = files[0].name.replace(/\.(md|markdown|zip|tar|gz|tgz)$/i, "").replace(/\.tar$/, "") || "kb";
  }
  const fd = new FormData();
  fd.append("name", name);
  for (const f of files) fd.append("files", f, f.name);
  const r = await fetch("/api/kb/upload", { method: "POST", body: fd });
  const j = await r.json();
  if (r.ok) {
    $("kbName").value = "";
    await refreshKB();
    openKBEditor(name);
  } else {
    alert(t("error") + (j.error || ""));
  }
}

async function openKBEditor(name) {
  kbCurrent = name;
  $("kbModalTitle").textContent = name;
  const j = await (await fetch(`/api/kb/${encodeURIComponent(name)}/index`)).json();
  $("kbIndexEdit").value = j.content || "";
  kbModal.classList.remove("hidden");
}

async function saveKBIndex() {
  if (!kbCurrent) return;
  const r = await fetch(`/api/kb/${encodeURIComponent(kbCurrent)}/index`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ content: $("kbIndexEdit").value }),
  });
  if (r.ok) {
    kbModal.classList.add("hidden");
    await refreshKB();
  } else {
    alert(t("error") + (await r.text()));
  }
}

async function generateKBIndex() {
  if (!kbCurrent) return;
  const btn = $("kbGenIndex");
  const label = t("kbGen");
  const started = Date.now();
  // The server answers only after the whole index has been written, so a slow
  // (or stalled) provider used to leave a bare spinner that looked frozen.
  // Paint the elapsed seconds next to it so the button is visibly alive.
  const paint = () => {
    btn.textContent = "";
    btn.appendChild(spinnerEl("sm"));
    const el = document.createElement("span");
    el.textContent = label + " " + Math.floor((Date.now() - started) / 1000) + "s";
    btn.appendChild(el);
  };
  btn.disabled = true;
  paint();
  const timer = setInterval(paint, 1000);
  try {
    const r = await fetch(`/api/kb/${encodeURIComponent(kbCurrent)}/generate`, { method: "POST" });
    const raw = await r.text();
    let j = {};
    try { j = JSON.parse(raw); } catch (e) { j = { error: raw }; }
    if (r.ok) {
      $("kbIndexEdit").value = j.content || "";
    } else {
      alert(t("error") + (j.error || (r.status + " " + r.statusText)));
    }
  } catch (e) {
    // Connection-level failure (server gone, request aborted): without this
    // catch the rejection went unhandled and the modal silently did nothing.
    alert(t("error") + (e && e.message ? e.message : String(e)));
  } finally {
    clearInterval(timer);
    btn.disabled = false;
    btn.textContent = label;
  }
}

async function deleteKB() {
  if (!kbCurrent || !confirm(t("delete"))) return;
  await fetch(`/api/kb/${encodeURIComponent(kbCurrent)}`, { method: "DELETE" });
  kbModal.classList.add("hidden");
  await refreshKB();
}

/* ---------- Knowledge base ask flow ---------------------------------------- */
let kbAsk = null; // { convId, assistantId, kb }

async function confirmKB(action) {
  const ask = kbAsk;
  kbAsk = null;
  if (!ask) return;
  render();
  await send({ text: action === "use" ? t("kbUse") : t("kbDeny"), kbConfirm: action });
}

// parseTokenCount reads a token count typed by a human: "1000000", "1,000,000",
// "1m", "128k", "32 K". Returns NaN when the text is not a count, so the caller
// can complain instead of silently substituting a default.
function parseTokenCount(raw) {
  const s = String(raw == null ? "" : raw).trim().toLowerCase().replace(/[\s,_]/g, "");
  if (!s) return NaN;
  const m = s.match(/^(\d+(?:\.\d+)?)([km])?$/);
  if (!m) return NaN;
  const mult = m[2] === "m" ? 1e6 : m[2] === "k" ? 1e3 : 1;
  return Math.round(parseFloat(m[1]) * mult);
}

async function saveSettings() {
  let tools = [];
  const raw = $("cfgTools").value.trim();
  if (raw) {
    try { tools = JSON.parse(raw); if (!Array.isArray(tools)) throw new Error("must be an array"); }
    catch (e) { alert(e.message); return; }
  }
  // Numeric fields are validated instead of falling back to a default: a typed
  // "1M" (or an emptied field) used to be written as 32768 without a word,
  // which is why a configured million-token window showed up as 32k.
  const ctxWindow = parseTokenCount($("cfgContextWindow").value);
  if (!Number.isFinite(ctxWindow) || ctxWindow < 1024) {
    alert(t("invalidNumber") + "\n" + t("contextWindow"));
    $("cfgContextWindow").focus();
    return;
  }
  const maxTokens = parseTokenCount($("cfgMaxTokens").value);
  if (!Number.isFinite(maxTokens) || maxTokens < 0) {
    alert(t("invalidNumber") + "\n" + t("maxTokens"));
    $("cfgMaxTokens").focus();
    return;
  }
  const cfg = {
    provider: $("cfgProvider").value,
    model: config.model,
    base_url: $("cfgBase").value.trim(),
    protocol: $("cfgProtocol").value,
    api_key: $("cfgKey").value.trim(),
    max_tokens: maxTokens,
    max_iterations: parseInt($("cfgMaxIterations").value, 10) || 0,
    system_prompt: $("cfgSystem").value,
    reasoning_effort: reasoningLevel,
    language: $("cfgLanguage").value,
    swarm_workers: parseInt($("cfgSwarmWorkers").value, 10) || 4,
    swarm_timeout: parseInt($("cfgSwarmTimeout").value, 10) || 300,
    memory_enabled: isSwitchOn("cfgMemory"),
    memory_max: parseInt($("cfgMemoryMax").value, 10) || 0,
    kb_ask: isSwitchOn("cfgKbAsk"),
    search_enabled: isSwitchOn("cfgSearch"),
    context_window: ctxWindow,
    context_mode: $("cfgContextMode").value || "trim",
    context_threshold: parseInt($("cfgContextThreshold").value, 10) || 80,
  };
  const r1 = await fetch("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(cfg) });
  const r2 = await fetch("/api/tools", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(tools) });
  const r3 = await fetch("/api/memory", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ content: $("cfgMemoryEdit").value }) });
  if (r1.ok && r2.ok) {
    config = cfg;
    lang = cfg.language || "en";
    applyI18n();
    fillModelSelect();
    fillThinkLevel();
    updateThinkingUI();
    renderModelTag();
    renderSkillsList();
    render();
    overlay.classList.add("hidden");
    // The window/threshold changed, so the header's ctx numbers must follow.
    refreshConvContext();
  } else {
    alert(t("error") + (await r1.text()) + " | " + (await r2.text()));
  }
}

/* ---------- provider keys -------------------------------------------------- */
let availableModels = null;

async function refreshActiveModels() {
  try {
    const j = await (await fetch("/api/keys/models", {
      method: "POST", headers: { "Content-Type": "application/json" }, body: "{}",
    })).json();
    availableModels = (j.models && j.models.length) ? j.models : null;
  } catch (e) { availableModels = null; }
  fillModelSelect();
}

function maskKey(k) {
  if (!k) return "";
  if (k.length <= 8) return "••••";
  return k.slice(0, 4) + "••••" + k.slice(-4);
}

/* ---------- toggle switches ----------------------------------------------- */
function setSwitch(id, on) {
  $(id).setAttribute("aria-checked", on ? "true" : "false");
}
function isSwitchOn(id) {
  return $(id).getAttribute("aria-checked") === "true";
}
function initSwitches() {
  document.querySelectorAll("button.switch[role=switch]").forEach((btn) => {
    btn.addEventListener("click", () => {
      btn.setAttribute("aria-checked", btn.getAttribute("aria-checked") === "true" ? "false" : "true");
    });
  });
}

async function renderKeysList() {
  const j = await (await fetch("/api/keys")).json();
  const list = $("keysList");
  list.innerHTML = "";
  if (!j.keys.length) {
    const li = document.createElement("li");
    li.className = "hint";
    li.textContent = t("noKeys");
    list.appendChild(li);
    return;
  }
  for (const k of j.keys) {
    const li = document.createElement("li");
    li.className = "key-item" + (k.name === j.active ? " active" : "");
    const info = document.createElement("span");
    info.className = "key-info";
    const nameEl = document.createElement("span");
    nameEl.className = "key-name";
    nameEl.textContent = k.name + (k.name === j.active ? " · " + t("inUse") : "");
    const desc = document.createElement("span");
    desc.className = "key-desc";
    const preset = providers.find((p) => p.id === k.provider);
    desc.textContent = (preset ? preset.name : k.provider || "custom") + " · " + (k.base_url || "") + " · " + maskKey(k.api_key) + (k.model ? " · " + k.model : "");
    info.appendChild(nameEl);
    info.appendChild(desc);
    li.appendChild(info);
    const btns = document.createElement("span");
    btns.className = "key-btns";
    const useBtn = document.createElement("button");
    useBtn.className = "ghost";
    useBtn.textContent = t("use");
    useBtn.disabled = k.name === j.active;
    useBtn.addEventListener("click", () => selectKey(k.name));
    const delBtn = document.createElement("button");
    delBtn.className = "ghost danger";
    delBtn.textContent = t("delete");
    delBtn.addEventListener("click", () => deleteKey(k.name));
    btns.appendChild(useBtn);
    btns.appendChild(delBtn);
    li.appendChild(btns);
    list.appendChild(li);
  }
}

async function selectKey(name) {
  const r = await fetch("/api/keys/select", {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name }),
  });
  if (!r.ok) { alert(t("error") + (await r.text())); return; }
  config = await r.json();
  lang = config.language || "en";
  applyI18n();
  fillProviderSelect();
  $("cfgProvider").value = config.provider || "custom";
  $("cfgBase").value = config.base_url || "";
  $("cfgProtocol").value = config.protocol || "openai";
  $("cfgKey").value = config.api_key || "";
  fillModelSelect();
  updateThinkingUI();
  renderModelTag();
  renderKeysList();
  refreshActiveModels();
}

async function deleteKey(name) {
  if (!confirm(t("delete"))) return;
  await fetch(`/api/keys/${encodeURIComponent(name)}`, { method: "DELETE" });
  renderKeysList();
}

function fillKeyProviderSelect() {
  const sel = $("keyProvider");
  sel.innerHTML = "";
  for (const p of providers) {
    const o = document.createElement("option");
    o.value = p.id;
    o.textContent = p.name;
    sel.appendChild(o);
  }
  sel.value = "custom";
  applyKeyPreset();
}

function applyKeyPreset() {
  const p = providers.find((x) => x.id === $("keyProvider").value);
  if (!p) return;
  if (p.base_url) $("keyBase").value = p.base_url;
  $("keyProtocol").value = p.protocol || "openai";
}

async function fetchKeyModels() {
  const base = $("keyBase").value.trim();
  if (!base) { $("keyModelsMsg").textContent = t("baseUrl"); return; }
  $("keyModelsMsg").textContent = "";
  $("keyModelsMsg").appendChild(spinnerEl("sm"));
  const r = await fetch("/api/keys/models", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ base_url: base, api_key: $("keyKey").value.trim(), protocol: $("keyProtocol").value }),
  });
  const j = await r.json();
  const sel = $("keyModel");
  sel.innerHTML = "";
  const none = document.createElement("option");
  none.value = "";
  none.textContent = "—";
  sel.appendChild(none);
  if (r.ok && j.models) {
    for (const m of j.models) {
      const o = document.createElement("option");
      o.value = m;
      o.textContent = m;
      sel.appendChild(o);
    }
    $("keyModelsMsg").textContent = j.models.length + " " + t("models");
  } else {
    $("keyModelsMsg").textContent = t("error") + (j.error || "");
  }
}

async function saveKey() {
  const name = $("keyName").value.trim();
  if (!name) { alert(t("keyName")); return; }
  const r = await fetch("/api/keys", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      name,
      provider: $("keyProvider").value,
      protocol: $("keyProtocol").value,
      base_url: $("keyBase").value.trim(),
      api_key: $("keyKey").value.trim(),
      model: $("keyModel").value,
    }),
  });
  if (r.ok) {
    $("keyName").value = "";
    $("keyKey").value = "";
    $("keyModel").value = "";
    $("keyModelsMsg").textContent = "";
    renderKeysList();
  } else {
    alert(t("error") + (await r.text()));
  }
}

/* ---------- events -------------------------------------------------------- */
sendBtn.addEventListener("click", send);
inputEl.addEventListener("keydown", (e) => {
  // While a completion menu is open, its keys win over "send".
  if (menuKey(e)) { e.preventDefault(); return; }
  if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); send(); }
});
inputEl.addEventListener("input", () => { updateCommandMenu(); renderInputHighlight(); });
inputEl.addEventListener("keyup", () => { updateCommandMenu(); renderInputHighlight(); });
inputEl.addEventListener("scroll", () => {
  inputHighlight.scrollTop = inputEl.scrollTop;
  inputHighlight.scrollLeft = inputEl.scrollLeft;
});
newChatBtn.addEventListener("click", createConversation);
settingsBtn.addEventListener("click", openSettings);
fnChat.addEventListener("click", () => switchFn("chat"));
fnSkills.addEventListener("click", () => switchFn("skills"));
fnPlugins.addEventListener("click", () => switchFn("plugins"));
fnKb.addEventListener("click", () => switchFn("kb"));
$("skillSave").addEventListener("click", saveSkill);
$("skillCancel").addEventListener("click", () => skillModal.classList.add("hidden"));
$("skillDelete").addEventListener("click", deleteSkill);
skillDrop.addEventListener("click", () => skillFileInput.click());
skillFileInput.addEventListener("change", () => { installSkillFiles(skillFileInput.files); skillFileInput.value = ""; });
panelSkills.addEventListener("dragover", (e) => { e.preventDefault(); e.stopPropagation(); skillDrop.classList.add("dragging"); });
panelSkills.addEventListener("dragleave", () => skillDrop.classList.remove("dragging"));
panelSkills.addEventListener("drop", (e) => {
  e.preventDefault();
  e.stopPropagation();
  skillDrop.classList.remove("dragging");
  if (e.dataTransfer.files.length) installSkillFiles(e.dataTransfer.files);
});
$("kbImportBtn").addEventListener("click", importKB);
kbDrop.addEventListener("click", () => kbFileInput.click());
kbFileInput.addEventListener("change", () => { importKBFiles(kbFileInput.files); kbFileInput.value = ""; });
panelKb.addEventListener("dragover", (e) => { e.preventDefault(); e.stopPropagation(); kbDrop.classList.add("dragging"); });
panelKb.addEventListener("dragleave", () => kbDrop.classList.remove("dragging"));
panelKb.addEventListener("drop", (e) => {
  e.preventDefault();
  e.stopPropagation();
  kbDrop.classList.remove("dragging");
  if (e.dataTransfer.files.length) importKBFiles(e.dataTransfer.files);
});
$("kbSave").addEventListener("click", saveKBIndex);
$("kbCancel").addEventListener("click", () => kbModal.classList.add("hidden"));
$("kbDelete").addEventListener("click", deleteKB);
$("kbGenIndex").addEventListener("click", generateKBIndex);
$("closeCfg").addEventListener("click", () => overlay.classList.add("hidden"));
$("saveCfg").addEventListener("click", saveSettings);
$("cfgProvider").addEventListener("change", (e) => applyPreset(e.target.value));
$("keyProvider").addEventListener("change", applyKeyPreset);
$("keyFetchModels").addEventListener("click", fetchKeyModels);
$("keySave").addEventListener("click", saveKey);
document.querySelectorAll(".tab-btn").forEach((b) => b.addEventListener("click", () => switchTab(b.dataset.tab)));

thinkToggle.addEventListener("click", () => { thinkingOn = !thinkingOn; updateThinkingUI(); });
thinkLevel.addEventListener("change", () => { reasoningLevel = thinkLevel.value; updateThinkingUI(); });
modelSelect.addEventListener("change", async () => {
  let model = modelSelect.value;
  if (model === "__custom__") {
    const m = prompt(t("model"), config.model);
    if (!m || !m.trim()) { fillModelSelect(); return; }
    model = m.trim();
  }
  config = await (await fetch("/api/model", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ model }) })).json();
  fillModelSelect();
  renderModelTag();
});

attachBtn.addEventListener("click", () => fileInput.click());
fileInput.addEventListener("change", () => { readFiles(fileInput.files); fileInput.value = ""; });
["dragover", "dragenter"].forEach((ev) => document.body.addEventListener(ev, (e) => e.preventDefault()));
document.body.addEventListener("drop", (e) => { e.preventDefault(); if (e.dataTransfer.files.length) readFiles(e.dataTransfer.files); });
document.addEventListener("click", (e) => { if (!mentionMenu.contains(e.target)) hideMentionMenu(); if (!e.target.closest("#ctxMenu")) hideConvMenu(); });
// A fixed-position popup has to follow the anchor: close it when the window
// resizes or the conversation scrolls instead of leaving it stranded.
window.addEventListener("resize", hideMentionMenu);
messagesEl.addEventListener("scroll", hideMentionMenu, { passive: true });

$("testConn").addEventListener("click", async () => {
  const res = $("testResult");
  res.textContent = "";
  res.appendChild(spinnerEl("sm"));
  res.style.color = "";
  const testMax = parseTokenCount($("cfgMaxTokens").value);
  const cfg = {
    model: config.model,
    base_url: $("cfgBase").value.trim(),
    protocol: $("cfgProtocol").value,
    api_key: $("cfgKey").value.trim(),
    max_tokens: Number.isFinite(testMax) ? testMax : 0,
  };
  try {
    const r = await fetch("/api/test", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(cfg) });
    const j = await r.json();
    res.textContent = j.ok ? "OK" : t("error") + (j.error || "");
    res.style.color = j.ok ? "var(--success)" : "var(--danger)";
  } catch (e) {
    res.textContent = t("error") + e.message;
    res.style.color = "var(--danger)";
  }
});
cancelFork.addEventListener("click", () => { forkId = null; render(); });
overlay.addEventListener("click", (e) => { if (e.target === overlay) overlay.classList.add("hidden"); });

/* ---------- boot ---------------------------------------------------------- */
(async function init() {
  initSwitches();
  await Promise.all([loadProviders(), loadConfig(), loadSkills()]);
  kbList = await (await fetch("/api/kb")).json();
  fillProviderSelect();
  fillModelSelect();
  refreshActiveModels().catch(() => {});
  fillThinkLevel();
  updateThinkingUI();
  await loadList();
  if (conversations.length) openConversation(conversations[0].id);
  else await createConversation();
})();
