package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// anthropicProvider implements Anthropic's native Messages API with streaming
// and tool use.
type anthropicProvider struct {
	baseURL         string
	apiKey          string
	model           string
	maxTokens       int
	thinking        bool
	reasoningEffort string
	http            *http.Client
}

func newAnthropicProvider(cfg Config) *anthropicProvider {
	mt := cfg.MaxTokens
	if mt <= 0 {
		mt = 131072
	}
	return &anthropicProvider{
		baseURL:         strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:          cfg.APIKey,
		model:           cfg.Model,
		maxTokens:       mt,
		thinking:        cfg.Thinking,
		reasoningEffort: cfg.ReasoningEffort,
		http:            &http.Client{Timeout: 10 * time.Minute},
	}
}

// thinkingBudget maps a reasoning level to Anthropic extended-thinking budget
// tokens.
func thinkingBudget(effort string) int {
	switch effort {
	case "low":
		return 2048
	case "high":
		return 16384
	default:
		return 8192 // medium
	}
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
	Stream    bool               `json:"stream"`
	Thinking  any                `json:"thinking,omitempty"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"` // string or []anthropicBlock
}

type anthropicBlock struct {
	Type      string         `json:"type"`
	Text      string         `json:"text,omitempty"`
	ID        string         `json:"id,omitempty"`
	Name      string         `json:"name,omitempty"`
	Input     any            `json:"input,omitempty"`
	ToolUseID string         `json:"tool_use_id,omitempty"`
	Content   string         `json:"content,omitempty"`
	Source    map[string]any `json:"source,omitempty"`
}

type anthropicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// toAnthropic converts the internal message list to Anthropic's format,
// extracting the system prompt and grouping tool results into user turns.
func (p *anthropicProvider) toAnthropic(messages []Message) (string, []anthropicMessage) {
	var sys strings.Builder
	out := make([]anthropicMessage, 0, len(messages))

	for i := 0; i < len(messages); i++ {
		m := messages[i]
		switch m.Role {
		case "system":
			sys.WriteString(m.Content)
			sys.WriteString("\n")

		case "user":
			if len(m.Parts) > 0 {
				blocks := make([]anthropicBlock, 0, len(m.Parts))
				for _, p := range m.Parts {
					if p.Type == "image" {
						blocks = append(blocks, anthropicBlock{Type: "image", Source: map[string]any{"type": "base64", "media_type": p.MediaType, "data": p.Data}})
					} else {
						blocks = append(blocks, anthropicBlock{Type: "text", Text: p.Text})
					}
				}
				out = append(out, anthropicMessage{Role: "user", Content: blocks})
			} else {
				out = append(out, anthropicMessage{Role: "user", Content: m.Content})
			}

		case "assistant":
			if len(m.ToolCalls) > 0 {
				blocks := make([]anthropicBlock, 0, len(m.ToolCalls)+1)
				if m.Content != "" {
					blocks = append(blocks, anthropicBlock{Type: "text", Text: m.Content})
				}
				for _, tc := range m.ToolCalls {
					var input any
					if err := json.Unmarshal([]byte(tc.Function.Arguments), &input); err != nil {
						input = map[string]any{}
					}
					blocks = append(blocks, anthropicBlock{
						Type:  "tool_use",
						ID:    tc.ID,
						Name:  tc.Function.Name,
						Input: input,
					})
				}
				out = append(out, anthropicMessage{Role: "assistant", Content: blocks})
			} else {
				out = append(out, anthropicMessage{Role: "assistant", Content: m.Content})
			}

		case "tool":
			blocks := make([]anthropicBlock, 0, 1)
			for i < len(messages) && messages[i].Role == "tool" {
				blocks = append(blocks, anthropicBlock{
					Type:      "tool_result",
					ToolUseID: messages[i].ToolCallID,
					Content:   messages[i].Content,
				})
				i++
			}
			i-- // the outer loop's i++ moves past the group
			out = append(out, anthropicMessage{Role: "user", Content: blocks})
		}
	}

	return sys.String(), out
}

