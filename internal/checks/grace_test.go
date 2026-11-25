package checks_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/tools"
)

func TestGoListDate(t *testing.T) {
	tests := []struct {
		out  tools.Output
		want time.Time
		ok   bool
	}{
		{tools.Output{Stdout: "{\n\t\"Path\": \"example.com/harmless\",\n\t\"Version\": \"v1.1.0\",\n\t\"Time\": \"2026-01-01T00:00:00Z\"\n}\n"}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), true},
		{tools.Output{Stdout: "{\"Path\":\"example.com/harmless\",\"Version\":\"v1.1.0\",\"Time\":\"0001-01-01T00:00:00Z\"}\n"}, time.Time{}, false},
		{tools.Output{Code: 1, Stderr: "go: example.com/harmless@v9.9.9: reading file:///proxy/example.com/harmless/@v/v9.9.9.info: no such file or directory\n"}, time.Time{}, false},
		{tools.Output{Stdout: "not JSON"}, time.Time{}, false},
	}
	for _, tt := range tests {
		var argv, env []string
		g := tools.Go{Dir: "/m", Toolchain: "go1.26.0", Env: []string{"GOOS=windows"}, Exec: func(_ context.Context, _ string, e []string, a []string) tools.Output {
			argv, env = a, e
			return tt.out
		}}
		got, ok := checks.GoListDate(context.Background(), g, "example.com/harmless", "v1.1.0")
		if !got.Equal(tt.want) || ok != tt.ok || !slices.Equal(argv, []string{"go", "list", "-m", "-json", "example.com/harmless@v1.1.0"}) ||
			!slices.Contains(env, "GOTOOLCHAIN=go1.26.0") || !slices.Contains(env, "GOOS=windows") {
			t.Errorf("%+v: %v, %v; ran %q", tt.out, got, ok, argv)
		}
	}
}
