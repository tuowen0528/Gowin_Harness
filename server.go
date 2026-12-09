package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

type server struct {
	cfgPath         string
	workdir         string
	toolsPath       string
	memoryPath      string
	kbRoot          string
	skillsDir       string
	pluginsDir      string
	pluginStatePath string
	store           *Store
	skills          []Skill
	pendingKB       map[string]pendingKB
	baseTools       []CustomTool
	pluginsDisabled map[string]bool
	runCancel       map[string]*runHandle
	mu              sync.Mutex
	cfg             Config
	customTools     []CustomTool
	agent           *Agent
}

func newServer(cfg Config, cfgPath, workdir, toolsPath, memoryPath, kbRoot, skillsDir, pluginsDir, pluginStatePath string, store *Store, baseTools []CustomTool) *server {
	s := &server{
		cfg: cfg, cfgPath: cfgPath, workdir: workdir, toolsPath: toolsPath,
		memoryPath: memoryPath, kbRoot: kbRoot, skillsDir: skillsDir,
		pluginsDir: pluginsDir, pluginStatePath: pluginStatePath,
		store: store, pendingKB: map[string]pendingKB{}, baseTools: baseTools,
		pluginsDisabled: loadPluginState(pluginStatePath),
		runCancel:       map[string]*runHandle{},
	}
	s.reloadExtensions()
	return s
}

// reloadExtensions rebuilds skills and tools from the skills dir and the
// enabled plugins, then rebuilds the agent. Caller must not hold s.mu.
func (s *server) reloadExtensions() {
	pluginTools, pluginSkills := loadPlugins(s.pluginsDir, s.pluginsDisabled)
	s.skills = loadSkills(s.skillsDir)
	s.skills = append(s.skills, pluginSkills...)
	s.customTools = append(append([]CustomTool{}, s.baseTools...), pluginTools...)
	s.rebuildAgent()
}

func (s *server) rebuildAgent() {
	tools := builtinTools(s.cfg.SearchEnabled)
	tools = append(tools, toModelTools(s.customTools)...)
	s.agent = &Agent{
		provider:      newProvider(s.cfg),
		tools:         tools,
		runner:        newToolRunner(s.workdir, s.customTools, s.memoryPath),
		maxIterations: s.cfg.MaxIterations,
		lang:          s.cfg.Language,
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()

	web, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))

	mux.HandleFunc("GET /api/providers", s.handleProviders)
	mux.HandleFunc("GET /api/skills", s.handleSkills)
	mux.HandleFunc("GET /api/skills/{name}", s.handleSkillGet)
	mux.HandleFunc("POST /api/skills", s.handleSkillSave)
	mux.HandleFunc("POST /api/skills/upload", s.handleSkillUpload)
	mux.HandleFunc("DELETE /api/skills/{name}", s.handleSkillDelete)
	mux.HandleFunc("GET /api/memory", s.handleMemory)
	mux.HandleFunc("POST /api/memory", s.handleMemory)
	mux.HandleFunc("POST /api/test", s.handleTest)
	mux.HandleFunc("GET /api/config", s.handleConfig)
	mux.HandleFunc("POST /api/config", s.handleConfig)
	mux.HandleFunc("POST /api/model", s.handleModel)
	mux.HandleFunc("GET /api/tools", s.handleTools)
	mux.HandleFunc("POST /api/tools", s.handleTools)

	mux.HandleFunc("GET /api/keys", s.handleKeys)
	mux.HandleFunc("POST /api/keys", s.handleKeys)
	mux.HandleFunc("DELETE /api/keys/{name}", s.handleKeyDelete)
	mux.HandleFunc("POST /api/keys/select", s.handleKeySelect)
	mux.HandleFunc("POST /api/keys/models", s.handleKeyModels)

	mux.HandleFunc("GET /api/plugins", s.handlePlugins)
	mux.HandleFunc("POST /api/plugins/{id}", s.handlePluginToggle)

	mux.HandleFunc("GET /api/kb", s.handleKBList)
	mux.HandleFunc("POST /api/kb/import", s.handleKBImport)
	mux.HandleFunc("POST /api/kb/upload", s.handleKBUpload)
	mux.HandleFunc("DELETE /api/kb/{name}", s.handleKBDelete)
	mux.HandleFunc("GET /api/kb/{name}/index", s.handleKBIndex)
	mux.HandleFunc("POST /api/kb/{name}/index", s.handleKBIndex)
	mux.HandleFunc("POST /api/kb/{name}/generate", s.handleKBGenerate)

	mux.HandleFunc("GET /api/conversations", s.handleConversations)
	mux.HandleFunc("POST /api/conversations", s.handleConversations)
	mux.HandleFunc("GET /api/conversations/{id}", s.handleConversation)
	mux.HandleFunc("PATCH /api/conversations/{id}", s.handleConversation)
	mux.HandleFunc("DELETE /api/conversations/{id}", s.handleConversation)
	mux.HandleFunc("POST /api/conversations/{id}/messages", s.handleMessage)
	mux.HandleFunc("GET /api/conversations/{id}/context", s.handleConversationContext)
	mux.HandleFunc("DELETE /api/conversations/{id}/nodes/{node}", s.handleNode)

	return withLogging(mux)
}

