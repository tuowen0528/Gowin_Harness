package main

import (
	"context"
	"strings"
)

// Context management: token estimation, budget-aware trimming with safe
// cutoffs (never split a tool-call/tool-result pair), and optional LLM
// summarization of the trimmed-away history.

// contextWindow resolves the effective context window (0 = the 32k default).
func contextWindow(cfg Config) int {
	if cfg.ContextWindow > 0 {
		return cfg.ContextWindow
	}
	return 32768
}

// contextBudget splits the window between conversation history and the reply.
//
// The output reserve is capped at a quarter of the window: with the default
// config (window 32768, max_tokens 131072) reserving the full max_tokens made
// the budget negative, which used to fall back to window/2 = 16384 — half of
// the context the user configured. Capping the reserve keeps a large
// max_tokens from eating the history budget.
func contextBudget(cfg Config, window int) int {
	if window <= 0 {
		window = 32768
	}
	threshold := cfg.ContextThreshold
	if threshold <= 0 || threshold > 100 {
		threshold = 80
	}
	budget := window * threshold / 100
	reserve := cfg.MaxTokens
	if reserve <= 0 || reserve > window/4 {
		reserve = window / 4
	}
	budget -= reserve
	if budget < 1024 {
		budget = window / 2
	}
	return budget
}

// estimateTokens approximates the token count of s. English averages ~4 chars
// per token; CJK averages ~1.5 chars per token. We count CJK runes separately
// and divide the rest by 4. Good enough for budget decisions.
func estimateTokens(s string) int {
	if s == "" {
		return 0
	}
	cjk := 0
	other := 0
	for _, r := range s {
		if isCJK(r) {
			cjk++
		} else {
			other++
		}
	}
	// CJK ~1.5 chars/token, latin ~4 chars/token.
	return (cjk*2+other)/3 + 1
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || // CJK Unified
		(r >= 0x3400 && r <= 0x4DBF) || // Extension A
		(r >= 0x3040 && r <= 0x30FF) || // Hiragana + Katakana
		(r >= 0xAC00 && r <= 0xD7AF) || // Hangul
		(r >= 0xF900 && r <= 0xFAFF) // Compatibility
}

// messagesTokens estimates the total tokens of a message list.
func messagesTokens(msgs []Message) int {
	n := 0
	for _, m := range msgs {
		n += estimateTokens(m.Content) + 4 // per-message overhead
		for _, tc := range m.ToolCalls {
			n += estimateTokens(tc.Function.Name) + estimateTokens(tc.Function.Arguments) + 4
		}
	}
	return n
}

// trimResult describes what trimming did.
type trimResult struct {
	Messages    []Message
	TrimmedMsgs int // how many messages were dropped
	Summary     string
}

