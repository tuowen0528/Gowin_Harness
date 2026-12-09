package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Skill is an installable @-mention skill. Instructions are injected into the
// conversation when the user mentions the skill's name with "@".
type Skill struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Instructions string `json:"-"`
}

// Plugin is a lightweight extension: it can contribute custom tools and skills
// without rebuilding Gowin. See PLUGINS.md.
type Plugin struct {
	Name        string       `json:"name"`
	Version     string       `json:"version"`
	Description string       `json:"description"`
	Tools       []CustomTool `json:"tools,omitempty"`
	Skills      []SkillDef   `json:"skills,omitempty"`
}

type SkillDef struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Instructions string `json:"instructions"`
}

// loadSkills scans a skills directory for SKILL.md files (either
// skills/<name>/SKILL.md or skills/<name>.md) and returns parsed skills.
func loadSkills(dir string) []Skill {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := []Skill{}
	for _, e := range entries {
		var path string
		if e.IsDir() {
			path = filepath.Join(dir, e.Name(), "SKILL.md")
		} else if strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			path = filepath.Join(dir, e.Name())
		} else {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		name, desc, body := parseSkillMarkdown(string(data))
		if name == "" {
			continue
		}
		out = append(out, Skill{Name: name, Description: desc, Instructions: body})
	}
	return out
}

// loadPlugins scans plugins/<name>/plugin.json and merges each enabled
// plugin's tools and skills into the returned slices.
func loadPlugins(dir string, disabled map[string]bool) ([]CustomTool, []Skill) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	var tools []CustomTool
	var skills []Skill
	for _, e := range entries {
		if !e.IsDir() || disabled[e.Name()] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name(), "plugin.json"))
		if err != nil {
			continue
		}
		data = []byte(strings.TrimPrefix(string(data), "\ufeff")) // tolerate a UTF-8 BOM
		var p Plugin
		if err := json.Unmarshal(data, &p); err != nil {
			logf("WARN", "plugin %s: invalid plugin.json: %v", e.Name(), err)
			continue
		}
		tools = append(tools, p.Tools...)
		for _, s := range p.Skills {
			skills = append(skills, Skill{Name: s.Name, Description: s.Description, Instructions: s.Instructions})
		}
		logf("INFO", "plugin loaded: %s %s (%d tools, %d skills)", p.Name, p.Version, len(p.Tools), len(p.Skills))
	}
	return tools, skills
}

// PluginInfo describes an installed plugin for the management UI.
type PluginInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Tools       int    `json:"tools"`
	Skills      int    `json:"skills"`
	Enabled     bool   `json:"enabled"`
}

// listPlugins returns every plugin found under dir with its enabled state.
func listPlugins(dir string, disabled map[string]bool) []PluginInfo {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := []PluginInfo{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name(), "plugin.json"))
		if err != nil {
			continue
		}
		data = []byte(strings.TrimPrefix(string(data), "\ufeff"))
		var p Plugin
		if json.Unmarshal(data, &p) != nil {
			continue
		}
		name := p.Name
		if name == "" {
			name = e.Name()
		}
		out = append(out, PluginInfo{
			ID:          e.Name(),
			Name:        name,
			Version:     p.Version,
			Description: p.Description,
			Tools:       len(p.Tools),
			Skills:      len(p.Skills),
			Enabled:     !disabled[e.Name()],
		})
	}
	return out
}

// loadPluginState reads the disabled-plugin set from a state file.
func loadPluginState(path string) map[string]bool {
	m := map[string]bool{}
	data, err := os.ReadFile(path)
	if err != nil {
		return m
	}
	var st struct {
		Disabled []string `json:"disabled"`
	}
	if json.Unmarshal(data, &st) != nil {
		return m
	}
	for _, name := range st.Disabled {
		m[name] = true
	}
	return m
}