// withLogging records every request to the log file.
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: 200}
		start := time.Now()
		next.ServeHTTP(sw, r)
		logf("HTTP", "%s %s -> %d (%s)", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

// Flush preserves streaming through the logging wrapper.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *server) handleProviders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, providerPresets)
}

func (s *server) handleSkills(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	skills := s.skills
	s.mu.Unlock()
	if skills == nil {
		skills = []Skill{}
	}
	writeJSON(w, http.StatusOK, skills)
}

// handleSkillGet returns one skill including its instructions.
func (s *server) handleSkillGet(w http.ResponseWriter, r *http.Request) {
	name := sanitizeKBName(r.PathValue("name"))
	data, err := os.ReadFile(filepath.Join(s.workdir, "skills", name, "SKILL.md"))
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	skName, skDesc, body := parseSkillMarkdown(string(data))
	writeJSON(w, http.StatusOK, map[string]any{"name": skName, "description": skDesc, "instructions": body})
}

// handleSkillSave creates or updates one SKILL.md under the skills directory.
func (s *server) handleSkillSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		Instructions string `json:"instructions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	name := sanitizeKBName(in.Name)
	if name == "" {
		http.Error(w, "invalid skill name", http.StatusBadRequest)
		return
	}
	dir := filepath.Join(s.workdir, "skills", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	doc := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", name, strings.TrimSpace(in.Description), in.Instructions)
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(doc), 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.reloadSkills()
	logf("SKILL", "saved skill %s", name)
	writeJSON(w, http.StatusOK, map[string]string{"ok": "saved"})
}

func (s *server) handleSkillDelete(w http.ResponseWriter, r *http.Request) {
	name := sanitizeKBName(r.PathValue("name"))
	if err := os.RemoveAll(filepath.Join(s.workdir, "skills", name)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.reloadSkills()
	logf("SKILL", "deleted skill %s", name)
	writeJSON(w, http.StatusOK, map[string]string{"ok": "deleted"})
}

// handleSkillUpload installs a skill from uploaded .md files or archives
// (.zip/.tar/.tar.gz). Archives are extracted preserving their structure.
// The skill name is optional; when omitted it is derived from the file name.
func (s *server) handleSkillUpload(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name")) // empty = derive from filename
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		http.Error(w, "upload too large: "+err.Error(), http.StatusBadRequest)
		return
	}
	fhs := r.MultipartForm.File["files"]
	if len(fhs) == 0 {
		http.Error(w, "no files uploaded", http.StatusBadRequest)
		return
	}
	files := make([]uploadedFile, 0, len(fhs))
	for _, fh := range fhs {
		f, err := fh.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, 32<<20))
		f.Close()
		if err != nil {
			continue
		}
		files = append(files, uploadedFile{name: filepath.Base(fh.Filename), data: bytes.NewReader(data)})
	}
	installed, err := installSkillFromUpload(s.skillsDir, name, files)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	s.reloadSkills()
	logf("SKILL", "installed skill %s from upload", installed)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": installed})
}

func (s *server) reloadSkills() {
	s.mu.Lock()
	pluginTools, pluginSkills := loadPlugins(s.pluginsDir, s.pluginsDisabled)
	s.skills = loadSkills(s.skillsDir)
	s.skills = append(s.skills, pluginSkills...)
	s.customTools = append(append([]CustomTool{}, s.baseTools...), pluginTools...)
	s.mu.Unlock()
}

// handlePlugins lists installed plugins with their enabled state.
func (s *server) handlePlugins(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	disabled := map[string]bool{}
	for k, v := range s.pluginsDisabled {
		disabled[k] = v
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, listPlugins(s.pluginsDir, disabled))
}

// handlePluginToggle enables or disables one plugin.
func (s *server) handlePluginToggle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if in.Enabled {
		delete(s.pluginsDisabled, id)
	} else {
		s.pluginsDisabled[id] = true
	}
	// Snapshot the disabled set under the lock; save and reload happen outside.
	disabled := map[string]bool{}
	for k, v := range s.pluginsDisabled {
		disabled[k] = v
	}
	s.mu.Unlock()
	if err := savePluginState(s.pluginStatePath, disabled); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.reloadExtensions()
	logf("PLUGINS", "plugin %s enabled=%v", id, in.Enabled)
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": in.Enabled})
}

// handleMemory reads or overwrites the single memory.md file.
func (s *server) handleMemory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		data, _ := os.ReadFile(s.memoryPath)
		writeJSON(w, http.StatusOK, map[string]string{"content": string(data)})
	case http.MethodPost:
		var in struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := os.WriteFile(s.memoryPath, []byte(in.Content), 0o600); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		logf("MEMORY", "memory.md updated (%d bytes)", len(in.Content))
		writeJSON(w, http.StatusOK, map[string]string{"ok": "saved"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// ---- knowledge base handlers ----

func (s *server) handleKBList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, kbList(s.kbRoot))
}

func (s *server) handleKBImport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if in.Name == "" || in.Path == "" {
		http.Error(w, "name and path are required", http.StatusBadRequest)
		return
	}
	count, err := kbImport(s.kbRoot, in.Name, in.Path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	logf("KB", "imported %s (%d docs)", in.Name, count)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "docs": count})
}

// handleKBUpload imports uploaded .md files and archives (.zip/.tar/.tar.gz).
// Folders are created and archives extracted automatically.
func (s *server) handleKBUpload(w http.ResponseWriter, r *http.Request) {
	name := sanitizeKBName(r.FormValue("name"))
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	if err := r.ParseMultipartForm(256 << 20); err != nil {
		http.Error(w, "upload too large: "+err.Error(), http.StatusBadRequest)
		return
	}
	fhs := r.MultipartForm.File["files"]
	if len(fhs) == 0 {
		http.Error(w, "no files uploaded", http.StatusBadRequest)
		return
	}
	// Read all uploads into memory up front so each file handle is closed
	// before the (potentially long) import runs.
	files := make([]uploadedFile, 0, len(fhs))
	for _, fh := range fhs {
		f, err := fh.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, 64<<20))
		f.Close()
		if err != nil {
			continue
		}
		files = append(files, uploadedFile{name: filepath.Base(fh.Filename), data: bytes.NewReader(data)})
	}
	count, err := kbImportUpload(s.kbRoot, name, files)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	logf("KB", "uploaded to %s (%d docs)", name, count)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "docs": count})
}

func (s *server) handleKBDelete(w http.ResponseWriter, r *http.Request) {
	name := sanitizeKBName(r.PathValue("name"))
	if err := kbDelete(s.kbRoot, name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	logf("KB", "deleted %s", name)
	writeJSON(w, http.StatusOK, map[string]string{"ok": "deleted"})
}

func (s *server) handleKBIndex(w http.ResponseWriter, r *http.Request) {
	name := sanitizeKBName(r.PathValue("name"))
	switch r.Method {
	case http.MethodGet:
		content, ok, err := kbIndexRead(s.kbRoot, name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"content": content, "exists": ok})
	case http.MethodPost:
		var in struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := kbIndexWrite(s.kbRoot, name, in.Content); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		logf("KB", "index updated for %s", name)
		writeJSON(w, http.StatusOK, map[string]string{"ok": "saved"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// kbGenerateTimeout bounds one index-generation call. Without it a provider
// that accepts the request and then goes quiet leaves the HTTP request - and
// the "AI generate index" spinner - hanging with no error at all.
const kbGenerateTimeout = 5 * time.Minute

func (s *server) handleKBGenerate(w http.ResponseWriter, r *http.Request) {
	name := sanitizeKBName(r.PathValue("name"))
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	if cfg.BaseURL == "" {
		http.Error(w, "no base URL configured — open Settings", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), kbGenerateTimeout)
	defer cancel()
	start := time.Now()
	content, err := kbGenerateIndex(ctx, newProvider(cfg), s.kbRoot, name)
	if err != nil {
		logf("KB", "index generation failed for %s: %v", name, err)
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	logf("KB", "index generated for %s (%d bytes in %s)", name, len(content), time.Since(start).Round(time.Millisecond))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "content": content})
}

// handleModel switches the active model from the composer.
func (s *server) handleModel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Model    string `json:"model"`
		Provider string `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if in.Model != "" {
		s.cfg.Model = in.Model
	}
	if in.Provider != "" {
		s.cfg.Provider = in.Provider
	}
	s.saveModelToActiveLocked()
	s.rebuildAgent()
	cfg := s.cfg
	s.mu.Unlock()
	_ = saveConfig(s.cfgPath, cfg)
	logf("MODEL", "model=%s provider=%s", cfg.Model, cfg.Provider)
	writeJSON(w, http.StatusOK, cfg)
}