// fitContext ensures the message list fits within budget tokens. It keeps the
// system message (msgs[0] when Role=="system") and as many recent messages as
// fit, trimming from the oldest. Trimming uses a SAFE CUTOFF: it never leaves
// an orphaned tool result (a "tool" message whose assistant tool_calls were
// trimmed away) nor a dangling assistant tool_calls message.
//
// When summarize is non-nil and messages were trimmed, the dropped portion is
// summarized and prepended as a single "summary" system-style message.
func fitContext(msgs []Message, budget int, summarize func([]Message) string) trimResult {
	if budget <= 0 {
		return trimResult{Messages: msgs}
	}
	if messagesTokens(msgs) <= budget {
		return trimResult{Messages: msgs}
	}

	// Find the start index: keep a leading system message.
	start := 0
	if len(msgs) > 0 && msgs[0].Role == "system" {
		start = 1
	}

	// Binary search the largest suffix [cut, len) that fits, then adjust for
	// safe cutoff so we never start mid tool-call group.
	lo, hi := start, len(msgs)
	cut := hi
	for lo <= hi {
		mid := (lo + hi) / 2
		if messagesTokens(msgs[mid:]) <= budget {
			cut = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	cut = safeCutoff(msgs, cut, start)

	// If even the smallest valid suffix (start..end) doesn't fit, keep the most
	// recent conversation turns only (drop the summary path) so the request is
	// still valid. This is the degenerate "history far exceeds window" case.
	kept := msgs[cut:]
	if messagesTokens(append(append([]Message{}, msgs[0:]...), kept...)) > budget && cut > start {
		// Fall back to the last few user/assistant pairs that fit.
		kept = tailFit(msgs, start, budget)
		cut = len(msgs) - len(kept)
	}

	dropped := msgs[start:cut]
	summary := ""
	if len(dropped) > 0 && summarize != nil {
		summary = summarize(dropped)
	}

	out := make([]Message, 0, len(kept)+2)
	if start == 1 {
		out = append(out, msgs[0]) // system
	}
	if summary != "" {
		out = append(out, Message{Role: "system", Content: "[Context summary of earlier conversation]\n" + summary})
	}
	out = append(out, kept...)
	return trimResult{Messages: out, TrimmedMsgs: len(dropped), Summary: summary}
}

// safeCutoff moves the cutoff forward so it does not begin with an orphaned
// "tool" message (whose assistant tool_calls message was cut) and does not end
// with a dangling assistant tool_calls message whose results were cut.
func safeCutoff(msgs []Message, cut, start int) int {
	// Never start on a tool message: walk forward past any leading tool msgs.
	for cut < len(msgs) && msgs[cut].Role == "tool" {
		cut++
	}
	// Never end with an assistant message that has tool_calls whose results
	// would be cut: walk backward while the last kept msg is such an assistant.
	for cut > start {
		last := msgs[cut-1]
		if last.Role == "assistant" && len(last.ToolCalls) > 0 {
			cut--
			continue
		}
		break
	}
	if cut < start {
		cut = start
	}
	return cut
}

// tailFit returns the smallest trailing slice of msgs[start:] (ending on a
// user or assistant message) whose tokens fit within budget. Used when the
// full suffix still exceeds the budget.
func tailFit(msgs []Message, start, budget int) []Message {
	// Walk from the end, accumulating pairs until adding one more would exceed.
	end := len(msgs)
	// Ensure we end on user or assistant.
	for end > start && msgs[end-1].Role == "tool" {
		end--
	}
	cut := end
	for cut > start {
		candidate := messagesTokens(msgs[cut-1:])
		if candidate > budget {
			break
		}
		cut--
	}
	if cut <= start {
		cut = start
	}
	// Never start on a tool message.
	for cut < end && msgs[cut].Role == "tool" {
		cut++
	}
	if cut >= end {
		cut = end - 1
	}
	return msgs[cut:end]
}

// defaultSummarizer produces a compact summary of trimmed messages without
// calling the model (cheap, no extra API cost). It keeps the first line of
// each user message and drops tool noise.
func defaultSummarizer(msgs []Message) string {
	var b strings.Builder
	count := 0
	for _, m := range msgs {
		if m.Role != "user" {
			continue
		}
		line := firstLine(m.Content)
		if line == "" {
			continue
		}
		b.WriteString("- " + line + "\n")
		count++
		if count >= 20 {
			b.WriteString("- ... (more)\n")
			break
		}
	}
	return strings.TrimSpace(b.String())
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len([]rune(s)) > 80 {
		r := []rune(s)
		s = string(r[:80]) + "…"
	}
	return s
}

// llmSummarizer asks the model to summarize the trimmed messages. Used when
// ContextMode == "summarize". Falls back to defaultSummarizer on error.
func llmSummarizer(p Provider, ctx context.Context) func([]Message) string {
	return func(msgs []Message) string {
		var b strings.Builder
		for _, m := range msgs {
			if m.Role == "user" || m.Role == "assistant" {
				b.WriteString(m.Role + ": " + firstLine(m.Content) + "\n")
			}
		}
		prompt := "Summarize the following conversation excerpt in 3-6 bullet points, preserving key facts, decisions, and file paths. Be concise.\n\n" + b.String()
		var sb strings.Builder
		_, _, _, err := p.Stream(ctx, []Message{{Role: "user", Content: prompt}}, nil,
			func(d string) { sb.WriteString(d) }, func(string) {})
		if err != nil || strings.TrimSpace(sb.String()) == "" {
			return defaultSummarizer(msgs)
		}
		return strings.TrimSpace(sb.String())
	}
}