// savePluginState persists the disabled-plugin set.
func savePluginState(path string, disabled map[string]bool) error {
	names := []string{}
	for name, off := range disabled {
		if off {
			names = append(names, name)
		}
	}
	data, err := json.MarshalIndent(struct {
		Disabled []string `json:"disabled"`
	}{names}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// parseSkillMarkdown extracts YAML-ish frontmatter (name, description) and the
// markdown body from a SKILL.md document.
func parseSkillMarkdown(raw string) (name, desc, body string) {
	raw = strings.TrimPrefix(raw, "\ufeff")
	t := strings.TrimSpace(raw)
	if !strings.HasPrefix(t, "---") {
		return "", "", raw
	}
	rest := strings.TrimPrefix(t, "---")
	idx := strings.Index(rest, "---")
	if idx < 0 {
		return "", "", raw
	}
	body = strings.TrimSpace(rest[idx+3:])
	for _, line := range strings.Split(rest[:idx], "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "name:"):
			name = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
		case strings.HasPrefix(line, "description:"):
			desc = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
		}
	}
	return name, desc, body
}

// ---------------------------------------------------------------------------
// Skill installation from uploaded files / archives
// ---------------------------------------------------------------------------

// installSkillFromUpload installs a skill from uploaded files. It accepts:
//   - a single .md file (treated as SKILL.md content)
//   - a .zip / .tar / .tar.gz archive containing a skill folder or SKILL.md
//
// The skill name defaults to the archive/file base name (or an explicit name).
// Files are extracted preserving their relative structure under skills/<name>/.
// Returns the installed skill name.
func installSkillFromUpload(skillsDir, name string, files []uploadedFile) (string, error) {
	if len(files) == 0 {
		return "", fmt.Errorf("no files uploaded")
	}

	// Determine the target skill name.
	if name == "" {
		// Derive from the first file's base name (strip extension).
		base := files[0].name
		base = strings.TrimSuffix(base, filepath.Ext(base))
		// Handle .tar.gz double extension.
		if strings.HasSuffix(strings.ToLower(base), ".tar") {
			base = strings.TrimSuffix(base, filepath.Ext(base))
		}
		name = sanitizeKBName(base)
	} else {
		name = sanitizeKBName(name)
	}
	if name == "" {
		return "", fmt.Errorf("could not determine skill name")
	}

	skillDir := filepath.Join(skillsDir, name)
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		return "", err
	}

	extracted := 0
	for _, uf := range files {
		lower := strings.ToLower(uf.name)
		switch {
		case strings.HasSuffix(lower, ".zip"):
			tmp, err := os.CreateTemp("", "skill-upload-*.zip")
			if err != nil {
				continue
			}
			_, _ = io.Copy(tmp, uf.data)
			tmp.Close()
			n, err := extractZipAll(tmp.Name(), skillDir)
			os.Remove(tmp.Name())
			if err == nil {
				extracted += n
			}
		case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
			n, err := extractTarAll(uf.data, skillDir, true)
			if err == nil {
				extracted += n
			}
		case strings.HasSuffix(lower, ".tar"):
			n, err := extractTarAll(uf.data, skillDir, false)
			if err == nil {
				extracted += n
			}
		case isMarkdown(uf.name):
			// Single .md file: write as SKILL.md (or preserve name if it's already SKILL.md).
			dstName := "SKILL.md"
			if strings.EqualFold(uf.name, "SKILL.md") || strings.EqualFold(uf.name, "skill.md") {
				dstName = "SKILL.md"
			}
			dst := filepath.Join(skillDir, dstName)
			if writeDoc(dst, uf.data) == nil {
				extracted++
			}
		default:
			// Other files in the archive are handled by extractZipAll/extractTarAll.
			// If a stray non-md file is uploaded directly, skip it.
			continue
		}
	}

	if extracted == 0 {
		return "", fmt.Errorf("no skill files found in the uploaded content")
	}

	// Normalize: archives often wrap the skill in a single top-level folder
	// (e.g. myskill/SKILL.md inside the zip). If skillDir contains exactly one
	// subdirectory and no SKILL.md at its root, hoist that subdirectory's
	// contents up one level so loadSkills can find skills/<name>/SKILL.md.
	normalizeSkillDir(skillDir)

	return name, nil
}

// normalizeSkillDir hoists wrapping directories up one level (repeatedly) so
// that a SKILL.md ends up directly at skillDir/SKILL.md. Archives often wrap
// the skill in one or more folders (e.g. myskill/ or deep/skill/); each
// single-child directory layer without a SKILL.md at the current level is
// collapsed.
func normalizeSkillDir(skillDir string) {
	for i := 0; i < 8; i++ { // bounded to avoid infinite loops
		rootSkill := filepath.Join(skillDir, "SKILL.md")
		if _, err := os.Stat(rootSkill); err == nil {
			return // already correct
		}
		entries, err := os.ReadDir(skillDir)
		if err != nil || len(entries) != 1 || !entries[0].IsDir() {
			return // not a single wrapping dir; leave as-is
		}
		inner := filepath.Join(skillDir, entries[0].Name())
		innerEntries, err := os.ReadDir(inner)
		if err != nil {
			return
		}
		// Hoist when the inner dir contains a markdown file directly, OR when
		// it contains only subdirectories (a pure wrapper that may lead to the
		// skill deeper down). Never hoist if it mixes files and dirs without a
		// markdown file at this level — that is a real skill layout.
		hasMD := false
		hasFile := false
		for _, e := range innerEntries {
			if e.IsDir() {
				continue
			}
			hasFile = true
			if isMarkdown(e.Name()) {
				hasMD = true
			}
		}
		if !hasMD && hasFile {
			return // real content at this level, not a wrapper
		}
		// Hoist: move inner contents up, remove the now-empty inner dir.
		for _, e := range innerEntries {
			_ = os.Rename(filepath.Join(inner, e.Name()), filepath.Join(skillDir, e.Name()))
		}
		_ = os.Remove(inner)
	}
}

// extractZipAll extracts ALL files (not just .md) from a zip, preserving structure.
func extractZipAll(zipPath, destDir string) (int, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, err
	}
	defer zr.Close()
	count := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dst, err := safeDocPath(destDir, f.Name)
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

// extractTarAll extracts ALL files from a (possibly gzipped) tar, preserving structure.
func extractTarAll(r io.Reader, destDir string, gzipped bool) (int, error) {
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
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		dst, err := safeDocPath(destDir, hdr.Name)
		if err != nil {
			continue
		}
		if writeDoc(dst, tr) == nil {
			count++
		}
	}
	return count, nil
}
