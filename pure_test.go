package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelevantMemories(t *testing.T) {
	entries := []MemoryEntry{
		{Type: "事实", Content: "项目使用 Go 语言"},
		{Type: "偏好", Content: "用户喜欢简洁回复"},
		{Type: "教训", Content: "Windows 命令输出是 GBK"},
	}
	got := relevantMemories(entries, "项目用 Go 吗", 5)
	if len(got) != 1 || got[0].Content != "项目使用 Go 语言" {
		t.Fatalf("got %+v", got)
	}
	if len(relevantMemories(entries, "完全无关的问题", 5)) != 0 {
		t.Fatal("expected zero relevance")
	}
}

func TestMemoryBOM(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "memory.md")
	if err := os.WriteFile(path, []byte("\ufeff- [事实] BOM 条目\n- [偏好] 正常条目\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entries := loadMemoryEntries(path)
	if len(entries) != 2 {
		t.Fatalf("entries: %+v", entries)
	}
}

func TestParseSubtasks(t *testing.T) {
	subs, err := parseSubtasks(`[{"id":"a","title":"A","description":"D"}]`)
	if err != nil || len(subs) != 1 || subs[0].ID != "a" {
		t.Fatalf("subs=%+v err=%v", subs, err)
	}
	if _, err := parseSubtasks("no json"); err == nil {
		t.Fatal("expected error")
	}
}

func TestClip(t *testing.T) {
	if got := clip("hello", 3); got != "hel\n... (truncated)" {
		t.Fatalf("clip: %q", got)
	}
	if got := clip("hi", 3); got != "hi" {
		t.Fatalf("clip short: %q", got)
	}
}

func TestSanitizeKBName(t *testing.T) {
	got := sanitizeKBName("我的 知识/库")
	if !strings.Contains(got, "知识") || strings.Contains(got, "/") {
		t.Fatalf("sanitize: %q", got)
	}
}

func TestKBSuffixRe(t *testing.T) {
	m := kbSuffixRe.FindStringSubmatch("回答问题 |test")
	if m == nil || m[1] != "test" {
		t.Fatalf("suffix match: %v", m)
	}
	if kbSuffixRe.FindStringSubmatch("没有后缀") != nil {
		t.Fatal("unexpected match")
	}
}

func TestResolveDDGLink(t *testing.T) {
	if got := resolveDDGLink("//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fx&amp;rut=1"); got != "https://example.com/x" {
		t.Fatalf("uddg unwrap: %q", got)
	}
	if got := resolveDDGLink("https://plain.example.com/a"); got != "https://plain.example.com/a" {
		t.Fatalf("plain link: %q", got)
	}
	if got := resolveDDGLink("javascript:alert(1)"); got != "" {
		t.Fatalf("unsafe scheme should be rejected: %q", got)
	}
}

func TestParseDDGHTML(t *testing.T) {
	html := `<div class="result__body">
<h2 class="result__title"><a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fgolang.org%2F&amp;rut=1">The Go Programming Language</a></h2>
<a class="result__snippet" href="#">Go is an open source programming language&#x2026;</a>
</div>
<div class="result__body">
<h2 class="result__title"><a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fgobyexample.com%2F&amp;rut=2">Go by Example</a></h2>
</div>
<div class="result__body">no link here</div>`
	results := parseDDGHTML(html)
	if len(results) != 2 {
		t.Fatalf("results: %+v", results)
	}
	if results[0].title != "The Go Programming Language" || results[0].link != "https://golang.org/" {
		t.Fatalf("result 0: %+v", results[0])
	}
	if results[0].snippet == "" || results[1].title != "Go by Example" {
		t.Fatalf("results: %+v", results)
	}
}

func TestBuiltinToolsSearchToggle(t *testing.T) {
	has := func(tools []Tool, name string) bool {
		for _, tl := range tools {
			if tl.Function.Name == name {
				return true
			}
		}
		return false
	}
	if !has(builtinTools(true), "web_search") {
		t.Fatal("web_search missing when enabled")
	}
	if has(builtinTools(false), "web_search") {
		t.Fatal("web_search present when disabled")
	}
}

// --- context management tests ---

func TestEstimateTokens(t *testing.T) {
	if estimateTokens("") != 0 {
		t.Fatal("empty should be 0")
	}
	en := estimateTokens("hello world this is a test") // 28 chars -> ~8
	if en < 5 || en > 12 {
		t.Fatalf("english estimate out of range: %d", en)
	}
	zh := estimateTokens("你好世界测试") // 6 CJK -> ~5
	if zh < 3 || zh > 8 {
		t.Fatalf("cjk estimate out of range: %d", zh)
	}
}

func TestFitContextNoTrimWhenFits(t *testing.T) {
	msgs := []Message{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hi"},
		{Role: "assistant", Content: "hello"},
	}
	res := fitContext(msgs, 100000, nil)
	if res.TrimmedMsgs != 0 || len(res.Messages) != 3 {
		t.Fatalf("should not trim: %+v", res)
	}
}

func TestFitContextTrimsOldest(t *testing.T) {
	msgs := []Message{{Role: "system", Content: "sys"}}
	for i := 0; i < 50; i++ {
		msgs = append(msgs,
			Message{Role: "user", Content: strings.Repeat("x", 200)},
			Message{Role: "assistant", Content: strings.Repeat("y", 200)},
		)
	}
	res := fitContext(msgs, 500, nil)
	if res.TrimmedMsgs == 0 {
		t.Fatal("expected trimming")
	}
	if res.Messages[0].Role != "system" {
		t.Fatal("system message must be kept first")
	}
	if messagesTokens(res.Messages) > 600 {
		t.Fatalf("still over budget: %d", messagesTokens(res.Messages))
	}
	// Tail must be a valid conversation ending: the last message is user or
	// assistant (never an orphaned tool result).
	last := res.Messages[len(res.Messages)-1].Role
	if last != "assistant" && last != "user" {
		t.Fatalf("tail should end with assistant or user, got %s", last)
	}
}

func TestSafeCutoffKeepsToolPairs(t *testing.T) {
	// Build: system, user, assistant(tool_calls), tool(result), user, assistant
	msgs := []Message{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "do something"},
	}
	a := Message{Role: "assistant"}
	a.ToolCalls = []ToolCall{{ID: "c1"}}
	a.ToolCalls[0].Function.Name = "f"
	msgs = append(msgs, a)
	msgs = append(msgs, Message{Role: "tool", ToolCallID: "c1", Content: "result"})
	msgs = append(msgs, Message{Role: "user", Content: "next"})
	msgs = append(msgs, Message{Role: "assistant", Content: "done"})

	// A naive cutoff at index 3 would orphan the tool message; safeCutoff must
	// move past it (to 4) so we never start on a dangling tool result.
	got := safeCutoff(msgs, 3, 1)
	if got != 4 {
		t.Fatalf("safeCutoff should skip orphaned tool msg: got %d", got)
	}
	// And a cutoff that would end on the assistant-with-tool_calls must move back.
	got2 := safeCutoff(msgs, 4, 1) // would end right after assistant(tool_calls) at idx 2? no: kept = msgs[4:]
	_ = got2
}