type anthropicEvent struct {
	Type         string `json:"type"`
	Index        int    `json:"index"`
	ContentBlock *struct {
		Type  string         `json:"type"`
		ID    string         `json:"id"`
		Name  string         `json:"name"`
		Text  string         `json:"text"`
		Input map[string]any `json:"input"`
	} `json:"content_block"`
	Delta *struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		Thinking    string `json:"thinking"`
		PartialJSON string `json:"partial_json"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
	Error *apiError `json:"error"`
	// Usage is reported on message_start and message_delta events.
	Usage *struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

// anthropicResponse is a non-streamed messages body (some relays ignore
// stream:true and answer with this).
type anthropicResponse struct {
	Type    string           `json:"type"`
	Content []anthropicBlock `json:"content"`
	Usage   *struct {
		InputTokens          int `json:"input_tokens"`
		OutputTokens         int `json:"output_tokens"`
		CacheReadInputTokens int `json:"cache_read_input_tokens"`
	} `json:"usage"`
	Error *apiError `json:"error"`
}

func (p *anthropicProvider) Stream(ctx context.Context, messages []Message, tools []Tool,
	onText func(string), onThinking func(string)) (string, []ToolCall, *Usage, error) {

	system, amsgs := p.toAnthropic(messages)

	atools := make([]anthropicTool, 0, len(tools))
	for _, t := range tools {
		atools = append(atools, anthropicTool{
			Name:        t.Function.Name,
			Description: t.Function.Description,
			InputSchema: t.Function.Parameters,
		})
	}

	body := anthropicRequest{
		Model:     p.model,
		MaxTokens: p.maxTokens,
		System:    strings.TrimSpace(system),
		Messages:  amsgs,
		Tools:     atools,
		Stream:    true,
	}
	if p.thinking {
		body.Thinking = map[string]any{"type": "enabled", "budget_tokens": thinkingBudget(p.reasoningEffort)}
	}
	reqBytes, err := json.Marshal(body)
	if err != nil {
		return "", nil, nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var idleFired atomic.Bool

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/messages", bytes.NewReader(reqBytes))
	if err != nil {
		return "", nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.http.Do(req)
	if err != nil {
		if idleFired.Load() {
			return "", nil, nil, stalledError()
		}
		return "", nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return "", nil, nil, fmt.Errorf("API error %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	// Watchdog: a stalled stream must fail instead of blocking until the HTTP
	// client's blanket timeout.
	watched, stopWatch := idleWatch(resp.Body, func() {
		idleFired.Store(true)
		cancel()
	})
	defer stopWatch()

	var content string
	var toolCalls []ToolCall
	var usage *Usage

	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		content, toolCalls, usage, err = consumeAnthropicSSE(watched, onText, onThinking)
	} else {
		raw, rerr := io.ReadAll(io.LimitReader(watched, maxCompletionBytes))
		if rerr != nil {
			if idleFired.Load() {
				return "", nil, nil, stalledError()
			}
			return "", nil, nil, rerr
		}
		if looksLikeSSE(raw) {
			content, toolCalls, usage, err = consumeAnthropicSSE(bytes.NewReader(raw), onText, onThinking)
		} else {
			content, toolCalls, usage, err = decodeAnthropicBody(raw)
			if err == nil && onText != nil && content != "" {
				onText(content)
			}
		}
	}
	if err != nil {
		if idleFired.Load() {
			return content, toolCalls, usage, stalledError()
		}
		return content, toolCalls, usage, err
	}
	return content, toolCalls, usage, nil
}

// consumeAnthropicSSE reads one Anthropic Messages event stream.
func consumeAnthropicSSE(r io.Reader, onText func(string), onThinking func(string)) (string, []ToolCall, *Usage, error) {
	var content strings.Builder
	toolCalls := map[int]*ToolCall{}
	var usage *Usage

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 32*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue // event: headers, comments, blank separators
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var ev anthropicEvent
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			continue
		}
		if ev.Usage != nil {
			// Anthropic reports input + cache reads; cache writes count as input.
			usage = &Usage{
				PromptTokens:     ev.Usage.InputTokens + ev.Usage.CacheCreationInputTokens,
				CompletionTokens: ev.Usage.OutputTokens,
				CachedTokens:     ev.Usage.CacheReadInputTokens,
			}
		}
		switch ev.Type {
		case "content_block_start":
			if ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
				toolCalls[ev.Index] = &ToolCall{
					ID:   ev.ContentBlock.ID,
					Type: "function",
				}
				toolCalls[ev.Index].Function.Name = ev.ContentBlock.Name
			}
		case "content_block_delta":
			if ev.Delta == nil {
				continue
			}
			switch ev.Delta.Type {
			case "text_delta":
				content.WriteString(ev.Delta.Text)
				if onText != nil {
					onText(ev.Delta.Text)
				}
			case "thinking_delta":
				if onThinking != nil {
					onThinking(ev.Delta.Thinking)
				}
			case "input_json_delta":
				if tc := toolCalls[ev.Index]; tc != nil {
					tc.Function.Arguments += ev.Delta.PartialJSON
				}
			}
		case "error":
			if ev.Error != nil {
				return content.String(), collectToolCalls(toolCalls), usage, ev.Error
			}
			return content.String(), collectToolCalls(toolCalls), usage, errors.New("provider stream reported an error")
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		// Keep whatever arrived: a stalled or broken stream still has a partial
		// answer worth showing.
		return content.String(), collectToolCalls(toolCalls), usage, err
	}
	return content.String(), collectToolCalls(toolCalls), usage, nil
}

// decodeAnthropicBody parses a non-streamed messages body.
func decodeAnthropicBody(raw []byte) (string, []ToolCall, *Usage, error) {
	var out anthropicResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", nil, nil, fmt.Errorf("provider returned a non-JSON body: %s", snippet(raw))
	}
	if out.Error != nil {
		return "", nil, nil, fmt.Errorf("provider error: %s", out.Error.Error())
	}
	var text strings.Builder
	var calls []ToolCall
	for _, blk := range out.Content {
		switch blk.Type {
		case "text":
			text.WriteString(blk.Text)
		case "tool_use":
			var args string
			if b, err := json.Marshal(blk.Input); err == nil {
				args = string(b)
			}
			call := ToolCall{ID: blk.ID, Type: "function"}
			call.Function.Name = blk.Name
			call.Function.Arguments = args
			calls = append(calls, call)
		}
	}
	if text.Len() == 0 && len(calls) == 0 {
		return "", nil, nil, fmt.Errorf("provider returned an empty completion: %s", snippet(raw))
	}
	var usage *Usage
	if out.Usage != nil {
		usage = &Usage{
			PromptTokens:     out.Usage.InputTokens,
			CompletionTokens: out.Usage.OutputTokens,
			CachedTokens:     out.Usage.CacheReadInputTokens,
		}
	}
	return text.String(), calls, usage, nil
}
