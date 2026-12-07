package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// uploadedFile is one file from a multipart upload.
type uploadedFile struct {
	name string
	data io.Reader
}

// A knowledge base is a directory under <workdir>/knowledge/:
//
//	knowledge/<name>/docs/**/*.md   imported markdown documents
//	knowledge/<name>/index.md       the index document (manual or AI-generated)
//
// Index format (standardized):
//
//	# 索引: <名称>
//	> 摘要: 一句话概括本知识库
//
//	## 主题
//	- **<主题名>** — 关键词: k1, k2, k3
//	  - 适用问题: 什么问题可以查这里
//	  - 文档: docs/a.md, docs/b.md
const kbDocCap = 16 * 1024   // per-document cap when injected
const kbTotalCap = 48 * 1024 // total cap for injected documents
const kbIndexCap = 64 * 1024 // master index cap

func clip(s string, n int) string {
	if len(s) > n {
		return cutUTF8(s, n) + "\n... (truncated)"
	}
	return s
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

type KnowledgeBase struct {
	Name     string `json:"name"`
	Docs     int    `json:"docs"`
	HasIndex bool   `json:"has_index"`
	Summary  string `json:"summary"`
}

var kbNameRe = regexp.MustCompile(`[^\p{L}\p{N}_-]+`)

func sanitizeKBName(name string) string {
	name = kbNameRe.ReplaceAllString(strings.TrimSpace(name), "")
	if len([]rune(name)) > 32 {
		name = string([]rune(name)[:32])
	}
	if name == "" {
		name = "kb"
	}
	return name
}

func kbList(root string) []KnowledgeBase {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	out := []KnowledgeBase{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		kb := KnowledgeBase{Name: name}
		docsDir := filepath.Join(root, name, "docs")
		_ = filepath.Walk(docsDir, func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() && isMarkdown(fi.Name()) {
				kb.Docs++
			}
			return nil
		})
		if idx, err := os.ReadFile(filepath.Join(root, name, "index.md")); err == nil {
			kb.HasIndex = true
			kb.Summary = firstSummary(string(idx))
		}
		out = append(out, kb)
	}
	return out
}

func firstSummary(index string) string {
	for _, line := range strings.Split(index, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ">") {
			return strings.TrimSpace(strings.TrimPrefix(line, ">"))
		}
		if strings.HasPrefix(line, "#") {
			return strings.TrimSpace(strings.TrimPrefix(line, "#"))
		}
	}
	return ""
}

// kbImport copies every .md file under srcPath into root/<name>/docs/.
func kbImport(root, name, srcPath string) (int, error) {
	name = sanitizeKBName(name)
	info, err := os.Stat(srcPath)
	if err != nil {
		return 0, fmt.Errorf("path not found: %v", err)
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("path is not a directory: %s", srcPath)
	}
	docsDir := filepath.Join(root, name, "docs")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		return 0, err
	}
	count := 0
	err = filepath.Walk(srcPath, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(strings.ToLower(fi.Name()), ".md") {
			return nil
		}
		rel, err := filepath.Rel(srcPath, p)
		if err != nil {
			return nil
		}
		// Reject traversal outside the source tree (symlinked dirs etc.).
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil
		}
		dst := filepath.Join(docsDir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := copyFile(p, dst); err == nil {
			count++
		}
		return nil
	})
	if count == 0 {
		return 0, fmt.Errorf("no .md files found under %s", srcPath)
	}
	return count, err
}

func kbDelete(root, name string) error {
	name = sanitizeKBName(name)
	if name == "" {
		return fmt.Errorf("invalid name")
	}
	return os.RemoveAll(filepath.Join(root, name))
}

func kbIndexRead(root, name string) (string, bool, error) {
	data, err := os.ReadFile(filepath.Join(root, name, "index.md"))
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(data), true, nil
}

func kbIndexWrite(root, name, content string) error {
	name = sanitizeKBName(name)
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.md"), []byte(content), 0o644)
}