// handleTest makes a tiny request with the provided config and returns a
// diagnostic so the user can see exactly why a call fails.
func (s *server) handleTest(w http.ResponseWriter, r *http.Request) {
	var cfg Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = 131072
	}
	if cfg.Protocol != "anthropic" {
		cfg.Protocol = "openai"
	}
	if cfg.BaseURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "no base URL configured"})
		return
	}
	if cfg.Protocol == "anthropic" && cfg.APIKey == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Anthropic requires an API key"})
		return
	}

	provider := newProvider(cfg)
	var sb strings.Builder
	_, _, _, err := provider.Stream(
		r.Context(),
		[]Message{{Role: "user", Content: "Reply with the single word: ok"}},
		nil,
		func(d string) { sb.WriteString(d) },
		func(string) {},
	)
	if err != nil {
		logf("TEST", "failed: %v", err)
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	logf("TEST", "ok model=%s", cfg.Model)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "reply": truncate(sb.String())})
}

func (s *server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.Lock()
		cfg := s.cfg
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, cfg)

	case http.MethodPost:
		var cfg Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if cfg.SystemPrompt == "" {
			cfg.SystemPrompt = defaultSystemPrompt
		}
		if cfg.MaxTokens <= 0 {
			cfg.MaxTokens = 131072
		}
		if cfg.MaxIterations < 0 {
			cfg.MaxIterations = 0 // 0 = use DefaultMaxIterations
		}
		// Context window: 0 means "use the 32k default"; anything tiny is
		// almost certainly a typo, so keep it at a usable floor.
		if cfg.ContextWindow < 0 {
			cfg.ContextWindow = 0
		}
		if cfg.ContextWindow > 0 && cfg.ContextWindow < 1024 {
			cfg.ContextWindow = 1024
		}
		if cfg.Protocol != "anthropic" {
			cfg.Protocol = "openai"
		}
		if cfg.Language == "" {
			cfg.Language = "en"
		}
		s.mu.Lock()
		if cfg.ReasoningEffort == "" {
			cfg.ReasoningEffort = s.cfg.ReasoningEffort
		}
		if cfg.ReasoningEffort != "low" && cfg.ReasoningEffort != "high" {
			cfg.ReasoningEffort = "medium"
		}
		// Preserve state the settings form does not manage.
		cfg.Keys = s.cfg.Keys
		cfg.ActiveKey = s.cfg.ActiveKey
		// Register the legacy single-key fields in the key registry so the
		// saved key also appears in the API Keys list.
		syncLegacyKeyToKeys(&cfg)
		s.cfg = cfg
		s.saveModelToActiveLocked()
		s.rebuildAgent()
		s.mu.Unlock()
		if err := saveConfig(s.cfgPath, cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		logf("CONFIG", "saved provider=%s model=%s lang=%s ctx_window=%d budget=%d max_tokens=%d",
			cfg.Provider, cfg.Model, cfg.Language, contextWindow(cfg), contextBudget(cfg, contextWindow(cfg)), cfg.MaxTokens)
		writeJSON(w, http.StatusOK, map[string]string{"ok": "saved"})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleTools(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.Lock()
		tools := s.customTools
		s.mu.Unlock()
		if tools == nil {
			tools = []CustomTool{}
		}
		writeJSON(w, http.StatusOK, tools)

	case http.MethodPost:
		var tools []CustomTool
		if err := json.NewDecoder(r.Body).Decode(&tools); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := saveCustomTools(s.toolsPath, tools); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		s.mu.Lock()
		s.customTools = tools
		s.rebuildAgent()
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]string{"ok": "saved"})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleConversations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.List())
	case http.MethodPost:
		writeJSON(w, http.StatusOK, s.store.Create())
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleConversationContext reports the estimated context usage of one
// conversation branch (?node=<leaf id>), so the header shows that
// conversation's numbers as soon as it is opened — not the numbers of whatever
// ran last. The estimate uses the same helpers as the per-run "context" event.
func (s *server) handleConversationContext(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.store.Get(id); !ok {
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	msgs := make([]Message, 0, 8)
	msgs = append(msgs, Message{Role: "system", Content: cfg.SystemPrompt})
	for _, n := range s.store.Path(id, r.URL.Query().Get("node")) {
		msgs = append(msgs, Message{Role: n.Role, Content: n.Content})
	}
	window := contextWindow(cfg)
	writeJSON(w, http.StatusOK, map[string]any{
		"tokens": messagesTokens(msgs),
		"window": window,
		"budget": contextBudget(cfg, window),
	})
}

func (s *server) handleConversation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		conv, ok := s.store.Get(id)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, conv)

	case http.MethodPatch:
		var in struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.store.Rename(id, in.Title); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"ok": "renamed"})

	case http.MethodDelete:
		if err := s.store.Delete(id); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"ok": "deleted"})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	nodeID := r.PathValue("node")
	if err := s.store.DeleteNode(id, nodeID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "deleted"})
}

