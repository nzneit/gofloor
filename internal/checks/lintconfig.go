package checks

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nzneit/gofloor/internal/ledger"
)

// lintConfig is golangci-lint's configuration as gofloor writes it, its keys
// in the order the encoder writes them.
type lintConfig struct {
	Version    string         `json:"version"`
	Run        lintRun        `json:"run"`
	Output     lintOutput     `json:"output"`
	Linters    lintLinters    `json:"linters"`
	Formatters lintFormatters `json:"formatters"`
	Issues     lintIssues     `json:"issues"`
}

type lintRun struct {
	RelativePathMode     string `json:"relative-path-mode"`
	Tests                bool   `json:"tests"`
	AllowParallelRunners bool   `json:"allow-parallel-runners"`
}

type lintOutput struct {
	Formats   lintFormats `json:"formats"`
	ShowStats bool        `json:"show-stats"`
	PathMode  string      `json:"path-mode"`
}

type lintFormats struct {
	JSON lintPath `json:"json"`
}

type lintPath struct {
	Path string `json:"path"`
}

type lintLinters struct {
	Default    string                     `json:"default"`
	Enable     []string                   `json:"enable"`
	Settings   map[string]json.RawMessage `json:"settings,omitempty"`
	Exclusions lintExclusions             `json:"exclusions"`
}

type lintFormatters struct {
	Enable     []string       `json:"enable,omitempty"`
	Exclusions lintExclusions `json:"exclusions"`
}

type lintExclusions struct {
	Generated string `json:"generated"`
}

type lintIssues struct {
	MaxIssuesPerLinter int  `json:"max-issues-per-linter"`
	MaxSameIssues      int  `json:"max-same-issues"`
	UniqByLine         bool `json:"uniq-by-line"`
}

// LintConfig returns the golangci-lint configuration that l's lint rows give
// as JSON (8, mechanic 3). It holds those rules alone, every finding shown,
// one JSON document on standard output with absolute paths, and generated
// files left out by linters and formatters alike. Equal rows give equal bytes.
func LintConfig(l *ledger.Ledger) []byte {
	c := lintConfig{
		Version: "2",
		Run:     lintRun{RelativePathMode: "wd", Tests: true, AllowParallelRunners: true},
		Output:  lintOutput{Formats: lintFormats{JSON: lintPath{Path: "stdout"}}, ShowStats: false, PathMode: "abs"},
		// An empty list, not null, when no lint row is a linter.
		Linters:    lintLinters{Default: "none", Enable: []string{}, Exclusions: lintExclusions{Generated: "strict"}},
		Formatters: lintFormatters{Exclusions: lintExclusions{Generated: "strict"}},
		Issues:     lintIssues{MaxIssuesPerLinter: 0, MaxSameIssues: 0, UniqByLine: false},
	}
	for _, r := range l.Rows {
		switch {
		case r.Check != "lint":
		case r.Formatter:
			c.Formatters.Enable = append(c.Formatters.Enable, r.Rule)
		default:
			c.Linters.Enable = append(c.Linters.Enable, r.Rule)
			if len(r.Settings) > 0 {
				if c.Linters.Settings == nil {
					c.Linters.Settings = map[string]json.RawMessage{}
				}
				c.Linters.Settings[r.Rule] = r.Settings
			}
		}
	}
	b, err := json.Marshal(c)
	if err != nil {
		// Only settings that are not JSON fail here, and ledger.Parse
		// rejects those.
		panic("checks: the lint rows' settings are not JSON: " + err.Error())
	}
	return b
}

// writeLintConfig writes config into gofloor's cache folder cacheDir and gives
// the file's path. The same bytes give the same path, and no reader sees a
// partial file. A cacheDir that is not absolute is an error, and nothing is
// written.
func writeLintConfig(cacheDir string, config []byte) (string, error) {
	// A folder that is not absolute would be written inside the folder the
	// run is in (J34).
	if !filepath.IsAbs(cacheDir) {
		return "", fmt.Errorf("gofloor's cache folder %q is not an absolute path", cacheDir)
	}
	dir := filepath.Join(cacheDir, "lint")
	sum := sha256.Sum256(config)
	path := filepath.Join(dir, "config-"+hex.EncodeToString(sum[:])+".json")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// Temporary files that a killed run left stay (J13).
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return "", err
	}
	_, err = tmp.Write(config)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		// Another run's rename won, or on Windows the file there is open:
		// the file holds the same bytes, being named by them.
		if fi, statErr := os.Stat(path); statErr == nil && fi.Mode().IsRegular() {
			return path, nil
		}
		return "", err
	}
	return path, nil
}
