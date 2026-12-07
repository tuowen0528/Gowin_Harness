package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// waitingHandler keeps the response open until the client goes away, so a test
// fails fast when the client stops waiting instead of blocking on Close.
func holdUntilGone(r *http.Request, d time.Duration) {
	select {
	case <-r.Context().Done():
	case <-time.After(d):
	}
}

// TestStreamErrorFrameIsReported covers the "AI generate index hangs" case: a
// relay answers 200, opens the stream, then sends an error object instead of
// content and keeps the connection open. The call must fail immediately with
// the provider's message instead of waiting for a terminator.
func TestStreamErrorFrameIsReported(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "data: {\"error\":{\"message\":\"upstream model overloaded\",\"type\":\"invalid_request_error\"}}\n\n")
		w.(http.Flusher).Flush()
		// Simulate the relay holding the socket open with nothing more to say.
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	p := newOpenAIProvider(Config{BaseURL: srv.URL, Model: "m"})
	start := time.Now()
	_, _, _, err := p.Stream(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil, nil, nil)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), "upstream model overloaded") {
		t.Fatalf("expected the in-stream error to be reported, got %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("error frame should surface immediately, took %s", elapsed)
	}
}

// TestStreamPlainCompletionBody covers relays that ignore stream:true and
// answer with one non-streamed completion body.
func TestStreamPlainCompletionBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"hello there"},"finish_reason":"stop"}],"usage":{"prompt_tokens":7,"completion_tokens":3,"prompt_tokens_details":{"cached_tokens":2}}}`)
	}))
	defer srv.Close()

	p := newOpenAIProvider(Config{BaseURL: srv.URL, Model: "m"})
	var got strings.Builder
	content, calls, usage, err := p.Stream(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil,
		func(d string) { got.WriteString(d) }, nil)
	if err != nil {
		t.Fatalf("plain body should be accepted: %v", err)
	}
	if content != "hello there" || got.String() != "hello there" {
		t.Fatalf("content=%q streamed=%q", content, got.String())
	}
	if len(calls) != 0 || usage == nil || usage.PromptTokens != 7 || usage.CachedTokens != 2 {
		t.Fatalf("calls=%v usage=%+v", calls, usage)
	}
}

// TestStreamPlainErrorBody covers the 200-with-error JSON shape.
func TestStreamPlainErrorBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"error":{"message":"invalid api key","type":"authentication_error"}}`)
	}))
	defer srv.Close()

	p := newOpenAIProvider(Config{BaseURL: srv.URL, Model: "m"})
	_, _, _, err := p.Stream(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "invalid api key") {
		t.Fatalf("expected provider error, got %v", err)
	}
}

// TestStreamIdleTimeout covers a stream that goes silent mid-answer: the call
// must end with a stall error instead of blocking for the HTTP client timeout.
func TestStreamIdleTimeout(t *testing.T) {
	old := streamIdleTimeout
	streamIdleTimeout = 300 * time.Millisecond
	defer func() { streamIdleTimeout = old }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"part\"}}]}\n\n")
		w.(http.Flusher).Flush()
		holdUntilGone(r, 30*time.Second)
	}))
	defer srv.Close()

	p := newOpenAIProvider(Config{BaseURL: srv.URL, Model: "m"})
	start := time.Now()
	content, _, _, err := p.Stream(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil, nil, nil)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), "stalled") {
		t.Fatalf("expected a stall error, got %v (content %q)", err, content)
	}
	if content != "part" {
		t.Fatalf("partial content should be preserved, got %q", content)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("idle timeout was not enforced, took %s", elapsed)
	}
}

// TestStreamPlainAnthropicBody checks the same fallback on the Anthropic
// protocol.
func TestStreamPlainAnthropicBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"type":"message","role":"assistant","content":[{"type":"text","text":"claude here"}],"usage":{"input_tokens":5,"output_tokens":2}}`)
	}))
	defer srv.Close()

	p := newAnthropicProvider(Config{BaseURL: srv.URL, Model: "m", Protocol: "anthropic"})
	content, _, usage, err := p.Stream(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil, nil, nil)
	if err != nil || content != "claude here" {
		t.Fatalf("content=%q err=%v", content, err)
	}
	if usage == nil || usage.PromptTokens != 5 || usage.CompletionTokens != 2 {
		t.Fatalf("usage=%+v", usage)
	}
}

// stalledProvider blocks until its context is done, like a provider that
// accepted the request and never answered.
type stalledProvider struct{}

func (stalledProvider) Stream(ctx context.Context, _ []Message, _ []Tool, _ func(string), _ func(string)) (string, []ToolCall, *Usage, error) {
	<-ctx.Done()
	return "", nil, nil, ctx.Err()
}

// TestKBGenerateIndexReportsTimeout: a context deadline must surface as a
// readable timeout message, not as an empty index or a raw context error.
func TestKBGenerateIndexReportsTimeout(t *testing.T) {
	root := t.TempDir()
	if _, err := kbImport(root, "demo", writeTempDocs(t)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := kbGenerateIndex(ctx, stalledProvider{}, root, "demo")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected a timeout message, got %v", err)
	}
}

// writeTempDocs creates a small markdown folder to import as a knowledge base.
func writeTempDocs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"a.md": "# A\n\nalpha\n", "b.md": "# B\n\nbeta\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