// Attachment is a user-attached file or image embedded in a message.
type Attachment struct {
	Name      string `json:"name"`
	Type      string `json:"type"`       // "text" | "image"
	MediaType string `json:"media_type"` // e.g. "image/png"
	Data      string `json:"data"`       // base64 for image
	Content   string `json:"content"`    // text content for files
}

type messageInput struct {
	ParentID        string       `json:"parent_id"`
	Content         string       `json:"content"`
	Thinking        bool         `json:"thinking"`
	ReasoningEffort string       `json:"reasoning_effort"`
	Skill           string       `json:"skill"`
	Attachments     []Attachment `json:"attachments"`
	Swarm           bool         `json:"swarm"`
	KB              string       `json:"kb"`         // forced knowledge base name
	KBConfirm       string       `json:"kb_confirm"` // "use" | "deny"
}

type pendingKB struct {
	KB       string
	Question string
}

// runHandle tracks one in-flight message run per conversation so a newer
// message can cancel and supersede it.
type runHandle struct {
	cancel     context.CancelFunc
	superseded bool
}

// kbAskText builds the localized "may I use this knowledge base?" question.
func kbAskText(lang, kb string) string {
	switch lang {
	case "zh-CN":
		return "这个问题可能需要使用知识库「" + kb + "」中的内容来回答。是否使用它解答？"
	case "zh-TW":
		return "這個問題可能需要使用知識庫「" + kb + "」中的內容來回答。是否使用它解答？"
	case "ja":
		return "この質問にはナレッジベース「" + kb + "」の内容が必要かもしれません。使用しますか？"
	default:
		return "This question may need the knowledge base \"" + kb + "\". Should I use it to answer?"
	}
}

