package repo

import (
	"slices"
	"testing"
)

func TestChooseToolchain(t *testing.T) {
	sup := []string{"1.26", "1.27"}
	const tail = " Supported releases: 1.26, 1.27."
	k1, k2 := "Go release not supported", "toolchain line refused"
	tests := []struct {
		goLine, tcLine, want string
		refusals             []string
		note                 string
	}{
		{"1.26.0", "", "go1.26.0", nil, ""},
		{"1.26.0", "go1.27.3", "go1.27.3", nil, ""},
		{"1.26.0", "go1.26.0", "go1.26.0", nil, ""},
		{"1.27", "", "go1.27.0", nil, ""},
		{"1.27.4", "go1.27.3", "", []string{"The toolchain line go1.27.3 is older than the go line 1.27.4. For this repository's owners: remove the toolchain line, or raise it to go1.27.4 or later."}, k2},
		{"1.27", "go1.26.5", "", []string{"The toolchain line go1.26.5 is older than the go line 1.27. For this repository's owners: remove the toolchain line, or raise it to go1.27.0 or later."}, k2},
		{"1.26.0", "default", "", []string{"The toolchain line reads default. For this repository's owners: remove it, or write toolchain go1.26.0 or later."}, k2},
		{"1.27", "default", "", []string{"The toolchain line reads default. For this repository's owners: remove it, or write toolchain go1.27.0 or later."}, k2},
		{"1.25.0", "", "", []string{"The go line names Go 1.25, a release this gofloor version was not proven with." + tail}, k1},
		{"1.16", "", "", []string{"The go line names Go 1.16, a release this gofloor version was not proven with." + tail}, k1},
		{"", "", "", []string{"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with." + tail}, k1},
		{"1.26.0", "go1.28.1", "", []string{"The toolchain go1.28.1 is of Go 1.28, a release this gofloor version was not proven with." + tail}, k1},
		{"1.27rc2", "", "", []string{"The go line reads 1.27rc2, which is not a release this gofloor version was proven with." + tail}, k1},
		{"1.26.0", "go1.27.3-custom", "", []string{"The toolchain line reads go1.27.3-custom, which is not a toolchain this gofloor version was proven with." + tail}, k1},
		{"1.25.0", "go1.27.3", "", []string{"The go line names Go 1.25, a release this gofloor version was not proven with." + tail}, k1},
		{"1.25.0", "go1.24.0", "", []string{
			"The go line names Go 1.25, a release this gofloor version was not proven with." + tail,
			"The toolchain line go1.24.0 is older than the go line 1.25.0. For this repository's owners: remove the toolchain line, or raise it to go1.25.0 or later.",
		}, k1},
		{"", "default", "", []string{
			"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with." + tail,
			"The toolchain line reads default. For this repository's owners: remove it.",
		}, k1},
		{"", "go1.28.1", "", []string{
			"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with." + tail,
			"The toolchain go1.28.1 is of Go 1.28, a release this gofloor version was not proven with." + tail,
		}, k1},
		{"", "go1.27.3", "", []string{"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with." + tail}, k1},
		{"1.27rc2", "default", "", []string{
			"The go line reads 1.27rc2, which is not a release this gofloor version was proven with." + tail,
			"The toolchain line reads default. For this repository's owners: remove it.",
		}, k1},
		{"1.27rc2", "go1.28.1", "", []string{
			"The go line reads 1.27rc2, which is not a release this gofloor version was proven with." + tail,
			"The toolchain go1.28.1 is of Go 1.28, a release this gofloor version was not proven with." + tail,
		}, k1},
		{"1.25.0", "go1.25.3", "", []string{"The go line names Go 1.25, a release this gofloor version was not proven with." + tail}, k1},
		{"1.026", "", "", []string{"The go line reads 1.026, which is not a release this gofloor version was proven with." + tail}, k1},
		{"1.26.0", "go1.+27.3", "", []string{"The toolchain line reads go1.+27.3, which is not a toolchain this gofloor version was proven with." + tail}, k1},
	}
	for _, tt := range tests {
		got := ChooseToolchain(GoMod{Go: tt.goLine, Toolchain: tt.tcLine}, sup)
		if got.Toolchain != tt.want || !slices.Equal(got.Refusals, tt.refusals) || got.Note != tt.note {
			t.Errorf("ChooseToolchain(go %q, toolchain %q) = %+v; want %q, %q, %q", tt.goLine, tt.tcLine, got, tt.want, tt.refusals, tt.note)
		}
	}
}

func TestToolchainOfAndLaterToolchain(t *testing.T) {
	for v, want := range map[string]string{"1.26": "go1.26.0", "1.26.0": "go1.26.0", "1.27.3": "go1.27.3", "1.27.10": "go1.27.10"} {
		if got, ok := ToolchainOf(v); !ok || got != want {
			t.Errorf("ToolchainOf(%q) = %q, %v; want %q", v, got, ok, want)
		}
	}
	for _, v := range []string{"", "go1.27.3", "1", "1.27.3.1", "1.027.3", "1.27rc1"} {
		if got, ok := ToolchainOf(v); ok {
			t.Errorf("ToolchainOf(%q) = %q, want false", v, got)
		}
	}
	tests := []struct{ a, b, want string }{
		{"go1.26.0", "go1.27.3", "go1.27.3"},
		{"go1.27.3", "go1.26.0", "go1.27.3"},
		{"go1.27.10", "go1.27.9", "go1.27.10"},
		{"go1.26.0", "go1.26.0", "go1.26.0"},
	}
	for _, tt := range tests {
		if got, ok := LaterToolchain(tt.a, tt.b); !ok || got != tt.want {
			t.Errorf("LaterToolchain(%q, %q) = %q, %v; want %q", tt.a, tt.b, got, ok, tt.want)
		}
	}
	if _, ok := LaterToolchain("go1.27.3", "default"); ok {
		t.Error("LaterToolchain accepted default")
	}
	// A first toolchain of another form is refused too; without the check,
	// LaterToolchain("default", "go1.27.3") would give go1.27.3.
	if _, ok := LaterToolchain("default", "go1.27.3"); ok {
		t.Error("LaterToolchain accepted default as the first toolchain")
	}
}

// TestOlderRelease: patches do not count; a suffix after a space, a tab or a hyphen is no part of
// the version; an empty version compares nothing; and one that names no release is older than any.
func TestOlderRelease(t *testing.T) {
	for _, tt := range []struct {
		built, toolchain string
		want             bool
	}{
		{"go1.26.7", "go1.27.5", true},
		{"go1.26.7", "go1.27.0", true},
		{"go1.27.3", "go1.27.5", false},
		{"go1.27.5", "go1.26.0", false},
		{"go1.27rc1", "go1.27.0", false},
		{"go1.26rc2", "go1.27.0", true},
		{"go1.26.7-X:nodwarf5", "go1.27.5", true},
		{"go1.27.5-X:nodwarf5", "go1.27.5", false},
		{"go1.27.5 (Red Hat 1.27.5-1.el10)", "go1.27.5", false},
		{"go1.27.5\tX:nodwarf5", "go1.27.5", false},
		{"go1.28-devel_abc Mon Jan 2 2026", "go1.27.5", false},
		{"go1.27.5+vendor", "go1.27.5", true},
		{"unknown", "go1.26.0", true},
		{"", "go1.27.5", false},
		{"go1.26.7", "", false},
	} {
		if got := OlderRelease(tt.built, tt.toolchain); got != tt.want {
			t.Errorf("OlderRelease(%q, %q) = %v, want %v", tt.built, tt.toolchain, got, tt.want)
		}
	}
}
