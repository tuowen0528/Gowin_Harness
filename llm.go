package main

import (
	"context"
	"fmt"
	"io"
	"time"
)

// Idle-stream watchdog.
//
// http.Client.Timeout bounds a whole response, which for a chat completion can
// legitimately be minutes. It is the wrong tool for detecting a *dead* stream:
// when a relay accepts the request (HTTP 200) and then either sends nothing
// more or stops mid-stream, the reader blocks until that blanket timeout
// expires — up to ten minutes of a spinner with no error anywhere.
//
// streamIdleTimeout instead bounds the gap between two reads of the body, so a
// stalled provider fails within seconds/tens of seconds with a clear message.
// It is a var so tests can shorten it.
var streamIdleTimeout = 120 * time.Second

// idleReader cancels the request when the underlying reader delivers no data
// for the configured duration.
type idleReader struct {
	r     io.Reader
	timer *time.Timer
	idle  func()
}

func (i *idleReader) Read(p []byte) (int, error) {
	i.timer.Reset(streamIdleTimeout)
	return i.r.Read(p)
}

// idleWatch wraps r and returns a stop function. onIdle runs once when no data
// arrives for streamIdleTimeout (typically: cancel the request context). A
// non-positive streamIdleTimeout disables the watchdog.
func idleWatch(r io.Reader, onIdle func()) (io.Reader, func()) {
	if streamIdleTimeout <= 0 {
		return r, func() {}
	}
	ir := &idleReader{r: r, idle: onIdle}
	ir.timer = time.AfterFunc(streamIdleTimeout, onIdle)
	return ir, func() { ir.timer.Stop() }
}

// stalledError reports a stream that stopped delivering data.
func stalledError() error {
	return fmt.Errorf("provider stream stalled: no data for %s (request aborted)", streamIdleTimeout)
}

// Message mirrors an OpenAI-compatible chat message and is the internal
// neutral representation used across providers.
type Message struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []ToolCall    `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
	Parts      []ContentPart `json:"-"` // multimodal parts; overrides Content when set
}

// ContentPart is one piece of a multimodal user message (text or image).
type ContentPart struct {
	Type      string `json:"type"` // "text" or "image"
	Text      string `json:"text,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	Data      string `json:"data,omitempty"` // base64 (no data: prefix)
}

// ToolCall is one request for a tool invocation by the model.
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// Tool describes a tool exposed to the model (function-calling schema).
type Tool struct {
	Type     string       `json:"type"`
	Function FunctionSpec `json:"function"`
}

type FunctionSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// Usage reports token consumption for one completion, including prompt-cache
// reads when the provider reports them.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	CachedTokens     int `json:"cached_tokens"` // prompt tokens served from cache
}

// CacheHitRate returns cached/prompt as a fraction (0 when prompt is 0).
func (u Usage) CacheHitRate() float64 {
	if u.PromptTokens <= 0 {
		return 0
	}
	return float64(u.CachedTokens) / float64(u.PromptTokens)
}

// Provider abstracts an LLM backend. Stream sends messages and calls onText
// for each content delta and onThinking for each reasoning/thinking delta,
// returning the final assembled content and tool calls. The call is
// cancelable via ctx. usage may be nil when the provider does not stream it.
type Provider interface {
	Stream(ctx context.Context, messages []Message, tools []Tool, onText func(string), onThinking func(string)) (string, []ToolCall, *Usage, error)
}

// newProvider builds the provider selected by the config protocol.
func newProvider(cfg Config) Provider {
	if cfg.Protocol == "anthropic" {
		return newAnthropicProvider(cfg)
	}
	return newOpenAIProvider(cfg)
}