func kbConfirmLine(lang, kb string, use bool) string {
	if use {
		switch lang {
		case "zh-CN":
			return "使用知识库「" + kb + "」来回答上面的问题。"
		case "zh-TW":
			return "使用知識庫「" + kb + "」來回答上面的問題。"
		case "ja":
			return "ナレッジベース「" + kb + "」を使って上の質問に答えてください。"
		default:
			return "Use the knowledge base \"" + kb + "\" to answer the question above."
		}
	}
	switch lang {
	case "zh-CN":
		return "不使用知识库，直接回答上面的问题。"
	case "zh-TW":
		return "不使用知識庫，直接回答上面的問題。"
	case "ja":
		return "ナレッジベースを使わず、上の質問に直接答えてください。"
	default:
		return "Do not use the knowledge base; answer the question above directly."
	}
}

// kbSuffixRe matches a trailing "|知识库名称" in the user's question.
var kbSuffixRe = regexp.MustCompile(`\s*\|\s*([\p{L}\p{N}_-]+)\s*$`)

func (s *server) handleMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var in messageInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Content) == "" && len(in.Attachments) == 0 {
		http.Error(w, "empty message", http.StatusBadRequest)
		return
	}
	if _, ok := s.store.Get(id); !ok {
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}

	s.mu.Lock()
	cfg := s.cfg
	agent := s.agent
	skills := s.skills
	s.mu.Unlock()

	if cfg.BaseURL == "" {
		http.Error(w, "no base URL configured — open Settings", http.StatusBadRequest)
		return
	}
	if cfg.Protocol == "anthropic" && cfg.APIKey == "" {
		http.Error(w, "Anthropic requires an API key", http.StatusBadRequest)
		return
	}

	// Parse a "|知识库名称" suffix to force a knowledge base.
	question := in.Content
	if m := kbSuffixRe.FindStringSubmatch(question); m != nil {
		question = strings.TrimSpace(question[:len(question)-len(m[0])])
		if in.KB == "" {
			in.KB = m[1]
		}
	}

	logf("CHAT", "conv=%s parent=%s len=%d thinking=%v effort=%s skill=%s kb=%s confirm=%s attachments=%d lang=%s",
		id, in.ParentID, len(in.Content), in.Thinking, in.ReasoningEffort, in.Skill, in.KB, in.KBConfirm, len(in.Attachments), cfg.Language)

	runCfg := cfg
	runCfg.Thinking = in.Thinking
	if in.ReasoningEffort == "low" || in.ReasoningEffort == "high" {
		runCfg.ReasoningEffort = in.ReasoningEffort
	} else {
		runCfg.ReasoningEffort = "medium"
	}
	runAgent := &Agent{provider: newProvider(runCfg), tools: agent.tools, runner: agent.runner, maxIterations: agent.maxIterations, lang: runCfg.Language}

	history := make([]Message, 0, 16)
	if in.ParentID != "" {
		for _, n := range s.store.Path(id, in.ParentID) {
			history = append(history, Message{Role: n.Role, Content: n.Content})
		}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	var emitMu sync.Mutex
	emit := func(ev event) {
		data, _ := json.Marshal(ev)
		emitMu.Lock()
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
		emitMu.Unlock()
	}

	// Knowledge base confirm flow (guarded: pendingKB is shared across requests).
	effectiveKB := in.KB
	if in.KBConfirm != "" {
		s.mu.Lock()
		p, ok := s.pendingKB[id]
		if ok {
			delete(s.pendingKB, id)
		}
		s.mu.Unlock()
		if ok {
			question = p.Question
			if in.KBConfirm == "use" {
				effectiveKB = p.KB
			}
		}
	} else {
		s.mu.Lock()
		delete(s.pendingKB, id) // the user moved on to a new question
		s.mu.Unlock()
	}

	// Ask-before-use: route the question through the master index.
	if effectiveKB == "" && cfg.KBAsk && in.KBConfirm == "" && len(kbList(s.kbRoot)) > 0 {
		if r, err := kbRoute(r.Context(), newProvider(runCfg), question, kbMasterIndex(s.kbRoot)); err == nil && r.KB != "" {
			ask := kbAskText(cfg.Language, r.KB)
			s.mu.Lock()
			s.pendingKB[id] = pendingKB{KB: r.KB, Question: question}
			s.mu.Unlock()
			userID, assistantID, perr := s.store.AppendExchange(id, in.ParentID, in.Content, ask, nil)
			if perr != nil {
				emit(event{Type: "error", Message: "persist: " + perr.Error()})
				return
			}
			logf("KB", "asked user about kb=%s for conv=%s", r.KB, id)
			emit(event{Type: "delta", Text: ask})
			emit(event{Type: "kb_ask", Data: map[string]any{"kb": r.KB, "reason": r.Reason}})
			emit(event{Type: "done", UserID: userID, AssistantID: assistantID})
			return
		}
	}

	// System prompt: base + memories + reply language + skill + knowledge base.
	sys := cfg.SystemPrompt
	if cfg.MemoryEnabled {
		if entries := relevantMemories(loadMemoryEntries(s.memoryPath), question, cfg.MemoryMax); len(entries) > 0 {
			sys += "\n\n" + memorySection(entries)
			logf("MEMORY", "injected %d memories", len(entries))
		}
	}
	if lang := replyLanguage(cfg.Language); lang != "" {
		sys += "\n\n" + lang
	}
	if in.Skill != "" {
		if inst := findSkill(skills, in.Skill); inst != "" {
			sys += "\n\nUse the following skill instructions when relevant:\n" + inst
			logf("CHAT", "skill %s applied (%d bytes)", in.Skill, len(inst))
		}
	}
	if effectiveKB != "" {
		idx, hasIndex, _ := kbIndexRead(s.kbRoot, effectiveKB)
		if idx != "" {
			sys += "\n\nKnowledge base \"" + effectiveKB + "\" (the user chose to use it):\n" + idx
		}
		if !hasIndex {
			// No index yet: list the documents so the model can read them directly.
			docs := kbDocList(s.kbRoot, effectiveKB)
			sys += "\n\nKnowledge base \"" + effectiveKB + "\" has no index. Available documents (read the relevant ones with read_file):\n" + strings.Join(docs, "\n")
		}
		if r, err := kbRoute(r.Context(), newProvider(runCfg), question, idx); err == nil && len(r.Docs) > 0 {
			if docs := kbLoadDocs(s.kbRoot, effectiveKB, r.Docs); docs != "" {
				sys += "\n\nKnowledge base documents:\n" + docs
			}
		}
		logf("KB", "injected kb=%s", effectiveKB)
	}

	messages := make([]Message, 0, len(history)+2)
	messages = append(messages, Message{Role: "system", Content: sys})
	messages = append(messages, history...)
	if in.KBConfirm != "" {
		messages = append(messages, Message{Role: "user", Content: kbConfirmLine(cfg.Language, effectiveKB, in.KBConfirm == "use")})
	} else {
		messages = append(messages, buildUserMessage(question, in.Attachments))
	}

	// Cancel any previous in-flight run for this conversation (a newer message
	// takes over, e.g. when the user injects a queued prompt).
	runCtx, runCancelFn := context.WithCancel(r.Context())
	s.mu.Lock()
	if prev := s.runCancel[id]; prev != nil {
		prev.superseded = true
		prev.cancel()
	}
	run := &runHandle{cancel: runCancelFn}
	s.runCancel[id] = run
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		if s.runCancel[id] == run {
			delete(s.runCancel, id)
		}
		s.mu.Unlock()
	}()

	// Context management: keep history within the model's context window.
	messages = applyContextManagement(runCtx, runCfg, messages, emit)

	start := time.Now()
	var content string
	var steps []Step
	var timeline []TimelineItem
	var runErr error
	if in.Swarm {
		logf("SWARM", "swarm mode for conv=%s task=%q", id, question)
		content, runErr = runSwarm(runCtx, runCfg, agent.tools, agent.runner, question, emit)
	} else {
		content, steps, timeline, runErr = runAgent.run(runCtx, messages, emit, in.Thinking)
	}
	if run.superseded || runCtx.Err() != nil {
		// Superseded by a newer message (or the client went away): the new run
		// owns the conversation tree, so nothing is persisted here.
		logf("CHAT", "run cancelled for conv=%s", id)
		emit(event{Type: "cancelled", Message: "superseded by a newer message"})
		return
	}
	if runErr != nil {
		logf("CHAT", "error: %v", runErr)
		if content == "" {
			content = "Error: " + runErr.Error()
		}
	}

	// Attach the timeline to the persisted assistant node so the UI can render
	// thinking and tool calls interleaved in chronological order.
	userID, assistantID, perr := s.store.AppendExchange(id, in.ParentID, in.Content, content, steps)
	if perr != nil {
		emit(event{Type: "error", Message: "persist: " + perr.Error()})
	}
	if len(timeline) > 0 {
		s.store.SetTimeline(id, assistantID, timeline)
	}
	logf("CHAT", "done conv=%s turns=%d steps=%d (%s)", id, len(history)/2+1, len(steps), time.Since(start).Round(time.Millisecond))
	emit(event{Type: "done", UserID: userID, AssistantID: assistantID})
}

