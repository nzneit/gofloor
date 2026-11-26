package repo

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseGoMod(t *testing.T) {
	tests := []struct {
		name, in string
		want     GoMod
	}{
		{
			"canonical", "module example.com/m\n\ngo 1.26.0\n\ntoolchain go1.27.3\n",
			GoMod{Module: "example.com/m", Go: "1.26.0", Toolchain: "go1.27.3"},
		},
		{
			"written by hand",
			"module \"example.com/q\" // the path\r\n\r\n// a comment\r\ngo 1.27\r\nrequire (\r\n\texample.com/a v1.0.0 // indirect\r\n)\r\n" +
				"ignore (\r\n\t./gen\r\n\t`node_modules` // any depth\r\n)\r\nignore ./tmp\r\n",
			GoMod{Module: "example.com/q", Go: "1.27", Ignore: []string{"./gen", "node_modules", "./tmp"}},
		},
		{"default", "module m\ngo 1.26.0\ntoolchain default\n", GoMod{Module: "m", Go: "1.26.0", Toolchain: "default"}},
		{
			"forms judged later", "module m\ngo 1.27rc2\ntoolchain go1.27.3-custom\n",
			GoMod{Module: "m", Go: "1.27rc2", Toolchain: "go1.27.3-custom"},
		},
		{"no go line", "module m\n", GoMod{Module: "m"}},
		{"ignore( with no space", "module m\nignore(\n\t./node_modules\n)\n", GoMod{Module: "m", Ignore: []string{"./node_modules"}}},
	}
	for _, tt := range tests {
		got, err := ParseGoMod([]byte(tt.in))
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: ParseGoMod = %+v, %v; want %+v", tt.name, got, err, tt.want)
		}
	}
	for _, bad := range []string{
		"module m\ngo 1.26.0\ngo 1.27.0\n",
		"module m\nignore (\n\t./a\n",
		"module \"example.com/m\n",
		"module m\ngo\n",
		// A ) outside a block, and a block that the go command does not let the go line open.
		"module m\n)\n",
		"module m\ngo (\n\t1.26.0\n)\n",
		"module m\ngo(\n\t1.26.0\n)\n",
	} {
		if _, err := ParseGoMod([]byte(bad)); err == nil {
			t.Errorf("ParseGoMod(%q) gave no error", bad)
		}
	}
}

func TestRequireAndReplaceLines(t *testing.T) {
	text := "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/a v1.0.0\n\nrequire (\n" +
		"\texample.com/b v1.0.0 // indirect\n\t\"example.com/c\" v1.0.0\n)\n\n" +
		"replace example.com/a => ../a\n\nreplace (\n" +
		"\texample.com/b v1.0.0 => example.com/fork v1.2.4\n\texample.com/b => example.com/other v0.5.0\n)\n"
	for _, data := range []string{text, strings.ReplaceAll(text, "\n", "\r\n")} {
		for path, want := range map[string]int{"example.com/a": 5, "example.com/b": 8, "example.com/c": 9, "example.com/d": 0} {
			if got := RequireLine([]byte(data), path); got != want {
				t.Errorf("RequireLine(%s) = %d, want %d", path, got, want)
			}
		}
		for _, tt := range []struct {
			path, version string
			want          int
		}{{"example.com/a", "", 12}, {"example.com/b", "v1.0.0", 15}, {"example.com/b", "", 16}, {"example.com/a", "v1.0.0", 0}} {
			if got := ReplaceLine([]byte(data), tt.path, tt.version); got != tt.want {
				t.Errorf("ReplaceLine(%s, %q) = %d, want %d", tt.path, tt.version, got, tt.want)
			}
		}
	}
	if got := RequireLine([]byte("require \"example.com/a v1.0.0\n"), "example.com/a"); got != 0 {
		t.Errorf("RequireLine of a text with an open quote = %d, want 0", got)
	}
	// require( and replace( with no space: the Go command reads the verb and the parenthesis
	// (tried on go1.26.0 and go1.27.3).
	noSpace := "module example.com/m\n\ngo 1.26.0\n\nrequire(\n\texample.com/a v1.0.0\n)\n\nreplace(\n\texample.com/a => ../a\n)\n"
	if got := RequireLine([]byte(noSpace), "example.com/a"); got != 6 {
		t.Errorf("RequireLine under require( = %d, want 6", got)
	}
	if got := ReplaceLine([]byte(noSpace), "example.com/a", ""); got != 10 {
		t.Errorf("ReplaceLine under replace( = %d, want 10", got)
	}
}
