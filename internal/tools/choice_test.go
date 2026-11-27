package tools_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestChoiceMatchesTheGoCommand checks that the toolchain gofloor sets for a module equals the
// one the Go command chooses from the same go.mod. Under GOTOOLCHAIN=go1.21.0+auto the Go command
// switches to exactly what go.mod asks for, since every case asks for more than go1.21.0. Offline
// it can only compare cases in which both sides choose the running Go; the full test of section
// 8, mechanic 2 needs the network.
func TestChoiceMatchesTheGoCommand(t *testing.T) {
	tc := tools.ReleaseToolchain(t)
	minor, patch, _ := strings.Cut(strings.TrimPrefix(tc, "go1."), ".")
	bodies := []string{"module m\n\ngo " + strings.TrimPrefix(tc, "go") + "\n"}
	if tc != "go1.26.0" {
		bodies = append(bodies, "module m\n\ngo 1.26.0\n\ntoolchain "+tc+"\n")
	}
	if patch == "0" {
		bodies = append(bodies, "module m\n\ngo 1."+minor+"\n")
	}
	for _, body := range bodies {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		gm, err := repo.ParseGoMod([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		c := repo.ChooseToolchain(gm, []string{"1.26", "1.27"})
		out := tools.Go{Dir: dir, Toolchain: "go1.21.0+auto", Env: append(os.Environ(), "GOENV=off", "GOPROXY=off")}.Plain(context.Background(), "version")
		if got, want := strings.TrimSpace(out.Stdout), "go version "+c.Toolchain+" "+runtime.GOOS+"/"+runtime.GOARCH; got != want {
			t.Errorf("for %q the Go command ran %q (%s), gofloor chose %q", body, got, out.Stderr, c.Toolchain)
		}
	}
}

// TestAnalyseSetsTheTarget ties the GOOS and GOARCH that Analyse sets to repo.Target, the target
// that the report and the build check name.
func TestAnalyseSetsTheTarget(t *testing.T) {
	var env []string
	g := tools.Go{
		Dir: t.TempDir(), Toolchain: "go1.27.3", Env: []string{"GOOS=windows", "GOARCH=arm64"},
		Exec: func(_ context.Context, _ string, e []string, _ []string) tools.Output {
			env = e
			return tools.Output{}
		},
	}
	g.Analyse(context.Background(), "build", "./...")
	if !slices.Contains(env, "GOOS="+repo.Target.OS) || !slices.Contains(env, "GOARCH="+repo.Target.Arch) ||
		slices.Contains(env, "GOOS=windows") || slices.Contains(env, "GOARCH=arm64") {
		t.Fatalf("Analyse ran with %q; want GOOS=%s and GOARCH=%s alone", env, repo.Target.OS, repo.Target.Arch)
	}
}
