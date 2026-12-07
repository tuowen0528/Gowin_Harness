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

// openaiProvider implements the OpenAI-compatible chat/completions API,
// which covers OpenAI, DeepSeek, Gemini (openai endpoint), Qwen, Kimi, GLM,
// Ollama, and many local servers.
type openaiProvider struct {
	baseURL         string
	apiKey          string
	model           string
	thinking        bool
	reasoningEffort string
	maxTokens       int
	http            *http.Client
}

func newOpenAIProvider(cfg Config) *openaiProvider {
	return &openaiProvider{
		baseURL:         strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:          cfg.APIKey,
		model:           cfg.Model,
		thinking:        cfg.Thinking,
		reasoningEffort: cfg.ReasoningEffort,
		maxTokens:       cfg.MaxTokens,
		http:            &http.Client{Timeout: 10 * time.Minute},
	}
}

type openAIChatRequest struct {
	Model           string          `json:"model"`
	Messages        []openAIMessage `json:"messages"`
	Tools           []Tool          `json:"tools,omitempty"`
	Stream          bool            `json:"stream"`
	MaxTokens       int             `json:"max_tokens,omitempty"`
	ReasoningEffort string          `json:"reasoning_effort,omitempty"`
	StreamOptions   map[string]any  `json:"stream_options,omitempty"`
}

// openAIMessage is the wire shape; content is a string or an array of parts.
type openAIMessage struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

func toOpenAIMessages(msgs []Message) []openAIMessage {
	out := make([]openAIMessage, 0, len(msgs))
	for _, m := range msgs {
		om := openAIMessage{Role: m.Role, ToolCalls: m.ToolCalls, ToolCallID: m.ToolCallID}
		if len(m.Parts) > 0 {
			parts := make([]map[string]any, 0, len(m.Parts))
			for _, p := range m.Parts {
				if p.Type == "image" {
					parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:" + p.MediaType + ";base64," + p.Data}})
				} else {
					parts = append(parts, map[string]any{"type": "text", "text": p.Text})
				}
			}
			om.Content = parts
		} else {
			om.Content = m.Content
		}
		out = append(out, om)
	}
	return out
}

// apiError is an error object as reported by OpenAI-compatible endpoints,
// either instead of an HTTP error status or inside an already-open stream.
type apiError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    any    `json:"code"`
}

// Error renders the provider's message, with its type when present.
func (e *apiError) Error() string {
	if e == nil {
		return ""
	}
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = strings.TrimSpace(e.Type)
	}
	if t := strings.TrimSpace(e.Type); t != "" && t != msg {
		return msg + " (" + t + ")"
	}
	return msg
}

// streamChunk is one SSE data payload from the streaming endpoint.
type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
			ToolCalls        []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	// Usage is reported in the final chunk when stream_options.include_usage
	// is set (OpenAI-compatible providers).
	Usage *struct {
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	// Error is what relays send for an upstream failure *after* they already
	// answered 200 and opened the stream. Ignoring it left the reader waiting
	// for chunks that never arrive (the "AI generate index hangs" bug).
	Error *apiError `json:"error"`
}