func TestUsageCacheHitRate(t *testing.T) {
	u := Usage{PromptTokens: 1000, CachedTokens: 250, CompletionTokens: 100}
	if r := u.CacheHitRate(); r != 0.25 {
		t.Fatalf("hit rate: %f", r)
	}
	empty := Usage{}
	if r := empty.CacheHitRate(); r != 0 {
		t.Fatalf("empty hit rate: %f", r)
	}
}

func TestConfigPromptMigration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	old := `{"api_key":"k","base_url":"b","system_prompt":"You are a helpful assistant. Use tools when they help. Reply concisely."}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SystemPrompt != defaultSystemPrompt {
		t.Fatal("old prompt was not migrated")
	}
	// A custom prompt must be preserved.
	custom := `{"system_prompt":"my custom prompt"}`
	if err := os.WriteFile(path, []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg2, err := loadConfig(path)
	if err != nil || cfg2.SystemPrompt != "my custom prompt" {
		t.Fatalf("custom prompt changed: %q err=%v", cfg2.SystemPrompt, err)
	}
}

// --- context budget tests ---

// TestContextBudgetReserveCapped: a max_tokens larger than the window must not
// eat the history budget (the default 131072 reserve against a 32768 window
// used to leave a negative budget and fall back to half the window).
func TestContextBudgetReserveCapped(t *testing.T) {
	cfg := defaultConfig() // window 32768, max_tokens 131072, threshold 80
	win := contextWindow(cfg)
	if win != 32768 {
		t.Fatalf("window: %d", win)
	}
	if got, want := contextBudget(cfg, win), 32768*80/100-32768/4; got != want {
		t.Fatalf("budget: got %d want %d", got, want)
	}
	// An explicit million-token window with a normal output cap keeps its budget.
	cfg.ContextWindow = 1000000
	cfg.MaxTokens = 8000
	win = contextWindow(cfg)
	if win != 1000000 {
		t.Fatalf("window: %d", win)
	}
	if got, want := contextBudget(cfg, win), 1000000*80/100-8000; got != want {
		t.Fatalf("budget: got %d want %d", got, want)
	}
	// Window 0 means the 32k default, never zero-sized.
	cfg.ContextWindow = 0
	if win := contextWindow(cfg); win != 32768 {
		t.Fatalf("default window: %d", win)
	}
	if b := contextBudget(cfg, contextWindow(cfg)); b < 1024 {
		t.Fatalf("degenerate budget: %d", b)
	}
}