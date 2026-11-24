package checks

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/nzneit/gofloor/internal/ledger"
)

// standIn is a ledger with lint rows of every kind, and rows of other checks around them.
func standIn() *ledger.Ledger {
	return &ledger.Ledger{Rows: []ledger.Row{
		{Rule: "tidy", Check: "tidy", Tool: "go"},
		{Rule: "errcheck", Check: "lint", Tool: "golangci-lint", Settings: json.RawMessage(`{"exclude-functions":["fmt.Fprint(os.Stdout)"]}`)},
		{Rule: "gofumpt", Check: "lint", Tool: "golangci-lint", Formatter: true},
		{Rule: "exhaustive", Check: "lint", Tool: "golangci-lint", Settings: json.RawMessage(`{"default-signifies-exhaustive":true}`)},
		{Rule: "goimports", Check: "lint", Tool: "golangci-lint", Formatter: true},
		{Rule: "nolintlint", Check: "lint", Tool: "golangci-lint"},
		{Rule: "test", Check: "test", Tool: "go"},
	}}
}

// decoded gives JSON text decoded into plain Go values, for a comparison that ignores layout.
func decoded(t *testing.T, text []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(text, &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, text)
	}
	return v
}

func TestTheLintConfiguration(t *testing.T) {
	want := `{"version":"2",
	  "run":{"relative-path-mode":"wd","tests":true,"allow-parallel-runners":true},
	  "output":{"formats":{"json":{"path":"stdout"}},"show-stats":false,"path-mode":"abs"},
	  "linters":{"default":"none","enable":["errcheck","exhaustive","nolintlint"],
	    "settings":{"errcheck":{"exclude-functions":["fmt.Fprint(os.Stdout)"]},"exhaustive":{"default-signifies-exhaustive":true}},
	    "exclusions":{"generated":"strict"}},
	  "formatters":{"enable":["gofumpt","goimports"],"exclusions":{"generated":"strict"}},
	  "issues":{"max-issues-per-linter":0,"max-same-issues":0,"uniq-by-line":false}}`
	if got := LintConfig(standIn()); !reflect.DeepEqual(decoded(t, got), decoded(t, []byte(want))) {
		t.Fatalf("LintConfig =\n%s\nwant\n%s", got, want)
	}
	if !bytes.Equal(LintConfig(standIn()), LintConfig(standIn())) || bytes.Equal(LintConfig(standIn()), LintConfig(standIn().Without("gofumpt"))) {
		t.Error("the bytes do not follow the rows alone")
	}
}

func TestWriteLintConfig(t *testing.T) {
	cache := t.TempDir()
	config := LintConfig(standIn())
	sum := sha256.Sum256(config)
	want := filepath.Join(cache, "lint", "config-"+hex.EncodeToString(sum[:])+".json")
	for range 2 {
		path, err := writeLintConfig(cache, config)
		if err != nil || path != want {
			t.Fatalf("path %s, err %v; want %s", path, err, want)
		}
	}
	if b, err := os.ReadFile(want); err != nil || !bytes.Equal(b, config) {
		t.Fatalf("the file holds %q, %v", b, err)
	}
	other, err := writeLintConfig(cache, LintConfig(standIn().Without("errcheck")))
	if err != nil || other == want {
		t.Fatalf("another configuration: %s, %v", other, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(cache, "lint")); len(entries) != 2 {
		t.Errorf("the folder holds %v, want the two configurations alone", entries)
	}
	fi, err := os.Stat(filepath.Join(cache, "lint"))
	switch {
	case err != nil:
		t.Errorf("the folder could not be examined: %v", err)
	case runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700:
		t.Errorf("the folder's mode: %v", fi.Mode())
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	// The refusal cases run in a folder of their own, so that a regression shows as lint/
	// written there (J34).
	t.Chdir(t.TempDir())
	for _, cache := range []string{file, "", "cache", filepath.Join("cache", "nested")} {
		if _, err := writeLintConfig(cache, config); err == nil {
			t.Errorf("writeLintConfig(%q) gave no error", cache)
		}
	}
	if _, err := os.Stat("lint"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("writeLintConfig wrote the folder lint in the working folder: %v", err)
	}
	// A folder at the final path makes the rename fail, and is not taken for the file.
	blocked := t.TempDir()
	if err := os.MkdirAll(filepath.Join(blocked, "lint", "config-"+hex.EncodeToString(sum[:])+".json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := writeLintConfig(blocked, config); err == nil {
		t.Error("a folder at the configuration's path gave no error")
	}
}

// TestNoFormatterRowCarriesSettings: golangci-lint reads a formatter's settings from
// formatters.settings, which this configuration has no key for, so a formatter row with settings
// would drop them in silence.
func TestNoFormatterRowCarriesSettings(t *testing.T) {
	for _, r := range ledger.Embedded().Rows {
		if r.Formatter && len(r.Settings) != 0 {
			t.Errorf("the formatter row %s carries settings", r.Rule)
		}
	}
}

// A ledger whose lint rows have no settings and no formatter row gives a
// configuration without the keys linters.settings and formatters.enable: not
// null, not empty, absent.
func TestTheLintConfigurationLeavesOutWhatNoRowGives(t *testing.T) {
	l := &ledger.Ledger{Rows: []ledger.Row{
		{Rule: "nolintlint", Check: "lint", Tool: "golangci-lint"},
		{Rule: "tidy", Check: "tidy", Tool: "go"},
		{Rule: "errcheck", Check: "lint", Tool: "golangci-lint"},
	}}
	got := LintConfig(l)
	doc, ok := decoded(t, got).(map[string]any)
	if !ok {
		t.Fatalf("LintConfig is not a JSON object:\n%s", got)
	}
	linters, _ := doc["linters"].(map[string]any)
	formatters, _ := doc["formatters"].(map[string]any)
	if linters == nil || formatters == nil {
		t.Fatalf("LintConfig has no object linters or formatters:\n%s", got)
	}
	if v, ok := linters["settings"]; ok {
		t.Errorf("linters holds the key settings, with %v:\n%s", v, got)
	}
	if v, ok := formatters["enable"]; ok {
		t.Errorf("formatters holds the key enable, with %v:\n%s", v, got)
	}
	strict := map[string]any{"generated": "strict"}
	if !reflect.DeepEqual(linters["exclusions"], strict) || !reflect.DeepEqual(formatters["exclusions"], strict) {
		t.Errorf("the exclusions are %v and %v, want %v for both:\n%s", linters["exclusions"], formatters["exclusions"], strict, got)
	}
	if want := []any{"nolintlint", "errcheck"}; !reflect.DeepEqual(linters["enable"], want) {
		t.Errorf("linters.enable is %v, want %v:\n%s", linters["enable"], want, got)
	}
}

// TestTheEmbeddedLedgersConfiguration: the configuration of the ledger this version ships with is
// the reference golangci-lint was run with (tried on go1.26.0 and go1.27.3).
func TestTheEmbeddedLedgersConfiguration(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "lint-config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := LintConfig(ledger.Embedded()); !reflect.DeepEqual(decoded(t, got), decoded(t, want)) {
		t.Fatalf("LintConfig(Embedded()) =\n%s\nwant\n%s", got, want)
	}
}
