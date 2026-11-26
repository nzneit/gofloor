//go:build live

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestLiveTheTyposquatIsReported is the live proof of 6.4's fixture: a go.mod with no Go file,
// naming the known typosquat, fails compromised alone against the public OSV archive, with the
// advisory's sentence and the require line.
func TestLiveTheTyposquatIsReported(t *testing.T) {
	dir := t.TempDir()
	goMod := "module example.com/typo\n\n" + floortest.GoLines(t, "1.26.0") + "\nrequire github.com/boltdb-go/bolt v1.3.1\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	inv := testInvocationWithoutTools(t, t.TempDir(), dir, ledger.Embedded(), floortest.Env(t), &out, "check", "compromised")
	inv.archive = osvAddress
	code := run(t.Context(), inv)
	got := out.String()
	// The require line's number, counted from the text: the lines before it, plus one.
	var requireLine int
	for n, line := range strings.Split(goMod, "\n") {
		if strings.HasPrefix(line, "require ") {
			requireLine = n + 1
			break
		}
	}
	for _, want := range []string{
		fmt.Sprintf("\n    go.mod:%d  require github.com/boltdb-go/bolt v1.3.1\n", requireLine),
		"\n      MAL-2025-2545 reports github.com/boltdb-go/bolt v1.3.1 as malicious and covers every version.\n",
		"\ncompromised       FAIL ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	for _, other := range []string{"tidy", "build", "lint", "vulnerabilities", "test"} {
		if strings.Contains(got, "\n"+fmt.Sprintf("%-18s", other)) {
			t.Errorf("the summary holds the %s line, and only compromised was named:\n%s", other, got)
		}
	}
	if want := "\n\nSuppressions in this repo: 0\nResult: FAIL (compromised)\nRerun one check: go tool floor check compromised\n"; code != 1 || !strings.HasSuffix(got, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, got, want)
	}
}

// go1260Published is the UTC day go1.26.0 was published, filled from Go's release page; until then
// it is a day of 0001, so the date test fails by design.
var go1260Published = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)

// TestLiveTheDateOfOneToolchain reads go1.26.0's date through checks.GoListDate under the
// machine's own settings (not floortest.Env, whose GOPROXY=off would end the lookup), and fails
// when the date cannot be read or does not fall before the end of the publication day: 6.2, rule 2
// makes the date the build's time, before the publication.
func TestLiveTheDateOfOneToolchain(t *testing.T) {
	g := tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: os.Environ()}
	at, ok := checks.GoListDate(t.Context(), g, "golang.org/toolchain", "v0.0.1-go1.26.0.linux-amd64")
	if !ok {
		t.Fatal("checks.GoListDate could not read the date of golang.org/toolchain at v0.0.1-go1.26.0.linux-amd64")
	}
	if end := go1260Published.AddDate(0, 0, 1); !at.Before(end) {
		t.Fatalf("the date %s is not before %s, the end of the day go1.26.0 was published (%s)",
			at.UTC().Format(time.DateOnly), end.Format(time.DateOnly), go1260Published.Format(time.DateOnly))
	}
}