func kbDocList(root, name string) []string {
	docsDir := filepath.Join(root, name, "docs")
	out := []string{}
	_ = filepath.Walk(docsDir, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(strings.ToLower(fi.Name()), ".md") {
			return nil
		}
		rel, err := filepath.Rel(docsDir, p)
		if err == nil {
			out = append(out, "docs/"+filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// kbGenerateIndex asks the model to produce the standardized index once.
func kbGenerateIndex(ctx context.Context, p Provider, root, name string) (string, error) {
	docs := kbDocList(root, name)
	if len(docs) == 0 {
		return "", fmt.Errorf("knowledge base has no documents")
	}
	var b strings.Builder
	for i, d := range docs {
		if i >= 40 {
			fmt.Fprintf(&b, "- %s\n", d)
			continue
		}
		preview := ""
		if data, err := os.ReadFile(filepath.Join(root, name, filepath.FromSlash(d))); err == nil {
			preview = clip(string(data), 300)
		}
		fmt.Fprintf(&b, "- %s\n  %s\n", d, preview)
	}
	prompt := fmt.Sprintf(`You are building an index for a personal markdown knowledge base named "%s".
Generate the index in EXACTLY this format (Chinese, one index only):

# 索引: %s
> 摘要: 一句话概括本知识库内容

## 主题
- **<主题名>** — 关键词: k1, k2, k3
  - 适用问题: 什么问题可以查这里
  - 文档: docs/xxx.md, docs/yyy.md

List 5 to 12 topics that actually cover the documents. Only reference real document paths from the list below.
Documents:
%s`, name, name, b.String())

	var sb strings.Builder
	var mu sync.Mutex
	_, _, _, err := p.Stream(ctx, []Message{{Role: "user", Content: prompt}}, nil,
		func(d string) { mu.Lock(); sb.WriteString(d); mu.Unlock() }, func(string) {})
	if err != nil {
		// A watchdog/caller timeout must read as a timeout, not as a raw
		// "context deadline exceeded" or a silently empty index.
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("index generation timed out after %s — check the provider endpoint/key, or add fewer documents", kbGenerateTimeout)
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return "", fmt.Errorf("index generation canceled: %v", err)
		}
		return "", err
	}
	content := strings.TrimSpace(sb.String())
	if content == "" {
		return "", fmt.Errorf("index generation returned empty — the provider sent no text (check the model and endpoint)")
	}
	if err := kbIndexWrite(root, name, content); err != nil {
		return "", err
	}
	return content, nil
}

// kbMasterIndex concatenates every KB's index (capped) for the router.
func kbMasterIndex(root string) string {
	var b strings.Builder
	for _, kb := range kbList(root) {
		idx, ok, _ := kbIndexRead(root, kb.Name)
		if !ok {
			fmt.Fprintf(&b, "\n# 知识库: %s（无索引，%d 篇文档）\n", kb.Name, kb.Docs)
			continue
		}
		if len(idx) > kbIndexCap/4 {
			idx = cutUTF8(idx, kbIndexCap/4)
		}
		b.WriteString("\n" + idx + "\n")
	}
	return b.String()
}

type kbRouteResult struct {
	KB     string   `json:"kb"`
	Docs   []string `json:"docs"`
	Reason string   `json:"reason"`
}

// kbRoute asks the model which knowledge base (if any) can answer the question.
func kbRoute(ctx context.Context, p Provider, question, masterIndex string) (*kbRouteResult, error) {
	prompt := fmt.Sprintf(`You are a knowledge-base router. Below is the master index of personal knowledge bases and a user question.
Decide which single knowledge base (if any) is genuinely needed to answer the question. If none is relevant, return an empty kb.
Return ONLY JSON: {"kb":"<name or empty>","docs":["docs/..."],"reason":"one short sentence"}
Question: %s

%s`, question, masterIndex)

	var sb strings.Builder
	_, _, _, err := p.Stream(ctx, []Message{{Role: "user", Content: prompt}}, nil,
		func(d string) { sb.WriteString(d) }, func(string) {})
	if err != nil {
		return nil, err
	}
	res := &kbRouteResult{}
	start := strings.Index(sb.String(), "{")
	end := strings.LastIndex(sb.String(), "}")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("no JSON in router output")
	}
	if err := json.Unmarshal([]byte(sb.String()[start:end+1]), res); err != nil {
		return nil, err
	}
	return res, nil
}

// kbLoadDocs loads the selected documents, truncated and capped.
func kbLoadDocs(root, name string, docs []string) string {
	var b strings.Builder
	loaded := 0
	for _, d := range docs {
		d = filepath.ToSlash(strings.TrimSpace(d))
		d = strings.TrimPrefix(d, "docs/")
		if d == "" || strings.Contains(d, "..") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, name, "docs", filepath.FromSlash(d)))
		if err != nil {
			continue
		}
		content := clip(string(data), kbDocCap)
		remaining := kbTotalCap - b.Len()
		if remaining <= 0 {
			break
		}
		if len(content) > remaining {
			content = cutUTF8(content, remaining)
		}
		fmt.Fprintf(&b, "\n\n### 文档: %s\n%s", d, content)
		loaded++
	}
	if loaded == 0 {
		return ""
	}
	return b.String()
}