// completionResponse is a non-streamed chat.completion body. Some relays and
// proxies ignore stream:true and answer with this instead.
type completionResponse struct {
	Choices []struct {
		Message struct {
			Content          string     `json:"content"`
			ReasoningContent string     `json:"reasoning_content"`
			Refusal          string     `json:"refusal"`
			ToolCalls        []ToolCall `json:"tool_calls"`
		} `json:"message"`
		Text string `json:"text"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	Error *apiError `json:"error"`
}

// maxCompletionBytes caps a non-streamed body we are willing to buffer.
const maxCompletionBytes = 64 << 20

func (p *openaiProvider) Stream(ctx context.Context, messages []Message, tools []Tool,
	onText func(string), onThinking func(string)) (string, []ToolCall, *Usage, error) {

	body := openAIChatRequest{Model: p.model, Messages: toOpenAIMessages(messages), Tools: tools, Stream: true}
	// Ask for usage in the final stream chunk so we can report cache hits.
	body.StreamOptions = map[string]any{"include_usage": true}
	if p.maxTokens > 0 {
		body.MaxTokens = p.maxTokens
	}
	// reasoning_effort is sent whenever it is set, independent of the thinking
	// toggle (the toggle only controls whether reasoning deltas are displayed).
	if p.reasoningEffort != "" {
		body.ReasoningEffort = p.reasoningEffort
	}
	reqBytes, err := json.Marshal(body)
	if err != nil {
		return "", nil, nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var idleFired atomic.Bool

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(reqBytes))
	if err != nil {
		return "", nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	req.Header.Set("Accept", "text/event-stream")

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

	// Watchdog: a stream that stops delivering data ends the request instead of
	// blocking until the HTTP client's blanket 10-minute timeout.
	watched, stopWatch := idleWatch(resp.Body, func() {
		idleFired.Store(true)
		cancel()
	})
	defer stopWatch()

	var content string
	var toolCalls []ToolCall
	var usage *Usage

	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		content, toolCalls, usage, err = consumeOpenAISSE(watched, onText, onThinking)
	} else {
		// Not an SSE stream: read it once and handle a plain completion body
		// (or, if it turns out to be SSE with a wrong content type, parse it).
		raw, rerr := io.ReadAll(io.LimitReader(watched, maxCompletionBytes))
		if rerr != nil {
			if idleFired.Load() {
				return "", nil, nil, stalledError()
			}
			return "", nil, nil, rerr
		}
		if looksLikeSSE(raw) {
			content, toolCalls, usage, err = consumeOpenAISSE(bytes.NewReader(raw), onText, onThinking)
		} else {
			content, toolCalls, usage, err = decodeCompletionBody(raw)
			if err == nil {
				// Deliver the whole answer in one callback so streaming callers
				// (chat, swarm) still see it.
				if onText != nil && content != "" {
					onText(content)
				}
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

// consumeOpenAISSE reads one OpenAI-compatible event stream.
func consumeOpenAISSE(r io.Reader, onText func(string), onThinking func(string)) (string, []ToolCall, *Usage, error) {
	var content strings.Builder
	toolCalls := map[int]*ToolCall{}
	var usage *Usage

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 32*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue // blank lines, comments (: keep-alive), event: headers
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		// An error frame mid-stream means nothing else is coming: report it now
		// instead of waiting for a terminator the relay will never send.
		if chunk.Error != nil {
			return content.String(), collectToolCalls(toolCalls), usage, chunk.Error
		}
		if chunk.Usage != nil {
			usage = &Usage{
				PromptTokens:     chunk.Usage.PromptTokens,
				CompletionTokens: chunk.Usage.CompletionTokens,
				CachedTokens:     chunk.Usage.PromptTokensDetails.CachedTokens,
			}
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.ReasoningContent != "" && onThinking != nil {
				onThinking(ch.Delta.ReasoningContent)
			}
			if ch.Delta.Content != "" {
				content.WriteString(ch.Delta.Content)
				if onText != nil {
					onText(ch.Delta.Content)
				}
			}
			for _, tc := range ch.Delta.ToolCalls {
				call := toolCalls[tc.Index]
				if call == nil {
					call = &ToolCall{Type: "function"}
					toolCalls[tc.Index] = call
				}
				if tc.ID != "" {
					call.ID = tc.ID
				}
				if tc.Function.Name != "" {
					call.Function.Name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					call.Function.Arguments += tc.Function.Arguments
				}
			}
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		// Keep whatever arrived: a stalled or broken stream still has a partial
		// answer worth showing.
		return content.String(), collectToolCalls(toolCalls), usage, err
	}
	return content.String(), collectToolCalls(toolCalls), usage, nil
}

// collectToolCalls flattens the indexed accumulator in declaration order.
func collectToolCalls(m map[int]*ToolCall) []ToolCall {
	out := make([]ToolCall, 0, len(m))
	for i := 0; i < len(m); i++ {
		if call := m[i]; call != nil {
			out = append(out, *call)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// looksLikeSSE reports whether a body is an SSE stream despite its declared
// content type.
func looksLikeSSE(raw []byte) bool {
	trimmed := bytes.TrimLeft(raw, " \t\r\n")
	return bytes.HasPrefix(trimmed, []byte("data:")) || bytes.Contains(raw, []byte("\ndata:"))
}

// decodeCompletionBody parses a non-streamed chat.completion body, including
// the 200-with-error shape that relays use for upstream failures.
func decodeCompletionBody(raw []byte) (string, []ToolCall, *Usage, error) {
	var out completionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", nil, nil, fmt.Errorf("provider returned a non-JSON body: %s", snippet(raw))
	}
	if out.Error != nil {
		return "", nil, nil, fmt.Errorf("provider error: %s", out.Error.Error())
	}
	if len(out.Choices) == 0 {
		return "", nil, nil, fmt.Errorf("provider returned no choices: %s", snippet(raw))
	}
	choice := out.Choices[0]
	text := choice.Message.Content
	if text == "" {
		text = choice.Text
	}
	var usage *Usage
	if out.Usage != nil {
		usage = &Usage{
			PromptTokens:     out.Usage.PromptTokens,
			CompletionTokens: out.Usage.CompletionTokens,
			CachedTokens:     out.Usage.PromptTokensDetails.CachedTokens,
		}
	}
	if text == "" && len(choice.Message.ToolCalls) == 0 {
		if choice.Message.Refusal != "" {
			return "", nil, nil, fmt.Errorf("provider refused: %s", choice.Message.Refusal)
		}
		return "", nil, nil, fmt.Errorf("provider returned an empty completion: %s", snippet(raw))
	}
	return text, choice.Message.ToolCalls, usage, nil
}

// snippet renders a short single-line preview of a provider body for errors.
func snippet(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = cutUTF8(s, 300) + "..."
	}
	if s == "" {
		return "(empty body)"
	}
	return s
}