func findSkill(skills []Skill, name string) string {
	for _, sk := range skills {
		if sk.Name == name {
			return sk.Instructions
		}
	}
	return ""
}

// applyContextManagement trims (or summarizes) the message list so it fits
// within the configured context window. Emits a "context" event describing
// what happened so the UI can show usage. Returns the (possibly trimmed) list.
func applyContextManagement(ctx context.Context, cfg Config, messages []Message, emit func(event)) []Message {
	window := contextWindow(cfg)
	budget := contextBudget(cfg, window)

	res := fitContext(messages, budget, nil)
	if res.TrimmedMsgs == 0 {
		emit(event{Type: "context", Data: map[string]any{
			"tokens": messagesTokens(messages), "budget": budget, "window": window, "trimmed": 0,
		}})
		return messages
	}

	// Optional LLM summarization of the dropped portion.
	var summaryFn func([]Message) string
	if cfg.ContextMode == "summarize" {
		summaryFn = llmSummarizer(newProvider(cfg), ctx)
	} else {
		summaryFn = defaultSummarizer
	}
	res = fitContext(messages, budget, summaryFn)
	logf("CTX", "trimmed %d messages (tokens~%d budget=%d window=%d mode=%s)",
		res.TrimmedMsgs, messagesTokens(res.Messages), budget, window, cfg.ContextMode)
	emit(event{Type: "context", Data: map[string]any{
		"tokens": messagesTokens(res.Messages), "budget": budget, "window": window,
		"trimmed": res.TrimmedMsgs, "mode": cfg.ContextMode,
	}})
	return res.Messages
}

func buildUserMessage(content string, attachments []Attachment) Message {
	text := content
	for _, a := range attachments {
		if a.Type != "image" && a.Content != "" {
			text += "\n\n[Attached file: " + a.Name + "]\n" + a.Content
		}
	}
	var parts []ContentPart
	for _, a := range attachments {
		if a.Type == "image" && a.Data != "" {
			parts = append(parts, ContentPart{Type: "image", MediaType: a.MediaType, Data: a.Data})
		}
	}
	if len(parts) > 0 {
		parts = append([]ContentPart{{Type: "text", Text: text}}, parts...)
		return Message{Role: "user", Parts: parts}
	}
	return Message{Role: "user", Content: text}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