// safeDocPath joins an archive entry name onto docsDir, rejecting traversal.
func safeDocPath(docsDir, name string) (string, error) {
	name = strings.TrimPrefix(filepath.ToSlash(name), "/")
	clean := filepath.Clean(filepath.FromSlash(name))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe path: %s", name)
	}
	dst := filepath.Join(docsDir, clean)
	if dst != docsDir && !strings.HasPrefix(dst, docsDir+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe path: %s", name)
	}
	return dst, nil
}

func isMarkdown(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".md") || strings.HasSuffix(n, ".markdown")
}

func writeDoc(dst string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, r)
	return err
}

// extractZip copies every .md entry of a zip archive into docsDir.
func extractZip(path, docsDir string) (int, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return 0, err
	}
	defer zr.Close()
	count := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !isMarkdown(f.Name) {
			continue
		}
		dst, err := safeDocPath(docsDir, f.Name)
		if err != nil {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		if writeDoc(dst, rc) == nil {
			count++
		}
		rc.Close()
	}
	return count, nil
}

// extractTar copies every .md entry of a (possibly gzipped) tar into docsDir.
func extractTar(r io.Reader, docsDir string, gzipped bool) (int, error) {
	if gzipped {
		gz, err := gzip.NewReader(r)
		if err != nil {
			return 0, err
		}
		defer gz.Close()
		r = gz
	}
	tr := tar.NewReader(r)
	count := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return count, err
		}
		if hdr.Typeflag != tar.TypeReg || !isMarkdown(hdr.Name) {
			continue
		}
		dst, err := safeDocPath(docsDir, hdr.Name)
		if err != nil {
			continue
		}
		if writeDoc(dst, tr) == nil {
			count++
		}
	}
	return count, nil
}

// kbImportUpload imports uploaded .md files and archives into a knowledge base.
// It creates the folder structure automatically and extracts archives.
func kbImportUpload(root, name string, files []uploadedFile) (int, error) {
	name = sanitizeKBName(name)
	docsDir := filepath.Join(root, name, "docs")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		return 0, err
	}
	count := 0
	for _, uf := range files {
		ext := strings.ToLower(filepath.Ext(uf.name))
		isTarGz := strings.HasSuffix(strings.ToLower(uf.name), ".tar.gz")
		switch {
		case ext == ".zip":
			tmp, err := os.CreateTemp("", "kb-upload-*.zip")
			if err != nil {
				continue
			}
			_, _ = io.Copy(tmp, uf.data)
			tmp.Close()
			n, err := extractZip(tmp.Name(), docsDir)
			os.Remove(tmp.Name())
			if err == nil {
				count += n
			}
		case isTarGz:
			n, err := extractTar(uf.data, docsDir, true)
			if err == nil {
				count += n
			}
		case ext == ".tar":
			n, err := extractTar(uf.data, docsDir, false)
			if err == nil {
				count += n
			}
		case isMarkdown(uf.name):
			dst, err := safeDocPath(docsDir, filepath.Base(uf.name))
			if err == nil && writeDoc(dst, uf.data) == nil {
				count++
			}
		}
	}
	if count == 0 {
		return 0, fmt.Errorf("no .md documents found in the uploaded files")
	}
	return count, nil
}
